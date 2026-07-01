# Chapter 05 — Scope and Discipline

The main risk of DevBox is not technical impossibility.

The main risk is scope creep.

DevBox could easily become:

- a Docker wrapper;
- a catalog website;
- a Terraform generator;
- a Kubernetes tool;
- a marketplace;
- a plugin platform;
- a dashboard;
- a cloud provisioner.

Trying to build all of that too early would likely kill the project.

## Discipline Rule

Build the tool that is useful locally before building the platform that is impressive.

## Current Guardrails

- local-first;
- small curated catalog;
- Docker Compose renderer first;
- no cloud until local is stable;
- no graph database;
- no runtime AI dependency;
- no large provider ingestion early;
- no hand-written website pages.

## Personal Criterion

If the maintainer continues writing Docker Compose manually after six months, the project failed.

If the maintainer uses DevBox daily, the project succeeded.
