// Lab 04 — log/slog: Structured Logging na Standard Library (Go 1.21+)
//
// slog é o pacote de structured logging da stdlib do Go.
// Ele oferece uma API limpa para logs estruturados sem dependências externas.
//
// Execute: go run lab_04_slog.go

package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"
)

func main() {
	fmt.Println("=== Lab 04: log/slog — Structured Logging (Go 1.21+) ===")
	fmt.Println()

	// ---------------------------------------------------------------
	// 1. Logger Padrão (default logger)
	// ---------------------------------------------------------------
	fmt.Println("--- 1. Default Logger ---")

	slog.Debug("esta mensagem não aparece por padrão") // nível padrão é Info
	slog.Info("servidor iniciado", "port", 8080)
	slog.Warn("conexão lenta", "latency_ms", 250)
	slog.Error("falha ao conectar", "err", errors.New("connection refused"), "host", "db.local")
	fmt.Println()

	// ---------------------------------------------------------------
	// 2. JSON Handler — output em JSON (ideal para produção)
	// ---------------------------------------------------------------
	fmt.Println("--- 2. JSON Handler ---")

	jsonLogger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug, // mostrar todos os níveis
	}))

	jsonLogger.Debug("debug em JSON", "component", "cache")
	jsonLogger.Info("request recebido", "method", "GET", "path", "/api/v1/items")
	jsonLogger.Error("falha no banco", "err", errors.New("timeout"), "query", "SELECT * FROM items")
	fmt.Println()

	// ---------------------------------------------------------------
	// 3. Text Handler — output em formato text (ideal para dev)
	// ---------------------------------------------------------------
	fmt.Println("--- 3. Text Handler ---")

	textLogger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	textLogger.Info("formato texto", "chave", "valor", "numero", 42)
	textLogger.Warn("atenção", "motivo", "disco quase cheio", "uso_pct", 92)
	fmt.Println()

	// ---------------------------------------------------------------
	// 4. Log Levels
	// ---------------------------------------------------------------
	fmt.Println("--- 4. Log Levels ---")

	// Os 4 níveis padrão: Debug (-4), Info (0), Warn (4), Error (8)
	// Você pode criar níveis customizados com slog.Level(n)
	levelsLogger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	levelsLogger.Debug("debug: informação detalhada para troubleshooting")
	levelsLogger.Info("info: operação normal do sistema")
	levelsLogger.Warn("warn: algo inesperado, mas o sistema continua")
	levelsLogger.Error("error: algo falhou e precisa de atenção")

	// Nível customizado (entre Info e Warn)
	const LevelNotice = slog.Level(2)
	levelsLogger.Log(context.Background(), LevelNotice, "notice: evento importante")
	fmt.Println()

	// ---------------------------------------------------------------
	// 5. With() — Campos Fixos (como Zap's With)
	// ---------------------------------------------------------------
	fmt.Println("--- 5. With() — Campos Fixos ---")

	// Cria um logger filho com campos que aparecem em TODAS as mensagens
	serviceLogger := jsonLogger.With("service", "api", "version", "2.1.0")

	serviceLogger.Info("request processado", "method", "POST", "status", 201)
	serviceLogger.Info("request processado", "method", "GET", "status", 200)
	serviceLogger.Error("request falhou", "method", "DELETE", "status", 500)
	fmt.Println()

	// ---------------------------------------------------------------
	// 6. WithGroup() — Agrupamento de Campos
	// ---------------------------------------------------------------
	fmt.Println("--- 6. WithGroup() — Agrupamento ---")

	groupLogger := jsonLogger.WithGroup("request")
	groupLogger.Info("handled",
		"method", "GET",
		"path", "/api/v1/items",
		"status", 200,
		"duration_ms", 42,
	)
	// No JSON, os campos ficam aninhados dentro de "request": { ... }
	fmt.Println()

	// ---------------------------------------------------------------
	// 7. Context-Aware Logging
	// ---------------------------------------------------------------
	fmt.Println("--- 7. Context-Aware Logging ---")

	// slog.InfoContext permite passar context para o handler
	// Útil para propagar request_id, trace_id, etc.
	ctx := context.Background()

	slog.InfoContext(ctx, "processando com contexto", "request_id", "req-abc-123")

	// Em produção, você usaria um handler customizado que extrai
	// valores do context automaticamente (ex: trace ID do OpenTelemetry)
	fmt.Println()

	// ---------------------------------------------------------------
	// 8. Substituir o Logger Global
	// ---------------------------------------------------------------
	fmt.Println("--- 8. Logger Global ---")

	// Definir o logger padrão para toda a aplicação
	prodLogger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
		// AddSource adiciona arquivo e linha ao log
		AddSource: true,
	}))
	slog.SetDefault(prodLogger)

	// Agora slog.Info() usa o JSON logger com source
	slog.Info("usando logger global customizado", "env", "production")
	fmt.Println()

	// ---------------------------------------------------------------
	// 9. slog.LogValuer — Tipos que Sabem se Logar
	// ---------------------------------------------------------------
	fmt.Println("--- 9. LogValuer Interface ---")

	user := User{ID: "u-42", Name: "Gopher", Email: "gopher@go.dev"}
	slog.Info("usuário autenticado", "user", user)
	fmt.Println()

	// ---------------------------------------------------------------
	// 10. Comparação slog vs Zap
	// ---------------------------------------------------------------
	fmt.Println("--- 10. Quando usar slog vs Zap? ---")
	fmt.Println()
	fmt.Println("  slog (stdlib):")
	fmt.Println("    - Zero dependências externas")
	fmt.Println("    - API simples e idiomática")
	fmt.Println("    - Bom para a maioria dos projetos")
	fmt.Println("    - Projetos novos em Go 1.21+")
	fmt.Println()
	fmt.Println("  Zap (uber-go/zap):")
	fmt.Println("    - Performance superior (zero-allocation)")
	fmt.Println("    - Milhões de logs/segundo")
	fmt.Println("    - Sampling, hooks, sinks customizados")
	fmt.Println("    - Projetos com requisitos extremos de performance")
	fmt.Println()
	fmt.Println("  Dica: slog aceita handlers customizados.")
	fmt.Println("  Existem bridges como slogzap que usam Zap como backend do slog.")
	fmt.Println()

	// ---------------------------------------------------------------
	// Benchmark simulado
	// ---------------------------------------------------------------
	fmt.Println("--- Benchmark Simulado ---")

	// Descartar output para medir só overhead
	discardLogger := slog.New(slog.NewJSONHandler(os.NewFile(0, os.DevNull), &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	start := time.Now()
	for range 100_000 {
		discardLogger.Info("benchmark", "iteration", 1, "value", 42.0)
	}
	elapsed := time.Since(start)
	fmt.Printf("  100k logs com slog/JSON: %v\n", elapsed)
	fmt.Printf("  ~%.0f ns/op\n", float64(elapsed.Nanoseconds())/100_000)
}

// User implementa slog.LogValuer para controlar como aparece nos logs.
// Isso evita logar dados sensíveis (como email) acidentalmente.
type User struct {
	ID    string
	Name  string
	Email string // dado sensível — não deve aparecer em logs!
}

// LogValue implementa slog.LogValuer
func (u User) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", u.ID),
		slog.String("name", u.Name),
		// Email omitido intencionalmente — dado sensível!
	)
}
