# ADR-0012 — Cloud Targets

## Status

Proposed

## Decision

Cloud support will be implemented through targets and renderers.

## Initial targets

- local
- kubernetes
- aws
- azure
- gcp

## Rule

An Architecture must not directly depend on a specific cloud provider unless it is explicitly provider-specific.
