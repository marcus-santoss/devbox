# Example — Keycloak Local Stack

`keycloak-local` is the first MVP Stack used to validate the `Stack -> Services` workflow.

## Commands

```bash
devbox stack info keycloak-local
devbox stack render keycloak-local
devbox stack up keycloak-local
devbox stack down keycloak-local
```

## Expected Services

- `postgres`
- `keycloak`

## Expected Runtime Artifacts

After `devbox stack up keycloak-local`, DevBox writes:

```text
~/.devbox/workspaces/stacks/keycloak-local/docker-compose.yml
~/.devbox/workspaces/stacks/keycloak-local/metadata.json
```

Live Docker validation for this Stack is pending an explicit validation run.
