# Design: Enriquecimento do Go Mastery para DevOps/SRE/Platform Engineers

**Data:** 2026-03-20
**Abordagem:** Enriquecimento Cirúrgico (manter estrutura, adicionar profundidade)
**Público-alvo:** DevOps, SRE e Engenheiros de Plataforma com conhecimento básico de Go

---

## Resumo

O treinamento Go Mastery já é excepcional (11 fases, 110+ exercícios, Go 1.20-1.24). Este plano enriquece o conteúdo para o perfil DevOps/SRE/Platform sem quebrar a estrutura existente, usando como fonte 4 livros-chave e documentação do ecossistema.

### 4 Frentes de Melhoria

1. **Injeções de conteúdo** em 4 fases existentes
2. **Nova Fase 11** — O Engenheiro de Plataforma
3. **Banco de 10 desafios finais** temáticos (aluno escolhe)
4. **Seções "Para DevOps/SRE"** contextuais em todas as fases

---

## Frente 1: Injeções de Conteudo nas Fases Existentes

### Fase 03 — O Arsenal Completo
- **Adicionar:** Secao "Go Idiomatico" com padroes do livro *Efficient Golang Code*
- **Conteudo:** `strings.EqualFold`, `slices.Contains`, early return, append eficiente
- **Justificativa:** DevOps/SRE escrevem muitos scripts/tools rapidos, codigo idiomatico e conciso e essencial

### Fase 06 — O Teste e Lei
- **Adicionar:** testify (assert/require), gomock com mockgen, testes por camada (repo -> service -> controller)
- **Fonte:** livro *Testes em Go* do Mercado Livre
- **Justificativa:** O treinamento atual so cobre mocking manual via interfaces. gomock e testify sao padrao de mercado

### Fase 09 — A Arquitetura Limpa
- **Adicionar:** Secao sobre DI frameworks — Google Wire (code gen) e Uber FX (runtime)
- **Fonte:** livro *DI in Golang*
- **Abordagem:** Manter DI manual como base, frameworks como evolucao
- **Justificativa:** Projetos grandes de plataforma (Cadence/Temporal da Uber) usam FX extensivamente

### Fase 10 — O Mestre Completo
- **Expandir:** Kubernetes basics (client-go, informers), Observabilidade avancada (Prometheus client_golang, custom metrics), Chaos Engineering principles
- **Fonte:** livro *Go for DevOps*
- **Justificativa:** Gap mais critico para o perfil. Phase 10 hoje e rasa demais em infra

---

## Frente 2: Nova Fase 11 — O Engenheiro de Plataforma

Posicionada apos Fase 10, antes dos desafios finais.

### Modulos

| Modulo | Topico | Fonte |
|--------|--------|-------|
| 11.1 | **Kubernetes client-go** — listar pods, watch events, informers, cache | Go for DevOps + docs oficiais |
| 11.2 | **Custom Kubernetes Operator** — CRDs, controller-runtime, reconciliation loop | Go for DevOps |
| 11.3 | **Terraform Provider SDK** — schema, CRUD resources, acceptance tests | Go for DevOps |
| 11.4 | **Prometheus Instrumentation** — client_golang, custom collectors, /metrics endpoint, alerting rules | Go for DevOps |
| 11.5 | **Automacao de Infra** — SSH programatico (golang.org/x/crypto/ssh), execucao remota, file transfer | Go for DevOps |
| 11.6 | **Chaos Engineering** — principios, fault injection, circuit breaker pattern (sony/gobreaker), health checks avancados | Go for DevOps |
| 11.7 | **ChatOps & Webhooks** — bots para Slack/Discord, webhook receivers, event-driven automation | Go for DevOps |

### Metodologia (mesma do treinamento)
- 20% teoria com analogias
- 30% labs guiados
- 30% exercicios progressivos (3 por modulo)
- 20% projeto integrador da fase

### Projeto integrador da Fase 11
**"Platform Toolkit"** — CLI que combina: listar recursos K8s, expor metricas custom no Prometheus, e executar runbooks automatizados via SSH.

