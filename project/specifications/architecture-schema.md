# Architecture Schema

```yaml
apiVersion: devbox/v1
kind: Architecture
metadata:
  name: lakehouse
spec:
  profiles:
    minimal:
      stacks:
        - lakehouse-minimal
    standard:
      stacks:
        - lakehouse-standard
```
