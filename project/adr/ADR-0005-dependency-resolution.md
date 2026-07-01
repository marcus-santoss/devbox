# ADR-0005 — Dependency Resolution

## Status

Proposed

## Decision

DevBox will resolve dependencies through a directed acyclic graph.

## Responsibilities

The resolver must:

- expand architectures into stacks
- expand stacks into services
- resolve service dependencies
- detect cycles
- detect missing dependencies
- produce deterministic ordering

## Example

```text
gitlab-local
  -> gitlab
  -> postgres-gitlab
  -> valkey-gitlab
  -> nginx-gitlab
```

## Failure behavior

Dependency errors must fail before any artifact is rendered.
