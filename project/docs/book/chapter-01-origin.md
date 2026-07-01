# Chapter 01 — Origin

DevBox started as a personal local automation tool.

The original pain was simple:

> Managing many local Docker Compose files becomes repetitive, error-prone and boring.

The first version was a Python script that located compose files, listed services, generated aliases and executed Docker Compose commands.

The original goal was not to build a market product.

The goal was to stop repeatedly solving the same local environment problems.

## Original Use Case

Examples:

- run PostgreSQL locally;
- run Redis/Valkey locally;
- run MongoDB locally;
- run MinIO locally;
- run a known development stack without rewriting Compose files;
- list what is running;
- stop all local compose services.

## Core Insight

A useful local CLI can grow into something more valuable if it captures reusable architectural knowledge instead of only executing shell commands.
