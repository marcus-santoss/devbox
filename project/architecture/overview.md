# Architecture Overview

```text
Catalog
  -> Loader
  -> Validator
  -> Resolver
  -> Solution Graph
  -> Renderer
  -> Artifact
  -> Runtime
```

## Local path

```text
Architecture/Stack/Service
  -> Docker Compose Renderer
  -> docker-compose.yml
  -> Docker Runtime
```

## Cloud path

```text
Architecture
  -> Cloud Target Mapping
  -> Terraform/OpenTofu Renderer
  -> IaC artifacts
```
