/*
Copyright 2026 The gpu-mcp-server Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	topologyURI       = "gpu://topology"
	devicePrefix      = "gpu://device/"
	deviceURITemplate = devicePrefix + "{index}"
	jsonMIME          = "application/json"
)

// GPUTopology is the layout of the GPUs on this node: what is installed and
// how it is partitioned, without live readings.
type GPUTopology struct {
	DriverVersion string    `json:"driver_version,omitempty"`
	CUDAVersion   string    `json:"cuda_version,omitempty"`
	GPUCount      int       `json:"gpu_count"`
	GPUs          []GPUInfo `json:"gpus"`
}

// GPUInfo describes one physical GPU and its MIG instances.
type GPUInfo struct {
	Index        int       `json:"index"`
	UUID         string    `json:"uuid"`
	Name         string    `json:"name"`
	MemTotal     uint64    `json:"memory_total_mib"`
	PowerCap     uint32    `json:"power_limit_watts"`
	MIGEnabled   bool      `json:"mig_enabled"`
	MIGInstances []MIGInfo `json:"mig_instances,omitempty"`
}

// MIGInfo describes one MIG instance on a physical GPU.
type MIGInfo struct {
	Index    int    `json:"index"`
	UUID     string `json:"uuid"`
	Profile  string `json:"profile,omitempty"`
	MemTotal uint64 `json:"memory_total_mib"`
}

// registerResources exposes the GPU layout as MCP resources, so an agent can
// load it as context instead of calling a tool for basic questions like
// "how many GPUs are there?". Live readings stay in the tools.
func (h *Handler) registerResources() {
	h.srv.AddResource(&mcp.Resource{
		URI:         topologyURI,
		Name:        "gpu-topology",
		Title:       "GPU topology",
		Description: "GPUs on this node with names, UUIDs, memory, power limits and MIG layout, plus driver and CUDA versions. No live utilization; use the tools for that.",
		MIMEType:    jsonMIME,
	}, h.readTopology)

	h.srv.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: deviceURITemplate,
		Name:        "gpu-device",
		Title:       "GPU device",
		Description: "One physical GPU by index (0-based) with its name, UUID, memory, power limit and MIG layout",
		MIMEType:    jsonMIME,
	}, h.readDevice)
}

// topology reads the layout on every request rather than caching it at
// start, because MIG instances can be created or destroyed while the server
// runs. The NVML calls involved are cheap.
func (h *Handler) topology() (GPUTopology, error) {
	count, err := h.collector.Count()
	if err != nil {
		return GPUTopology{}, fmt.Errorf("counting GPUs: %w", err)
	}

	topo := GPUTopology{GPUs: []GPUInfo{}}
	pos := make(map[int]int, count) // physical index -> position in topo.GPUs
	for i := 0; i < count; i++ {
		m, err := h.collector.ByIndex(i)
		if err != nil {
			slog.Warn("skipping device in topology", "index", i, "err", err)
			continue
		}
		if topo.DriverVersion == "" {
			topo.DriverVersion = m.DriverVersion
			topo.CUDAVersion = m.CUDAVersion
		}
		pos[i] = len(topo.GPUs)
		topo.GPUs = append(topo.GPUs, GPUInfo{
			Index:      i,
			UUID:       m.UUID,
			Name:       m.Name,
			MemTotal:   m.MemTotal,
			PowerCap:   m.PowerCap,
			MIGEnabled: m.MIGEnabled,
		})
	}

	all, err := h.collector.All()
	if err != nil {
		return GPUTopology{}, fmt.Errorf("reading MIG instances: %w", err)
	}
	for _, m := range all {
		if !m.IsMIG {
			continue
		}
		p, ok := pos[m.ParentGPU]
		if !ok {
			continue
		}
		g := &topo.GPUs[p]
		g.MIGEnabled = true
		g.MIGInstances = append(g.MIGInstances, MIGInfo{
			Index:    m.Index,
			UUID:     m.UUID,
			Profile:  m.MIGProfile,
			MemTotal: m.MemTotal,
		})
	}

	topo.GPUCount = len(topo.GPUs)
	return topo, nil
}

func (h *Handler) readTopology(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	topo, err := h.topology()
	if err != nil {
		return nil, err
	}
	return jsonResource(req.Params.URI, topo)
}

func (h *Handler) readDevice(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	uri := req.Params.URI
	index, err := strconv.Atoi(strings.TrimPrefix(uri, devicePrefix))
	if err != nil || !strings.HasPrefix(uri, devicePrefix) {
		return nil, mcp.ResourceNotFoundError(uri)
	}

	topo, err := h.topology()
	if err != nil {
		return nil, err
	}
	for _, g := range topo.GPUs {
		if g.Index == index {
			return jsonResource(uri, g)
		}
	}
	return nil, mcp.ResourceNotFoundError(uri)
}

func jsonResource(uri string, v any) (*mcp.ReadResourceResult, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encoding %s: %w", uri, err)
	}
	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{{
			URI:      uri,
			MIMEType: jsonMIME,
			Text:     string(data),
		}},
	}, nil
}
