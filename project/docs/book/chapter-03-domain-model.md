# Chapter 03 — Domain Model

The DevBox public domain model is intentionally small.

```text
Architecture
    ↓
Stack
    ↓
Service
```

## Service

A Service is the smallest executable unit.

Example:

```bash
devbox service up postgres
```

## Stack

A Stack is a functional group of Services.

Example:

```bash
devbox stack up keycloak-local
```

## Architecture

An Architecture is a reference design composed of Stacks.

Example:

```bash
devbox architecture up lakehouse --target local
```

## Vocabulary Discipline

The public model should remain this small unless a new product need proves otherwise.

This decision reduces cognitive load and aligns DevBox with existing vocabulary.
