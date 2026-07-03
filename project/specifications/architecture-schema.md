# Architecture Schema

The active Go MVP Architecture manifest is JSON and is embedded from `internal/catalog/architectures`.

## Fields

- `apiVersion`: must be `devbox/v1`.
- `kind`: must be `Architecture`.
- `metadata.name`: unique Architecture name.
- `metadata.description`: human-readable description.
- `spec.stacks`: ordered default Stack list.
- `spec.profiles`: optional named Stack selections.

The resolver keeps Stack order and then Service order. Profiles are optional; when omitted, DevBox resolves `spec.stacks`.

## Example

```json
{
  "apiVersion": "devbox/v1",
  "kind": "Architecture",
  "metadata": {
    "name": "lakehouse-minimal",
    "description": "Minimal local lakehouse architecture"
  },
  "spec": {
    "stacks": [
      "lakehouse-minimal"
    ],
    "profiles": {
      "minimal": {
        "stacks": [
          "lakehouse-minimal"
        ]
      }
    }
  }
}
```

## Validation Rules

- `apiVersion` must match the current catalog version.
- `kind` must be `Architecture`.
- `metadata.name` is required.
- `metadata.description` is required.
- At least one of `spec.stacks` or `spec.profiles` is required.
- Every referenced Stack must exist in the embedded Stack catalog.
- Architecture names must be unique.
