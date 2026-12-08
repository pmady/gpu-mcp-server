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

package gpu

import "fmt"

// Metrics is a point-in-time snapshot for a single GPU or MIG instance.
type Metrics struct {
	Index         int    `json:"index"`
	UUID          string `json:"uuid"`
	Name          string `json:"name"`
	DriverVersion string `json:"driver_version,omitempty"`
	CUDAVersion   string `json:"cuda_version,omitempty"`
	GPUUtil       uint32 `json:"gpu_utilization_percent"`
	MemUtil       uint32 `json:"memory_utilization_percent"`
	MemUsed       uint64 `json:"memory_used_mib"`
	MemTotal      uint64 `json:"memory_total_mib"`
	TempC         uint32 `json:"temperature_celsius"`
	PowerW        uint32 `json:"power_draw_watts"`
	PowerCap      uint32 `json:"power_limit_watts"`
	// bus throughput
	PCIeTxKBps   uint32 `json:"pcie_tx_kbps"`
	PCIeRxKBps   uint32 `json:"pcie_rx_kbps"`
	NVLinkTxMBps uint64 `json:"nvlink_tx_mbps"`
	NVLinkRxMBps uint64 `json:"nvlink_rx_mbps"`
	// MIGEnabled is set on a physical GPU that has MIG mode turned on.
	MIGEnabled bool `json:"mig_enabled,omitempty"`
	// MIG fields — zero for non-MIG GPUs
	IsMIG      bool   `json:"is_mig,omitempty"`
	ParentGPU  int    `json:"parent_gpu,omitempty"`
	MIGProfile string `json:"mig_profile,omitempty"`
}

// ProcessInfo describes a single process using GPU resources.
type ProcessInfo struct {
	PID        uint32 `json:"pid"`
	Name       string `json:"name"`
	GPUIndex   int    `json:"gpu_index"`
	GPUUUID    string `json:"gpu_uuid,omitempty"`
	MemUsedMiB uint64 `json:"memory_used_mib"`
	// Type is "compute" or "graphics".
	Type string `json:"type"`
}

// ErrorInfo is the memory error and memory repair state of one physical GPU.
// MIG instances share their parent's memory, so they are not listed
// separately. Sections the GPU can't report are left out.
type ErrorInfo struct {
	Index int    `json:"index"`
	UUID  string `json:"uuid"`
	Name  string `json:"name"`
	// ECCSupported is false on GPUs without ECC memory, such as most
	// GeForce cards.
	ECCSupported bool `json:"ecc_supported"`
	ECCEnabled   bool `json:"ecc_enabled"`
	// ECC is set only when ECC is enabled.
	ECC *ECCCounts `json:"ecc,omitempty"`
	// RetiredPages is set on GPUs that retire bad memory pages (before Ampere).
	RetiredPages *RetiredPages `json:"retired_pages,omitempty"`
	// RemappedRows is set on GPUs that remap bad memory rows (Ampere and later).
	RemappedRows *RemappedRows `json:"remapped_rows,omitempty"`
	// Issues lists conditions an operator should act on. See FindIssues.
	Issues []string `json:"issues,omitempty"`
}

// ECCCounts holds ECC error counters. Volatile counts reset when the driver
// reloads. Aggregate counts cover the life of the device.
type ECCCounts struct {
	Volatile  *ECCErrorCount `json:"volatile,omitempty"`
	Aggregate *ECCErrorCount `json:"aggregate,omitempty"`
}

// ECCErrorCount is a pair of corrected and uncorrected error counts.
type ECCErrorCount struct {
	Corrected   uint64 `json:"corrected"`
	Uncorrected uint64 `json:"uncorrected"`
}

// RetiredPages counts memory pages taken out of service, by cause.
type RetiredPages struct {
	SingleBitECC int `json:"single_bit_ecc"`
	DoubleBitECC int `json:"double_bit_ecc"`
	// Pending means a page is marked for retirement and the GPU needs a
	// reset for it to take effect.
	Pending bool `json:"pending"`
}

// RemappedRows counts memory rows replaced with spare rows.
type RemappedRows struct {
	Correctable   int `json:"correctable"`
	Uncorrectable int `json:"uncorrectable"`
	// Pending means a remap is waiting for a GPU reset.
	Pending bool `json:"pending"`
	// Failed means a remap was needed and couldn't be done.
	Failed bool `json:"failed"`
}

// FindIssues returns the conditions in e that need an operator's attention,
// worded for a person or an agent to act on. It returns nil when there are
// none.
func (e ErrorInfo) FindIssues() []string {
	var out []string
	if e.ECC != nil && e.ECC.Volatile != nil && e.ECC.Volatile.Uncorrected > 0 {
		out = append(out, fmt.Sprintf("%d uncorrected ECC errors since the driver loaded", e.ECC.Volatile.Uncorrected))
	}
	if e.RetiredPages != nil && e.RetiredPages.Pending {
		out = append(out, "page retirement pending, reset the GPU to apply it")
	}
	if e.RemappedRows != nil {
		if e.RemappedRows.Pending {
			out = append(out, "row remapping pending, reset the GPU to apply it")
		}
		if e.RemappedRows.Failed {
			out = append(out, "row remapping failed, the GPU needs service")
		}
	}
	return out
}

// Collector reads GPU metrics from the node.
// Implementations must be safe for concurrent use.
type Collector interface {
	All() ([]Metrics, error)
	ByIndex(index int) (Metrics, error)
	ByUUID(uuid string) (Metrics, error)
	Count() (int, error)
	// Processes returns the processes currently using each GPU on the node.
	Processes() ([]ProcessInfo, error)
	// Errors returns the memory error state of each physical GPU.
	Errors() ([]ErrorInfo, error)
	Close() error
}
