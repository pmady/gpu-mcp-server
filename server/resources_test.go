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
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pmady/gpu-mcp-server/gpu"
)

// connect starts h on an in-memory transport and returns a client session.
func connect(t *testing.T, h *Handler) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)

	serverT, clientT := mcp.NewInMemoryTransports()
	ss, err := h.srv.Connect(ctx, serverT, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() { _ = ss.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	cs, err := client.Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func readJSON(t *testing.T, cs *mcp.ClientSession, uri string, v any) {
	t.Helper()
	res, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: uri})
	if err != nil {
		t.Fatalf("read %s: %v", uri, err)
	}
	if len(res.Contents) != 1 {
		t.Fatalf("read %s: got %d contents, want 1", uri, len(res.Contents))
	}
	c := res.Contents[0]
	if c.URI != uri || c.MIMEType != "application/json" {
		t.Errorf("read %s: got uri %q mime %q", uri, c.URI, c.MIMEType)
	}
	if err := json.Unmarshal([]byte(c.Text), v); err != nil {
		t.Fatalf("read %s: decode %q: %v", uri, c.Text, err)
	}
}

func TestResources_Advertised(t *testing.T) {
	cs := connect(t, newTestHandler())
	ctx := context.Background()

	res, err := cs.ListResources(ctx, nil)
	if err != nil {
		t.Fatalf("list resources: %v", err)
	}
	if len(res.Resources) != 1 || res.Resources[0].URI != "gpu://topology" {
		t.Errorf("resources = %+v, want only gpu://topology", res.Resources)
	}

	tmpl, err := cs.ListResourceTemplates(ctx, nil)
	if err != nil {
		t.Fatalf("list resource templates: %v", err)
	}
	if len(tmpl.ResourceTemplates) != 1 || tmpl.ResourceTemplates[0].URITemplate != "gpu://device/{index}" {
		t.Errorf("templates = %+v, want only gpu://device/{index}", tmpl.ResourceTemplates)
	}
}

func TestResources_Topology(t *testing.T) {
	cs := connect(t, newTestHandler())

	var topo GPUTopology
	readJSON(t, cs, "gpu://topology", &topo)

	if topo.GPUCount != 2 || len(topo.GPUs) != 2 {
		t.Fatalf("gpu_count = %d with %d gpus, want 2", topo.GPUCount, len(topo.GPUs))
	}
	if topo.DriverVersion != "550.90.07" || topo.CUDAVersion != "12.4" {
		t.Errorf("versions = %q / %q, want 550.90.07 / 12.4", topo.DriverVersion, topo.CUDAVersion)
	}
	g := topo.GPUs[1]
	if g.Index != 1 || g.UUID != "GPU-bbbb-2222" || g.MemTotal != 81920 || g.PowerCap != 400 {
		t.Errorf("gpus[1] = %+v", g)
	}
	if g.MIGEnabled || len(g.MIGInstances) != 0 {
		t.Errorf("gpus[1] should have no MIG: %+v", g)
	}
}

func TestResources_TopologyWithMIG(t *testing.T) {
	m := gpu.NewMock([]gpu.Metrics{
		{Index: 0, UUID: "GPU-aaaa-1111", Name: "NVIDIA A100-SXM4-80GB", MemTotal: 81920, MIGEnabled: true},
		{Index: 1, UUID: "GPU-bbbb-2222", Name: "NVIDIA A100-SXM4-80GB", MemTotal: 81920},
		// MIG mode on, no instances created yet.
		{Index: 2, UUID: "GPU-cccc-3333", Name: "NVIDIA A100-SXM4-80GB", MemTotal: 81920, MIGEnabled: true},
	})
	m.MIG = []gpu.Metrics{
		{Index: 0, UUID: "MIG-0001", IsMIG: true, ParentGPU: 0, MIGProfile: "3g.40gb", MemTotal: 40192},
		{Index: 1, UUID: "MIG-0002", IsMIG: true, ParentGPU: 0, MIGProfile: "3g.40gb", MemTotal: 40192},
	}
	cs := connect(t, New(m, "test"))

	var topo GPUTopology
	readJSON(t, cs, "gpu://topology", &topo)

	if topo.GPUCount != 3 {
		t.Fatalf("gpu_count = %d, want 3 physical GPUs", topo.GPUCount)
	}
	g0 := topo.GPUs[0]
	if !g0.MIGEnabled || len(g0.MIGInstances) != 2 {
		t.Fatalf("gpus[0] = %+v, want MIG with 2 instances", g0)
	}
	if g0.MIGInstances[1].UUID != "MIG-0002" || g0.MIGInstances[1].Profile != "3g.40gb" {
		t.Errorf("gpus[0].mig_instances[1] = %+v", g0.MIGInstances[1])
	}
	if topo.GPUs[1].MIGEnabled {
		t.Errorf("gpus[1] should not have MIG enabled")
	}
	if g2 := topo.GPUs[2]; !g2.MIGEnabled || len(g2.MIGInstances) != 0 {
		t.Errorf("gpus[2] = %+v, want MIG enabled with no instances", g2)
	}
}

func TestResources_Device(t *testing.T) {
	cs := connect(t, newTestHandler())

	var g GPUInfo
	readJSON(t, cs, "gpu://device/1", &g)
	if g.Index != 1 || g.UUID != "GPU-bbbb-2222" {
		t.Errorf("device 1 = %+v", g)
	}
}

func TestResources_DeviceNotFound(t *testing.T) {
	cs := connect(t, newTestHandler())
	for _, uri := range []string{"gpu://device/7", "gpu://device/-1", "gpu://device/abc"} {
		if _, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: uri}); err == nil {
			t.Errorf("read %s: expected an error", uri)
		}
	}
}

func TestResources_EmptyNode(t *testing.T) {
	cs := connect(t, New(gpu.NewMock(nil), "test"))

	var topo GPUTopology
	readJSON(t, cs, "gpu://topology", &topo)
	if topo.GPUCount != 0 || topo.GPUs == nil {
		t.Errorf("got %+v, want gpu_count 0 and an empty list", topo)
	}
}
