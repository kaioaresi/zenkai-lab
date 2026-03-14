// Lab 02 — Tratamento de Erros em Go
// Objetivo: Dominar o sistema de erros de Go — errors.New, fmt.Errorf %w,
// erros sentinela, erros customizados, errors.Is, errors.As, cadeia de wrapping
// Inspirado no pattern AppError do infra-vision-analyzer
//
// Execute: go run lab_02_errors.go

package main

import (
	"errors"
	"fmt"
	"strings"
)

// ============================================================
// 1. ERROS SENTINELA — Variáveis de erro reutilizáveis
// ============================================================

var (
	ErrNotFound     = errors.New("recurso não encontrado")
	ErrUnauthorized = errors.New("não autorizado")
	ErrValidation   = errors.New("erro de validação")
)

// ============================================================
// 2. ERRO CUSTOMIZADO — Implementa error interface
// ============================================================

// ValidationError é um erro com detalhes estruturados
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validação falhou: campo '%s' — %s", e.Field, e.Message)
}

// ============================================================
// 3. AppError — Pattern inspirado no infra-vision-analyzer
// ============================================================

// AppError é um erro de aplicação com código, mensagem e status HTTP
type AppError struct {
	Code       string
	Message    string
	HTTPStatus int
	Err        error // erro original (para wrapping)
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap permite que errors.Is e errors.As atravessem a cadeia
func (e *AppError) Unwrap() error {
	return e.Err
}

// Construtores de AppError
func NewAppError(code, message string, status int, err error) *AppError {
	return &AppError{Code: code, Message: message, HTTPStatus: status, Err: err}
}

func NewNotFoundError(resource string, err error) *AppError {
	return NewAppError("NOT_FOUND", resource+" não encontrado", 404, err)
}

func NewInternalError(message string, err error) *AppError {
	return NewAppError("INTERNAL", message, 500, err)
}

// ============================================================
// FUNÇÕES QUE SIMULAM CAMADAS (Repository → Service → Handler)
// ============================================================

func findUserInDB(id int) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("id inválido: %d", id)
	}
	if id == 42 {
		return "Gopher", nil
	}
	return "", ErrNotFound // erro sentinela
}

func getUserService(id int) (string, error) {
	user, err := findUserInDB(id)
	if err != nil {
		// Wrapping com contexto usando %w
		if errors.Is(err, ErrNotFound) {
			return "", NewNotFoundError(fmt.Sprintf("user(id=%d)", id), err)
		}
		return "", fmt.Errorf("serviço de usuário: %w", err)
	}
	return user, nil
}

func handleGetUser(id int) {
	user, err := getUserService(id)
	if err != nil {
		// errors.As — extrair tipo específico
		var appErr *AppError
		if errors.As(err, &appErr) {
			fmt.Printf("  HTTP %d — %s\n", appErr.HTTPStatus, appErr.Error())
			return
		}
		fmt.Printf("  Erro genérico: %v\n", err)
		return
	}
	fmt.Printf("  Usuário encontrado: %s\n", user)
}

func validateEmail(email string) error {
	if email == "" {
		return &ValidationError{Field: "email", Message: "não pode ser vazio"}
	}
	if !strings.Contains(email, "@") {
		return &ValidationError{Field: "email", Message: "formato inválido"}
	}
	return nil
}

