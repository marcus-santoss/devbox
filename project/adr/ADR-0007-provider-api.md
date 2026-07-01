# ADR-0007 — Provider API

## Status

Proposed

## Decision

Providers import metadata only. They do not generate final deployment artifacts.

## Provider examples

- Docker Hub
- GitHub
- LinuxServer
- Bitnami
- Awesome Compose

## Responsibilities

Providers may collect:

- image name
- tags
- description
- source repository
- documentation URL
- license
- popularity/download indicators

## Non-goal

Providers should not blindly import third-party docker-compose files as source of truth.
