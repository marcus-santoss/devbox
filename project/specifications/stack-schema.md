# Stack Schema

The active Go MVP Stack manifest is JSON and is embedded from `internal/catalog/stacks`.

## Fields

- `apiVersion`: must be `devbox/v1`.
- `kind`: must be `Stack`.
- `metadata.name`: unique Stack name.
- `metadata.description`: human-readable description.
- `spec.services`: ordered list of Service names from the catalog.

The resolver keeps `spec.services` order and rejects unknown Services or published-port conflicts.

## Example

```json
{
  "apiVersion": "devbox/v1",
  "kind": "Stack",
  "metadata": {
    "name": "keycloak-local",
    "description": "Keycloak local identity stack"
  },
  "spec": {
    "services": [
      "postgres",
      "keycloak"
    ]
  }
}
```

## Validation Rules

- `apiVersion` must match the current catalog version.
- `kind` must be `Stack`.
- `metadata.name` is required.
- `metadata.description` is required.
- `spec.services` must contain at least one Service name.
- Every Service name must exist in the embedded Service catalog.
- Stack names must be unique.
- Published ports must not conflict after resolving the Stack.
