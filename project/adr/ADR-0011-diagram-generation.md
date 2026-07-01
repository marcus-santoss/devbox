# ADR-0011 — Diagram Generation

## Status

Proposed

## Decision

DevBox will generate diagrams from the solution graph.

## Initial format

Mermaid.

## Example

```mermaid
graph TD
  Lakehouse --> MinIO
  Lakehouse --> Spark
  Lakehouse --> Trino
  Lakehouse --> Airflow
```

## Goal

Diagrams must be generated, not manually drawn.
