# CloudPilot

An educational resource-placement simulator in Go. It models CPU and memory requests and compares deterministic bin-packing and spreading strategies.

## Run

    go run ./cmd/cloudpilot
    go test -race ./...

## v0.1.0

- CPU and memory fit checks; no overcommit.
- BinPack prefers the most utilized feasible node.
- Spread prefers the least utilized feasible node.
- Stable node-ID tie-breaking and input validation.
- Pending workload explanations and immutable caller inputs.

This is a scheduling simulator, not a Kubernetes controller or cloud provisioning tool. It has no live cluster integration, topology constraints, autoscaling, preemption, persistence, or failure recovery. The combined utilization score is an educational heuristic, not an optimal scheduler.
