// Lab 07 — Debugger com Delve (dlv)
// Objetivo: Demonstrar conceitos e uso do debugger Delve
// para depurar aplicações Go de forma eficiente.
//
// SETUP: go install github.com/go-delve/delve/cmd/dlv@latest
// Execute: go run lab_07_debugger.go

package main

import (
	"errors"
	"fmt"
	"strings"
)

// ============================================================
// 1. INSTALAÇÃO E COMANDOS BÁSICOS DO DELVE
// ============================================================
//
// Instalação:
//   go install github.com/go-delve/delve/cmd/dlv@latest
//
// Formas de iniciar:
//   dlv debug .                    # Compilar e debugar o pacote atual
//   dlv debug ./cmd/server         # Debugar um pacote específico
//   dlv test .                     # Debugar testes
//   dlv attach <pid>               # Attach em processo rodando
//   dlv exec ./binary              # Debugar binário já compilado
//   dlv connect localhost:2345     # Conectar em sessão remota
//
// IMPORTANTE:
//   Compile sem otimizações para melhor debug:
//   go build -gcflags="all=-N -l" -o app .

// ============================================================
// 2. CÓDIGO PARA DEBUGAR
// ============================================================

// User é o modelo para demonstração
type User struct {
	ID    int
	Name  string
	Email string
	Score int
}

// UserStore simula um repositório de usuários
type UserStore struct {
	users map[int]*User
}

func NewUserStore() *UserStore {
	return &UserStore{users: make(map[int]*User)}
}

func (s *UserStore) Add(user *User) {
	s.users[user.ID] = user
}

func (s *UserStore) FindByID(id int) (*User, error) {
	user, ok := s.users[id]
	if !ok {
		return nil, fmt.Errorf("user %d not found", id)
	}
	return user, nil
}

func (s *UserStore) FindByName(name string) []*User {
	var result []*User
	for _, u := range s.users {
		if strings.Contains(strings.ToLower(u.Name), strings.ToLower(name)) {
			result = append(result, u)
		}
	}
	return result
}

// ProcessUsers processa uma lista de usuários — ideal para breakpoints
func ProcessUsers(store *UserStore, ids []int) ([]string, error) {
	var results []string
	var errs []error

	for _, id := range ids {
		user, err := store.FindByID(id)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		// Lógica de negócio — bom lugar para breakpoint
		grade := calculateGrade(user.Score)
		result := fmt.Sprintf("%s: %s (%d pontos)", user.Name, grade, user.Score)
		results = append(results, result)
	}

	if len(errs) > 0 {
		return results, errors.Join(errs...)
	}
	return results, nil
}

func calculateGrade(score int) string {
	// Bug intencional para encontrar com debugger:
	// A lógica deveria ser >= mas está com >
	switch {
	case score > 90:
		return "A"
	case score > 80:
		return "B"
	case score > 70:
		return "C"
	case score > 60:
		return "D"
	default:
		return "F"
	}
}

// ============================================================
// 3. COMANDOS DO DELVE (referência)
// ============================================================

func printDelveCommands() {
	fmt.Println("--- Comandos Essenciais do Delve ---")

	commands := []struct {
		cmd  string
		desc string
	}{
		// Navegação
		{"break main.go:42", "Breakpoint na linha 42 de main.go"},
		{"break ProcessUsers", "Breakpoint na função ProcessUsers"},
		{"break main.calculateGrade", "Breakpoint em função específica"},
		{"condition 1 id == 3", "Breakpoint condicional (só para quando id == 3)"},
		{"continue (c)", "Continuar até próximo breakpoint"},
		{"next (n)", "Executar próxima linha (step over)"},
		{"step (s)", "Entrar na função (step into)"},
		{"stepout (so)", "Sair da função atual (step out)"},

		// Inspeção
		{"print user", "Imprimir variável user"},
		{"print user.Name", "Imprimir campo da struct"},
		{"print len(results)", "Imprimir expressão"},
		{"locals", "Listar todas as variáveis locais"},
		{"args", "Listar argumentos da função"},
		{"whatis user", "Tipo da variável"},

		// Goroutines
		{"goroutines", "Listar todas as goroutines"},
		{"goroutine 1", "Mudar para goroutine 1"},
		{"stack (bt)", "Stack trace da goroutine atual"},
		{"frame 2", "Mudar para frame 2 do stack"},

		// Breakpoints
		{"breakpoints (bp)", "Listar breakpoints"},
		{"clear 1", "Remover breakpoint 1"},
		{"clearall", "Remover todos os breakpoints"},
		{"toggle 1", "Habilitar/desabilitar breakpoint"},

		// Avançado
		{"set user.Score = 95", "Modificar variável em runtime"},
		{"call calculateGrade(85)", "Chamar função diretamente"},
		{"rewind", "Voltar no tempo (com rr backend)"},
		{"exit (quit/q)", "Sair do debugger"},
	}

	maxCmd := 0
	for _, c := range commands {
		if len(c.cmd) > maxCmd {
			maxCmd = len(c.cmd)
		}
	}

	for _, c := range commands {
		fmt.Printf("  %-*s  %s\n", maxCmd+2, c.cmd, c.desc)
	}
}

