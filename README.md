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
90.6%
```

## Commands

```bash
devbox help
devbox version
devbox service
devbox service help
devbox service list
devbox service info postgres
devbox service up postgres
devbox service up postgres --version 16
devbox service status postgres
devbox service restart postgres
devbox service logs postgres
devbox service down postgres
devbox stack
devbox stack help
devbox stack list
devbox stack info keycloak-local
devbox stack render keycloak-local
devbox stack up keycloak-local
devbox stack down keycloak-local
devbox doctor
```

`devbox` without arguments shows the top-level help. `devbox service` without a subcommand shows the Service help. `devbox stack` without a subcommand shows the Stack help.

The renderer is an internal system capability. `devbox service render` is intentionally not part of the public CLI.

## Service Catalog

The catalog is embedded from JSON manifests in `internal/catalog/services`.

Current catalog contents:

- 5 curated MVP Services: `postgres`, `mongodb`, `valkey`, `nginx` and `minio`.
- 99 imported Services generated from `~/Containers/compose/*.yaml`.
- 104 Service manifests total.
- 4 Stack manifests: `django-dev`, `fastapi-dev`, `keycloak-local` and `observability-local`.

Multi-Service Compose files are split into individual manifests. Imported Services from those files use `<compose-file>-<service-name>` names, for example `druid-coordinator` and `postgres-pgadmin`.

Sensitive environment values in imported manifests are sanitized to `${VAR:-}` placeholders. The curated MVP Services keep explicit local-only development defaults.

## Stack Catalog

Stack manifests are embedded from JSON files in `internal/catalog/stacks`.

Each Stack declares an ordered list of Service names. DevBox resolves the Services from the catalog, preserves manifest order and rejects published-port conflicts before rendering or running the Stack.

`keycloak-local` currently resolves to:

- `postgres`
- `keycloak`

## Local Runtime

Before `service up` or `stack up`, DevBox checks:

- Docker executable availability.
- Docker Compose v2 availability.
- Docker daemon reachability.
- Published port availability.

Each Service or Stack workspace stores:

- `docker-compose.yml`
- `metadata.json`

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

- Start P3 Local Architectures with the active Architecture manifest schema.
- Resolve `Architecture -> Stacks -> Services`.
- Implement `devbox architecture list` and `devbox architecture info lakehouse-minimal`.
- Keep coverage at or above 90%.
