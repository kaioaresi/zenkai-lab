# Exercício 02 — Postmortem Review: Identificar e Corrigir Anti-patterns

## Objetivo

Dado um postmortem escrito de forma errada, com 5 anti-patterns embutidos, você deve:
1. Identificar todos os 5 problemas (sem consultar as respostas abaixo)
2. Reescrever cada seção problemática corretamente
3. Justificar por que cada versão corrigida é melhor

**Não avance para a seção de respostas antes de completar a análise por conta própria.**

---

## O Postmortem com Problemas

Leia cuidadosamente. Há exatamente 5 anti-patterns embutidos. Identifique-os antes de continuar.

---

```markdown
# Postmortem — Falha no Serviço de Notificações

**Status**: Aprovado
**Incidente ID**: INC-2026-031
**Data do Incidente**: 2026-03-10
**Data do Postmortem**: 2026-03-12
**Autores**: João Silva, Maria Santos
**Severidade**: SEV2

---

## Summary

Na tarde de 2026-03-10, o serviço de notificações apresentou falha ao enviar emails e
push notifications. O problema foi investigado pelo time de backend e resolvido após
identificação da causa.

---

## Impact

Alguns usuários foram afetados durante o período do incidente. O serviço ficou com
comportamento degradado por aproximadamente 2 horas. O impacto no negócio foi
considerado moderado.

---

## Timeline

| Timestamp (UTC) | Evento |
|-----------------|--------|
| 15:00 | Usuários começaram a reclamar no suporte que não recebiam emails |
| 15:45 | Time de suporte escalou para engenharia |
| 16:30 | Problema identificado como falha no worker de envio |
| 17:00 | Serviço normalizado |

---

## Root Cause Analysis

O serviço de notificações parou de funcionar porque a fila de mensagens ficou cheia.
A fila ficou cheia porque o worker não estava processando mensagens rápido o suficiente.
O serviço foi reiniciado e voltou a funcionar normalmente.

---

## Contributing Factors

- Alto volume de notificações no período
- Fila sem configuração de DLQ (Dead Letter Queue)
- Alertas não configurados para profundidade da fila

---

## Action Items

| Prioridade | Ação | Owner | Deadline |
|------------|------|-------|----------|
| P1 | João precisa prestar mais atenção ao monitorar a fila de mensagens durante pico de tráfego | João Silva | Contínuo |
| P2 | Configurar DLQ para a fila de notificações | Time de Backend | 2026-04-01 |
| P3 | Adicionar alerta de fila cheia | Time de SRE | 2026-04-01 |

---

## Lessons Learned

### O que foi bem
- O time respondeu rapidamente após ser acionado

### O que poderia ter sido melhor
- Precisamos melhorar o monitoramento
- A comunicação entre o suporte e a engenharia poderia ter sido mais rápida

---

## Supporting Information

- Logs do serviço de notificações foram analisados
```

---

## Sua Tarefa

### Parte 1: Identificação (faça antes de ver as respostas)

Liste os 5 anti-patterns que você identificou. Para cada um, indique:
- Qual seção contém o problema
- O que está errado
- Por que é um problema

```markdown
Anti-pattern 1:
  Seção:
  Problema:
  Por que é ruim:

Anti-pattern 2:
  Seção:
  Problema:
  Por que é ruim:

Anti-pattern 3:
  Seção:
  Problema:
  Por que é ruim:

Anti-pattern 4:
  Seção:
  Problema:
  Por que é ruim:

Anti-pattern 5:
  Seção:
  Problema:
  Por que é ruim:
```

### Parte 2: Reescrita

Reescreva cada seção problemática corretamente. Use dados fictícios mas realistas e específicos (invente números, timestamps, e detalhes técnicos coerentes).

---

## Respostas — Anti-patterns e Correções

**Avance apenas após completar a Parte 1 e Parte 2 por conta própria.**

---

### Anti-pattern 1: Action Item Individual (Seção: Action Items)

**O problema:**

```markdown
❌ "João precisa prestar mais atenção ao monitorar a fila de mensagens durante pico de tráfego"
```

Este action item:
- Culpa uma pessoa específica ("João")
- Depende de que um ser humano "preste mais atenção" — um mecanismo completamente não confiável
- É imune a escalar: quando João sair de férias, o problema volta
- Não melhora nada sistemicamente
- É impossível verificar se foi "concluído"

Isso viola o princípio fundamental do blameless postmortem: **foco em sistemas, não em pessoas**.

**A correção:**

O que o action item tentava endereçar? Provavelmente: "precisamos saber quando a fila está cheia antes que usuários sejam afetados". Isso é um problema de observabilidade.

