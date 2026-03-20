// Exercicio 12 — Alerting Engine
// Dificuldade: Dificil
//
// OBJETIVO:
// Criar um motor de alertas simples que avalia regras sobre metricas Prometheus
// e dispara notificacoes (Slack, log) quando os thresholds sao violados.
//
// REQUISITOS:
// 1. Definir struct AlertRule com:
//    - Name string
//    - MetricName string
//    - Condition string ("gt", "lt", "eq" — greater than, less than, equal)
//    - Threshold float64
//    - Duration time.Duration (quanto tempo a condicao deve persistir)
//    - Severity string (critical, warning, info)
//    - Labels map[string]string
//    - Annotations map[string]string (summary, description)
//
// 2. Implementar um AlertEvaluator que:
//    - Recebe uma lista de AlertRules
//    - A cada ciclo (10s), avalia cada regra contra o valor atual
//    - Se a condicao for verdadeira por mais de Duration, dispara o alerta
//    - Se a condicao voltar a ser falsa, resolve o alerta
//
// 3. Implementar estados de alerta:
//    - Inactive → Pending → Firing → Resolved
//    - Pending: condicao verdadeira, mas Duration nao atingido
//    - Firing: condicao verdadeira por mais de Duration
//    - Resolved: condicao voltou a ser falsa apos Firing
//
// 4. Implementar notificadores:
//    - LogNotifier — imprime no log
//    - WebhookNotifier — envia POST para uma URL (formato Alertmanager)
//
// 5. Expor metricas sobre o proprio alerting:
//    - alerts_total (Counter) — total de alertas disparados
//    - alerts_active (Gauge) — alertas ativos agora
//    - alert_evaluation_duration_seconds (Histogram) — tempo de avaliacao
//
// 6. Simular metricas que variam ao longo do tempo para testar as regras
//
// DICA:
// - Use um map[string]time.Time para rastrear quando cada regra entrou em Pending
// - O formato do webhook pode seguir o padrao do Alertmanager
// - Separe a interface Notifier para facilitar testes e extensibilidade
// - Use select com time.Ticker para o loop de avaliacao
//
// REFERENCIA:
// Veja lab_03_prometheus.go e lab_06_chatops.go (Alertmanager webhook).

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 12 — Implemente o Alerting Engine!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")

	// TODO: Definir AlertRule, AlertState, AlertEvaluator
	// TODO: Definir interface Notifier com metodo Notify(alert Alert)
	// TODO: Implementar LogNotifier e WebhookNotifier
	// TODO: Implementar logica de avaliacao com estados
	// TODO: Implementar metricas do proprio alerting
	// TODO: Simular metricas e demonstrar alertas disparando
}
