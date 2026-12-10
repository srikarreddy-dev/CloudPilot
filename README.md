# CloudPilot

## v0.9.0 development preview

Fixed-placement priority admission/preemption simulation, utilization metrics, strategy comparison and measured synthetic scheduling benchmark. See [milestones and limits](docs/v0.9.md). AI-assisted educational implementation.

## v0.4.0 milestone

ScaleOut retries deterministic priority placement with fresh template nodes up to a configured limit. It models batch capacity planning, not live Kubernetes autoscaling or scale-in.

## v0.3.0 milestone

SchedulePriority sorts workloads by descending priority then ID; SimulateFailure recomputes placement on surviving nodes from the original capacities. This is a full what-if replan, not live migration or preemption.

An educational resource-placement simulator in Go. It models CPU and memory requests, deterministic bin-packing/spreading, required node labels and anti-affinity groups.

## Run

    go run ./cmd/cloudpilot
    go test -race ./...

## v0.2.0

- CPU and memory fit checks; no overcommit.
- BinPack and Spread heuristics with stable tie-breaking.
- Required node-label selectors.
- Anti-affinity groups place at most one workload from a group on each node.
- Explicit pending reasons when constraints or capacity prevent placement.
- Caller input is not mutated.

This is a scheduling simulator, not a Kubernetes controller or cloud provisioning tool. It has no live cluster integration, topology-aware scoring, autoscaling, preemption, persistence, node health or failure recovery. The combined utilization score is an educational heuristic, not an optimal scheduler.
