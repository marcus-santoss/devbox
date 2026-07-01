# Chapter 04 — Catalog and Renderers

The catalog is the source of truth.

The CLI, website and future APIs are consumers of the catalog.

## Catalog Layout

```text
catalog/
  services/
  stacks/
  architectures/
```

## Render Flow

```text
Catalog
  -> Loader
  -> Validator
  -> Resolver
  -> In-memory Graph
  -> Renderer
  -> Artifact
```

## Initial Renderer

Docker Compose.

## Future Renderers

- Kubernetes YAML
- Helm
- Terraform/OpenTofu
- AWS
- Azure
- GCP

## Key Rule

The Core does not know Docker, Kubernetes or Terraform.

The Core resolves architecture.

Renderers produce deployment artifacts.
