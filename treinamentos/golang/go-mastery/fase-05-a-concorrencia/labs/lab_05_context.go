// Lab 05 — Context Package
// Objetivo: Entender context para cancelamento, timeout, deadline e valores
// Context é essencial em Go — todo request HTTP, query de banco, e chamada
// de API devem propagar context para permitir cancelamento graceful.
//
// Execute: go run lab_05_context.go

package main

import (
	"context"
	"fmt"
	"time"
)

// ============================================================
// Custom key type para context.WithValue
// ============================================================
// IMPORTANTE: usar tipo próprio evita colisão de chaves entre pacotes.
// Mesmo padrão usado no infra-vision-analyzer (loggerKey, etc.)
type contextKey string

const (
	requestIDKey contextKey = "request_id"
	userKey      contextKey = "user"
)

// ============================================================
// Função que respeita cancelamento do context
// ============================================================
func operacaoLonga(ctx context.Context, nome string) error {
	for i := 1; i <= 10; i++ {
		// Verifica se o context foi cancelado ANTES de cada iteração
		select {
		case <-ctx.Done():
			fmt.Printf("  [%s] Cancelado na iteração %d: %v\n", nome, i, ctx.Err())
			return ctx.Err()
		default:
			// Continua processando
		}

		fmt.Printf("  [%s] Iteração %d/10...\n", nome, i)
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Printf("  [%s] Concluído com sucesso!\n", nome)
	return nil
}

// ============================================================
// Função que propaga context para sub-chamadas
// ============================================================
func processarRequest(ctx context.Context) {
	// Extrair valores do context
	reqID := ctx.Value(requestIDKey)
	user := ctx.Value(userKey)
	fmt.Printf("  Request ID: %v, User: %v\n", reqID, user)

	// Propagar context para sub-operações
	buscarDoBanco(ctx)
}

func buscarDoBanco(ctx context.Context) {
	reqID := ctx.Value(requestIDKey)
	fmt.Printf("  [DB] Buscando dados (request: %v)...\n", reqID)

	select {
	case <-ctx.Done():
		fmt.Printf("  [DB] Query cancelada: %v\n", ctx.Err())
	case <-time.After(100 * time.Millisecond):
		fmt.Printf("  [DB] Dados retornados com sucesso\n")
	}
}

// ============================================================
// Simula operação que pode demorar
// ============================================================
func operacaoComDuracao(ctx context.Context, duracao time.Duration) string {
	select {
	case <-ctx.Done():
		return fmt.Sprintf("cancelado: %v", ctx.Err())
	case <-time.After(duracao):
		return "sucesso"
	}
}

func main() {
	fmt.Println("=== Context Package ===\n")

	// ============================================================
	// 1. context.Background() e context.TODO()
	// ============================================================
	fmt.Println("--- Background e TODO ---")

	// Background: context "raiz" — usado no main, testes, e inicialização
	bg := context.Background()
	fmt.Printf("  Background: %v (nunca cancela)\n", bg)

	// TODO: placeholder para quando você ainda não sabe qual context usar
	// Ferramentas de lint podem encontrar TODO() no código de produção
	todo := context.TODO()
	fmt.Printf("  TODO: %v (placeholder para refactoring)\n", todo)

	// ============================================================
	// 2. context.WithCancel — cancelamento manual
	// ============================================================
	fmt.Println("\n--- WithCancel ---")

	ctx, cancel := context.WithCancel(context.Background())

	// Goroutine que será cancelada após 500ms
	go func() {
		time.Sleep(500 * time.Millisecond)
		fmt.Println("  Chamando cancel()...")
		cancel() // Cancela o context (e todos os filhos)
	}()

	err := operacaoLonga(ctx, "WithCancel")
	fmt.Printf("  Resultado: %v\n", err)

	// ============================================================
	// 3. context.WithTimeout — cancelamento automático por tempo
	// ============================================================
	fmt.Println("\n--- WithTimeout ---")

	// Context que cancela automaticamente após 600ms
	ctxTimeout, cancelTimeout := context.WithTimeout(context.Background(), 600*time.Millisecond)
	defer cancelTimeout() // SEMPRE chame defer cancel() para liberar recursos!

	err = operacaoLonga(ctxTimeout, "WithTimeout")
	fmt.Printf("  Resultado: %v\n", err)

	// ============================================================
	// 4. context.WithDeadline — cancelamento em horário específico
	// ============================================================
	fmt.Println("\n--- WithDeadline ---")

	// Deadline: momento exato no tempo (vs Timeout: duração relativa)
	deadline := time.Now().Add(400 * time.Millisecond)
	ctxDeadline, cancelDeadline := context.WithDeadline(context.Background(), deadline)
	defer cancelDeadline()

	fmt.Printf("  Deadline definido para: %v\n", deadline.Format("15:04:05.000"))

	// Verificar deadline programaticamente
	if dl, ok := ctxDeadline.Deadline(); ok {
		fmt.Printf("  Context tem deadline: %v (em %v)\n", dl.Format("15:04:05.000"), time.Until(dl).Round(time.Millisecond))
	}

	resultado := operacaoComDuracao(ctxDeadline, 1*time.Second)
	fmt.Printf("  Resultado: %s\n", resultado)

	// ============================================================
	// 5. context.WithValue — passar valores pelo context
	// ============================================================
	fmt.Println("\n--- WithValue ---")

	// Criar context com valores (imutável — cada With cria um novo)
	// Padrão comum: request ID, user info, logger, etc.
	ctxBase := context.Background()
	ctxComReqID := context.WithValue(ctxBase, requestIDKey, "req-abc-123")
	ctxComUser := context.WithValue(ctxComReqID, userKey, "gopher@go.dev")

	// Os valores propagam para todas as funções que recebem o context
	processarRequest(ctxComUser)

	// AVISO: context.WithValue NÃO é para passar parâmetros de função!
	// Use apenas para dados request-scoped que cruzam limites de API:
	// - Request ID (tracing)
	// - User autenticado
	// - Logger configurado
	// - Deadline/cancelamento (já embutido)
	fmt.Println("\n  AVISO: Use WithValue apenas para dados request-scoped!")
	fmt.Println("  Parâmetros normais devem ser argumentos de função.")

	// ============================================================
	// 6. Propagando context em cadeia de funções
	// ============================================================
	fmt.Println("\n--- Propagação em Cadeia ---")

	ctxPropagado, cancelPropagado := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancelPropagado()

	// Simula cadeia: Handler → Service → Repository
	fmt.Println("  Handler → Service → Repository")
	handler(ctxPropagado)

	// ============================================================
	// 7. Verificando ctx.Done() em loops (padrão produtor)
	// ============================================================
	fmt.Println("\n--- ctx.Done() em Loop ---")

	ctxLoop, cancelLoop := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancelLoop()

	contador := 0
	for {
		select {
		case <-ctxLoop.Done():
			fmt.Printf("  Loop encerrado após %d iterações: %v\n", contador, ctxLoop.Err())
			goto fim
		default:
			contador++
			time.Sleep(50 * time.Millisecond)
		}
	}

fim:
	fmt.Println("\nResumo de boas práticas:")
	fmt.Println("  1. Sempre passe context como primeiro parâmetro: func Foo(ctx context.Context, ...)")
	fmt.Println("  2. Sempre chame defer cancel() após With*")
	fmt.Println("  3. Verifique ctx.Done() em loops e operações longas")
	fmt.Println("  4. Use WithValue com tipos próprios como chave")
	fmt.Println("  5. Nunca armazene context em structs (exceto para Request)")
}

// ============================================================
// Cadeia de funções que propaga context
// ============================================================
func handler(ctx context.Context) {
	fmt.Println("    [Handler] Processando request...")

	// Pode criar sub-context com timeout menor
	ctxService, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
	defer cancel()

	service(ctxService)
}

func service(ctx context.Context) {
	fmt.Println("    [Service] Executando lógica de negócio...")

	// Propaga o MESMO context
	repository(ctx)
}

func repository(ctx context.Context) {
	fmt.Println("    [Repository] Buscando no banco...")

	select {
	case <-ctx.Done():
		fmt.Printf("    [Repository] Cancelado: %v\n", ctx.Err())
	case <-time.After(100 * time.Millisecond):
		fmt.Println("    [Repository] Dados encontrados!")
	}
}