func printIDEIntegration() {
	fmt.Println("\n--- Integração com IDEs ---")
	fmt.Println(`
  VS Code (Go extension):
    1. Instalar extensão "Go" oficial
    2. Abrir Debug panel (Ctrl+Shift+D)
    3. Criar launch.json:
       {
         "version": "0.2.0",
         "configurations": [{
           "name": "Launch",
           "type": "go",
           "request": "launch",
           "mode": "debug",
           "program": "${workspaceFolder}",
           "args": [],
           "env": {"DEBUG": "true"}
         }]
       }
    4. F5 para iniciar debug
    5. F9 para toggle breakpoint
    6. F10 step over, F11 step into

  GoLand/IntelliJ:
    - Debug nativo com Delve integrado
    - Click na margem para breakpoints
    - Evaluate Expression: Alt+F8

  Neovim (nvim-dap + nvim-dap-go):
    - Breakpoints e step-through no terminal
    - Require: nvim-dap, nvim-dap-go, nvim-dap-ui

  Debug Remoto:
    # No servidor:
    dlv debug --headless --listen=:2345 --api-version=2 .
    # No VS Code: usar mode "remote" no launch.json`)
}

func printDebugTips() {
	fmt.Println("\n--- Dicas de Debug Produtivo ---")

	tips := []string{
		"Compile com -gcflags='all=-N -l' para desabilitar otimizações",
		"Use 'dlv test' para debugar testes — mais útil que fmt.Println",
		"Breakpoints condicionais economizam tempo: condition 1 err != nil",
		"'goroutines' mostra onde cada goroutine está — essencial para deadlocks",
		"'set variable = value' permite testar hipóteses sem recompilar",
		"Para race conditions: go test -race + dlv com breakpoints estratégicos",
		"Prefira logs estruturados (slog/zap) para debug em produção",
		"dlv attach <pid> funciona em processos já rodando (staging/dev)",
		"pprof + trace são complementares ao debugger para performance",
		"NUNCA use dlv attach em produção real — apenas em ambientes controlados",
	}

	for i, tip := range tips {
		fmt.Printf("  %2d. %s\n", i+1, tip)
	}
}

// ============================================================
// DEMONSTRAÇÃO
// ============================================================

func main() {
	fmt.Println("=== Lab 07 — Debugger com Delve ===\n")

	// Setup de dados para debugar
	store := NewUserStore()
	store.Add(&User{ID: 1, Name: "Alice", Email: "alice@go.dev", Score: 95})
	store.Add(&User{ID: 2, Name: "Bob", Email: "bob@go.dev", Score: 80})
	store.Add(&User{ID: 3, Name: "Carol", Email: "carol@go.dev", Score: 70})
	store.Add(&User{ID: 4, Name: "Dave", Email: "dave@go.dev", Score: 60})
	store.Add(&User{ID: 5, Name: "Eve", Email: "eve@go.dev", Score: 90})

	fmt.Println("--- Dados para Debug ---")
	for id := 1; id <= 5; id++ {
		user, _ := store.FindByID(id)
		fmt.Printf("  [%d] %s — Score: %d\n", user.ID, user.Name, user.Score)
	}

	// Processamento — set breakpoint aqui!
	fmt.Println("\n--- Processamento (ideal para breakpoints) ---")
	results, err := ProcessUsers(store, []int{1, 2, 3, 4, 5, 99})
	for _, r := range results {
		fmt.Printf("  %s\n", r)
	}
	if err != nil {
		fmt.Printf("  Erros: %v\n", err)
	}

	// Bug: Alice tem 95 mas recebe "A" (> 90, OK)
	// Bug: Eve tem 90 mas recebe "B" (> 90 é false, deveria ser >= 90)
	// Bug: Bob tem 80 mas recebe "C" (> 80 é false, deveria ser >= 80)
	fmt.Println("\n  NOTA: Há um bug sutil em calculateGrade!")
	fmt.Println("  Use o debugger para encontrar: dlv debug lab_07_debugger.go")
	fmt.Println("  Dica: break calculateGrade, depois inspect score em cada chamada")

	// Referência de comandos
	fmt.Println()
	printDelveCommands()
	printIDEIntegration()
	printDebugTips()

	fmt.Println("\n" + strings.Repeat("─", 55))
	fmt.Println("PONTOS CHAVE:")
	fmt.Println("  dlv debug . — inicia o debugger")
	fmt.Println("  break, continue, next, step — navegação")
	fmt.Println("  print, locals, args — inspeção de variáveis")
	fmt.Println("  goroutines, stack — debug de concorrência")
	fmt.Println("  Breakpoints condicionais são seus melhores amigos")
	fmt.Println("  IDEs integram Delve — use a interface gráfica!")
}