---

## Frente 3: Banco de Desafios Finais

Mantem o desafio atual (Mini System Analyzer) e adiciona 9 novos. Aluno escolhe no minimo 2.

| # | Nome | Tipo | Fases que exercita | Dificuldade |
|---|------|------|--------------------|-------------|
| 1 | **Mini System Analyzer** (atual) | CLI + API | 05, 07, 08, 09, 10 | 3/5 |
| 2 | **REST API de Gestao de Deploys** | API | 03, 06, 07, 07b, 09 | 3/5 |
| 3 | **CLI Multi-Cloud** | CLI | 04, 08, 09, 11 | 3/5 |
| 4 | **Kubernetes Operator** | Operator | 02, 05, 09, 11 | 4/5 |
| 5 | **Terraform Provider Custom** | Provider | 02, 06, 09, 11 | 4/5 |
| 6 | **Prometheus Exporter** | Observabilidade | 05, 07, 10, 11 | 3/5 |
| 7 | **Pipeline CI/CD Engine** | Automacao | 03, 05, 08, 09 | 5/5 |
| 8 | **Incident Bot (ChatOps)** | Bot/Webhook | 05, 07, 08, 11 | 3/5 |
| 9 | **Chaos Testing Tool** | SRE | 05, 06, 11 | 4/5 |
| 10 | **Internal Developer Platform (IDP) API** | Plataforma | 05, 07, 07b, 09, 10, 11 | 5/5 |

### Regra de conclusao
- Minimo **2 desafios** para certificacao
- Recomendado **3+** para dominio completo
- Pelo menos **1 deve ser 4/5 ou superior**

### Estrutura de cada desafio
- **Contexto:** cenario realista
- **Requisitos obrigatorios:** funcionalidades minimas
- **Requisitos bonus:** extras opcionais
- **Criterios de avaliacao:** 10 dimensoes, 0-10 cada
- **Dicas de arquitetura:** sugestao de estrutura sem entregar a solucao

---

## Frente 4: Secoes "Para DevOps/SRE" nas Fases Existentes

Cada fase ganha um bloco contextual curto (callout/admonition, max 10-15 linhas) que conecta o conceito ao dia-a-dia do perfil.

| Fase | Secao |
|------|-------|
| 00 - Setup | "Por que Go domina o ecossistema cloud-native" — lista de tools escritas em Go |
| 01 - Fundamentos | "Onde voce vai usar isso" — parsing de YAML/configs, validacao de inputs de pipeline |
| 02 - Structs/Interfaces | "Interfaces no ecossistema" — como K8s usa interfaces (runtime.Object, client.Client) |
| 03 - Collections/IO | "Parsing de logs e metricas" — leitura de /proc, parsing de output de comandos |
| 04 - Modulos | "Anatomia de um projeto de infra" — estrutura de um operator, provider, exporter |
| 05 - Concorrencia | "Concorrencia em infra" — watch loops, reconciliation, parallel health checks |
| 06 - Testes | "Testando infra" — fake K8s client, envtest, testcontainers |
| 07 - HTTP | "APIs de plataforma" — webhooks de admission, health/readiness probes |
| 07b - Database | "State stores" — etcd patterns, estado de operators, migrations em producao |
| 08 - CLI | "Ferramentas internas" — kubectl plugins, CLIs de plataforma |
| 09 - Arquitetura | "Arquitetura de operators" — controller pattern, reconciliation loop |
| 10 - Producao | "Day-2 operations" — rollout strategies, runbooks automatizados, SLO/SLI |

---

## Fontes

| Livro | Uso Principal |
|-------|---------------|
| Go for DevOps (Packt) | Fase 10 expansao, Fase 11 inteira |
| Testes em Go (Mercado Livre) | Fase 06 enriquecimento |
| DI in Golang | Fase 09 enriquecimento |
| Efficient Golang Code | Fase 03 enriquecimento |
