# DevBox — Current State

_Last updated: 2026-07-01_

## Project Status

DevBox has completed the first Go MVP milestones for the local Service workflow, the curated Service catalog, reliable local runtime diagnostics and the initial Stack workflow.

The Go module has been promoted to the repository root using the standard Go layout:

- `cmd/devbox`
- `internal/*`
- `testdata/*`
- `Makefile`
- `go.mod`

The original Python implementation remains under `devbox/versions/v0` as historical reference. The active implementation is the Go CLI at the repository root.

## Product Vision

DevBox is a catalog-driven architecture provisioning platform.

It starts as a local-first CLI to create, render and run development environments using Docker Compose.

Long term, DevBox may support other targets such as Kubernetes, Helm, Terraform/OpenTofu, AWS, Azure and GCP through renderers.

## Current Strategic Decision

DevBox must remain useful for the maintainer before trying to become popular.

The initial success criterion is simple:

> The maintainer should stop writing repetitive Docker Compose files manually for common local development environments.

## Public Domain Model

The public model has been simplified to three concepts:

```text
Architecture
    ↓
Stack
    ↓
Service
```

## Definitions

### Service

The smallest executable unit in DevBox.

Examples:

- postgres
- mongodb
- valkey
- nginx
- minio
- keycloak

Example:

```bash
devbox service up postgres
```

### Stack

A group of Services that forms a functional development environment.

Examples:

- django-dev
- fastapi-dev
- keycloak-local
- observability-local
- gitlab-local

Example:

```bash
devbox stack up keycloak-local
```

### Architecture

A reference architecture composed of one or more Stacks.

Examples:

- lakehouse
- event-driven
- data-platform
- reverse-etl
- medallion

Example:

```bash
devbox architecture up lakehouse --target local --profile minimal
```

Short form:

```bash
devbox arch up lakehouse --target local
```

## Vocabulary Policy

The public vocabulary is intentionally limited to:

- Service
- Stack
- Architecture

No other public domain entity should be introduced unless it represents a real product concept that cannot be expressed by the current model.

## Current Priorities

1. Keep the project local-first.
2. Move from embedded Services toward catalog manifests.
3. Keep test coverage at or above 90%.
4. Avoid cloud support until the local workflow is stable.

## Explicit Non-Priorities

These are not first-phase goals:

- Terraform/OpenTofu renderer
- Kubernetes renderer
- Helm renderer
- Public marketplace
- Plugin system
- Cloud deployment
- Paid hosting
- Large external catalog ingestion
- AI-based compose generation
- Full website/blog implementation

## Important Engineering Principles

- The catalog is the source of truth.
- The CLI, website and future API are catalog consumers.
- The Core must not depend on Docker, Terraform, Kubernetes or cloud providers.
- Renderers transform a resolved graph into artifacts.
- Providers import metadata only; they are not the source of truth.
- Use an in-memory graph first; do not introduce a graph database.
- Prefer established industry terms over DevBox-specific vocabulary.
- Build the tool that is useful every day before building the ambitious platform.

## Implemented MVP Through P3 Stacks

The Go MVP implementation is complete through the initial Stack milestone:

```bash
devbox doctor
devbox service list
devbox service info postgres
devbox service help
devbox service
devbox service up postgres
devbox service up postgres --version 16
devbox service status postgres
devbox service restart postgres
devbox service down postgres
devbox service logs postgres
devbox stack
devbox stack help
devbox stack list
devbox stack info keycloak-local
devbox stack render keycloak-local
devbox stack up keycloak-local
devbox stack down keycloak-local
```

The Docker Compose renderer exists as an internal capability. The public `service render` command was removed during Pre-P1.

Latest validation:

```text
go test ./...
make coverage   # 90.6%
make build
docker compose -f testdata/compose/postgres.yaml config
manual CLI validation for imported Service manifests
manual Docker validation for service up/logs/down
manual CLI validation for root help, service help and hidden service render
```

The embedded catalog currently contains:

- 104 Service JSON manifests: 5 curated MVP Services and 99 imported Services from `~/Containers/compose/*.yaml`.
- 4 Stack JSON manifests: `django-dev`, `fastapi-dev`, `keycloak-local` and `observability-local`.

Real Docker execution for `up`, `logs` and `down` was validated successfully.

Live Docker execution for `devbox stack up keycloak-local` is pending an explicit validation run.

## Next Implementation Step

Continue P3 with Local Architectures:

```text
Define the current Architecture manifest schema and implement the first Architecture list/info workflow.
```

## Recommended First Services

- postgres
- mongodb
- valkey
- nginx
- minio

## Recommended First Stacks

- django-dev
- fastapi-dev
- keycloak-local
- observability-local

## Recommended First Architecture

- lakehouse-minimal

## Quality Bar

Minimum coverage is a release gate:

```text
90%
```

Any implementation milestone below 90% test coverage is not considered complete.

Testing strategy:

- unit tests for domain and resolver
- integration tests for catalog loading
- golden tests for Docker Compose rendering
- CLI E2E tests for common workflows


V0 Path: /run/media/msantos/data/marcus.santos/Projects/MRSoftware/devbox/devbox/versions/v0
Go MVP Path: /run/media/msantos/data/marcus.santos/Projects/MRSoftware/devbox
Project Book: /run/media/msantos/data/marcus.santos/Projects/MRSoftware/devbox/project/docs/book
Documentation Alignment Actions: /run/media/msantos/data/marcus.santos/Projects/MRSoftware/devbox/project/docs/process/DOCUMENTATION_ALIGNMENT_ACTIONS.md
