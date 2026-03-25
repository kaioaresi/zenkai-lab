# Plano de Treinamento SRE — 4 Semanas

**Carga diária:** 2 horas/dia | 5 dias/semana
**Divisão:** 70% prática (84 min) / 30% teoria (36 min)

---

## Semana 1 — Fundação: SLI / SLO / Error Budget

**Objetivo:** Ao final da semana, você será capaz de definir SLOs para qualquer serviço, implementar SLIs com PromQL e configurar error budget alerting funcional.

| Dia | Teoria (36 min) | Prática (84 min) |
|-----|----------------|-----------------|
| 1 | SRE Workbook Ch.2 — seções "Defining SLIs" + "Specifying SLOs" | [Lab 01](fase-01-fundacao-sli-slo/labs/lab_01_ambiente.md): Setup Prometheus + Grafana + app de exemplo |
| 2 | SRE Book Ch.4 — Service Level Objectives (completo) | [Lab 02](fase-01-fundacao-sli-slo/labs/lab_02_sli_promql.md): SLI de disponibilidade e latência com PromQL |
| 3 | SRE Workbook Ch.5 — "Alerting on SLOs" (seção burn rate) | [Lab 03](fase-01-fundacao-sli-slo/labs/lab_03_error_budget_alert.md): Error budget + multi-burn-rate alert |
| 4 | Revisar conceitos dos dias anteriores | [Ex 01](fase-01-fundacao-sli-slo/exercicios/ex_01_definir_slo.md): Definir SLOs para e-commerce |
| 5 | — | [Ex 02](fase-01-fundacao-sli-slo/exercicios/ex_02_multi_burn_rate.md) + [Projeto](fase-01-fundacao-sli-slo/exercicios/ex_03_projeto_fase.md) |

**Checkpoint de validação (Feynman test — sem consulta):**
> "Explique para um PM por que o time de SRE pode bloquear novos features quando o error budget está 80% consumido na semana 2 do mês. Use matemática, não abstração."

**Critério de aprovação:** Resposta inclui cálculo do error budget restante, impacto no SLO do período e a policy de freeze de features.

---

## Semana 2 — Monitoring & Alerting (Four Golden Signals)

**Objetivo:** Ao final da semana, você será capaz de construir um dashboard de produção com Four Golden Signals e configurar alertas que acordam pessoas apenas quando necessário.

| Dia | Teoria (36 min) | Prática (84 min) |
|-----|----------------|-----------------|
| 1 | SRE Book Ch.6 — Monitoring Distributed Systems (completo) | [Lab 01](fase-02-monitoring-alerting/labs/lab_01_four_signals.md): Implementar dashboard Four Golden Signals |
| 2 | SRE Workbook Ch.5 — Multi-window alerting | [Lab 01 continuação](fase-02-monitoring-alerting/labs/lab_01_four_signals.md): Injetar anomalias com toxiproxy/tc netem |
| 3 | Prometheus Docs: https://prometheus.io/docs/querying/functions/ | [Lab 02](fase-02-monitoring-alerting/labs/lab_02_alertas_acionaveis.md): Alertas acionáveis vs ruidosos |
| 4 | Revisar alertas configurados, validar critérios de disparo | [Ex 01](fase-02-monitoring-alerting/exercicios/ex_01_dashboard_signals.md) + [Ex 02](fase-02-monitoring-alerting/exercicios/ex_02_debug_alertas_broken.md) |
| 5 | — | [Projeto de Fase](fase-02-monitoring-alerting/exercicios/ex_03_projeto_fase.md) |

**Checkpoint de validação (Feynman test — sem consulta):**
> "Por que alertar em `node_cpu_usage > 0.8` viola os princípios do SRE Book Ch.6? Mostre o alerta correto equivalente em YAML."

**Critério de aprovação:** Resposta menciona sintoma vs. causa, cita Four Golden Signals, e o YAML usa latency ou error rate — não CPU.

---

