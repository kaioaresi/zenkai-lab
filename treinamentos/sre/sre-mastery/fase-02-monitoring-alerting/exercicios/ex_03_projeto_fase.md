# Projeto de Fase 02 — Alerting Strategy para Microserviço

**Dificuldade:** Desafio
**Tempo estimado:** 2 horas

---

## Cenário

Você é SRE responsável por um microserviço de autenticação (`auth-service`) que tem 5 dependências:

```
auth-service
├── PostgreSQL (banco de usuários)
├── Redis (cache de sessões)
├── email-service (envio de confirmação)
├── audit-log (registro de eventos de segurança)
└── identity-provider (OAuth externo)
```

O serviço processa 2.000 logins/minuto e 200 registros/minuto. Uma falha total impede todos os usuários de acessar o sistema.

---

## Requisitos

### 1. Mapa de Sintomas vs. Causas (documento)

Crie `alerting-strategy.md` com uma tabela mapeando:

| Sintoma (o que o usuário vê) | Possível causa | SLI afetado |
|------------------------------|---------------|------------|
| Login retorna 500 | PostgreSQL down, Redis down, ou bug | Disponibilidade |
| Login lento > 2s | Redis miss (cold cache), DB lento | Latência |
| ... | ... | ... |

Mínimo: 8 linhas de sintoma.

### 2. Configuração de Alertas (YAML)

Crie `prometheus/rules/auth_service_alerts.yml` com **6 alertas**:

**Obrigatório incluir:**
- `AuthServiceHighErrorRate` — page, burn rate fast (disponibilidade do serviço)
- `AuthServiceHighLatency` — page, p99 de login endpoint
- `AuthServiceSlowBurnBudget` — ticket, burn rate slow
- `AuthDependencyDegraded` — ticket, quando uma dependência está lenta (não down)
- Mais 2 alertas de sua escolha baseados no cenário

**Cada alert deve ter:**
- `for:` definido (não `0m`)
- `severity:` label
- `annotations.description` com `$value` e contexto do impacto
- `annotations.runbook` com URL fictícia mas descritiva

### 3. Filosofia de On-Call (documento)

Escreva em `alerting-strategy.md` uma seção "Filosofia de On-Call" respondendo:

1. **Qual a taxa de alertas acionáveis aceitável?** (ex: meta de > 80% dos alerts que acordam alguém têm ação clara)
2. **Como você revisaria os alertas mensalmente?** (processo concreto, não genérico)
3. **Para este serviço, quais alertas justificam acordar alguém às 3h?** Liste por nome e justifique cada um.
4. **O que acontece se `audit-log` ficar down?** O serviço deve degradar gracefully ou falhar hard? Isso afeta se você alerta em page ou ticket?

### 4. Runbook de Referência

Crie `runbooks/auth-high-error-rate.md` com o runbook completo para `AuthServiceHighErrorRate`:

- Trigger e contexto
- Impacto potencial (em número de usuários, não "alguns usuários")
- Queries de diagnóstico (PromQL)
- Árvore de decisão de mitigation (pelo menos 3 caminhos)
- Critério de resolução
- Escalation

---

## Entregáveis

```
projeto-fase-02/
├── alerting-strategy.md
├── prometheus/
│   └── rules/
│       └── auth_service_alerts.yml
└── runbooks/
    └── auth-high-error-rate.md
```

---

## Critérios de Aceitação

| Critério | Obrigatório |
|----------|-------------|
| 6 alertas carregam sem erro | Sim |
| Zero alertas em causa pura (CPU, memória, disco isolados) | Sim |
| `AuthServiceHighErrorRate` usa multi-window burn rate | Sim |
| Mapa de sintomas tem ≥ 8 entradas | Sim |
| Seção de on-call responde as 4 perguntas com especificidade | Sim |
| Runbook tem árvore de decisão com ≥ 3 caminhos | Sim |
| `annotation.description` usa `$value` em pelo menos 3 alertas | Sim |
