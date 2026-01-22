# GoFlow POC

> **Proof of Concept** - Aplicação de exemplo para demonstração de pipeline CI/CD

## Sobre

Este projeto é uma **POC (Proof of Concept)** simples desenvolvida em Go para demonstrar o funcionamento de uma pipeline CI/CD completa usando:

- **Jenkins** para automação CI/CD
- **Docker** para containerização
- **Kubernetes (Kind)** para orquestração
- **Helm** para gerenciamento de deploys

## O que é?

Uma aplicação web minimalista em Go que expõe um único endpoint REST (`/health`) para validar o funcionamento da infraestrutura de deployment.

## Estrutura

```
goflow-poc/
├── main.go              # Aplicação Go com endpoint /health
├── go.mod               # Módulo Go
├── Dockerfile           # Build multi-stage da imagem
└── scripts/
    └── helm/            # Helm charts para deploy
        ├── homolog/     # Configuração ambiente homologação
        └── production/  # Configuração ambiente produção
```

## Funcionalidades

### Endpoint `/health`

Retorna informações sobre o ambiente de execução:

```bash
curl http://localhost:8080/health
```

**Resposta:**
```json
{
  "message": "Application is running on environment: homolog",
  "environment": "homolog",
  "app_name": "goflow-poc-homolog"
}
```

### Variáveis de Ambiente

A aplicação lê as seguintes variáveis de ambiente (configuradas via ConfigMap do Kubernetes):

- `ENVIRONMENT`: Ambiente de execução (homolog/production)
- `APP_NAME`: Nome da aplicação
- `PORT`: Porta do servidor (padrão: 8080)

## Como Rodar Localmente

### Desenvolvimento (Go)

```bash
go run main.go
```

### Docker

```bash
# Build
docker build -t goflow-poc:latest .

# Run
docker run -p 8080:8080 \
  -e ENVIRONMENT=dev \
  -e APP_NAME=goflow-poc-dev \
  goflow-poc:latest

# Testar
curl http://localhost:8080/health
```

### Via Pipeline

A forma recomendada é usar a pipeline Jenkins que:
1. Faz build da imagem
2. Testa
3. Publica no registry
4. Deploy no Kubernetes (homolog ou production)

Veja o [guia principal](../README.MD) para instruções completas.

## Deploy no Kubernetes

### Manual com Helm

```bash
# Homolog
helm upgrade --install goflow-poc-homolog ./scripts/helm/homolog \
  --namespace homolog \
  --create-namespace

# Production
helm upgrade --install goflow-poc-prod ./scripts/helm/production \
  --namespace production \
  --create-namespace
```

### Via Pipeline Jenkins

Use a pipeline configurada no projeto principal. Ela automatiza todo o processo de build e deploy.

## Configuração por Ambiente

### Homologação
- **Namespace**: `homolog`
- **Réplicas**: 1
- **CPU**: 100m - 200m
- **Memory**: 128Mi - 256Mi
- **Deploy**: Automático via pipeline

### Produção
- **Namespace**: `production`
- **Réplicas**: 3 (alta disponibilidade)
- **CPU**: 250m - 500m
- **Memory**: 256Mi - 512Mi
- **Deploy**: Requer aprovação manual na pipeline

## Objetivo da POC

Esta POC demonstra:

✅ **CI/CD Completo**
- Build automatizado
- Testes integrados
- Deploy multi-ambiente

✅ **Containerização**
- Multi-stage build otimizado
- Imagem mínima com Alpine

✅ **Kubernetes & Helm**
- ConfigMaps para configuração
- Health checks (liveness/readiness)
- Resource limits
- Multi-ambiente

✅ **GitOps (Futuro)**
- Preparado para ArgoCD
- Helm charts versionados
- Configuração declarativa

## Tecnologias

- **Linguagem**: Go 1.21
- **Web Framework**: net/http (stdlib)
- **Container**: Docker (Alpine)
- **Orquestração**: Kubernetes (Kind)
- **Package Manager**: Helm 3
- **CI/CD**: Jenkins

## Próximos Passos

Esta POC pode evoluir para:
- [ ] Adicionar testes unitários
- [ ] Adicionar testes de integração
- [ ] Implementar métricas (Prometheus)
- [ ] Adicionar logging estruturado
- [ ] Integrar com ArgoCD (GitOps)
- [ ] Deploy em cluster real

## Observações

⚠️ **Esta é uma POC para fins de demonstração.**

Não use em produção sem:
- Adicionar autenticação/autorização
- Implementar observabilidade completa
- Configurar TLS/HTTPS
- Adicionar rate limiting
- Revisar security best practices

## Licença

Este é um projeto de demonstração para fins educacionais.
