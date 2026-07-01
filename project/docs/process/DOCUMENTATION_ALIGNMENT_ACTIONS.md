# DevBox — Documentation Alignment Actions

_Last updated: 2026-06-30_

## Purpose

This file keeps the documentation alignment work visible while DevBox moves from the original Python utility to the Go implementation.

The current normative product direction is:

```text
Architecture
    ↓
Stack
    ↓
Service
```

No additional public domain entity should be introduced without a new accepted ADR.

## Current Source of Truth

Use these documents as the current direction:

- `CURRENT_STATE.md`
- `docs/book/*`
- `adr/ADR-0018-naming-model-and-vocabulary.md`
- `adr/ADR-0019-domain-model-simplification.md`
- `decisions/DECISION_LOG.md`

Treat these as historical or partially stale until updated:

- `roadmap/devbox-roadmap.md`
- `roadmap/devbox-roadmap-v2.md`
- `roadmap/devbox-roadmap-v3.md`
- `roadmap/roadmap-v3.md`
- `architecture/domain.md`
- `architecture/overview.md`
- `philosophy/manifesto.md`
- `philosophy/principles.md`
- `specifications/service-schema.md`
- `specifications/architecture-schema.md`
- `examples/*`
- older ADRs that predate ADR-0019

## Open Alignment Actions

### P0 — Before Go implementation

- [ ] Mark old roadmaps as superseded or historical.
- [ ] Create a current implementation roadmap based on `CURRENT_STATE.md`.
- [ ] Update examples to use `service`, `stack` and `architecture`.
- [ ] Ensure active examples use only `service`, `stack`, `architecture` and `arch`.
- [ ] Ensure obsolete public entities do not appear in docs, examples, specs or ADRs.
- [ ] Update `architecture/domain.md` to the current three-entity model.
- [ ] Update `architecture/overview.md` to show only the current public flow.
- [ ] Keep Service manifests self-contained and aligned with the public model.
- [ ] Keep only active schema files under `specifications/`.
- [ ] Update `specifications/architecture-schema.md` title and example.

### P1 — During first Go milestone

- [ ] Document the v0 behavior that must be preserved in Go.
- [ ] Document v0 limitations that should not be carried forward.
- [x] Define the minimal Service manifest for `postgres`, `mongodb`, `valkey`, `nginx` and `minio`.
- [ ] Define the Docker Compose renderer contract for a single Service.
- [x] Define CLI output expectations for `service list`, `service info`, `service help`, `service up`, `service down` and `service logs`.
- [x] Remove public documentation for `service render`; rendering remains an internal system capability.
- [x] Document `service up --version` as the supported way to run a Service version different from the catalog default.
- [x] Add catalog loading and rendering examples that match the Go implementation.

### P2 — After first local workflow works

- [ ] Rework stack documentation around Services only.
- [ ] Define the first Stack manifests: `django-dev`, `fastapi-dev`, `keycloak-local`, `observability-local`.
- [ ] Define `lakehouse-minimal` as the first Architecture example.
- [ ] Revisit docs for workspaces, lock files and local state.
- [ ] Move cloud, providers, plugin system, website and community catalog details to future/backlog docs.

## Terminology Rules

- Public CLI should use `service`, `stack`, `architecture` and `arch`.
- New public commands must fit the current three-entity model.
- Obsolete public entities must not appear in implementation or documentation.
- The catalog remains the source of truth.
- Docker Compose files can inspire manifests, but must not become the long-term source of truth.

## Implementation Reminder

The first Go milestone should preserve the useful local behavior from v0 while adopting the current product model:

```bash
devbox service list
devbox service info postgres
devbox service help
devbox service up postgres
devbox service down postgres
devbox service logs postgres
```
