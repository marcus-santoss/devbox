# ADR-0003 — Catalog Specification

## Status

Proposed

## Decision

The catalog will be stored as versioned manifests.

Initial layout:

```text
catalog/
  services/
  stacks/
  architectures/
```

## Manifest requirements

Every manifest must include:

- apiVersion
- kind
- metadata.name
- metadata.description
- spec

## Example

```yaml
apiVersion: devbox/v1
kind: Service
metadata:
  name: postgres
  description: PostgreSQL database
spec:
  image: postgres:17
  ports:
    - 5432
```

## Validation

All manifests must be validated against schemas before rendering.
