# Catalog Architecture

The catalog stores versioned manifests.

In the Go MVP, the first catalog is local and embedded into the binary from JSON Service manifests.

The catalog is consumed by:

- CLI
- website
- providers
- validators
- renderers indirectly through the resolved graph

The catalog is not generated from arbitrary docker-compose files.

Current MVP Services:

- postgres
- mongodb
- valkey
- nginx
- minio
