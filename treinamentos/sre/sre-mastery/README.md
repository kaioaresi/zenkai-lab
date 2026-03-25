# SRE Mastery - Engenharia de Confiabilidade em Produção

```
  ____  ____  _____   __  __           _
 / ___||  _ \| ____| |  \/  | __ _ ___| |_ ___ _ __ _   _
 \___ \| |_) |  _|   | |\/| |/ _` / __| __/ _ \ '__| | | |
  ___) |  _ <| |___  | |  | | (_| \__ \ ||  __/ |  | |_| |
 |____/|_| \_\_____| |_|  |_|\__,_|___/\__\___|_|   \__, |
                                                      |___/
```

> "Hope is not a strategy." — Google SRE Book, Capítulo 1

## Perfil Alvo

Otimizado para **Engenheiros que querem dominar SRE** para operar sistemas de alta confiabilidade em produção — reduzindo downtime, melhorando observabilidade e respondendo a incidentes com eficácia e dados.

## Filosofia

Este treinamento foi construído com uma premissa: **você não aprende SRE lendo sobre SRE, você aprende SRE operando sistemas reais.** Cada fase tem labs guiados com stacks reais, exercícios progressivos e projetos que seriam aprovados em code review de qualquer equipe SRE de nível Google, Stripe ou Netflix.

A teoria do Google SRE Book é poderosa. Mas teoria sem prática vira dogma. Aqui, você escreve PromQL real, configura alertas que acordam pessoas (ou deveriam acordar), e aprende a definir SLOs que realmente representam a experiência do usuário.

## Metodologia

| Componente | Proporção | Descrição |
|-----------|-----------|-----------|
| Teoria | 20% | Conceitos explicados com analogias + referências diretas ao SRE Book |
| Labs Guiados | 30% | Configurações completas passo a passo para executar localmente |
| Exercícios | 30% | Desafios práticos com requisitos claros e critérios de avaliação |
| Projeto de Fase | 20% | Mini-projeto que integra tudo da fase em um entregável real |

## Pré-requisitos

- Linux básico (navegar sistema de arquivos, ler logs, usar curl)
- Scripting básico em Python ou Go (loops, funções, chamadas HTTP)
- Sistemas distribuídos básicos (o que são serviços, APIs, dependências)
- Redes básicas (TCP, HTTP request/response, DNS lookup)
- Docker básico (subir e parar containers)

## Stack Tecnológica

| Ferramenta | Versão | Propósito |
|-----------|--------|-----------|
| Prometheus | 2.x | Coleta e armazenamento de métricas (TSDB) |
| Grafana | 10+ | Dashboards e visualização de métricas |
| Alertmanager | 0.26+ | Roteamento e deduplicação de alertas |
| Docker + Compose | 24+ | Ambiente isolado e reproduzível |
| k6 | 0.50+ | Load testing e geração de tráfego realista |
| Toxiproxy | 2.x | Fault injection (latência, erros, timeout) |

## Jornada de Aprendizado

| Faixa | Fases | Foco |
|-------|-------|------|
| Fundação | 01 | SLI, SLO, Error Budget, PromQL |
| Operações | 02 | Four Golden Signals, alertas acionáveis |
| Resposta | 03 | Incident management, postmortem blameless |
| Engenharia | 04 | Toil reduction, automação, chaos engineering |

## Fases do Treinamento

| # | Fase | Foco Principal | Labs | Exercícios | Projeto |
|---|------|---------------|------|-----------|---------|
| 01 | [Fundação SLI/SLO](fase-01-fundacao-sli-slo/) | SLI, SLO, Error Budget, PromQL | 3 | 3 | SLO completo para API REST |
| 02 | [Monitoring e Alerting](fase-02-monitoring-alerting/) | Four Golden Signals, alertas, dashboards | 2 | 3 | Alerting strategy para microserviço |
| 03 | [Incident Management](fase-03-incident-postmortem/) | On-call, runbooks, postmortem blameless | 2 | 3 | Runbook + Postmortem completo |
| 04 | [Toil e Chaos Engineering](fase-04-toil-chaos/) | Automação, Toxiproxy, GameDays, k6 | 2 | 3 | Chaos experiment + automação |

**Total: 27+ exercícios práticos**

## Referências Oficiais

- [Google SRE Book](https://sre.google/sre-book/table-of-contents/) — A bíblia. Leia em paralelo com os labs.
- [Google SRE Workbook](https://sre.google/workbook/table-of-contents/) — Implementações práticas (mais útil que o Book para execução).
- [Prometheus Docs](https://prometheus.io/docs/) — PromQL, configuração, alerting rules.
- [Alertmanager Docs](https://prometheus.io/docs/alerting/latest/alertmanager/) — Routing, inhibition, silences.
- [k6 Docs](https://grafana.com/docs/k6/latest/) — Load testing scripts e métricas.
- [Toxiproxy](https://github.com/Shopify/toxiproxy) — Fault injection via API.

## Como Usar Este Treinamento

1. Siga a ordem das fases — cada fase depende de conceitos da anterior.
2. **Execute todos os labs localmente.** Não pule. Você precisa ver as queries rodando.
3. Faça todos os exercícios antes de avançar para a próxima fase.
4. Consulte as referências oficiais quando travar — o SRE Workbook responde 90% das dúvidas de implementação.
5. Complete o projeto de cada fase — é o critério real de conclusão.
6. Ao depurar: primeiro entenda o sintoma, depois a causa. Isso não é só debugging — é o modo mental SRE.

---

*"Se você não consegue explicar a confiabilidade do seu sistema com um número, você não a está medindo."*
