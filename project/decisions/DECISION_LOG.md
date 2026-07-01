# DevBox — Decision Log

_Last updated: 2026-06-30_

This file is a compact chronological log of important decisions.

Detailed rationale should live in ADRs.

| Date | Decision | Rationale | Related Doc |
|---|---|---|---|
| 2026-06-30 | DevBox is local-first | The original pain is local development environment creation. | ADR-0017 |
| 2026-06-30 | DevBox is catalog-driven | The catalog is more valuable than generated deployment syntax. | ADR-0001 |
| 2026-06-30 | DevBox is not a Terraform/Docker/Helm replacement | It works one level above deployment tools and delegates execution to renderers. | ADR-0001 |
| 2026-06-30 | Public model fixed as Architecture → Stack → Service | Avoid private vocabulary and unnecessary abstractions. | ADR-0019 |
| 2026-06-30 | Public vocabulary is strict | Implementation and documentation must use only the current public model. | ADR-0019 |
| 2026-06-30 | Use in-memory graph, not graph database | Avoid unnecessary runtime dependency and complexity. | Future ADR |
| 2026-06-30 | Cloud support is future work | Cloud introduces IAM, networking, billing, secrets and provider complexity. | ADR-0017 |
| 2026-06-30 | Website/blog must be generated from catalog later | Avoid manual documentation drift. | ADR-0010 |
| 2026-06-30 | Custom Stacks are valuable but not first milestone | They depend on stable Service and Stack generation. | Roadmap |
| 2026-06-30 | Minimum test coverage fixed at 90% | Maintain confidence while the resolver and renderer evolve. | ADR-0008 |
| 2026-06-30 | AI may support development, but should not be a runtime dependency | Keep DevBox deterministic and affordable to run. | Future ADR |
