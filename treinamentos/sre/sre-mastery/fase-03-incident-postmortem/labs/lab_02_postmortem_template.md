# Lab 02 — Postmortem Writing: Template e Exemplo Completo

## Objetivo

Aprender a estrutura de um postmortem blameless de qualidade baseado no modelo do Google SRE Book. Ao final, você terá um template preenchível e um exemplo completo de postmortem fictício realista para usar como referência.

**Resultado esperado**: postmortem escrito com todas as seções preenchidas, zero action items individuais, e 5 Whys com >= 3 níveis de profundidade.

---

## Por Que o Template Importa

Um bom template remove a carga cognitiva de "o que eu preciso incluir" no momento em que o time está exausto pós-incidente. O template garante consistência entre postmortems e facilita análise de tendências ao longo do tempo.

O template abaixo é baseado no [Google SRE Book — Example Postmortem](https://sre.google/sre-book/example-postmortem/) com adaptações práticas.

---

## Template Completo

```markdown
# Postmortem — [Título Descritivo do Incidente]

**Status**: [Rascunho | Em Revisão | Aprovado]
**Incidente ID**: INC-YYYY-NNN
**Data do Incidente**: YYYY-MM-DD
**Data do Postmortem**: YYYY-MM-DD
**Autores**: [Roles — não nomes. Ex: "Ops Lead, IC"]
**Revisores**: [Roles]
**Duração do Incidente**: [X horas Y minutos]
**Severidade**: SEV[1-4]

---

## Summary

[2-3 frases descrevendo: o que aconteceu, quando, impacto imediato, e como foi resolvido.
Deve ser compreensível por alguém de fora do time técnico.]

---

## Impact

**Quantificar sempre. "Alguns usuários foram afetados" não é aceitável.**

| Métrica | Valor |
|---------|-------|
| Duração da degradação | X minutos |
| Usuários afetados | N (ou N% da base) |
| Requests falhos | N requests (N% do total no período) |
| Error budget consumido | X% (de Y% disponível no mês) |
| Disponibilidade no período | X% (SLO: Y%) |
| Impacto financeiro estimado | R$ X (se aplicável) |
| Serviços downstream afetados | [lista] |

**Cálculo do error budget consumido:**
```
erro_budget_mensal = (1 - SLO%) × minutos_no_mês
                   = (1 - 0.999) × 43200 = 43.2 minutos

budget_consumido = duração_incidente / error_budget_mensal × 100
```

---

## Timeline

**Formato**: UTC | Role | Evento (DISCOVERY/ACTION/COMMS/DETECTION/RESOLUTION)

| Timestamp (UTC) | Role | Evento | Tipo |
|-----------------|------|--------|------|
| HH:MM:SS | Alerta | [descrição do alerta] | DETECTION |
| HH:MM:SS | [Role] | [ação ou descoberta] | [tipo] |
| ... | ... | ... | ... |

**Regras de uma boa timeline:**
- Mínimo 5 entradas, ideal >= 8
- Incluir tanto descobertas quanto ações
- Incluir comunicações externas (status page, stakeholders)
- Incluir hipóteses descartadas — elas mostram o processo de investigação
- Não editar retroativamente para parecer que o time foi mais eficiente

---

## Root Cause Analysis

### 5 Whys

**Problema imediato observado**: [sintoma que o usuário viu]

**Por que #1**: [primeiro nível de causa — geralmente técnico]
> Evidência: [log, métrica, ou observação que confirma]

**Por que #2**: [por que o #1 aconteceu]
> Evidência: [...]

**Por que #3**: [por que o #2 aconteceu]
> Evidência: [...]

**Por que #4**: [por que o #3 aconteceu — geralmente processo ou tooling]
> Evidência: [...]

**Por que #5**: [causa raiz sistêmica — geralmente ausência de controle, processo, ou automação]
> Evidência: [...]

### Causa Raiz (Root Cause)

[1-2 frases descrevendo a causa raiz sistêmica. Deve ser algo que, se corrigido, previne a recorrência.]

---

## Contributing Factors

[Fatores que contribuíram para o incidente mas não são a causa raiz. Podem ser corrigidos independentemente.]

- [Fator 1]: [descrição]
- [Fator 2]: [descrição]
- [Fator N]: [descrição]

---

## Action Items

**Regras para action items:**
- Cada item é sistêmico (não individual)
- Tem owner (role, não nome)
- Tem deadline específico
- Está linked a uma issue no sistema de tickets
- Descreve como previne recorrência

| Prioridade | Ação | Owner (Role) | Deadline | Issue | Como Previne |
|------------|------|--------------|----------|-------|--------------|
| P1 | [ação específica] | [role] | YYYY-MM-DD | #NNN | [como previne] |
| P2 | [ação específica] | [role] | YYYY-MM-DD | #NNN | [como previne] |
| P3 | [ação específica] | [role] | YYYY-MM-DD | #NNN | [como previne] |

---

## Lessons Learned

### O que foi bem
- [coisa específica que funcionou durante a resposta]

### O que poderia ter sido melhor
- [coisa específica que atrasou a resolução ou dificultou a comunicação]

### O que foi surpreendente
- [algo que o time não esperava descobrir — valioso para aprendizado organizacional]

---

## Supporting Information

- Link para dashboard no período: [URL]
- Link para logs relevantes: [URL]
- Link para PR/commit causador (se aplicável): [URL]
- Link para runbook atualizado: [URL]
- Alertas que dispararam: [lista]
- Alertas que deveriam ter disparado mas não dispararam: [lista]
```

---

## Exemplo Completo: Incidente de Esgotamento de Connection Pool

A seguir, um postmortem fictício mas realista de um incidente de autenticação causado por connection pool esgotado no banco de dados.

---

```markdown
# Postmortem — Auth Service 503 por Esgotamento de DB Connection Pool

**Status**: Aprovado
**Incidente ID**: INC-2026-042
**Data do Incidente**: 2026-03-18
**Data do Postmortem**: 2026-03-20
**Autores**: Ops Lead, IC
**Revisores**: Tech Lead, Engineering Manager
**Duração do Incidente**: 23 minutos (14:07 - 14:30 UTC)
**Severidade**: SEV1

---

## Summary

Em 2026-03-18 às 14:07 UTC, o serviço de autenticação começou a retornar HTTP 503 para 100%
dos requests de login. A causa foi o esgotamento do connection pool do PostgreSQL no serviço
de auth, causado por uma query introduzida no deploy v2.14.1 (14:02 UTC) que não fechava
conexões após uso em uma transação específica. O incidente foi mitigado às 14:30 UTC via
rollback para v2.13.9. Todos os usuários que tentaram fazer login durante 23 minutos foram
afetados. A causa raiz é ausência de lint rule e testes de integração verificando
gerenciamento de conexões de banco.

---

## Impact

| Métrica | Valor |
|---------|-------|
| Duração da degradação | 23 minutos (14:07 - 14:30 UTC) |
| Usuários afetados | ~12.400 (100% dos usuários tentando login no período) |
| Requests falhos | 74.320 requests HTTP 503 (100% no período) |
| Error budget consumido | 53.4% (23 min de 43.2 min de budget mensal — SLO 99.9%) |
| Disponibilidade no período | 0% durante o incidente; 99.95% no mês até o incidente |
| Impacto financeiro estimado | R$ 28.000 (estimativa: conversão de login bloqueada × ticket médio) |
| Serviços downstream afetados | checkout-service, dashboard-service (dependem de auth) |

**Cálculo do error budget:**
```
SLO = 99.9%
budget_mensal = (1 - 0.999) × 43.200 min = 43.2 min
budget_consumido = 23 / 43.2 × 100 = 53.2%
budget_restante_no_mês = 46.8% = ~20.2 minutos
```

---

## Timeline

| Timestamp (UTC) | Role | Evento | Tipo |
|-----------------|------|--------|------|
| 14:02:00 | CI/CD | Deploy v2.14.1 para produção (auth-service) | ACTION |
| 14:07:00 | Alerta | AuthService503RateHigh disparado — error_rate=100% | DETECTION |
| 14:07:15 | IC | Alerta confirmado: curl retorna 503 em 100% dos requests | DETECTION |
| 14:07:20 | IC | Incidente aberto SEV1, Ops Lead e Comms Lead acionados | ACTION |
| 14:08:00 | Comms | Status page atualizado: "Investigando problemas com login" | COMMS |
| 14:09:00 | Ops | Logs do auth-service mostram: "too many connections: connection pool exhausted" | DISCOVERY |
| 14:09:30 | Ops | Métrica `db_connections_active` em 100/100 (pool max) desde 14:07 | DISCOVERY |
| 14:10:00 | Ops | Verificado: DB PostgreSQL está saudável, CPU e IOPS normais | DISCOVERY |
| 14:10:30 | IC | Hipótese inicial: surge de tráfego esgotou pool. Descartada: tráfego normal | DISCOVERY |
| 14:11:00 | Ops | Correlação: problema iniciou exatamente em 14:07, deploy foi 14:02 | DISCOVERY |
| 14:11:30 | IC | Hipótese: deploy v2.14.1 introduziu connection leak | DISCOVERY |
| 14:12:00 | Ops | Code review do diff: nova query em /api/auth/refresh não fecha conexão no finally block | DISCOVERY |
| 14:12:30 | IC | Root cause preliminar confirmado. Decisão: rollback imediato | ACTION |
| 14:13:00 | IC | Comms Lead notificado para preparar update de status | COMMS |
| 14:13:30 | Ops | Iniciado rollback: kubectl rollout undo deployment/auth-service -n production | ACTION |
| 14:15:00 | Ops | Rollback concluído. Pod restart em progresso. | ACTION |
| 14:16:00 | Ops | Primeiros requests com 200 OK. Pool começando a drenar. | RESOLUTION |
| 14:20:00 | Ops | error_rate=0%, db_connections_active=12/100 (nível normal) | RESOLUTION |
| 14:25:00 | Ops | 5 minutos estáveis. Latência p99=120ms (baseline: 130ms). | RESOLUTION |
| 14:30:00 | IC | Incidente resolvido. Status page atualizado. | RESOLUTION |
| 14:30:00 | Comms | Status page: "Serviço de login normalizado. Investigação em andamento." | COMMS |

---

## Root Cause Analysis

### 5 Whys

**Problema imediato observado**: usuários não conseguiam fazer login — auth-service retornava HTTP 503

**Por que #1**: O auth-service retornava 503 porque o PostgreSQL connection pool estava esgotado (100/100 conexões ativas)
> Evidência: métrica `db_connections_active` atingiu 100 às 14:07:00 e se manteve saturada. Logs: `pq: sorry, too many clients already`

**Por que #2**: O connection pool estava esgotado porque conexões estavam sendo abertas mas nunca fechadas no endpoint `/api/auth/refresh`
> Evidência: diff do commit `a3f8c21` mostra transação de DB sem `defer conn.Close()` no handler de token refresh; profiling mostrou conexões em estado `idle in transaction` acumulando

**Por que #3**: A conexão não era fechada porque o desenvolvedor implementou o handler seguindo um padrão antigo do codebase que não usava `defer` para limpeza
> Evidência: 3 handlers antigos no mesmo arquivo usam padrão sem `defer conn.Close()`; o novo handler copiou o estilo existente

**Por que #4**: O padrão antigo existia no codebase porque não havia lint rule ou análise estática que detectasse connection leaks
> Evidência: `.golangci.yml` não tem regras para `sqlclosecheck` ou `rowserrcheck`; nenhum teste unitário ou de integração verifica se conexões são fechadas

**Por que #5**: Não havia lint rule porque gerenciamento de conexões de banco nunca foi adicionado aos padrões de engenharia documentados nem ao pipeline de CI
> Evidência: `CONTRIBUTING.md` e `ENGINEERING_STANDARDS.md` não mencionam padrões de gerenciamento de DB; o pipeline de CI roda apenas `go vet` e `golangci-lint` sem as regras específicas de DB

### Causa Raiz

A ausência de lint rules para detecção de connection leaks (`sqlclosecheck`, `rowserrcheck`) no pipeline de CI, combinada com ausência de padrões documentados de gerenciamento de conexões de banco, permitiu que código com connection leak chegasse a produção sem ser detectado durante code review ou CI.

---

## Contributing Factors

- **Deploy sem canary release**: o deploy v2.14.1 foi para 100% do tráfego imediatamente, sem período de canary com 5% do tráfego. Um canary release teria exposto o leak antes de afetar todos os usuários.
- **Pool size subestimado**: o connection pool máximo de 100 conexões foi configurado 18 meses atrás com volume de tráfego 4x menor. Com o tráfego atual, qualquer leak drena o pool em menos de 5 minutos.
- **Ausência de alerta de connection pool saturation**: não havia alerta para `db_connections_active > 80%`. O primeiro sinal foi o 503, não o pool se enchendo.
- **Padrões de código desatualizados**: o codebase tem exemplos de padrão antigo (sem `defer`) que servem como referência inadvertida para novos handlers.

---

## Action Items

| Prioridade | Ação | Owner (Role) | Deadline | Issue | Como Previne |
|------------|------|--------------|----------|-------|--------------|
| P1 | Adicionar `sqlclosecheck` e `rowserrcheck` ao `.golangci.yml` e garantir que CI falha se algum linter reportar erro | Backend Tech Lead | 2026-03-22 | #1847 | CI rejeita código com connection leak antes do merge |
| P1 | Implementar canary release para auth-service: 5% do tráfego por 10min antes de 100% | Platform Team | 2026-03-25 | #1848 | Leak detectado com 5% do impacto antes de escalar |
| P1 | Criar alerta `DBConnectionPoolSaturation`: dispara quando `db_connections_active > 80%` por 2min | SRE Lead | 2026-03-22 | #1849 | Time recebe alerta antes do pool esgotar e causar 503 |
| P2 | Atualizar todos os handlers antigos para o padrão `defer conn.Close()` | Backend Tech Lead | 2026-04-05 | #1850 | Elimina padrão antigo que serve como referência incorreta |
| P2 | Revisar e aumentar connection pool max para 250 baseado em análise de capacidade | DBA + Backend Lead | 2026-04-05 | #1851 | Aumenta margem de segurança contra picos de conexão |
| P3 | Adicionar seção de "DB Connection Management" ao ENGINEERING_STANDARDS.md com exemplos corretos | Tech Lead | 2026-04-12 | #1852 | Desenvolvedores têm referência clara de padrão correto |
| P3 | Adicionar teste de integração que verifica number of connections antes/depois de cada handler | Backend Tech Lead | 2026-04-19 | #1853 | Testes detectam leaks em ambiente de desenvolvimento |

---

## Lessons Learned

### O que foi bem
- **Correlação rápida com deploy**: o Ops Lead correlacionou o início do problema com o timestamp do deploy em menos de 2 minutos, focando a investigação imediatamente
- **Decisão de rollback sem hesitação**: quando a hipótese de connection leak foi confirmada, o IC decidiu pelo rollback imediatamente sem esperar aprovação adicional, reduzindo o MTTR
- **Comunicação de status page**: o Comms Lead atualizou a status page em 1 minuto após abertura do incidente, antes mesmo de ter detalhes completos

### O que poderia ter sido melhor
- **Ausência de alerta de pool saturation**: se houvesse alerta em 80% do pool, o time teria 3-4 minutos de aviso antes do 503. O incidente poderia ter sido mitigado antes de afetar usuários
- **Deploy sem canary**: um canary de 5% por 10 minutos teria exposto o leak com 95% menos impacto
- **Review do diff não capturou o pattern**: o code review aprovou o PR sem identificar o connection leak — lint rule automatizada é mais confiável do que revisão manual

### O que foi surpreendente
- O connection pool foi drenado em apenas 5 minutos (14:02 deploy → 14:07 esgotamento), muito mais rápido do que o time estimava. O volume de chamadas ao endpoint de token refresh era 3x maior do que documentado.

---

## Supporting Information

- [Dashboard auth-service (14:00-14:35 UTC)](http://grafana.internal/d/auth-service?from=1742303400&to=1742305200)
- [Logs auth-service (14:07-14:16 UTC)](http://loki.internal/explore?query={app="auth-service"}&from=1742305620)
- [Commit causador: a3f8c21](http://github.internal/platform/auth-service/commit/a3f8c21)
- [PR #892 (deploy v2.14.1)](http://github.internal/platform/auth-service/pull/892)
- [Runbook atualizado: auth-service-503](http://wiki.internal/runbooks/auth-service-503)

**Alertas que dispararam:**
- `AuthService503RateHigh` (14:07:00) — 100% error rate por 2 minutos

**Alertas que deveriam ter disparado mas não dispararam:**
- `DBConnectionPoolSaturation` — não existia (action item #1849)
- `AuthServiceDeployCanaryFailed` — não existia, deploy sem canary (action item #1848)
```

---

## Anti-patterns para Evitar

Estes são os erros mais comuns em postmortems. Reconhecê-los é tão importante quanto escrever os corretos.

### Anti-pattern 1: Action Item Individual

```markdown
❌ ERRADO:
"Carlos precisa ser mais cuidadoso ao revisar PRs relacionados a banco de dados."
"A engenheira responsável pelo deploy deve verificar as métricas por 30 minutos após deploy."

✅ CORRETO:
"Adicionar lint rule sqlclosecheck ao pipeline de CI que bloqueia merge se detectar connection leak."
"Implementar smoke test automático pós-deploy que verifica error rate por 10 minutos e bloqueia rollout se > 1%."
```

### Anti-pattern 2: Root Cause Superficial (Para no Sintoma)

```markdown
❌ ERRADO:
"Root cause: connection pool esgotado."
(Isso é o sintoma, não a causa raiz — por que o pool esgotou? Por que o leak chegou a produção?)

✅ CORRETO:
"Root cause: ausência de lint rules para detecção de connection leaks no pipeline de CI, combinada com padrões de código desatualizados no codebase."
```

### Anti-pattern 3: Impact Não Quantificado

```markdown
❌ ERRADO:
"Alguns usuários foram afetados durante o incidente."
"O serviço ficou lento por um tempo."

✅ CORRETO:
"12.400 usuários não conseguiram fazer login durante 23 minutos. 74.320 requests retornaram HTTP 503.
53.2% do error budget mensal foi consumido."
```

### Anti-pattern 4: Timeline Incompleta (Só Descobertas, Sem Ações)

```markdown
❌ ERRADO:
| 14:07 | Alerta disparado |
| 14:09 | Logs mostram erro de connection pool |
| 14:12 | Encontramos o problema no código |
| 14:30 | Serviço normalizado |

(Cadê as ações? Quem fez o quê? Hipóteses descartadas? Comunicações?)

✅ CORRETO: Ver exemplo completo acima com tipo de evento, role, e tanto descobertas quanto ações
```

### Anti-pattern 5: Lessons Learned Vazias

```markdown
❌ ERRADO:
"Precisamos melhorar o monitoramento."
"O time deve se comunicar melhor."
"É importante fazer deploys mais cuidadosos."

(O que especificamente? Como? Quem? Quando?)

✅ CORRETO:
"Ausência de alerta para db_connections_active > 80% significou que o time só soube do problema
quando usuários já estavam sendo afetados. Action item #1849 cria este alerta com threshold de 80%
e janela de 2 minutos."
```

---

## Critério de Sucesso

Para considerar este lab completo:

- [ ] Template preenchido para o incidente do Lab 01 com todas as seções
- [ ] Impact quantificado com números reais (usuários, requests, error budget)
- [ ] Timeline com >= 5 entradas incluindo tipos (DETECTION, DISCOVERY, ACTION, COMMS, RESOLUTION)
- [ ] 5 Whys com >= 3 níveis de profundidade chegando a causa sistêmica
- [ ] Zero action items individuais — todos os itens são sistêmicos
- [ ] Cada action item tem owner (role), deadline, e descrição de como previne recorrência
- [ ] Você consegue explicar verbalmente por que "Carlos precisa prestar mais atenção" não é um bom action item