```markdown
✅ Seção Action Items — versão corrigida:

| Prioridade | Ação | Owner (Role) | Deadline | Issue | Como Previne |
|------------|------|--------------|----------|-------|--------------|
| P1 | Criar alerta `NotificationQueueDepthHigh` que dispara quando profundidade da fila > 10.000 mensagens por 5 minutos | SRE Lead | 2026-03-17 | #2041 | Time recebe alerta antes de usuários serem impactados |
| P1 | Implementar auto-scaling de workers baseado em profundidade da fila: escalar quando queue_depth > 5.000, desescalar quando < 1.000 | Backend Tech Lead | 2026-03-24 | #2042 | Sistema automaticamente adiciona capacidade durante picos, sem intervenção manual |
| P2 | Configurar DLQ com alertas para mensagens em dead letter — alerta dispara se DLQ_depth > 0 por 10 minutos | Backend Tech Lead | 2026-04-01 | #2043 | Mensagens que falham não são perdidas silenciosamente |
| P3 | Adicionar `queue_depth`, `worker_throughput`, e `processing_lag` ao dashboard de produção | SRE Lead | 2026-04-01 | #2044 | Visibilidade imediata do estado da fila sem precisar consultar logs |
```

---

### Anti-pattern 2: Root Cause Superficial — Para no Sintoma (Seção: Root Cause Analysis)

**O problema:**

```markdown
❌ "O serviço de notificações parou de funcionar porque a fila de mensagens ficou cheia.
A fila ficou cheia porque o worker não estava processando mensagens rápido o suficiente.
O serviço foi reiniciado e voltou a funcionar normalmente."
```

Isso descreve o sintoma (`fila cheia`) e a mitigação (`reiniciado`), mas não responde:
- Por que o worker ficou lento neste momento?
- O que causou o pico de mensagens? Era esperado?
- Por que a fila não tinha limite ou DLQ?
- Por que o sistema não escala automaticamente?

Sem o 5 Whys, o mesmo incidente vai se repetir no próximo pico de tráfego.

**A correção:**

```markdown
✅ Seção Root Cause Analysis — versão corrigida:

### 5 Whys

**Problema imediato observado**: usuários não recebiam emails e push notifications

**Por que #1**: O worker de notificações parou de processar mensagens
> Evidência: métrica `notification_worker_processed_messages_total` zerou às 15:02 UTC; logs mostram `FATAL: out of memory — worker killed by OOMKiller`

**Por que #2**: O worker foi morto pelo OOMKiller do kernel porque atingiu o memory limit de 512Mi
> Evidência: `kubectl describe pod notification-worker-xxx` mostra `OOMKilled: true`; `container_memory_working_set_bytes` atingiu 512Mi às 15:01:47 UTC

**Por que #3**: O consumo de memória excedeu 512Mi porque o worker carregava o payload completo de todas as mensagens da fila em memória antes de processar
> Evidência: code review do worker mostra `messages := queue.ReceiveAll()` sem paginação; neste dia havia 87.000 mensagens pendentes vs baseline de ~3.000

**Por que #4**: Havia 87.000 mensagens pendentes porque um job de marketing disparou um blast de notificações para toda a base (1.2 milhão de usuários) sem rate limiting
> Evidência: logs do job de marketing mostram início às 14:55 UTC com `SendToAll(userList, notification)` sem batching; `notification_queue_depth` saltou de 2.100 para 87.000 em 5 minutos

**Por que #5**: O job de marketing não tinha rate limiting e o worker não tinha paginação porque não existia guideline ou review obrigatório para jobs que interagem com o sistema de notificações — a integração foi feita ad hoc sem avaliação de capacidade
> Evidência: PR #734 (job de marketing) foi revisado apenas pelo time de produto sem SRE review; `CONTRIBUTING.md` não menciona requisitos para jobs de alta volumetria

### Causa Raiz

A ausência de um processo de review para jobs de alta volumetria permitiu que um blast de marketing para 1.2 milhão de usuários fosse disparado sem rate limiting, esgotando a memória do worker (que não tinha paginação) e causando falha total do serviço de notificações.
```

---

### Anti-pattern 3: Impact Não Quantificado (Seção: Impact)

**O problema:**

```markdown
❌ "Alguns usuários foram afetados durante o período do incidente."
❌ "O serviço ficou com comportamento degradado por aproximadamente 2 horas."
❌ "O impacto no negócio foi considerado moderado."
```

