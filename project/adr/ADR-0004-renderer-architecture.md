# ADR-0004 — Renderer Architecture

## Status

Proposed

## Decision

DevBox Core will produce a solution graph. Renderers transform that graph into deployment artifacts.

```text
Catalog -> Resolver -> Solution Graph -> Renderer -> Artifact
```

## Initial renderer

- Docker Compose

## Future renderers

- Kubernetes YAML
- Helm
- Terraform AWS
- Terraform Azure
- Terraform GCP
- OpenTofu

## Constraint

Renderer-specific logic must not leak into the Core domain model.
