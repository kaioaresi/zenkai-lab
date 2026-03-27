# Semana 14 — Arquitetura em Escala e IaC

> Sistema pequeno perdoa arquitetura ruim. Sistema para 50 times nao. Em escala, cada decisao errada vira fila, custo, latencia, vazamento de contexto ou incidente repetido.

---

## Objetivo Mensuravel

Ao final desta semana, voce sera capaz de:

- Desenhar arquitetura AIOps enterprise-ready para multiplos times e servicos, com tradeoffs explicitos de crescimento e isolamento
- Versionar a infraestrutura-base com Terraform usando modulos, state remoto e workspaces
- Simular pipeline de eventos com backbone assíncrono
- Demonstrar isolamento de blast radius entre tenants
- Identificar gargalos ao aumentar 10x o volume de eventos

---

## 1. Leitura Pre-Lab

| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `agentic-architectural-patterns-for-building-multi-agent-systems.pdf` | caps. iniciais | (1) Confiabilidade em escala (2) Auditabilidade (3) Padroes enterprise |
| `ai-engineering-system-design-patterns-for-applied-ai.pdf` | "5 Levels", "7 Patterns", A2A | (1) Maturidade (2) Multi-agent patterns (3) Protocolos de coordenacao |
| `terraform.pdf` | Caps. 12-14 | (1) Modules (2) State (3) Workspaces (4) Team workflows |
| `kubernetes-security-and-observability.pdf` | Caps. 1, 7-11 | (1) Network policy (2) Trust boundaries (3) Defesa em ambiente distribuido |
| `observability-engineering.pdf` | Caps. 18, 19, 21 | (1) Telemetry pipelines (2) Business case (3) Maturidade operacional |
| `bae10551-ebk-observability-guide-platform-engineering.pdf` | p.10-25 | (1) Platform engineering (2) AI observability (3) Eficiência do pipeline |

