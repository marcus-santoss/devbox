# ADR-0001 — Product Vision

## Status

Accepted

## Context

DevBox began as a local utility for managing Docker Compose files. The product direction expanded into a catalog-driven architecture provisioning platform.

## Decision

DevBox will model architectures declaratively and materialize them through renderers.

It will not compete with Docker Compose, Terraform, OpenTofu, Helm or Kubernetes. It will use them as deployment mechanisms.

## Consequences

- The catalog becomes the main asset.
- The core must be independent from renderers.
- Local Docker Compose remains the first target.
- Cloud targets are added later through renderer modules.
