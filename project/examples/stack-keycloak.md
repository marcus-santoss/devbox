# Example — Keycloak Local Stack

`keycloak` is the first MVP Stack used to validate the `Stack -> Services` workflow.

## Commands

```bash
devbox stack info keycloak
devbox stack render keycloak
devbox stack up keycloak
devbox stack down keycloak
```

## Expected Services

- `postgres`
- `keycloak`

## Expected Runtime Artifacts

After `devbox stack up keycloak`, DevBox writes:

```text
~/.devbox/workspaces/stacks/keycloak/docker-compose.yml
~/.devbox/workspaces/stacks/keycloak/metadata.json
```