**Docs oficiais (consultar durante labs):**
- [Terraform Docs](https://developer.hashicorp.com/terraform/docs)
- [Apache Kafka Documentation](https://kafka.apache.org/documentation/)
- [OpenTelemetry Collector](https://opentelemetry.io/docs/collector/)

---

## 2. Dia 1 — Backbone de Eventos

### Objetivo

Modelar ingestao assíncrona para alertas, anomalias e deploys.

### BUILD (40 min)

Desenhe e implemente uma PoC com:

- produtor de alertas
- produtor de eventos de deploy
- produtor de anomaly findings
- consumidores por dominio

Topicos/logicos minimos:

- `alerts`
- `deploy-events`
- `anomaly-findings`
- `incident-enrichment`

Explique:

- quem publica
- quem consome
- o que precisa ser idempotente

### BREAK (20 min)

Duplique um consumidor e observe:

- mensagens reprocessadas
- risco de efeitos colaterais duplicados
- necessidade de chaves, offsets e idempotencia

### EXPLAIN (5 min)

- Por que Kafka/backbone assíncrono e nao REST direto?
- O que muda quando o consumidor atrasa 20 minutos?
- Onde a duplicidade machuca mais: analise ou remediacao?

### REFINE (15 min)

Documente politica minima:

- retenção
- DLQ
- reprocessamento
- deduplicacao

---

## 3. Dia 2 — Terraform em Escala

### Objetivo

Estruturar IaC reutilizavel por time e ambiente.

### BUILD (40 min)

Monte exemplo com:

- modulo base de observabilidade
- modulo por squad/tenant
- `backend` remoto conceitual
- `workspace` por ambiente

Estrutura sugerida:

```text
terraform/
├── modules/
│   ├── observability-stack/
│   └── aiops-tenant/
├── envs/
│   ├── dev/
│   ├── staging/
│   └── prod/
```

### BREAK (20 min)

Simule `apply` concorrente sem lock efetivo e explique:

- o que pode corromper
- como detectar
- por que `state` remoto importa

### EXPLAIN (5 min)

- Por que `state` remoto e obrigatorio em escala?
- O que `workspace` resolve e o que nao resolve?
- Qual o risco de modulo mal projetado em multiplos squads?

### REFINE (15 min)

Crie checklist de modulo reutilizavel:

- inputs minimos
- outputs claros
- tags obrigatorias
- observabilidade padrao

---

## 4. Dia 3 — Multi-Tenant e Blast Radius

### Objetivo

Desenhar isolamento entre tenants sem duplicar toda a plataforma.

### BUILD (40 min)

Modele:

- pipeline compartilhado
- dados isolados por tenant
- limites por tenant
- controle de acesso por tenant

Especifique:

- o que e shared
- o que e isolated
- onde mora o maior blast radius

### BREAK (20 min)

Simule tenant com 100x mais eventos e avalie:

- filas
- custo
- latencia
- impacto nos demais

### EXPLAIN (5 min)

- Como isolar blast radius entre tenants?
- O que vale a pena compartilhar?
- Quando shared infra vira gargalo politico alem de tecnico?

### REFINE (15 min)

Produza matriz:

```md
| Componente | Shared | Isolado | Motivo |
```

---

## 5. Dia 4 — 10x Volume, Sampling e Gargalos

### Objetivo

Encontrar o primeiro gargalo e decidir onde amostrar.

### BUILD (40 min)

Aumente 10x o volume simulado de:

- logs
- traces
- findings
- requests ao RAG/agente

Mapeie gargalos em:

- ingestao
- armazenamento
- consulta
- enriquecimento
- resposta em tempo real

### BREAK (20 min)

Aplique sampling agressivo e mostre o risco:

- incidente critico perdido
- RCA piorado por falta de contexto
- dashboard “limpo” mas enganoso

### EXPLAIN (5 min)

- Qual o tradeoff entre latencia e precisao em tempo real?
- Onde sampling pode ser aceitavel?
- Onde sampling e proibitivo?

### REFINE (15 min)

Crie politica simples:

- metricas: pouco/no sampling
- traces: tail/head sampling condicionado
- logs: priorizar erro/warn
- findings: nunca perder severidade alta

---

## 6. Dia 5 — Arquitetura Completa em Escala

### Objetivo

Desenhar a arquitetura final com tradeoffs explicitos.

### BUILD (40 min)

Produza um desenho textual ou diagrama com:

- fontes de sinais
- pipeline de telemetria
- correlacao/RCA
- RAG
- agentes/workflows
- guardrails
- IaC
- observabilidade do proprio sistema

Inclua para cada componente:

- funcao
- principal risco
- principal mitigacao

### BREAK (20 min)

Responda:

- onde vai falhar primeiro?
- onde o custo cresce mais rapido?
- onde a confiabilidade e mais fragil?

### EXPLAIN (5 min)

- Quais sao os 3 maiores tradeoffs em AIOps em escala?
- Qual parte precisa ser mais simples do que “parece elegante”?
- O que deve continuar deterministicamente controlado?

### REFINE (15 min)

Escreva `reports/arquitetura-escala.md` com:

- desenho
- tradeoffs
- risco residual
- proximo passo

---

## 7. Checkpoint de Validacao

- [ ] Backbone de eventos documentado com consumidores por dominio
- [ ] Estrutura Terraform com modulos/workspaces desenhada
- [ ] State remoto e lock explicados com impacto real
- [ ] Modelo multi-tenant com isolamento documentado
- [ ] Gargalos identificados em simulacao de 10x volume
- [ ] Politica de sampling explicita
- [ ] Arquitetura completa documentada com tradeoffs
- [ ] Pode explicar sem docs onde o sistema falha primeiro em escala

### Evidencias Minimas

Para considerar a semana aprovada, salve pelo menos:

- `reports/event-backbone.md` com topicos, produtores, consumidores e estrategia de idempotencia
- `reports/tenant-isolation.md` com componentes shared vs. isolated e blast radius
- `reports/capacity-tradeoffs.md` com gargalo principal, politica de sampling e custo estimado

### Rubrica Minima

| Criterio | Peso | O que comprova aprovacao |
|----------|------|--------------------------|
| Backbone de eventos | 25% | Fluxo assíncrono coerente com reprocessamento e deduplicacao |
| IaC em escala | 25% | Modulos, state remoto e isolamento por ambiente justificados |
| Isolamento e blast radius | 25% | Tradeoffs claros entre shared e isolated |
| Escalabilidade operacional | 25% | Gargalos, custo e impacto de 10x volume explicitados |
