# Example — Lakehouse Architecture

```bash
devbox architecture info lakehouse-minimal
devbox architecture render lakehouse-minimal --profile minimal
devbox architecture up lakehouse-minimal --target local --profile minimal
devbox architecture down lakehouse-minimal
devbox arch up lakehouse-minimal --target local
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
