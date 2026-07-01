# DevBox Principles

## Local-first, not local-only

The first DevBox use case is local development with Docker Compose. This must remain excellent.

Cloud support is a strategic extension, not a reason to make the local workflow complex.

## Catalog-first

The catalog is the product. The CLI, website and future API are consumers.

## No blind compose scraping

External Docker Compose files may be used as inspiration or metadata sources, but they are not the source of truth.

## Explicit over magic

DevBox should automate repetitive work, but important infrastructure and architecture decisions must remain visible.

## Stable domain model

Service, Stack and Architecture are core concepts and should not be diluted by renderer-specific concerns.

## Renderers as adapters

Docker Compose, Terraform, Helm and Kubernetes output are generated artifacts, not the internal model.
