# DevBox Manifesto

## Core Belief

Architectural knowledge is more valuable than deployment syntax.

Docker Compose, Terraform, Helm and Kubernetes manifests are implementation details. The durable asset is the description of a solution: its purpose, services, relationships, constraints and operational expectations.

## What DevBox Is

DevBox is a catalog-driven platform for provisioning reproducible development environments and reference architectures.

It allows a user to run a single service, compose a local stack, or materialize a complete architecture architecture.

## What DevBox Is Not

DevBox is not a Terraform replacement.
DevBox is not a Kubernetes platform.
DevBox is not a CI/CD system.
DevBox is not a cloud management platform.

DevBox sits one level above those tools and delegates execution to them.

## Principles

1. The catalog is the source of truth.
2. Every environment should be reproducible.
3. Local-first is the adoption path.
4. Cloud support must not corrupt the domain model.
5. Renderers are replaceable.
6. Services must be small and composable.
7. Architectures describe architecture, not vendors.
8. The CLI must remain useful for daily development.
