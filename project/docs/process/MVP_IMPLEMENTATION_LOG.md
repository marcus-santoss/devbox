# DevBox MVP Implementation Log

_Last updated: 2026-07-01_

This log keeps implementation traceability from the beginning of the Go MVP.

## Source Context

- Current state: `CURRENT_STATE.md`
- Product backlog: `backlog/devbox-backlog.md`
- Go MVP path: `/run/media/msantos/data/marcus.santos/Projects/MRSoftware/devbox`
- Public model: `Architecture -> Stack -> Service`
- Coverage gate: `coverage >= 90%`

## Implementation Entries

### 2026-06-30 — Go skeleton

Implemented:

- Go module.
- `cmd/devbox` entrypoint.
- `devbox help`.
- `devbox version`.
- Unit tests for CLI wiring.
- `Makefile` with `test`, `coverage` and `build`.

Validation:

- `go test ./...`
- `make coverage`
- `make build`

### 2026-06-30 — CLI command router

Implemented:

- Internal command router in `internal/cli`.
- Command registration.
- Aliases.
- Deterministic help output.

Validation:

- `go test ./...`
- `make coverage`
- `make build`

### 2026-06-30 — Minimal local catalog

Implemented:

- Embedded local Service catalog in `internal/catalog`.
- Initial Services: `postgres`, `mongodb`, `valkey`, `nginx`, `minio`.
- Catalog validation.
- Sorted Service listing API.
- Service lookup API.

Validation:

- `go test ./...`
- `make coverage`
- `make build`

### 2026-06-30 — Service list command

Implemented:

- `devbox service list`.
- Help output includes `service`.
- CLI tests for list output and service subcommand errors.

Validation:

- `go test ./...`
- `make coverage`
- `make build`
- Manual command: `./bin/devbox service list`

### 2026-06-30 — Service info command

Implemented:

- `devbox service info <name>`.
- Service details output for name, description, image, ports, environment keys and volumes.
- CLI tests for success, missing name and missing Service.

Validation:

- `go test ./...`
- `make coverage` — total coverage 91.7%
- `make build`
- Manual command: `./bin/devbox service info postgres`
- Manual error check: `./bin/devbox service info missing`

### 2026-06-30 — Service render command

Implemented:

- Docker Compose renderer for one Service in `internal/render/compose`.
- `devbox service render <name>`.
- Golden test for `postgres` Compose output.
- CLI tests for success, missing name and missing Service.

Validation:

- `go test ./...`
- `make coverage` — total coverage 92.5%
- `make build`
- Manual command: `./bin/devbox service render postgres`
- Manual error check: `./bin/devbox service render missing`

### 2026-06-30 — Service up command

Implemented:

- Local runtime executor in `internal/runtime`.
- Workspace creation for rendered Service artifacts.
- Compose file writing to `services/<name>/docker-compose.yml`.
- Docker Compose execution through an injectable command runner.
- `devbox service up <name>`.
- CLI tests for success, missing name, missing Service and runtime errors.
- Runtime tests for workspace creation, Compose writing, runner invocation and error paths.

Validation:

- `go test ./...`
- `make coverage` — total coverage 91.8%
- `make build`
- Real Docker execution was not run during this implementation turn to avoid starting containers unintentionally.

### 2026-06-30 — Service down command

Implemented:

- Runtime `Down` execution using an existing Service workspace.
- Docker Compose command: `docker compose -f <compose-file> down -t0`.
- `devbox service down <name>`.
- CLI tests for success, missing name, missing Service and runtime errors.
- Runtime tests for Compose lookup, runner invocation, missing Compose file and runner errors.

Validation:

- `go test ./...`
- `make coverage` — total coverage 91.6%
- `make build`
- Real Docker execution was not run during this implementation turn to avoid stopping containers unintentionally.

### 2026-07-01 — Service logs command

Implemented:

- Runtime `Logs` execution using an existing Service workspace.
- Docker Compose command: `docker compose -f <compose-file> logs -f`.
- `devbox service logs <name>`.
- CLI tests for success, missing name, missing Service and runtime errors.
- Runtime tests for Compose lookup, runner invocation, missing Compose file and runner errors.

Validation:

- `go test ./...`
- `make coverage` — total coverage 91.4%
- `make build`
- Real Docker execution was not run during this implementation turn to avoid following live container logs unintentionally.

