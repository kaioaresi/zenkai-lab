package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
)

type logEvent struct {
	Timestamp     string `json:"ts"`
	Level         string `json:"level"`
	Service       string `json:"service"`
	CorrelationID string `json:"correlation_id"`
	TenantID      string `json:"tenant_id,omitempty"`
	Operation     string `json:"operation"`
	Message       string `json:"message"`
	DurationMS    int64  `json:"duration_ms,omitempty"`
	Retryable     bool   `json:"retryable,omitempty"`
	Error         string `json:"error,omitempty"`
}

func main() {
	rand.Seed(time.Now().UnixNano())
	fmt.Println("=== Lab 09: Structured Logging ===")
	fmt.Println("Compare como correlation_id e campos fixos deixam a investigacao objetiva.")
	fmt.Println()

	correlationID := "req-7f3a"
	logJSON(logEvent{Level: "info", Service: "checkout", CorrelationID: correlationID, TenantID: "tenant-a", Operation: "checkout.start", Message: "checkout iniciado"})

	start := time.Now()
	time.Sleep(time.Duration(40+rand.Intn(80)) * time.Millisecond)
	logJSON(logEvent{Level: "info", Service: "checkout", CorrelationID: correlationID, TenantID: "tenant-a", Operation: "stock.reserve", Message: "estoque reservado", DurationMS: time.Since(start).Milliseconds()})

	start = time.Now()
	time.Sleep(120 * time.Millisecond)
	logJSON(logEvent{Level: "warn", Service: "checkout", CorrelationID: correlationID, TenantID: "tenant-a", Operation: "payment.capture", Message: "timeout no gateway de pagamento", DurationMS: time.Since(start).Milliseconds(), Retryable: true, Error: "gateway timeout"})

	logJSON(logEvent{Level: "error", Service: "checkout", CorrelationID: correlationID, TenantID: "tenant-a", Operation: "checkout.finish", Message: "checkout marcado para retry async", Retryable: true, Error: "payment capture pending"})

	fmt.Println("\nQuery mental: correlation_id=req-7f3a mostra a requisicao inteira sem comparar timestamps manualmente.")
}

func logJSON(event logEvent) {
	event.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	payload, _ := json.Marshal(event)
	fmt.Println(string(payload))
}
