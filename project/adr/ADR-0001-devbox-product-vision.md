# ADR-0001 — Product Vision & Architectural Principles

# Status

Accepted

# Context

O DevBox nasceu como uma ferramenta para gerenciar ambientes Docker locais. A evolução natural do projeto mostrou que seu valor não está em executar Docker Compose, mas em representar conhecimento arquitetural e transformá-lo em ambientes reproduzíveis.

O projeto deve evitar se tornar apenas mais um catálogo de docker-compose.yml ou um wrapper de Docker.

# Decisão

O DevBox será uma plataforma de provisionamento de arquiteturas baseada em catálogo.

Ele modela arquiteturas em alto nível e as materializa em diferentes destinos através de renderizadores especializados.

O DevBox não substitui Terraform, OpenTofu, Helm ou Docker Compose. Essas ferramentas são utilizadas como mecanismos de implantação.

# Problema que resolve

- Padronizar ambientes locais.
- Reproduzir arquiteturas completas.
- Reduzir tempo para montar laboratórios.
- Compartilhar conhecimento arquitetural.
- Diminuir duplicação de docker-compose e manifests.

# Problemas que NÃO resolve

- Gerenciamento completo de infraestrutura.
- Substituição de IaC.
- Orquestração de produção.
- CI/CD.
- Gestão de custos de cloud.

# Usuários

- Desenvolvedores
- Arquitetos de Software
- Data Engineers
- Platform Engineers
- DevOps
- Equipes de treinamento

# Modelo Conceitual

Architecture
    ↓
Stack
    ↓
Service

Todos os níveis são executáveis.

# Definições

## Service

Menor unidade executável.

Exemplos:

- PostgreSQL
- MongoDB
- Valkey
- Kafka
- MinIO

## Stack

Ambiente funcional composto por múltiplos Services.

Exemplos:

- keycloak-local
- gitlab-local
- django-dev

## Architecture

Arquitetura de referência composta por uma ou mais Stacks.

Exemplos:

- Lakehouse
- Event Driven
- Data Warehouse
- Reverse ETL

# Renderizadores

O núcleo do DevBox produz um grafo da solução.

Esse grafo pode ser convertido para:

- Docker Compose
- Kubernetes
- Helm
- Terraform AWS
- Terraform Azure
- Terraform GCP
- OpenTofu

A definição de Architecture não muda.

Somente o Renderer muda.

# DevBox Core

Responsabilidades:

- Catálogo
- Resolução de dependências
- Validação
- Versionamento
- Composição
- Grafo da solução

# Catálogo

O catálogo é o ativo principal do projeto.

Consumidores:

- CLI
- Website
- API
- Extensões futuras

O catálogo é composto por manifests versionados.

Não utilizar docker-compose externos como fonte de verdade.

# Providers

Providers importam apenas metadados.

Exemplos:

- Docker Hub
- GitHub
- Bitnami
- LinuxServer
- Awesome Compose

A normalização acontece dentro do catálogo.

# Website

Todo o website deverá ser gerado automaticamente a partir dos manifests.

Nenhuma página deverá ser mantida manualmente.

# Custom Stacks

Usuários poderão criar stacks locais utilizando Services oficiais.

Exemplo:

devbox stack create api-dev
devbox stack add api-dev postgres
devbox stack add api-dev valkey
devbox stack up api-dev

# Qualidade

- Cobertura mínima de testes: 90%
- Testes unitários obrigatórios
- Testes de integração
- Testes E2E do CLI
- Interfaces desacopladas
- Arquitetura modular

# Princípios Arquiteturais

1. Catálogo é a fonte de verdade.
2. O Core não conhece Docker, Terraform ou Kubernetes.
3. Renderizadores são plugins.
4. Conhecimento arquitetural é separado da tecnologia de implantação.
5. Services são reutilizáveis.
6. Architectures representam conceitos arquiteturais, não produtos.
7. Tudo deve ser reproduzível por comandos declarativos.

# Exemplos

Executar um service:

devbox service up postgres

Executar uma stack:

devbox stack up keycloak-local

Executar uma architecture local:

devbox architecture up lakehouse --target local

Executar uma architecture na GCP:

devbox architecture up lakehouse --target gcp

# Visão de Longo Prazo

O DevBox deverá se tornar um catálogo executável de arquiteturas, permitindo que organizações compartilhem, versionem e provisionem ambientes completos, tanto localmente quanto em nuvens públicas e privadas, utilizando uma única descrição arquitetural.
