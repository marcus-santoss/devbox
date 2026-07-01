# ADR-0013 — Resource Mapping

## Status

Proposed

## Decision

DevBox will map architectural roles to runtime or cloud resources.

## Example

Storage role:

- local -> MinIO
- aws -> S3
- gcp -> Cloud Storage
- azure -> Blob Storage

Database role:

- local -> PostgreSQL container
- aws -> RDS PostgreSQL
- gcp -> Cloud SQL PostgreSQL
- azure -> Azure Database for PostgreSQL

## Consequence

Architectures describe capabilities, not only concrete products.
