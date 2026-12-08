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

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFindIssues(t *testing.T) {
	tests := []struct {
		name string
		info ErrorInfo
		want []string
	}{
		{
			name: "no ECC, nothing to report",
			info: ErrorInfo{},
		},
		{
			name: "corrected errors alone are not an issue",
			info: ErrorInfo{ECC: &ECCCounts{Volatile: &ECCErrorCount{Corrected: 100}}},
		},
		{
			name: "uncorrected volatile errors",
			info: ErrorInfo{ECC: &ECCCounts{Volatile: &ECCErrorCount{Uncorrected: 3}}},
			want: []string{"3 uncorrected ECC errors"},
		},
		{
			name: "aggregate only does not count as current",
			info: ErrorInfo{ECC: &ECCCounts{Aggregate: &ECCErrorCount{Uncorrected: 5}}},
		},
		{
			name: "page retirement pending",
			info: ErrorInfo{RetiredPages: &RetiredPages{DoubleBitECC: 1, Pending: true}},
			want: []string{"page retirement pending"},
		},
		{
			name: "row remap pending and failed",
			info: ErrorInfo{RemappedRows: &RemappedRows{Pending: true, Failed: true}},
			want: []string{"row remapping pending", "row remapping failed"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.info.FindIssues()
			if len(got) != len(tt.want) {
				t.Fatalf("FindIssues() = %v, want %d issues", got, len(tt.want))
			}
			for i, prefix := range tt.want {
				if !strings.HasPrefix(got[i], prefix) {
					t.Errorf("issue %d = %q, want prefix %q", i, got[i], prefix)
				}
			}
		})
	}
}

// Sections a GPU can't report must be absent from the JSON, not zero.
func TestErrorInfoJSONOmitsUnsupportedSections(t *testing.T) {
	b, err := json.Marshal(ErrorInfo{Index: 0, UUID: "GPU-x", Name: "NVIDIA GeForce RTX 4090"})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"ecc"`, `"retired_pages"`, `"remapped_rows"`, `"issues"`} {
		if strings.Contains(string(b), key) {
			t.Errorf("JSON %s contains %s", b, key)
		}
	}
	for _, key := range []string{`"ecc_supported":false`, `"ecc_enabled":false`} {
		if !strings.Contains(string(b), key) {
			t.Errorf("JSON %s is missing %s", b, key)
		}
	}
}
