# Service Schema

Status: active for the Go MVP.

The MVP stores curated Service manifests as JSON files embedded into the binary.

Required fields:

- `apiVersion`: must be `devbox/v1`.
- `kind`: must be `Service`.
- `metadata.name`: catalog identifier used by CLI commands.
- `metadata.description`: short human-readable description.
- `spec.image`: default container image and tag.

Optional fields:

- `spec.ports`: list of `{target, published}` port mappings.
- `spec.env`: map of environment variables.
- `spec.volumes`: list of `{name, target}` named volume mappings.

CLI overrides for `devbox service up <name>`:

- `--image <image:tag>` replaces the Service image.
- `--target-port <number>` with `--published-port <number>` replaces rendered port mappings.
- `--volume <source>:<target>` replaces rendered volumes.
- `--env <name>:<value>` overrides or appends environment variables.

Example:

```json
{
  "apiVersion": "devbox/v1",
  "kind": "Service",
  "metadata": {
    "name": "postgres",
    "description": "PostgreSQL database"
  },
  "spec": {
    "image": "postgres:17",
    "ports": [
      {
        "target": 5432,
        "published": 5432
      }
    ],
    "env": {
      "POSTGRES_DB": "${POSTGRES_DB:-devbox}",
      "POSTGRES_PASSWORD": "${POSTGRES_PASSWORD:-devbox}",
      "POSTGRES_PORT": "${POSTGRES_PORT:-5432}",
      "POSTGRES_USER": "${POSTGRES_USER:-devbox}"
    },
    "volumes": [
      {
        "name": "postgres_data",
        "target": "/var/lib/postgresql/data"
      }
    ]
  }
}
```

Validation rules:

- Unsupported `apiVersion` is rejected.
- Any `kind` other than `Service` is rejected.
- Service names must be unique.
- Port numbers must be greater than zero.
- Volume entries must include both source and target. Named volumes use `name` and `target`; bind mounts may use `localPath` and `containerPath`.
- Unknown JSON fields are rejected by the MVP loader.
