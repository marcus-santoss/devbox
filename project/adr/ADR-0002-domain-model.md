# ADR-0002 — Domain Model

## Status

Proposed

## Decision

DevBox will use three primary public domain entities:

```text
Architecture
  -> Stack
    -> Service
```

## Service

A Service is the smallest executable unit.

Examples:

- postgres
- mongodb
- valkey
- nginx
- minio

## Stack

A functional environment composed of services.

Examples:

- keycloak-local
- gitlab-local
- django-dev
- observability-local

## Architecture

A reference architecture composed of one or more stacks.

Examples:

- lakehouse
- event-driven
- data-platform
- reverse-etl

## Rule

All levels are executable:

```bash
devbox service up postgres
devbox stack up keycloak-local
devbox architecture up lakehouse --target local
```
