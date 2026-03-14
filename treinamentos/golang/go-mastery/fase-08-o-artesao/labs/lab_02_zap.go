// Lab 02 — Zap Structured Logging
// Objetivo: Logging estruturado com zap: níveis, campos, contexto, 3 tiers
//
// Execute: go run lab_02_zap.go
// Execute: go run lab_02_zap.go --level debug
// Execute: go run lab_02_zap.go --level silent
//
// NOTA: Este lab requer o pacote zap:
//   go get go.uber.org/zap

package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ============================================================
// 1. Logger Factory — 3 tiers de verbosidade
// ============================================================

// NewLogger cria um logger baseado no nível de verbosidade
// Inspirado no padrão do infra-vision-analyzer: silent/verbose/debug
func NewLogger(level string) (*zap.Logger, error) {
	switch level {
	case "silent":
		// Tier 1: Silent — sem output (para testes ou produção silenciosa)
		return zap.NewNop(), nil

	case "debug":
		// Tier 3: Debug — máximo detalhe, formato legível para desenvolvimento
		config := zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		config.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("15:04:05.000")
		config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
		return config.Build()

	default:
		// Tier 2: Normal/Verbose — formato JSON para produção
		config := zap.NewProductionConfig()
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

		// Mapear nível
		var zapLevel zapcore.Level
		switch level {
		case "warn":
			zapLevel = zap.WarnLevel
		case "error":
			zapLevel = zap.ErrorLevel
		default: // "info" ou qualquer outro
			zapLevel = zap.InfoLevel
		}
		config.Level = zap.NewAtomicLevelAt(zapLevel)

		return config.Build()
	}
}

// ============================================================
// 2. Logger from Context — pattern para passar logger
// ============================================================

// contextKey tipo privado para chaves de contexto
type contextKey string

const loggerKey contextKey = "logger"

// WithLogger adiciona um logger ao contexto
func WithLogger(ctx context.Context, logger *zap.Logger) context.Context {
	return context.WithValue(ctx, loggerKey, logger)
}

// FromContext extrai o logger do contexto (retorna nop se não existir)
func FromContext(ctx context.Context) *zap.Logger {
	if logger, ok := ctx.Value(loggerKey).(*zap.Logger); ok {
		return logger
	}
	return zap.NewNop()
}

// ============================================================
// 3. Simulação de operações com logging estruturado
// ============================================================

// processOrder simula processamento de um pedido
func processOrder(ctx context.Context, orderID int, customerName string) error {
	logger := FromContext(ctx)

	// Log com campos estruturados
	logger.Info("processando pedido",
		zap.Int("order_id", orderID),
		zap.String("customer", customerName),
	)

	// Simula etapas do processamento
	start := time.Now()

	// Etapa 1: Validação
	logger.Debug("validando pedido",
		zap.Int("order_id", orderID),
		zap.String("step", "validation"),
	)
	time.Sleep(50 * time.Millisecond)

	// Etapa 2: Processamento de pagamento
	logger.Debug("processando pagamento",
		zap.Int("order_id", orderID),
		zap.String("step", "payment"),
		zap.Float64("amount", 149.90),
	)
	time.Sleep(100 * time.Millisecond)

	// Etapa 3: Confirmação
	duration := time.Since(start)
	logger.Info("pedido concluído",
		zap.Int("order_id", orderID),
		zap.Duration("duration", duration),
		zap.String("status", "confirmed"),
	)

	return nil
}

// scanResources simula scan de recursos com warnings
func scanResources(ctx context.Context, region string) {
	logger := FromContext(ctx)

	logger.Info("iniciando scan",
		zap.String("region", region),
	)

	resources := []struct {
		name   string
		status string
		risk   string
	}{
		{"web-server", "running", "low"},
		{"db-server", "running", "medium"},
		{"old-instance", "stopped", "high"},
		{"api-gateway", "running", "low"},
	}

	for _, r := range resources {
		fields := []zap.Field{
			zap.String("resource", r.name),
			zap.String("status", r.status),
			zap.String("risk", r.risk),
		}

		// Nível de log baseado no risco
		switch r.risk {
		case "high":
			logger.Warn("recurso com risco alto", fields...)
		case "medium":
			logger.Warn("recurso com risco médio", fields...)
		default:
			logger.Debug("recurso OK", fields...)
		}
	}

	logger.Info("scan concluído",
		zap.String("region", region),
		zap.Int("total_resources", len(resources)),
	)
}

// demonstrateError mostra logging de erros
func demonstrateError(ctx context.Context) {
	logger := FromContext(ctx)

	// Simulando um erro
	err := fmt.Errorf("conexão recusada: host=db-prod port=5432")

	logger.Error("falha na conexão com banco",
		zap.Error(err), // zap.Error formata o campo como "error":"mensagem"
		zap.String("host", "db-prod"),
		zap.Int("port", 5432),
		zap.Int("retry_count", 3),
		zap.Duration("retry_interval", 5*time.Second),
	)
}

// ============================================================
// 4. Main — demonstra os 3 tiers
// ============================================================

func main() {
	// Ler nível do argumento de linha de comando
	level := "info"
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--level":
			if len(os.Args) > 2 {
				level = os.Args[2]
			}
		case "debug", "info", "warn", "error", "silent":
			level = os.Args[1]
		}
	}

	fmt.Println("=== Zap Structured Logging ===")
	fmt.Printf("Nível: %s\n\n", level)

	// Criar logger no nível escolhido
	logger, err := NewLogger(level)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao criar logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync() // Flush buffers antes de sair

	// Logger com campos fixos (adiciona a todos os logs)
	logger = logger.With(
		zap.String("app", "go-mastery-lab"),
		zap.String("version", "1.0.0"),
	)

	// Criar contexto com o logger
	ctx := WithLogger(context.Background(), logger)

	// ---- Demo 1: Processamento de pedido ----
	fmt.Println("--- Processamento de Pedido ---")
	processOrder(ctx, 1001, "Alice")
	fmt.Println()

	// ---- Demo 2: Scan de recursos ----
	fmt.Println("--- Scan de Recursos ---")
	scanResources(ctx, "us-east-1")
	fmt.Println()

	// ---- Demo 3: Error logging ----
	fmt.Println("--- Error Logging ---")
	demonstrateError(ctx)
	fmt.Println()

	// ---- Sugar Logger (API mais simples, menos performática) ----
	fmt.Println("--- Sugar Logger (API simples) ---")
	sugar := logger.Sugar()
	sugar.Infof("Formato printf: %s processou %d itens", "worker-1", 42)
	sugar.Infow("Formato key-value",
		"worker", "worker-2",
		"items", 37,
		"duration", 1500*time.Millisecond,
	)

	fmt.Println()
	fmt.Println("Tiers de verbosidade:")
	fmt.Println("  go run lab_02_zap.go --level silent  → sem output")
	fmt.Println("  go run lab_02_zap.go --level info    → produção (JSON)")
	fmt.Println("  go run lab_02_zap.go --level debug   → desenvolvimento (colorido)")
}
