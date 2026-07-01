# ADR-0006 — Configuration Resolution

## Status

Proposed

## Decision

Configuration will be resolved by precedence.

Lowest to highest:

1. Service defaults
2. Service overrides
3. Stack overrides
4. Architecture profile overrides
5. User workspace overrides
6. CLI flags

## Example

A Service may expose port 5432. A Stack may remap it to 55432. A CLI flag may override it again.

## Rule

The final resolved configuration must be inspectable:

```bash
devbox inspect stack gitlab-local
```
