# DevBox

DevBox is a local-first CLI for running development Services from a curated catalog.

The current public model is:

```text
Architecture
    ↓
Stack
    ↓
Service
```

The Go implementation now lives at the repository root using the conventional Go layout:

```text
cmd/devbox/        CLI entrypoint
internal/catalog/  embedded Service catalog and validation
internal/cli/      command routing and user-facing CLI behavior
internal/render/   internal renderers
internal/runtime/  local Docker Compose runtime
testdata/          golden files and test fixtures
project/           product documentation, ADRs, backlog and traceability
```

## Development

```bash
make test
make coverage
make build
```

Coverage below 90% blocks milestone completion.

Latest validated coverage:

```text
90.2%
```

## Commands

```bash
devbox help
devbox version
devbox service
devbox service help
devbox service list
devbox service info postgres
devbox service render postgres
devbox service up postgres
devbox service up postgres --version 16
devbox service up postgres --image postgres:16 --target-port 5432 --published-port 55432
devbox service up postgres --env POSTGRES_DB:demo --volume $PWD/data:/var/lib/postgresql/data
devbox service status postgres
devbox service restart postgres
devbox service logs postgres
devbox service down postgres
devbox stack
devbox stack help
devbox stack list
devbox stack info keycloak
devbox stack render keycloak
devbox stack up keycloak
devbox stack down keycloak
devbox architecture
devbox architecture help
devbox architecture list
devbox architecture info lakehouse
devbox architecture render lakehouse
devbox architecture up lakehouse --target local
devbox architecture down lakehouse
devbox arch up lakehouse --target local
devbox doctor
```

`devbox` without arguments shows the top-level help. `devbox service`, `devbox stack` and `devbox architecture` without a subcommand show their own help.

Rendering is a public product capability. The current local renderer outputs Docker Compose YAML for Services, Stacks and Architectures.

## Service Catalog

The catalog is embedded from JSON manifests in `internal/catalog/services`.

Current catalog contents:

- 5 curated MVP Services: `postgres`, `mongodb`, `valkey`, `nginx` and `minio`.
- 79 imported Services generated from `~/Containers/compose/*.yaml`.
- 84 Service manifests total.
- 12 Stack manifests: `airflow`, `django-dev`, `druid`, `fastapi-dev`, `flink`, `keycloak`, `lakehouse`, `observability`, `openmetadata`, `pinot`, `pulsar` and `trino`.
- 1 Architecture manifest: `lakehouse`.

Multi-Service Compose files are normalized into pure product or component Service names. Stack-specific customization now belongs in Stack manifests through inline overrides.

Sensitive environment values in imported manifests are sanitized to `${VAR:-}` placeholders. The curated MVP Services keep explicit local-only development defaults.

## Stack Catalog

Stack manifests are embedded from JSON files in `internal/catalog/stacks`.

Each Stack declares an ordered list of service entries. A stack entry can reference a catalog Service directly or define inline overrides for `image`, `ports`, `volumes` and `env`. DevBox preserves manifest order and rejects published-port conflicts before rendering or running the Stack.

`keycloak` currently resolves to:

- `postgres`
- `keycloak`

## Architecture Catalog

Architecture manifests are embedded from JSON files in `internal/catalog/architectures`.

Each Architecture resolves ordered Stacks and then ordered Services. The MVP supports optional profiles and a local target.

`lakehouse` currently resolves to:

- Stack: `lakehouse`
- Services: `minio`, `trino-coordinator`, `pyspark`

## Local Runtime

Before `service up`, `stack up` or `architecture up`, DevBox checks:

- Docker executable availability.
- Docker Compose v2 availability.
- Docker daemon reachability.
- Published port availability.

Each Service, Stack or Architecture workspace stores:

- `docker-compose.yml`
- `metadata.json`

Architecture workspaces also store:

- `README.md`
- `graph.mmd`

`devbox doctor` runs the Docker and Docker Compose diagnostics without starting a Service.

## Documentation Map

Primary project state:

- [Current State](project/CURRENT_STATE.md)
- [Product Backlog](project/backlog/devbox-backlog.md)
- [MVP Implementation Log](project/docs/process/MVP_IMPLEMENTATION_LOG.md)
- [Documentation Alignment Actions](project/docs/process/DOCUMENTATION_ALIGNMENT_ACTIONS.md)

Product book:

- [Book README](project/docs/book/README.md)
- [Full DevBook](project/docs/book/devbook.md)
- [Origin](project/docs/book/chapter-01-origin.md)
- [Product Vision](project/docs/book/chapter-02-product-vision.md)
- [Domain Model](project/docs/book/chapter-03-domain-model.md)
- [Catalog and Renderers](project/docs/book/chapter-04-catalog-and-renderers.md)
- [Scope and Discipline](project/docs/book/chapter-05-scope-and-discipline.md)
- [Future](project/docs/book/chapter-06-future.md)

Architecture:

- [Catalog](project/architecture/catalog.md)
- [Domain](project/architecture/domain.md)
- [Overview](project/architecture/overview.md)
- [Providers](project/architecture/providers.md)
- [Renderers](project/architecture/renderers.md)
- [Testing](project/architecture/testing.md)

Specifications:

- [Service Schema](project/specifications/service-schema.md)
- [Stack Schema](project/specifications/stack-schema.md)
- [Architecture Schema](project/specifications/architecture-schema.md)
- [Renderer API](project/specifications/renderer-api.md)
- [Provider API](project/specifications/provider-api.md)

Examples:

- [PostgreSQL Service](project/examples/service-postgres.md)
- [Keycloak Stack](project/examples/stack-keycloak.md)
- [Lakehouse Architecture](project/examples/architecture-lakehouse.md)

Decisions:

- [Decision Log](project/decisions/DECISION_LOG.md)
- [ADRs](project/adr)

Historical implementation:

- `devbox/versions/v0/` keeps the original Python implementation for reference.

## Next Steps

- Start P4 polish and documentation alignment.
- Add CLI E2E coverage for the main public workflows.
- Keep coverage at or above 90%.