"Alguns usuários" não diz nada. "Moderado" é completamente subjetivo. Sem números:
- É impossível saber se o problema está melhorando ou piorando ao longo do tempo
- É impossível calcular se o SLO foi violado
- É impossível priorizar o postmortem vs outros trabalhos
- É impossível justificar investimento em melhorias

**A correção:**

```markdown
✅ Seção Impact — versão corrigida:

| Métrica | Valor |
|---------|-------|
| Duração da degradação | 2 horas exatas (15:00 - 17:00 UTC) |
| Usuários afetados | 847.000 usuários (68% da base ativa) que aguardavam notificação no período |
| Notificações não entregues | 87.340 notificações (emails e push) — 23.400 emails de confirmação de compra, 63.940 push notifications de marketing |
| Notificações entregues com atraso | ~63.940 processadas após resolução com atraso médio de 2h15min |
| Error budget consumido | 91.6% (120 min de 131 min de budget mensal — SLO 99.97% de delivery rate) |
| Impacto financeiro estimado | R$ 47.000 (23.400 emails de confirmação de compra × taxa de cancelamento estimada de 2% × ticket médio R$ 100) |
| Serviços downstream afetados | checkout-service (emails de confirmação), marketing-service (push notifications) |

**Cálculo do error budget:**
SLO de delivery rate = 99.97% (no máximo 0.03% das notificações podem falhar por mês)
Budget mensal = (1 - 0.9997) × 43.200 min = 12.96 min... [adaptado para SLO de entrega, não disponibilidade]
```

---

### Anti-pattern 4: Timeline Incompleta — Sem Ações, Só Descobertas (Seção: Timeline)

**O problema:**

```markdown
❌ | 15:00 | Usuários começaram a reclamar no suporte que não recebiam emails |
❌ | 15:45 | Time de suporte escalou para engenharia |
❌ | 16:30 | Problema identificado como falha no worker de envio |
❌ | 17:00 | Serviço normalizado |
```

Problemas:
- Sem timestamps precisos — "15:00" é pouco, "15:00:34 UTC" é o padrão
- Sem ações — o time ficou parado entre 15:45 e 16:30? O que investigaram?
- Sem tipo de evento (DETECTION/ACTION/COMMS)
- Sem comunicações — a status page foi atualizada? Stakeholders foram notificados?
- Sem hipóteses descartadas — o processo de investigação é invisível
- Só 4 entradas para 2 horas de incidente — completamente insuficiente
- "Problema identificado" e "Serviço normalizado" são vagos — o que especificamente foi feito?

**A correção:**

```markdown
✅ Seção Timeline — versão corrigida:

| Timestamp (UTC) | Role | Evento | Tipo |
|-----------------|------|--------|------|
| 14:55:00 | Automação | Job de marketing iniciou blast para 1.2M usuários | ACTION |
| 15:00:47 | Alerta (suprimido) | `NotificationQueueDepthHigh` teria disparado aqui — alerta não existia | DETECTION (faltante) |
| 15:00:00 | Suporte | Primeiros tickets de usuários não recebendo confirmação de compra | DETECTION |
| 15:03:12 | Alerta | `NotificationWorkerDown` disparado — 0 mensagens processadas em 5 min | DETECTION |
| 15:03:30 | IC (on-call) | Alerta confirmado. Incidente aberto SEV2. | ACTION |
| 15:04:00 | Comms | Status page atualizado: "Investigando lentidão no envio de emails" | COMMS |
| 15:45:00 | Suporte | Escalação formal para engenharia com amostra de tickets | ACTION |
| 15:46:00 | Ops | Pods do notification-worker todos em CrashLoopBackOff | DISCOVERY |
| 15:47:30 | Ops | kubectl describe mostra OOMKilled — memory limit atingido | DISCOVERY |
| 15:50:00 | Ops | Hipótese: pico de tráfego causou OOM. Verificando volume da fila. | DISCOVERY |
| 15:51:00 | Ops | queue_depth=87.340 mensagens (baseline: ~3.000). Pico anormal. | DISCOVERY |
| 15:53:00 | Ops | Correlação: blast de marketing iniciou às 14:55. Job de marketing como causador. | DISCOVERY |
| 15:55:00 | IC | Decisão: parar job de marketing + reiniciar worker com memory limit aumentado | ACTION |
| 16:00:00 | Ops | Job de marketing interrompido. Fila parou de crescer. | ACTION |
| 16:05:00 | Ops | Worker reiniciado com limit=1Gi (era 512Mi). Observando. | ACTION |
| 16:15:00 | Ops | Worker OOMKilled novamente — ainda tentando processar fila de 87k em memória | DISCOVERY |
| 16:16:00 | Ops | Hipótese revisada: não é memory limit, é padrão de consumo da fila sem paginação | DISCOVERY |
| 16:25:00 | Ops | Patch emergencial: modificar worker para processar em batches de 500 | ACTION |
| 16:30:00 | Ops | Worker rodando com batching. Processando ~500 msg/min. | RESOLUTION |
| 17:00:00 | Ops | Fila drenada. Todas as mensagens processadas. Worker estável. | RESOLUTION |
| 17:00:00 | IC | Incidente resolvido. Status page atualizado. Postmortem agendado. | RESOLUTION |
| 17:02:00 | Comms | Status page: "Serviços de email e push notification normalizados" | COMMS |
```

