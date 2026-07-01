# ADR-0009 — Versioning

## Status

Proposed

## Decision

Catalog manifests and CLI releases will be versioned independently.

## Manifest version

```yaml
apiVersion: devbox/v1
```

## Compatibility

The CLI must reject unsupported manifest versions with actionable errors.

## Future

Migration tools may be introduced:

```bash
devbox catalog migrate --from v1 --to v2
```
