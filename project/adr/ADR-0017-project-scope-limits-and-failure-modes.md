# ADR-0017 — Project Scope, Limits and Failure Modes

## Status

Proposed

## Context

DevBox has the potential to grow into many directions: Docker Compose, Kubernetes, Terraform, cloud providers, providers, website, plugins and community catalogs.

This flexibility is valuable, but it is also the main risk of the project. A solo-maintained project can fail if it tries to solve too many problems before becoming useful in its original local-first use case.

## Decision

DevBox will remain local-first until the local workflow is stable, tested and useful for daily development.

Cloud targets, plugins, public catalogs and advanced providers are future extensions. They must not block the first working releases.

## Primary Success Criteria

The project is successful if the maintainer can use it daily to:

- run individual local services;
- compose small local stacks;
- avoid repeatedly writing Docker Compose files;
- reproduce known development environments;
- document reusable architecture knowledge.

Popularity, monetization and market adoption are optional outcomes, not primary success criteria.

## Main Failure Modes

### 1. Trying to solve everything

DevBox must not attempt to implement every renderer, every cloud provider and every catalog source before shipping a useful local version.

### 2. Becoming only a Docker Compose wrapper

DevBox must provide architectural knowledge and reusable catalog definitions, not only execute Compose files.

### 3. Catalog maintenance overload

The official catalog must start small and curated. It should contain what is useful, tested and maintainable.

### 4. Cloud complexity too early

Cloud support introduces IAM, networking, billing, regions, secrets, DNS, quotas and security concerns. It must be delayed until the local engine is stable.

### 5. Over-documentation before implementation

After the foundational ADRs are created, implementation must take priority. New ideas should go to the backlog unless they are required for the current milestone.

## Guardrails

- Local-first before cloud.
- Small catalog before large catalog.
- Working CLI before website.
- Docker Compose renderer before Terraform/Kubernetes renderers.
- Curated manifests before external providers.
- Daily usefulness before market ambition.

## Consequences

This decision intentionally slows down some ambitious areas of the project. The trade-off is better focus, higher probability of completion and a stronger foundation.
