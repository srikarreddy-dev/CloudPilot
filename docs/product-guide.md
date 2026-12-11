# CloudPilot — product guide and edition specification

**Public engineering preview; no paid edition is available.** Product focus: Infrastructure placement and simulated cost estimates. Existing core and merged preview are implemented; other tier descriptions are proposed requirements. Public visibility does not grant a license.

## Setup and first workflow

Go 1.22+. Run `go test -race ./...`, `go vet ./...`, then `go run ./cmd/cloudpilot`.

Call `scheduler.EstimateCost(result, hourlyMicros)` using the scheduler Result and an explicit uniform positive price in microcurrency units per active node-hour. A result with one active node and price 250000 produces hourlyMicros 250000. Zero prices and arithmetic overflow are rejected. This is not an actual provider bill and idle provisioned node costs are excluded.

## Verification and troubleshooting

- Run README verification commands on the checked-out revision, where permitted.
- [Post-merge CI evidence](https://github.com/srikarreddy-dev/CloudPilot/actions/runs/48640332369) is historical, not a warranty.
- Use synthetic inputs. Report revision, environment, configuration and sanitized errors; never submit secrets.
- Do not infer safety or correctness from a missing finding or failed report.

## Edition specification

| Edition | Scope | Release requirement |
|---|---|---|
| Community | Existing documented core | Publicly viewable; reuse rights not established |
| Pro | Uniform simulated capacity-cost estimates and strategy comparisons; explicit pricing metadata and report exports | Preview implemented; remaining features require documented API, positive and negative tests, clean-install verification and versioned outputs |
| Team | Shared scenario registry, versioned assumptions and approvals | Planned; demonstrate scope isolation, authorized collaboration, configuration history and conflict handling |
| Enterprise | Controlled live integration, least privilege, audit retention and independent validation against real workloads | Planned; threat model, least privilege, recovery/retention tests, independent review and support terms |
| Commercial/OEM | Support, integration and separately negotiated add-ons | Not offered; ownership, dependency and written agreement review required |

## Security and operational boundaries

In-memory deterministic scheduling simulation; no live provisioning, Kubernetes integration or guarantee of optimality. No service-level agreement, hosted service or compliance certification is promised.

## Licensing and distribution

No LICENSE file is currently present and the README does not declare reuse rights. Public visibility is not permission to copy, redistribute or commercialize the source. Before distributing any edition, the maintainer must verify ownership, dependency obligations and any contributor rights and choose and publish appropriate terms. The planned model is a permissively licensed core where authorized, paid support or services and separately developed add-ons under reviewed terms. This guide grants no additional rights, and sets no pricing or entitlement system.

## Release checklist

- [ ] Resolve and publish approved license and notices before distribution.
- [ ] Complete remaining Pro functionality with end-to-end tests.
- [ ] Complete Team and Enterprise isolation, governance and audit controls.
- [ ] Publish versioned artifacts, user/administrator guides and upgrade/rollback notes.
- [ ] Independently review release and document support/security contact arrangements.

## Strategy cost comparison preview

Call `scheduler.CompareCost(nodes, jobs, hourlyMicros)` to compare BinPack and Spread on the same inputs. Both results report active-node hourly cost, placed count and pending count. Compare completion before interpreting cost differences. A cheaper incomplete scenario is not automatically preferable. The uniform price is a user assumption; no cloud resources are provisioned and idle-node charges are not modeled.

## Versioned scenario profile (local collaboration preview)

Use `scheduler.ReviewScenario(nodes, jobs, scheduler.ScenarioProfile{SchemaVersion:1, Revision:2, HourlyMicros:100, MaxHourlyMicros:200, MaxPending:0})`. Both strategies are evaluated against the same cost and pending-work limits. Reports retain the typed assumptions and strategy outcomes. Store them in a reviewed source revision. These are simulations, not provisioning or actual cloud billing.

## Audit evidence preview

Use `scheduler.ScenarioEvidence(nodes, jobs, profile)` to bind ordered scenario inputs, policy and simulated outcomes to a SHA-256 digest over Go JSON encoding. Workload IDs and assumptions are bound; store the digest independently. No live billing, provisioning, signature or immutable audit storage.

## Release source inventory

Run `python3 tools/release_inventory.py > /tmp/source-inventory.json` from a clean repository root and `python3 tools/release_inventory.py --verify /tmp/source-inventory.json` against the same revision. CI tests the inventory tool and archives a bounded, deterministic manifest of tracked regular files, Git blob IDs and SHA-256 hashes of checkout bytes. Dirty tracked files and unsupported file types fail closed; untracked files are intentionally excluded. This requires a trusted checkout with no concurrent writer, and line-ending conversion can change hashes. It is a source inventory, not a dependency SBOM, signed provenance, reproducible binary build or security certification. Retain the manifest independently.