## MVP P0 Closure

Status: complete.

Completed commands:

```bash
devbox help
devbox version
devbox service list
devbox service info postgres
devbox service render postgres
devbox service up postgres
devbox service down postgres
devbox service logs postgres
```

Final validation:

```text
go test ./...
make coverage   # 91.4%
make build
manual Docker validation for service up/logs/down
```

Manual Docker validation completed successfully:

```bash
./bin/devbox service up postgres
./bin/devbox service logs postgres
./bin/devbox service down postgres
```

Note: real Docker execution was validated after explicit maintainer confirmation.

Recommended next steps:

1. Complete Pre-P1 CLI adjustments: `service help`, `service up --version` and removal of public `service render`.
2. Start P1 by defining the active Service manifest schema.
3. Replace embedded Service definitions with catalog-backed manifests.
4. Keep Docker Compose rendering deterministic during the migration.
5. Keep `coverage >= 90%` as a blocking gate.

### 2026-07-01 — Pre-P1 Service CLI adjustments

Status: complete.

Implemented:

- `devbox service help` with Service command and subcommand descriptions.
- `devbox service` without subcommands now opens the Service help.
- `devbox service up <name> --version <version>` for temporary image tag override without changing the catalog default.
- Public removal of `devbox service render <name>`.
- Internal renderer kept in `internal/render/compose` and still covered by golden tests.

Validation:

```text
go test ./...
make coverage   # 92.0%
make build
./bin/devbox
./bin/devbox service
./bin/devbox service help
./bin/devbox service render postgres   # returns unknown service subcommand: render
```

Recommended next steps:

1. Start P1 by defining the active Service manifest schema.
2. Replace embedded Service definitions with catalog-backed manifests.
3. Keep Docker Compose rendering deterministic during the migration.
4. Keep `coverage >= 90%` as a blocking gate.

### 2026-07-01 — P1 Service catalog manifests

Status: complete.

Implemented:

- JSON Service manifest schema for the Go MVP.
- Embedded manifest catalog under `internal/catalog/services`.
- Catalog loader based on `fs.FS` and `go:embed`.
- Service manifests for `postgres`, `mongodb`, `valkey`, `nginx` and `minio`.
- Manifest validation for `apiVersion`, `kind`, metadata, image, ports, volumes and duplicate names.
- In-memory catalog fixtures for loader tests.
- Renderer coverage for all default catalog Services.
- Service schema, catalog architecture and PostgreSQL example documentation updates.

Validation:

```text
go test ./...
make coverage   # 92.1%
make build
docker compose -f testdata/compose/postgres.yaml config
./bin/devbox service list
./bin/devbox service info minio
```

Note: `./bin/devbox service up postgres --version 16` was not used as a live runtime validation in this turn. It attempted to write the runtime workspace under `~/.devbox` and was blocked by the sandbox before Docker execution. The version override behavior remains covered through the injected runner tests.

Recommended next steps:

1. Start P2 by improving runtime reliability checks.
2. Detect missing Docker and inactive Docker daemon before execution.
3. Detect occupied ports before starting a Service.
4. Keep `coverage >= 90%` as a blocking gate.

### 2026-07-01 — P1 bonus local Compose import

Status: complete.

Implemented:

- Imported 99 Services from 56 Compose files in `~/Containers/compose/*.yaml`.
- Preserved the 5 curated MVP manifests.
- Split multi-Service Compose files into individual JSON Service manifests.
- Used `<compose-file>-<service-name>` naming for Services imported from multi-Service Compose files.
- Kept generated manifests compatible with the active MVP Service schema: image, ports, environment variables and named volumes.
- Sanitized sensitive environment values in imported manifests to `${VAR:-}` placeholders.
- Updated catalog tests for the 104-Service catalog baseline.

Validation:

```text
go test ./...
make coverage   # 92.1%
make build
./bin/devbox service info druid-coordinator
./bin/devbox service info postgres-postgres
./bin/devbox service list   # 104 Services plus header
```

### 2026-07-01 — Repository Go layout

Status: complete.

Implemented:

- Promoted the Go module from the historical `devbox/versions/mvp` path to the repository root.
- Kept the standard Go directories at root: `cmd/`, `internal/` and `testdata/`.
- Kept `project/` as the documentation, backlog, ADR and traceability area.
- Kept `devbox/versions/v0/` as the historical Python implementation.
- Added a root `README.md` with project overview, commands, structure and documentation map.
- Updated `.gitignore` for Go build/test artifacts and historical Python cache files.