## Semana 3 — Incident Management & Postmortem

**Objetivo:** Ao final da semana, você será capaz de conduzir uma resposta estruturada a incidentes e escrever postmortems que geram aprendizado sistêmico real.

| Dia | Teoria (36 min) | Prática (84 min) |
|-----|----------------|-----------------|
| 1 | SRE Book Ch.14 — Managing Incidents | [Lab 01](fase-03-incident-postmortem/labs/lab_01_incident_simulation.md): Simular incidente com toxiproxy |
| 2 | SRE Book Ch.15 — Postmortem Culture | Completar resposta ao incidente + timeline |
| 3 | Google postmortem example: https://sre.google/sre-book/example-postmortem/ | [Lab 02](fase-03-incident-postmortem/labs/lab_02_postmortem_template.md): Escrever postmortem completo |
| 4 | SRE Workbook Ch.8 — On-Call | [Ex 01](fase-03-incident-postmortem/exercicios/ex_01_runbook.md) + [Ex 02](fase-03-incident-postmortem/exercicios/ex_02_postmortem_review.md) |
| 5 | — | [Projeto de Fase](fase-03-incident-postmortem/exercicios/ex_03_projeto_fase.md) |

**Checkpoint de validação (Feynman test — sem consulta):**
> "Você recebe um postmortem com o action item: 'Ana precisa verificar os alertas antes de fazer deploy.' Reescreva como 2 action items sistêmicos e blameless."

**Critério de aprovação:** Reescrita remove a pessoa, aponta para processo/sistema, tem owner por role (não nome) e deadline.

---

## Semana 4 — Toil, Automação e Chaos Engineering

**Objetivo:** Ao final da semana, você será capaz de quantificar e automatizar toil operacional e executar experimentos de chaos engineering com hipótese documentada.

| Dia | Teoria (36 min) | Prática (84 min) |
|-----|----------------|-----------------|
| 1 | SRE Book Ch.5 — Eliminating Toil | [Lab 01](fase-04-toil-chaos/labs/lab_01_toil_automation.md): Mapear e automatizar toil |
| 2 | Principles of Chaos: https://principlesofchaos.org/ | [Lab 02](fase-04-toil-chaos/labs/lab_02_chaos_engineering.md): Primeiro experimento com toxiproxy |
| 3 | k6 Docs — https://grafana.com/docs/k6/latest/get-started/ | Lab 02 continuação: Load test com k6 |
| 4 | SRE Book Ch.17 — Testing for Reliability | [Ex 01](fase-04-toil-chaos/exercicios/ex_01_automacao_toil.md) + [Ex 02](fase-04-toil-chaos/exercicios/ex_02_load_test.md) |
| 5 | — | [Projeto Final](fase-04-toil-chaos/exercicios/ex_03_projeto_final.md) |

**Checkpoint de validação (Feynman test — sem consulta):**
> "Calcule o ROI de automatizar um processo de on-call que leva 45 minutos por ocorrência, acontece 3x por semana, e a automação leva 8 horas para construir. Quando você atinge break-even?"

**Critério de aprovação:** Resposta inclui cálculo correto (45min × 3 × 52 semanas = 117h/ano vs 8h de dev) e menciona que o ROI ignora o custo cognitivo do on-call.

---

## Métricas de Conclusão do Treinamento

| Critério | Como medir | Meta |
|----------|-----------|------|
| SLO funcional | PromQL retorna valor entre 0 e 1; alert dispara durante injeção de falha | 100% |
| Dashboard de produção | 4 Golden Signals visíveis com thresholds corretos | 100% |
| Alert acionável | 0 alertas em causa (CPU/memória pura); todos em sintoma | 100% |
| Postmortem blameless | 0 action items individuais; ≥ 3 sistêmicos com owner e deadline | 100% |
| Automação de toil | Script executa sem intervenção + gera log estruturado | 100% |
| Chaos experiment | Hipótese documentada + resultado observado + action item | 1 experimento completo |
