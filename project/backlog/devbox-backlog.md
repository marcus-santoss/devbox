# DevBox Product Backlog

_Last updated: 2026-07-01_

## Backlog Principle

The backlog is organized around product value:

```text
Make DevBox useful locally every day
    -> stabilize Service
    -> compose Stacks
    -> materialize Architectures
    -> expand targets, catalog, site and providers later
```

The current public model is:

```text
Architecture
    ↓
Stack
    ↓
Service
```

No additional public domain entity should be introduced unless the current model cannot express the product need.

## Item Format

```text
[Priority][Area][Type] Title
```

Priorities:

- `P0`: required for first useful Go CLI milestone.
- `Pre-P1`: corrections required before starting the curated Service catalog.
- `P1`: required for a curated local Service catalog.
- `P2`: required for reliable repeated local use.
- `P3`: required for Stacks and Architectures.
- `P4`: quality, documentation and polish.
- `Future`: explicitly out of the first local milestone.

Areas:

- `CLI`
- `Catalog`
- `Renderer`
- `Runtime`
- `Resolver`
- `Docs`
- `Quality`
- `Future`

Types:

- `Feature`
- `Task`
- `Test`
- `Cleanup`
- `ADR`
- `Spike`

## P0 — Local Foundation

Goal: replace the Python v0 with a useful Go CLI for daily local work.

Status: complete.

Notes:

- Final validated coverage: 91.4%.
- `up`, `down` and `logs` are implemented and covered through an injected runtime runner.
- Real Docker execution for `up`, `logs` and `down` was validated successfully.

- [x] `[P0][CLI][Task]` Create Go project skeleton.
- [x] `[P0][CLI][Task]` Configure `go.mod`.
- [x] `[P0][CLI][Task]` Choose and wire CLI framework.
- [x] `[P0][CLI][Feature]` Implement `devbox version`.
- [x] `[P0][CLI][Feature]` Implement `devbox help`.
- [x] `[P0][Catalog][Feature]` Load a minimal local catalog.
- [x] `[P0][CLI][Feature]` Implement `devbox service list`.
- [x] `[P0][CLI][Feature]` Implement `devbox service info postgres`.
- [x] `[P0][CLI][Feature]` Implement `devbox service render postgres`.
- [x] `[P0][CLI][Feature]` Implement `devbox service up postgres`.
- [x] `[P0][CLI][Feature]` Implement `devbox service down postgres`.
- [x] `[P0][CLI][Feature]` Implement `devbox service logs postgres`.
- [x] `[P0][Renderer][Feature]` Implement Docker Compose rendering for one Service.
- [x] `[P0][Test][Test]` Add unit tests for CLI command wiring.
- [x] `[P0][Test][Test]` Add golden test for rendered `postgres` compose output.
- [x] `[P0][Quality][Task]` Enforce minimum 90% coverage for implemented packages.
- [x] `[P0][Quality][Task]` Fail CI when coverage is below 90%.
- [x] `[P0][Quality][Task]` Treat coverage below 90% as milestone-blocking.

Done when:

```bash
devbox service up postgres
devbox service logs postgres
devbox service down postgres
```

work better than the Python v0 for the maintainer.

Coverage gate:

```text
coverage >= 90%
```

This is mandatory for every implementation milestone.

## Pre-P1 — MVP Service CLI Adjustments

Goal: close the MVP CLI gaps before starting the curated Service catalog work.

Status: complete.

Notes:

- `service render` was implemented during P0 to validate renderer behavior and is now removed from the public user CLI.
- That specific public removal was a temporary product decision and was superseded later when render became a first-class public capability again.
- Public Service CLI behavior should focus on daily user workflows: discover, inspect, start, stop and inspect logs.
- Calling `devbox service` without a subcommand opens the Service help.
- Version override support is available in `service up` before catalog manifests become the source of truth.
- Final validated coverage after Pre-P1: 92.0%.