---

### Anti-pattern 5: Lessons Learned Vazias (Seção: Lessons Learned)

**O problema:**

```markdown
❌ "Precisamos melhorar o monitoramento"
❌ "A comunicação entre o suporte e a engenharia poderia ter sido mais rápida"
```

Estas frases não dizem nada acionável:
- O que especificamente no monitoramento?
- Melhorar como? Qual métrica? Qual alerta?
- "Comunicação mais rápida" — qual processo específico causou o atraso de 45 minutos?
- Não há aprendizado concreto que o time pode aplicar no próximo incidente

Lessons Learned genéricas são um sinal de que o postmortem foi escrito às pressas para "cumprir tabela". O valor real está nos detalhes.

**A correção:**

```markdown
✅ Seção Lessons Learned — versão corrigida:

### O que foi bem
- **Correlação com job de marketing**: o Ops Lead identificou a correlação entre o job de marketing e o início do incidente em ~8 minutos consultando os logs de jobs — essa investigação focada encurtou o MTTR em pelo menos 30 minutos

### O que poderia ter sido melhor
- **45 minutos sem engineer**: o alerta `NotificationWorkerDown` disparou às 15:03, mas o suporte só escalou para engenharia às 15:45. A causa: o alerta foi para o canal Slack #alerts mas não gerou page no PagerDuty. Engineers não monitoram Slack ativamente. Action item #2041 configura page para este alerta.
- **OOM não revelou o padrão de consumo imediatamente**: o worker foi reiniciado com mais memória antes de o padrão de consumo sem paginação ser identificado, causando um segundo OOMKill e atraso de ~10 minutos. Um `heap profile` ou análise do `--memory-profile` antes do reinício teria revelado o problema mais rápido.
- **Falta de dry-run no job de marketing**: o blast foi executado em produção sem teste em ambiente de staging com volume representativo. Um teste com 10% da lista teria revelado o problema com escala.

### O que foi surpreendente
- O worker não tinha qualquer lógica de batching/paginação — ele carregava o payload completo de toda a fila em memória. Isso nunca foi problema antes porque a fila nunca ultrapassou 5.000 mensagens. A escala do blast (1.2M de usuários) revelou uma limitação arquitetural latente.
- O atraso de entrega de 2h para ~64.000 push notifications de marketing não gerou nenhum impacto mensurável em métricas de engajamento — sugere que o SLO de delivery para notificações de marketing pode ser relaxado de 99.97% para 99.9%, liberando mais error budget.
```

---

## Rubrica de Avaliação

| Critério | Pontos | Descrição |
|----------|--------|-----------|
| Identificou todos os 5 anti-patterns | 25 pts | 5 pts por anti-pattern correto |
| Reescreveu Impact com números reais | 15 pts | Números específicos, error budget calculado |
| Reescreveu Timeline com >= 8 entradas | 15 pts | Tipos corretos, ações e descobertas misturadas |
| Reescreveu Root Cause com 5 Whys >= 4 níveis | 20 pts | Cada nível com evidência |
| Reescreveu Action Items sem itens individuais | 15 pts | Todos sistêmicos, com role e deadline |
| Reescreveu Lessons Learned com especificidade | 10 pts | Cada aprendizado é acionável e específico |

**Total**: 100 pontos. Aprovado com >= 80 pontos.

---

## Critérios de Conclusão do Exercício

- [ ] Identificou os 5 anti-patterns antes de ver as respostas
- [ ] Reescreveu Impact com pelo menos 5 métricas quantificadas e error budget calculado
- [ ] Reescreveu Timeline com >= 8 entradas, timestamps precisos, e tipos de evento
- [ ] Reescreveu Root Cause com 5 Whys chegando a causa sistêmica (>= 4 níveis)
- [ ] Zero action items individuais na versão reescrita
- [ ] Lessons Learned com pelo menos 1 aprendizado completamente específico e acionável
- [ ] Você consegue explicar para alguém de fora do time por que cada versão corrigida é melhor
