# ADR-0018 — Naming Model and External Vocabulary Alignment

## Status

Proposed

## Context

The project should avoid inventing a private dictionary when well-known terms already exist in Docker Compose, Kubernetes and Terraform/OpenTofu ecosystems.

## Decision

DevBox will align its public vocabulary with established ecosystem terms whenever possible.

## Revised Public Model

```text
Architecture
    ↓
Stack
    ↓
Service
```

## Service

A Service is the smallest executable unit in DevBox.

This aligns with Docker Compose, where a service is an application container definition.

Examples:

- postgres
- mongodb
- valkey
- nginx
- minio
- keycloak

Example commands:

```bash
devbox service up postgres
devbox service logs postgres
devbox service down postgres
```

## Stack

A Stack is a group of Services that forms a functional environment.

This aligns with the common Docker and infrastructure usage of "stack".

Examples:

- keycloak-local
- gitlab-local
- django-dev
- observability-local

Example:

```bash
devbox stack up keycloak-local
```

## Architecture

An Architecture is a higher-level reference design that may contain one or more Stacks, profiles and target mappings.

This is the public term for reference designs, profiles and target mappings.

Examples:

- lakehouse
- event-driven
- data-platform
- reverse-etl
- microservices-platform

Example:

```bash
devbox architecture up lakehouse --target local --profile minimal
```

## Internal Term: Module

The project may use "Module" internally for reusable implementation blocks, especially when mapping to Terraform/OpenTofu concepts.

However, the public CLI should avoid exposing Module unless needed.

## Alias Policy

A short alias may be provided for Architecture:

```bash
devbox arch up lakehouse
```

Recommended alias:

```text
arch -> architecture
```

## Resulting CLI

```bash
devbox service up postgres
devbox service up mongodb
devbox service up valkey

devbox stack create my-custom-stack
devbox stack add my-custom-stack mongodb valkey
devbox stack up my-custom-stack

devbox architecture up lakehouse --target local
devbox arch up event-driven --target local
```

## Consequences

The model becomes simpler and more familiar:

- Service maps naturally to Docker Compose Service.
- Stack maps naturally to an application/environment group.
- Architecture maps naturally to reference architectures from cloud providers and platform engineering.
- The public model avoids unnecessary abstraction.
