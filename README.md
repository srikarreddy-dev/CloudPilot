# CloudPilot

[Product guide and edition roadmap](docs/product-guide.md) — usage, limits and planned commercial tiers.

**A Go resource-placement and scheduling simulator.**  
**Version:** 1.0.0-rc.1 · **Status:** Release candidate, not a live cluster controller.

CloudPilot models CPU and memory placement, deterministic bin-packing and spreading, label constraints, anti-affinity, priority ordering, scale-out planning and simulated preemption.

## Capabilities

- CPU and memory fit checks without overcommit.
- BinPack and Spread heuristics with deterministic tie-breaking.
- Required node-label selectors and anti-affinity groups.
- Priority scheduling and failure what-if replanning.
- Fixed-placement admission simulation that evicts only lower-priority jobs.
- Bounded scale-out planning and CPU/memory utilization comparisons.

## Quick start

Requires Go 1.22+.

\`\`\`bash
go test -race ./...
go vet ./...
go run ./cmd/cloudpilot
go test -run '^$' -bench BenchmarkCompare -benchtime=20x ./scheduler
\`\`\`

## Architecture and limits

All operations are in-memory simulations. Admission/preemption reports hypothetical victims and does not evict real workloads. Scale-out creates simulated template nodes; it does not provision cloud resources. The algorithms are deterministic greedy heuristics, not globally optimal placement. There is no Kubernetes API integration, migration, persistent state, live health monitoring or production autoscaling.

See [v0.9 implementation notes](docs/v0.9.md) and the [v1.0 release gate](docs/v1.0-release-checklist.md).

## License status

No LICENSE file or SPDX license is currently declared. Do not assume reuse or redistribution rights until the maintainer chooses and records a license.
