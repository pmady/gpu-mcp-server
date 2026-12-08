# Changelog

All notable changes to this project will be documented in this file.

## v0.3.0 (2026-12-08)

### New
- **feat:** `get_gpu_errors` tool: ECC error counts, retired pages (before Ampere) or remapped rows (Ampere and later), and a list of issues that need an operator (#28)
- **feat:** MCP resources `gpu://topology` and `gpu://device/{index}` with each GPU's name, UUID, memory, power limit and MIG layout (#8)
- **feat:** `get_gpu_metrics` reports `mig_enabled` on physical GPUs that have MIG mode on

### Go API
- `gpu.Collector` has a new `Errors()` method. Code that implements the interface outside this repo needs to add it. `gpu.Mock` gains `Errs` and `MIG` fields for tests.

### CI
- Keep `github/codeql-action` init and analyze on the same version, and group their Dependabot updates. CodeQL was failing on every run because of the mismatch.
- `ossf/scorecard-action` 2.5.0 to 2.6.0

## v0.2.1 (2026-12-07)

### Fixes
- **fix(helm):** The chart's default image tag pointed at `ghcr.io/pmady/gpu-mcp-server:0.1.0`, which was never published (release images are tagged `vX.Y.Z`). `appVersion` is now `v0.2.1`, so a default install pulls the image from this release.
- **ci(helm):** Publish the chart to `oci://ghcr.io/pmady/charts` when a `v*` tag is pushed. It used to wait for a `release: published` event, which never fires for releases created by the release workflow's `GITHUB_TOKEN`, so the chart was never published.

### Dependencies
- `github.com/modelcontextprotocol/go-sdk` v1.7.0 to v1.9.0
- `github.com/NVIDIA/go-nvml` v0.13.3-1 to v0.13.5-0
- `nvidia/cuda` base image 13.3.1 to 13.5.0
- GitHub Actions: codeql-action, scorecard-action, upload-artifact

### Docs
- Clearer README intro and feature list
- Citation metadata: `CITATION.cff` with ORCID, `codemeta.json`, Zenodo DOI
- `server.json` now points at the current release image

## v0.2.0 (2026-09-20)

### New
- **feat:** `get_gpu_processes` tool for PID-level GPU process attribution (#21)
- **feat:** Streamable HTTP transport with `--transport` and `--port` flags (#20)
- **feat:** `--version`/`-v` flag to print build version (#18)
- **feat:** Helm chart for Kubernetes DaemonSet deployment (#23)

### Improvements
- **docs:** Sample JSON output section in README (#17)
- **docs:** Cursor and Windsurf MCP client config examples (#22)
- **ci:** CGO build verification job (#21)
- **ci:** Helm chart lint, render, unit test, and OCI publish workflow (#23)
- **ci:** Upgrade golangci-lint-action to v7 for v2 config support

### Fixes
- **fix:** Handle `collector.Close()` return value (errcheck)
- **fix:** Migrate `.golangci.yml` to v2 schema

## v0.1.0 (2026-05-15)

### New
- Initial release
- MCP server exposing NVIDIA GPU metrics via stdio transport
- Tools: `list_gpus`, `get_gpu_metrics`, `gpu_summary`
- MIG (Multi-Instance GPU) support
- Mock collector for testing without GPU hardware
- Docker image and CI workflow
