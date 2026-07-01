# DevBox — Future Ideas

This file stores useful ideas that should not distract the current milestone.

## Product Ideas

### Dynamic Architecture Dashboard

For local development environments, DevBox may start a dashboard explaining the running architecture.

Possible features:

- dynamic diagram rendered with HTML/D3;
- list of services;
- links to service UIs;
- port map;
- dependency graph;
- explanation of why each service exists;
- generated documentation from the catalog;
- health status;
- logs shortcut.

This is valuable, but it must not block the first CLI milestones.

### Website / Blog

A public website may be generated from the catalog.

It should resemble a curated catalog of architectures, stacks and services.

Pages should be generated from manifests, not manually written.

### Cloud Targets

Future support for:

- GCP
- AWS
- Azure
- Kubernetes
- Helm
- Terraform/OpenTofu

Cloud support must wait until the local engine is stable.

### Provider Metadata Importers

Possible providers:

- Docker Hub
- GitHub
- LinuxServer
- Bitnami
- Awesome Compose

Providers import metadata only.

### VS Code Extension

Possible future extension for:

- browsing the catalog;
- running stacks;
- inspecting architectures;
- opening dashboards.

### Community Catalogs

Potential future support for external catalogs maintained by the community.

Requires validation, trust model and versioning.

## AI-Assisted Development

AI may be used to accelerate implementation and documentation.

However:

- DevBox runtime should not require AI;
- generated manifests should be deterministic;
- catalog definitions should be human-reviewable;
- AI-generated code must be tested;
- AI-generated documentation must be reviewed.
