# Example — Lakehouse Architecture

```bash
devbox architecture info lakehouse
devbox architecture render lakehouse --profile minimal
devbox architecture up lakehouse --target local --profile minimal
devbox architecture down lakehouse
devbox arch up lakehouse --target local
```

Local services may include:

- MinIO
- PySpark
- Trino

Runtime artifacts:

- `docker-compose.yml`
- `metadata.json`
- `README.md`
- `graph.mmd`
