# Example — PostgreSQL Service

Manifest shape:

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
      "POSTGRES_PASSWORD": "devbox",
      "POSTGRES_USER": "devbox"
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

User workflow:

```bash
devbox service up postgres
devbox service up postgres --version 16
devbox service logs postgres
devbox service down postgres
```
