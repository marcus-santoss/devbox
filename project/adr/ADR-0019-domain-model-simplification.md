# ADR-0019 — Simplificação do Modelo de Domínio

## Status

Accepted

## Contexto

Durante a evolução da visão do produto ficou evidente que o modelo público precisava ser pequeno, direto e alinhado ao vocabulário já estabelecido no ecossistema Docker, Kubernetes e Cloud.

O objetivo do DevBox não é criar uma linguagem própria.

## Decisão

O modelo público do DevBox será reduzido para apenas três entidades.

```text
Architecture
    ↓
Stack
    ↓
Service
```

## Service

A menor unidade executável do DevBox.

Corresponde ao conceito de *service* do Docker Compose.

Exemplos:

- postgres
- mongodb
- valkey
- kafka
- keycloak
- grafana

Exemplos de uso:

```bash
devbox service up postgres
devbox service logs postgres
devbox service down postgres
```

## Stack

Um conjunto de Services que forma um ambiente funcional.

Exemplos:

- django-dev
- fastapi-dev
- keycloak-local
- gitlab-local
- observability-local

Exemplo:

```bash
devbox stack up keycloak-local
```

Também suporta composição dinâmica:

```bash
devbox stack create api-dev
devbox stack add api-dev postgres
devbox stack add api-dev valkey
devbox stack up api-dev
```

## Architecture

Uma arquitetura de referência composta por uma ou mais Stacks.

Exemplos:

- lakehouse
- event-driven
- reverse-etl
- data-platform
- medallion

Exemplo:

```bash
devbox architecture up lakehouse --target local --profile standard
```

## Motivação

Service, Stack e Architecture são suficientes para expressar o produto neste estágio.

"Architecture" é um termo amplamente utilizado por AWS, Google Cloud, Azure e pela literatura de arquitetura de software.

É imediatamente compreensível para qualquer desenvolvedor.

## Princípios

- Reutilizar vocabulário consolidado da indústria.
- Evitar abstrações sem valor para o usuário.
- Manter o modelo de domínio o menor possível.
- O domínio nunca deve refletir detalhes dos renderizadores.

## Impacto no Catálogo

```text
catalog/
├── services/
├── stacks/
└── architectures/
```

## Benefícios

- Menor curva de aprendizado.
- CLI mais intuitiva.
- Menos documentação conceitual.
- Melhor alinhamento com Docker Compose.
- Melhor alinhamento com arquiteturas de cloud.

## Consequências

Toda nova entidade pública deverá responder à pergunta:

> Representa um novo conceito de negócio ou apenas um detalhe de implementação?

Se representar apenas um detalhe de implementação, não deverá fazer parte do modelo público do DevBox.