- [x] `[Pre-P1][CLI][Feature]` Add `devbox service help` with full Service command and subcommand descriptions.
- [x] `[Pre-P1][CLI][Feature]` Make `devbox service` without subcommands show the Service help.
- [x] `[Pre-P1][CLI][Feature]` Add `--version` to `devbox service up <name>` so users can run a Service version different from the catalog default.
- [x] `[Pre-P1][CLI][Cleanup]` Remove `devbox service render <name>` from the public user CLI.
- [x] `[Pre-P1][Renderer][Cleanup]` Keep rendering available only as an internal system capability.
- [x] `[Pre-P1][Docs][Task]` Update public command documentation so `service render` is not presented as a user command.
- [x] `[Pre-P1][Test][Test]` Cover `service help`, `service up --version` and the absence of public `service render`.
- [x] `[Pre-P1][Quality][Task]` Keep `coverage >= 90%` after the CLI adjustment.

Done when:

```bash
devbox service
devbox service help
devbox service up postgres --version 16
```

worked as public commands during Pre-P1, while `devbox service render postgres` remained temporarily hidden from users.

## P1 — Service Catalog

Goal: turn useful Compose definitions into a curated Service catalog.

Status: complete.

Next focus:

- Define the active Service manifest shape.
- Move from embedded Service definitions to catalog manifests.
- Keep Docker Compose rendering deterministic.
- Preserve coverage above 90%.

Notes:

- Service manifests are JSON files embedded from `internal/catalog/services`.
- The catalog contains 104 Services: 5 curated MVP Services plus 99 imported Services from `~/Containers/compose/*.yaml`.
- Multi-Service Compose files were split into individual Service manifests using `<compose-file>-<service-name>` naming.
- Final validated coverage after P1: 92.1%.
- `docker compose config` validated the rendered `postgres` golden Compose file.

- [x] `[P1][Catalog][Task]` Define the current `Service` manifest schema.
- [x] `[P1][Catalog][Cleanup]` Keep Service manifests self-contained and aligned with the public model.
- [x] `[P1][Catalog][Task]` Create `postgres` Service manifest.
- [x] `[P1][Catalog][Task]` Create `mongodb` Service manifest.
- [x] `[P1][Catalog][Task]` Create `valkey` Service manifest.
- [x] `[P1][Catalog][Task]` Create `nginx` Service manifest.
- [x] `[P1][Catalog][Task]` Create `minio` Service manifest.
- [x] `[P1][Catalog][Feature]` Validate required manifest fields.
- [x] `[P1][Catalog][Feature]` Reject unsupported `apiVersion`.
- [x] `[P1][Renderer][Task]` Render deterministic Compose YAML.
- [x] `[P1][Renderer][Test]` Validate rendered Compose with `docker compose config`.
- [x] `[P1][Docs][Task]` Document Service manifest fields.
- [x] `[P1][Test][Task]` Create catalog fixtures for Service loading tests.
- [x] `[P1][Catalog][Bonus]` Import local Compose Services from `~/Containers/compose/*.yaml` as individual JSON manifests.

Done when:

The first catalog-backed Services can be loaded from manifests and generate valid, deterministic and tested Docker Compose output through the internal renderer.

## P2 — Reliable Local Runtime

Goal: make local execution predictable and diagnosable.

Status: complete.

Notes:

- Runtime execution now goes through an internal Docker Compose wrapper.
- `service up` checks Docker, Docker Compose, Docker daemon and published ports before execution.
- Service workspaces save `docker-compose.yml` and `metadata.json`.
- Final validated coverage after P2: 90.8%.

- [x] `[P2][Runtime][Feature]` Create internal wrapper for `docker compose`.
- [x] `[P2][CLI][Feature]` Implement `devbox service status <name>`.
- [x] `[P2][CLI][Feature]` Implement `devbox service restart <name>`.
- [x] `[P2][Runtime][Feature]` Detect missing Docker installation.
- [x] `[P2][Runtime][Feature]` Detect Docker daemon not running.
- [x] `[P2][Runtime][Feature]` Detect occupied ports before execution.
- [x] `[P2][CLI][Feature]` Implement `devbox doctor`.
- [x] `[P2][Runtime][Task]` Create local workspace directory.
- [x] `[P2][Runtime][Task]` Save generated artifacts before execution.
- [x] `[P2][Runtime][Task]` Save minimal execution metadata.
- [x] `[P2][Quality][Task]` Improve error messages for common Docker failures.

