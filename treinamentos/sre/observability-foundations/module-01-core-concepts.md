# Módulo 1 — Core concepts (20 min)

[Theoretical Rigor]: observabilidade é a capacidade de inferir o estado interno de um sistema pelos seus outputs e responder perguntas novas. Não é sinônimo de dashboard.

| Conceito | Definição / por que existe | Exemplo e quando usar | Trade-off, erros e entrevista |
|---|---|---|---|
| Monitoring | Mede condição conhecida contra expectativa; detecta e alerta. | 5xx > 2% por 10 min; use para sintomas acionáveis. | Não confunda com investigação. “Monitoring detects known failure; observability explains unknown failure.” |
| Observabilidade | Inferência sobre estado interno por telemetria correlacionada. | Checkout só lento para um método; comece por trace. | Grafana sozinho não cria observabilidade; atributos/contexto são necessários. |
| Telemetria | Dados emitidos por software; matéria-prima dos sinais. | duração HTTP, log JSON, span SQL. | Emitir tudo gera custo e ruído. Telemetry é evidência, observability é raciocínio. |
| Métrica | Número agregável no tempo: counter, gauge, histogram. | p95 HTTP e SLO; use para tendência e alerta. | Nunca use UUID, URL crua, `user_id` ou trace ID como label. |
| Log | Fato discreto, idealmente JSON estruturado. | Erro de pagamento com IDs; use para evidência detalhada. | Sem estrutura/IDs não correlaciona; segredos e PII em log são incidentes. |
| Trace | Árvore de spans de uma operação entre serviços. | API → cache → DB, com SQL em 920 ms. | Sampling custa cobertura; sem propagação de contexto a árvore quebra. |
| Evento | Fato pontual com timestamp: deploy, flag, pedido. | Deploy 14:03 antes de erros 14:05. | Inclua ator/versão; evento sem contexto não explica mudança. |

| Sinal | Pergunta excelente | Forma |
|---|---|---|
| Métrica | “O p95 subiu?” | Série temporal por labels |
| Log | “Qual erro este request recebeu?” | Eventos/chunks pesquisáveis |
| Trace | “Onde foram gastos 1,2 s?” | Spans por trace ID |

**Por que tracing distribuído existe:** relógios e logs de processos separados não demonstram causalidade. O contexto W3C `traceparent` leva `trace_id`, `span_id` e flags para cada chamada, preservando a relação pai-filho.

> **Para agora:** retenha “métrica = tendência”, “log = detalhe” e “trace = jornada”. Counter, histogram, cardinalidade, W3C e labels aparecerão no lab; não é necessário memorizá-los nesta etapa.
