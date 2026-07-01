# ADR-0008 — Testing Strategy

## Status

Proposed

## Decision

DevBox will require at least 90% test coverage.

Coverage below 90% blocks milestone completion and release.

## Test types

- Unit tests for domain logic
- Integration tests for catalog loading and validation
- Golden tests for renderers
- CLI end-to-end tests
- Contract tests for providers

## Golden tests

Renderer outputs must be compared against expected artifacts.

Example:

```text
input: catalog/stacks/keycloak-local.yaml
output: testdata/compose/keycloak-local/docker-compose.yml
```