func main() {
	fmt.Println("=== Tratamento de Erros em Go ===\n")

	// ============================================================
	// 1. errors.New e fmt.Errorf
	// ============================================================

	fmt.Println("--- 1. Criando Erros ---")

	err1 := errors.New("algo deu errado")
	fmt.Printf("  errors.New:  %v (tipo: %T)\n", err1, err1)

	err2 := fmt.Errorf("falha ao processar item %d: %w", 5, err1)
	fmt.Printf("  fmt.Errorf:  %v\n", err2)

	// %w faz wrapping — %v não!
	err3 := fmt.Errorf("contexto: %v", err1) // SEM wrapping
	fmt.Printf("  sem wrap:    errors.Is? %t\n", errors.Is(err3, err1))
	fmt.Printf("  com wrap:    errors.Is? %t\n", errors.Is(err2, err1))

	// ============================================================
	// 2. ERROS SENTINELA com errors.Is
	// ============================================================

	fmt.Println("\n--- 2. Erros Sentinela ---")

	_, err := findUserInDB(99)
	fmt.Printf("  findUserInDB(99): %v\n", err)
	fmt.Printf("  É ErrNotFound?     %t\n", errors.Is(err, ErrNotFound))
	fmt.Printf("  É ErrUnauthorized? %t\n", errors.Is(err, ErrUnauthorized))

	// Funciona mesmo com wrapping
	wrapped := fmt.Errorf("camada service: %w", err)
	wrapped = fmt.Errorf("camada handler: %w", wrapped)
	fmt.Printf("  Wrapped 2x:        %v\n", wrapped)
	fmt.Printf("  Ainda é NotFound?  %t (errors.Is percorre a cadeia!)\n",
		errors.Is(wrapped, ErrNotFound))

	// ============================================================
	// 3. ERROS CUSTOMIZADOS com errors.As
	// ============================================================

	fmt.Println("\n--- 3. Erros Customizados (errors.As) ---")

	err = validateEmail("")
	fmt.Printf("  validateEmail(\"\"): %v\n", err)

	// errors.As extrai o tipo específico
	var valErr *ValidationError
	if errors.As(err, &valErr) {
		fmt.Printf("  Campo:    %s\n", valErr.Field)
		fmt.Printf("  Mensagem: %s\n", valErr.Message)
	}

	err = validateEmail("invalido")
	if errors.As(err, &valErr) {
		fmt.Printf("  validateEmail(\"invalido\"): campo=%s, msg=%s\n",
			valErr.Field, valErr.Message)
	}

	// ============================================================
	// 4. CADEIA DE ERROS — Unwrap completo
	// ============================================================

	fmt.Println("\n--- 4. Cadeia de Erros (Unwrap) ---")

	base := errors.New("conexão recusada")
	layer1 := fmt.Errorf("repository: falha ao consultar DB: %w", base)
	layer2 := fmt.Errorf("service: erro ao buscar dados: %w", layer1)
	layer3 := fmt.Errorf("handler: requisição falhou: %w", layer2)

	fmt.Printf("  Erro completo: %v\n", layer3)

	// Percorrer a cadeia manualmente
	fmt.Println("  Cadeia de Unwrap:")
	current := layer3
	for current != nil {
		fmt.Printf("    → %v\n", current)
		current = errors.Unwrap(current)
	}

	// errors.Is percorre toda a cadeia automaticamente
	fmt.Printf("  É 'conexão recusada'? %t\n", errors.Is(layer3, base))

	// ============================================================
	// 5. AppError — Pattern de aplicação real
	// ============================================================

	fmt.Println("\n--- 5. AppError Pattern ---")

	// Caso 1: usuário encontrado
	fmt.Print("  GET user/42: ")
	handleGetUser(42)

	// Caso 2: usuário não encontrado
	fmt.Print("  GET user/99: ")
	handleGetUser(99)

	// Caso 3: id inválido (erro genérico, não AppError)
	fmt.Print("  GET user/-1: ")
	handleGetUser(-1)

	// errors.As com AppError wrapping ErrNotFound
	_, err = getUserService(99)
	var appErr *AppError
	if errors.As(err, &appErr) {
		fmt.Printf("\n  AppError extraído:\n")
		fmt.Printf("    Code:       %s\n", appErr.Code)
		fmt.Printf("    Message:    %s\n", appErr.Message)
		fmt.Printf("    HTTPStatus: %d\n", appErr.HTTPStatus)
		fmt.Printf("    Unwrap:     %v\n", appErr.Unwrap())
		fmt.Printf("    É ErrNotFound? %t\n", errors.Is(err, ErrNotFound))
	}

	// ============================================================
	// 6. BOAS PRÁTICAS
	// ============================================================

	fmt.Println("\n--- 6. Boas Práticas ---")
	fmt.Println("  1. Sempre verifique erros (if err != nil)")
	fmt.Println("  2. Adicione contexto ao fazer wrap: fmt.Errorf(\"contexto: %w\", err)")
	fmt.Println("  3. Use erros sentinela para erros esperados (ErrNotFound)")
	fmt.Println("  4. Use erros customizados para dados estruturados")
	fmt.Println("  5. Use errors.Is para comparar, errors.As para extrair tipo")
	fmt.Println("  6. NÃO use panic para erros de lógica — apenas para bugs irreversíveis")

	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("Lição: Erros em Go são valores. Trate-os como dados, não exceções.")
	fmt.Println("Wrapping com %w cria cadeias rastreáveis. errors.Is/As percorrem tudo.")
}