Validation:

```text
go test ./...
make coverage
make build
```

### 2026-07-01 — P2 reliable local runtime

Status: complete.

Implemented:

- Internal `DockerCompose` wrapper for all Docker Compose calls.
- `devbox doctor` for local runtime diagnostics.
- `devbox service status <name>`.
- `devbox service restart <name>`.
- Runtime checks for missing Docker executable.
- Runtime checks for missing Docker Compose v2.
- Runtime checks for inactive or unreachable Docker daemon.
- Published-port availability checks before `service up`.
- Workspace creation and artifact persistence before execution.
- `metadata.json` saved beside the generated `docker-compose.yml`.
- Clearer error messages for common Docker and workspace failures.

Validation:

```text
go test ./...
make coverage   # 90.8%
make build
```

Recommended next steps:

1. Start P3 by defining the active Stack manifest schema.
2. Implement `devbox stack list`.
3. Implement `devbox stack info keycloak-local`.
4. Keep `coverage >= 90%` as a blocking gate.

### 2026-07-01 — P3 Stack workflow

Status: complete.

Implemented:

- JSON Stack manifest schema for the Go MVP.
- Embedded Stack manifest catalog under `internal/catalog/stacks`.
- Stack manifests for `django-dev`, `fastapi-dev`, `keycloak-local` and `observability-local`.
- Catalog validation for Stack metadata, declared Services, duplicate names and unknown Service references.
- Resolver for `Stack -> Services` with deterministic Service order.
- Published-port conflict detection for resolved Stacks.
- Docker Compose rendering for resolved Stacks.
- Golden test for the `keycloak-local` rendered Compose output.
- `devbox stack` and `devbox stack help`.
- `devbox stack list`.
- `devbox stack info keycloak-local`.
- `devbox stack render keycloak-local`.
- `devbox stack up keycloak-local`.
- `devbox stack down keycloak-local`.
- Runtime workspace support under `stacks/<name>`.
- Stack execution metadata beside the rendered `docker-compose.yml`.

Validation:

```text
go test ./...
make coverage   # 90.6%
make build
./bin/devbox stack list
./bin/devbox stack info keycloak-local
./bin/devbox stack render keycloak-local
```

Note: the original implementation step stopped before live Docker validation. That validation was completed later in the 2026-07-03 closure step.

Recommended next steps:

1. Run live validation for `./bin/devbox stack up keycloak-local` and `./bin/devbox stack down keycloak-local`.
2. Continue P3 with Local Architectures.
3. Define the active Architecture manifest schema.
4. Keep `coverage >= 90%` as a blocking gate.

### 2026-07-03 — Public render capability and P3 Local Architectures

Status: complete.

Implemented:

- Restored `devbox service render <name>` as a public CLI capability.
- Kept `devbox stack render <name>` public.
- Added Architecture manifests under `internal/catalog/architectures`.
- Added `Architecture` validation, lookup and resolution in the embedded catalog.
- Added optional Architecture profiles.
- Added `lakehouse-minimal` as the first MVP Architecture.
- Added `lakehouse-minimal` Stack to support the first Architecture flow.
- Added `devbox architecture`, `devbox architecture help`, `devbox architecture list`, `devbox architecture info`, `devbox architecture render` and `devbox architecture up`.
- Added `devbox arch` alias.
- Added local Architecture workspace generation with `docker-compose.yml`, `metadata.json`, `README.md` and `graph.mmd`.
- Fixed the `keycloak` catalog manifest to use a valid pinned image tag: `quay.io/keycloak/keycloak:24.0.5`.

Validation:

```text
go test ./...
make coverage   # 90.2%
make build
./bin/devbox service render postgres
./bin/devbox architecture list
./bin/devbox architecture info lakehouse-minimal
./bin/devbox architecture render lakehouse-minimal --profile minimal
```

Live validation status:

- `devbox stack up keycloak-local` completed successfully.
- `devbox stack down keycloak-local` completed successfully.
- `devbox architecture up lakehouse-minimal --target local --profile minimal` completed successfully.
- Architecture workspace artifacts `README.md` and `graph.mmd` were generated and validated.
