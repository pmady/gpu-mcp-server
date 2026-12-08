# Tools Reference

## list_gpus

Enumerate all GPUs (and MIG instances) on the node.

**Input:** none

**Output:**

```json
{
  "count": 2,
  "devices": [
    {
      "index": 0,
      "uuid": "GPU-aaaa-1111",
      "name": "NVIDIA A100-SXM4-80GB",
      "gpu_utilization_percent": 85,
      "memory_used_mib": 57344,
      "memory_total_mib": 81920
    }
  ]
}
```

## get_gpu_metrics

Detailed metrics for a single GPU by index or UUID.

**Input:**

| Field | Type | Description |
|-------|------|-------------|
| `index` | int (optional) | GPU device index (0-based) |
| `uuid` | string (optional) | GPU or MIG instance UUID |

Provide one of `index` or `uuid`.

**Output:**

```json
{
  "index": 0,
  "uuid": "GPU-aaaa-1111",
  "name": "NVIDIA A100-SXM4-80GB",
  "gpu_utilization_percent": 85,
  "memory_utilization_percent": 70,
  "memory_used_mib": 57344,
  "memory_total_mib": 81920,
  "temperature_celsius": 72,
  "power_draw_watts": 300,
  "power_limit_watts": 400,
  "pcie_tx_kbps": 0,
  "pcie_rx_kbps": 0,
  "nvlink_tx_mbps": 0,
  "nvlink_rx_mbps": 0
}
```

MIG instances add `is_mig`, `parent_gpu`, and `mig_profile` fields.

## get_gpu_processes

PID-level process attribution — who is using each GPU.

**Input:**

| Field | Type | Description |
|-------|------|-------------|
| `index` | int (optional) | Filter by GPU device index |
| `uuid` | string (optional) | Filter by GPU or MIG instance UUID |

**Output:**

```json
{
  "processes": [
    {
      "pid": 12345,
      "name": "python",
      "gpu_index": 0,
      "gpu_uuid": "GPU-aaaa-1111",
      "memory_used_mib": 4096,
      "type": "compute"
    }
  ]
}
```

The `type` field is `"compute"` or `"graphics"`.

## get_gpu_errors

Memory error and memory repair state for each physical GPU. MIG instances
share their parent's memory, so they are reported through the parent GPU.

**Input:**

| Field | Type | Description |
|-------|------|-------------|
| `index` | int (optional) | Filter by GPU device index |
| `uuid` | string (optional) | Filter by physical GPU UUID |

**Output:**

```json
{
  "count": 1,
  "devices_with_issues": 1,
  "devices": [
    {
      "index": 1,
      "uuid": "GPU-bbbb-2222",
      "name": "NVIDIA A100-SXM4-80GB",
      "ecc_supported": true,
      "ecc_enabled": true,
      "ecc": {
        "volatile": { "corrected": 12, "uncorrected": 2 },
        "aggregate": { "corrected": 40, "uncorrected": 2 }
      },
      "remapped_rows": {
        "correctable": 0,
        "uncorrectable": 2,
        "pending": true,
        "failed": false
      },
      "issues": [
        "2 uncorrected ECC errors since the driver loaded",
        "row remapping pending, reset the GPU to apply it"
      ]
    }
  ]
}
```

Volatile ECC counts reset when the driver reloads. Aggregate counts cover the
life of the device.

Which sections appear depends on the GPU. A section the GPU can't report is
left out instead of filled with zeros:

- `ecc` only appears when ECC is enabled. GPUs without ECC memory, such as
  most GeForce cards, report `"ecc_supported": false`.
- `retired_pages` appears on GPUs that retire bad memory pages (before Ampere).
- `remapped_rows` appears on GPUs that remap bad memory rows (Ampere and later).

`issues` lists conditions that need an operator: uncorrected ECC errors since
the driver loaded, a page retirement or row remap waiting for a GPU reset, or
a failed row remap. It is omitted when there are none.

## gpu_summary

Aggregate stats across all GPUs on the node.

**Input:** none

**Output:**

```json
{
  "device_count": 2,
  "avg_gpu_utilization": 52.5,
  "avg_memory_utilization": 42.5,
  "total_memory_used_mib": 69632,
  "total_memory_total_mib": 163840,
  "max_temperature_celsius": 72,
  "total_power_draw_watts": 375
}
```

## Resources

Besides tools, the server exposes the GPU layout as MCP resources. Clients
that support resources can load them into the agent's context up front, so
questions like "how many GPUs are there?" don't need a tool call.

Resources hold the layout only. Live readings such as utilization and
temperature come from the tools. The layout is read on every request, so MIG
instances created or destroyed while the server runs show up right away.

### gpu://topology

```json
{
  "driver_version": "550.90.07",
  "cuda_version": "12.4",
  "gpu_count": 2,
  "gpus": [
    {
      "index": 0,
      "uuid": "GPU-aaaa-1111",
      "name": "NVIDIA A100-SXM4-80GB",
      "memory_total_mib": 81920,
      "power_limit_watts": 400,
      "mig_enabled": true,
      "mig_instances": [
        { "index": 0, "uuid": "MIG-0001", "profile": "3g.40gb", "memory_total_mib": 40192 },
        { "index": 1, "uuid": "MIG-0002", "profile": "3g.40gb", "memory_total_mib": 40192 }
      ]
    },
    {
      "index": 1,
      "uuid": "GPU-bbbb-2222",
      "name": "NVIDIA A100-SXM4-80GB",
      "memory_total_mib": 81920,
      "power_limit_watts": 400,
      "mig_enabled": false
    }
  ]
}
```

### gpu://device/{index}

One entry from `gpus` above, by physical GPU index (0-based). Reading an index
that doesn't exist returns a resource-not-found error.
