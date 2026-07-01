# ADR-0014 — CLI Design

## Status

Proposed

## Decision

The CLI will mirror the domain model.

## Commands

```bash
devbox service up postgres
devbox service up postgres-gitlab
devbox stack up keycloak-local
devbox architecture up lakehouse --target local
```

## Common operations

- list
- search
- info
- inspect
- render
- up
- down
- logs
- status
- doctor

## UX principle

Daily local workflows must remain short and obvious.
