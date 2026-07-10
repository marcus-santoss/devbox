# Stack Schema

The active Go MVP Stack manifest is JSON and is embedded from `internal/catalog/stacks`.

## Fields

- `apiVersion`: must be `devbox/v1`.
- `kind`: must be `Stack`.
- `metadata.name`: unique Stack name.
- `metadata.description`: human-readable description.
- `spec.services`: ordered list of service entries. The legacy array form still works. The new object form preserves order and supports per-service overrides.

Each service entry may override:

- `image`
- `ports`
- `volumes`
- `env`

If the service name exists in the catalog, the override is applied on top of the catalog manifest. If the service name does not exist in the catalog, the entry must provide at least `image`, and DevBox creates a temporary inline Service for that Stack resolution.

## Example

```json
{
  "apiVersion": "devbox/v1",
  "kind": "Stack",
  "metadata": {
    "name": "keycloak",
    "description": "Keycloak local identity stack"
  },
  "spec": {
    "services": {
      "postgres": {},
      "keycloak": {}
    }
  }
}
```

## Validation Rules

- `apiVersion` must match the current catalog version.
- `kind` must be `Stack`.
- `metadata.name` is required.
- `metadata.description` is required.
- `spec.services` must contain at least one Service name.
- A missing Service name is allowed only when the Stack entry provides a complete inline Service definition with at least `image`.
- Stack names must be unique.
- Published ports must not conflict after resolving the Stack.
