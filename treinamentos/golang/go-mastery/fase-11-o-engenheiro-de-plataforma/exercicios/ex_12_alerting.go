// Exercício 12 — Alerting Engine
// Dificuldade: Difícil
//
// OBJETIVO:
// Criar um motor de alertas simples que avalia regras sobre métricas Prometheus
// e dispara notificações (Slack, log) quando os thresholds sao violados.
//
// REQUISITOS:
// 1. Definir struct AlertRule com:
//    - Name string
//    - MetricName string
//    - Condition string ("gt", "lt", "eq" — greater than, less than, equal)
//    - Threshold float64
//    - Duration time.Duration (quanto tempo a condição deve persistir)
//    - Severity string (critical, warning, info)
//    - Labels map[string]string
//    - Annotations map[string]string (summary, description)
//
// 2. Implementar um AlertEvaluator que:
//    - Recebe uma lista de AlertRules
//    - A cada ciclo (10s), avalia cada regra contra o valor atual
//    - Se a condição for verdadeira por mais de Duration, dispara o alerta
//    - Se a condição voltar a ser falsa, resolve o alerta
//
// 3. Implementar estados de alerta:
//    - Inactive → Pending → Firing → Resolved
//    - Pending: condição verdadeira, mas Duration não atingido
//    - Firing: condição verdadeira por mais de Duration
//    - Resolved: condição voltou a ser falsa após Firing
//
// 4. Implementar notificadores:
//    - LogNotifier — imprime no log
//    - WebhookNotifier — envia POST para uma URL (formato Alertmanager)
//
// 5. Expor métricas sobre o próprio alerting:
//    - alerts_total (Counter) — total de alertas disparados
//    - alerts_active (Gauge) — alertas ativos agora
//    - alert_evaluation_duration_seconds (Histogram) — tempo de avaliação
//
// 6. Simular métricas que variam ao longo do tempo para testar as regras
//
// DICA:
// - Use um map[string]time.Time para rastrear quando cada regra entrou em Pending
// - O formato do webhook pode seguir o padrão do Alertmanager
// - Separe a interface Notifier para fácilitar testes e extensibilidade
// - Use select com time.Ticker para o loop de avaliação
//
// REFERENCIA:
// Veja lab_03_prometheus.go e lab_06_chatops.go (Alertmanager webhook).

package main

import "fmt"

func main() {
	fmt.Println("Exercício 12 — Implemente o Alerting Engine!")
	fmt.Println("Veja os comentarios no código para instruções.")

	// TODO: Definir AlertRule, AlertState, AlertEvaluator
	// TODO: Definir interface Notifier com método Notify(alert Alert)
	// TODO: Implementar LogNotifier e WebhookNotifier
	// TODO: Implementar lógica de avaliação com estados
	// TODO: Implementar métricas do próprio alerting
	// TODO: Simular métricas e demonstrar alertas disparando
}