Done when the user can understand common failures without debugging Docker manually.

## P3 — Stacks

Goal: compose Services into useful local environments.

Status: complete.

Notes:

- Stack manifests are JSON files embedded from `internal/catalog/stacks`.
- The resolver preserves Service order from the Stack manifest.
- Published-port conflicts are detected before rendering or running a Stack.
- `stack up` and `stack down` use isolated workspaces under `stacks/<name>`.
- Final validated coverage after P3 Stacks: 90.2%.
- Live Docker validation for `devbox stack up keycloak-local` and `devbox stack down keycloak-local` completed successfully.

- [x] `[P3][Catalog][Task]` Define current `Stack` manifest schema.
- [x] `[P3][Resolver][Feature]` Resolve `Stack -> Services`.
- [x] `[P3][CLI][Feature]` Implement `devbox stack list`.
- [x] `[P3][CLI][Feature]` Implement `devbox stack info keycloak-local`.
- [x] `[P3][CLI][Feature]` Implement `devbox stack render keycloak-local`.
- [x] `[P3][CLI][Feature]` Implement `devbox stack up keycloak-local`.
- [x] `[P3][CLI][Feature]` Implement `devbox stack down keycloak-local`.
- [x] `[P3][Catalog][Task]` Create `django-dev` Stack manifest.
- [x] `[P3][Catalog][Task]` Create `fastapi-dev` Stack manifest.
- [x] `[P3][Catalog][Task]` Create `keycloak-local` Stack manifest.
- [x] `[P3][Catalog][Task]` Create `observability-local` Stack manifest.
- [x] `[P3][Resolver][Test]` Test port conflict detection.
- [x] `[P3][Resolver][Test]` Test deterministic Service ordering.
- [x] `[P3][Renderer][Test]` Add golden tests for Stack rendering.

Done when:

```bash
devbox stack up keycloak-local
```

starts a functional local environment without manual Compose work.

## P3 — Local Architectures

Goal: validate the third level of the public model while staying local-first.

Status: complete.

Notes:

- Architecture manifests are JSON files embedded from `internal/catalog/architectures`.
- The MVP supports direct Stack selection and optional profiles inside each Architecture manifest.
- `architecture render` is public and currently outputs Docker Compose YAML for the resolved local graph.
- `architecture up` writes `docker-compose.yml`, `metadata.json`, `README.md` and `graph.mmd`.
- Final validated coverage after P3 Local Architectures: 90.2%.
- Live Docker validation for `devbox architecture up lakehouse-minimal --target local --profile minimal` completed successfully.

- [x] `[P3][Catalog][Task]` Define current `Architecture` manifest schema.
- [x] `[P3][Resolver][Feature]` Resolve `Architecture -> Stacks -> Services`.
- [x] `[P3][Resolver][Feature]` Implement Architecture profiles.
- [x] `[P3][CLI][Feature]` Implement `devbox architecture list`.
- [x] `[P3][CLI][Feature]` Implement `devbox architecture info lakehouse-minimal`.
- [x] `[P3][CLI][Feature]` Implement `devbox architecture render lakehouse-minimal`.
- [x] `[P3][CLI][Feature]` Implement `devbox architecture up lakehouse-minimal`.
- [x] `[P3][CLI][Feature]` Support `devbox arch` alias.
- [x] `[P3][Catalog][Task]` Create `lakehouse-minimal` Architecture manifest.
- [x] `[P3][Docs][Feature]` Generate a local README for rendered Architecture workspaces.
- [x] `[P3][Docs][Feature]` Generate a simple Mermaid diagram from the resolved graph.

Done when:

