# Fase 02 — Monitoring e Alerting

> **Pergunta Gatilho:** "Quando você deve acordar alguém às 3h da manhã?"

## Analogia Feynman

Alertar em CPU alta é como acordar o bombeiro porque o termômetro da sala subiu 2 graus. O termômetro pode subir por mil razões — sol na janela, forno ligado, pessoas reunidas. O que importa é: tem fumaça na cozinha?

Em sistemas: CPU alta pode não estar afetando nenhum usuário. O que importa é se as requisições estão falhando ou lentas. Acorde alguém quando o usuário estiver sofrendo — não quando um servidor está trabalhando.

## Conceitos Fundamentais

### Os Four Golden Signals (Google SRE Book, Ch.6)

Os quatro sinais que, juntos, descrevem completamente a saúde de qualquer serviço:

| Sinal | O que mede | Pergunta que responde |
|-------|-----------|----------------------|
| **Latency** | Tempo para completar uma requisição | As respostas estão rápidas o suficiente? |
| **Traffic** | Volume de requisições por segundo | Qual a carga atual no sistema? |
| **Errors** | Taxa de requisições com falha | As respostas estão corretas? |
| **Saturation** | Quão cheio está o sistema | Quanto headroom ainda existe? |

**Por que esses quatro?**
- Juntos cobrem todos os sintomas que um usuário pode perceber
- São independentes o suficiente para diagnosticar causas diferentes
- Latência + Errors medem qualidade; Traffic + Saturation medem capacidade

### Latência

```promql
# p50, p95, p99 — use p99 para alertar
histogram_quantile(0.99,
  sum by(le) (
    rate(http_request_duration_seconds_bucket{job="sample-app"}[5m])
  )
)
```

**Atenção crítica:** meça latência de **sucesso** separado de **erro**. Erros são normalmente rápidos (fail fast), o que puxa a latência média para baixo — criando falsa sensação de saúde.

```promql
# Latência apenas de requests bem-sucedidas
histogram_quantile(0.99,
  sum by(le) (
    rate(http_request_duration_seconds_bucket{job="sample-app",status=~"2.."}[5m])
  )
)
```

### Traffic

```promql
# Requisições por segundo
sum(rate(http_requests_total{job="sample-app"}[5m]))

# Breakdown por endpoint
sum by(path) (rate(http_requests_total{job="sample-app"}[5m]))
```

Traffic não é um sinal de falha por si só — mas é essencial para contextualizar os outros sinais (um error rate de 5% com 10 req/s é diferente de 5% com 10.000 req/s).

### Errors

```promql
# Taxa de erro (proporção)
sum(rate(http_requests_total{job="sample-app",status=~"5.."}[5m]))
/
sum(rate(http_requests_total{job="sample-app"}[5m]))

# Erros absolutos por segundo
sum(rate(http_requests_total{job="sample-app",status=~"5.."}[5m]))
```

**Incluir 4xx ou não?** Depende. 404 provavelmente não é falha do serviço. 422 pode ser. 429 (rate limit) é uma falha do usuário, mas pode indicar problema de capacidade. Analise o contexto.

### Saturation

```promql
# CPU saturation
1 - avg(rate(node_cpu_seconds_total{mode="idle"}[5m]))

# Memory saturation
1 - (node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes)

# Para serviços com pool de conexões (ex: banco de dados):
# pool_connections_in_use / pool_connections_max
```

**Regra:** saturation de CPU/memória **não** deve gerar alertas de page diretamente. Alertar quando saturation + latência alta OU saturation + error rate alto. Saturation sozinha é contexto, não urgência.

### Sintomas vs. Causas

| Sintoma (acorda alguém) | Causa possível (diagnostique depois) |
|------------------------|--------------------------------------|
| Error rate > X% | Deploy quebrado, bug, dependência falha |
| Latência p99 > Yms | Banco lento, N+1 query, GC pause |
| SLO burn rate > 14.4x | Qualquer um acima |
| Saturation + latência alta | Necessidade de escalar |

**Nunca alerte diretamente em:** CPU %, uso de memória %, espaço em disco (exceto quando < 4h até esgotar). Esses são causas — alertar em causas gera ruído sem contexto.

## Labs

| # | Lab | Arquivo | Conceito |
|---|-----|---------|----------|
| 01 | Four Golden Signals | [lab_01_four_signals.md](labs/lab_01_four_signals.md) | Dashboard completo + injeção de anomalias |
| 02 | Alertas Acionáveis | [lab_02_alertas_acionaveis.md](labs/lab_02_alertas_acionaveis.md) | Sintomas vs causas, YAML de alertas corretos |

## Exercícios

| # | Exercício | Arquivo | Dificuldade |
|---|-----------|---------|-------------|
| 01 | Dashboard de Produção | [ex_01_dashboard_signals.md](exercicios/ex_01_dashboard_signals.md) | Médio |
| 02 | Debug: Alertas com Anti-padrões | [ex_02_debug_alertas_broken.md](exercicios/ex_02_debug_alertas_broken.md) | Médio |
| 03 | **Projeto: Alerting Strategy** | [ex_03_projeto_fase.md](exercicios/ex_03_projeto_fase.md) | Desafio |

## Critérios de Conclusão

- [ ] Dashboard com os 4 Golden Signals funcionando com dados reais
- [ ] Dashboard detecta anomalia em < 30s após injeção com toxiproxy
- [ ] 3 alertas configurados: HighLatency, HighErrorRate, Saturation
- [ ] Zero alertas apontando para causas (CPU, memória pura)
- [ ] Consegue explicar por que alertar em CPU é um anti-padrão sem consultar notas

## Próximo Passo

Quando completar todos os exercícios, avance para a [Fase 03 — Incident Management](../fase-03-incident-postmortem/).

---

*Referência oficial: https://sre.google/sre-book/monitoring-distributed-systems/*