```bash
devbox arch up lakehouse-minimal --target local
```

generates and runs a minimal local architecture.

## P4 — Product Quality

Goal: make DevBox pleasant and safe for repeated daily use.

- [ ] `[P4][CLI][Feature]` Improve table output.
- [ ] `[P4][CLI][Feature]` Add `--json`.
- [ ] `[P4][CLI][Feature]` Add `--quiet`.
- [ ] `[P4][CLI][Feature]` Add suggestions when a catalog item does not exist.
- [ ] `[P4][Catalog][Feature]` Implement simple local search.
- [ ] `[P4][Catalog][Feature]` Implement `devbox validate catalog`.
- [ ] `[P4][Docs][Task]` Document local installation.
- [ ] `[P4][Quality][Task]` Add Makefile.
- [ ] `[P4][Quality][Task]` Add CI.
- [ ] `[P4][Quality][Task]` Add local release build.
- [ ] `[P4][Test][Task]` Add CLI E2E tests for common workflows.

Done when DevBox feels like a working tool instead of a prototype.

## P4 — Documentation Alignment

Goal: stop documentation drift and make the current product model obvious.

- [ ] `[P4][Docs][Cleanup]` Mark old roadmaps as superseded or historical.
- [ ] `[P4][Docs][Task]` Create a current implementation roadmap based on `CURRENT_STATE.md`.
- [ ] `[P4][Docs][Cleanup]` Update examples to use `service`, `stack` and `architecture`.
- [ ] `[P4][Docs][Cleanup]` Ensure active examples use only `service`, `stack`, `architecture` and `arch`.
- [ ] `[P4][Docs][Cleanup]` Ensure no obsolete public entity appears in docs, examples, specs or ADRs.
- [ ] `[P4][Docs][Cleanup]` Update `architecture/domain.md` to the current three-entity model.
- [ ] `[P4][Docs][Cleanup]` Update `architecture/overview.md` to show only the current public flow.
- [ ] `[P4][Docs][Cleanup]` Update `specifications/service-schema.md`.
- [ ] `[P4][Docs][Cleanup]` Keep only active schema files under `specifications/`.
- [ ] `[P4][Docs][Cleanup]` Update `specifications/architecture-schema.md`.
- [ ] `[P4][Docs][Cleanup]` Add superseded notes to older ADRs where appropriate.
- [ ] `[P4][Docs][Task]` Keep `docs/process/DOCUMENTATION_ALIGNMENT_ACTIONS.md` updated.

Done when a new reader sees a single public model: `Architecture -> Stack -> Service`.

## Future — Controlled Expansion

Goal: preserve ambition without contaminating the first local milestone.

- [ ] `[Future][Catalog][Feature]` Remote catalog sync.
- [ ] `[Future][Catalog][Feature]` Multiple catalog sources.
- [ ] `[Future][Future][Feature]` Docker Hub metadata provider.
- [ ] `[Future][Future][Feature]` GitHub metadata provider.
- [ ] `[Future][Future][Feature]` Bitnami metadata provider.
- [ ] `[Future][Future][Feature]` LinuxServer metadata provider.
- [ ] `[Future][Docs][Feature]` Generated catalog website.
- [ ] `[Future][Docs][Feature]` Local architecture dashboard.
- [ ] `[Future][Future][Feature]` Plugin system.
- [ ] `[Future][Renderer][Feature]` Kubernetes renderer.
- [ ] `[Future][Renderer][Feature]` Helm renderer.
- [ ] `[Future][Renderer][Feature]` Terraform/OpenTofu renderer.
- [ ] `[Future][Future][Feature]` AWS target.
- [ ] `[Future][Future][Feature]` Azure target.
- [ ] `[Future][Future][Feature]` GCP target.
- [ ] `[Future][Catalog][Feature]` Community catalogs.
- [ ] `[Future][Future][Feature]` VS Code extension.

Entry rule:

Future items should only move into active work after Service, Stack and local Architecture workflows are stable, tested and useful.
