// Lab 00 — Packages em Go
// Objetivo: Entender o sistema de pacotes — exportação, init(), organização
// Este arquivo demonstra conceitos em um único arquivo (single-file demo)
//
// Execute: go run lab_00_packages.go

package main

import (
	"fmt"
	"strings"
)

// ============================================================
// 1. EXPORTED vs UNEXPORTED — A regra da letra maiúscula
// ============================================================

// UserPublic é EXPORTADO (letra maiúscula) — visível fora do pacote
type UserPublic struct {
	Name  string // exportado
	Email string // exportado
	age   int    // NÃO exportado (minúscula) — só visível dentro do pacote
}

// userPrivate é NÃO EXPORTADO — só visível dentro do pacote
type userPrivate struct {
	secret string
}

// NewUser é um construtor exportado — padrão Go para criar tipos
// Permite controlar a criação e inicializar campos não exportados
func NewUser(name, email string, age int) UserPublic {
	return UserPublic{
		Name:  name,
		Email: email,
		age:   age, // campo não exportado, mas acessível dentro do pacote
	}
}

// GetAge é um "getter" para campo não exportado
// Em Go, getters NÃO usam prefixo "Get" por convenção
// Mas para clareza didática, usamos aqui
func (u UserPublic) GetAge() int {
	return u.age
}

// ============================================================
// 2. PACKAGE-LEVEL VARIABLES
// ============================================================

// Variáveis no nível do pacote são inicializadas antes de main()
var (
	// Exportadas
	AppName    = "GoMastery"
	AppVersion = "1.0.0"

	// Não exportadas
	initialized = false
	counter     int // zero value: 0
)

// Constantes do pacote
const (
	MaxRetries = 3  // exportada
	minDelay   = 100 // não exportada
)

// ============================================================
// 3. init() — Função de inicialização automática
// ============================================================

// init() é chamada AUTOMATICAMENTE antes de main()
// Pode haver MÚLTIPLAS init() no mesmo arquivo e pacote
// Ordem: variáveis do pacote → init() → main()

func init() {
	// Inicialização 1: validar configuração
	initialized = true
	fmt.Println("[init 1] Pacote inicializado")
}

func init() {
	// Inicialização 2: configurar padrões
	counter = 42
	fmt.Println("[init 2] Contador configurado:", counter)
}

// ============================================================
// 4. ORGANIZAÇÃO EM MÚLTIPLOS ARQUIVOS
// ============================================================

// Em Go, um pacote pode ter MÚLTIPLOS arquivos .go
// Todos no mesmo diretório e com o mesmo 'package xxx'
//
// Exemplo de estrutura:
//
//   mypackage/
//   ├── mypackage.go      // Definição principal, doc do pacote
//   ├── user.go           // Tipo User e métodos
//   ├── user_test.go      // Testes (sufixo _test.go)
//   ├── repository.go     // Funções de repositório
//   └── helpers.go        // Funções auxiliares (não exportadas)
//
// REGRAS:
// 1. Todos os arquivos no diretório DEVEM ter o mesmo package name
// 2. O nome do package geralmente = nome do diretório
// 3. Exceção: package main (executáveis)
// 4. Arquivos _test.go são ignorados pelo compilador normal

// ============================================================
// 5. NAMING CONVENTIONS
// ============================================================

// Convenções de nomes em Go:
//
// Package names:
//   - Minúsculas, uma palavra: "http", "json", "sync"
//   - EVITE: "httpUtils", "json_parser", "myPackage"
//   - O nome do pacote é parte do qualificador: http.Get, json.Marshal
//
// Tipos:
//   - CamelCase: UserService, HTTPClient (não HttpClient!)
//   - Acrônimos em CAPS: ID (não Id), URL (não Url), HTTP, JSON
//
// Funções/Métodos:
//   - Exportadas: CamelCase — ParseJSON, NewServer
//   - Não exportadas: camelCase — parseJSON, newServer
//
// Getters/Setters (Go é diferente!):
//   - Getter: user.Name()      NÃO user.GetName()
//   - Setter: user.SetName(n)  (Set é OK, Get não)
//
// Interfaces:
//   - Um método: Reader, Writer, Stringer (sufixo -er)
//   - Múltiplos: ReadWriter, ReadCloser

// ============================================================
// 6. IMPORT PATHS E ALIASES
// ============================================================

// Exemplos de imports:
//
// import "fmt"                                    // stdlib
// import "github.com/user/repo/pkg"              // externo
// import mypkg "github.com/user/repo/pkg"        // alias
// import . "fmt"                                  // dot import (EVITE!)
// import _ "github.com/lib/pq"                   // blank import (só init/side-effects)
//
// Blank import é usado para:
//   - Registrar drivers de banco: _ "github.com/lib/pq"
//   - Registrar formatos de imagem: _ "image/png"
//   - Executar init() de um pacote sem usar funções dele

func main() {
	fmt.Println("\n=== Packages em Go ===\n")

	// ============================================================
	// DEMONSTRAÇÕES
	// ============================================================

	fmt.Println("--- 1. Exportação ---")
	user := NewUser("Alice", "alice@go.dev", 30)
	fmt.Printf("  User: %+v\n", user)
	fmt.Printf("  Name (exportado): %s\n", user.Name)
	fmt.Printf("  Age (via getter):  %d\n", user.GetAge())
	// fmt.Println(user.age)  // ERRO se estivéssemos em outro pacote!

	fmt.Println("\n--- 2. Variáveis do Pacote ---")
	fmt.Printf("  App: %s v%s\n", AppName, AppVersion)
	fmt.Printf("  Inicializado: %t\n", initialized)
	fmt.Printf("  Contador: %d\n", counter)
	fmt.Printf("  MaxRetries: %d\n", MaxRetries)

	fmt.Println("\n--- 3. init() ---")
	fmt.Println("  As mensagens [init 1] e [init 2] apareceram ANTES de main()!")
	fmt.Println("  Ordem: var declaration → init() → main()")

	fmt.Println("\n--- 4. Organização ---")
	fmt.Println("  Um pacote = um diretório")
	fmt.Println("  Múltiplos arquivos .go, mesmo package name")
	fmt.Println("  _test.go para testes")

	fmt.Println("\n--- 5. Convenções ---")
	fmt.Println("  Maiúscula = Exportado (público)")
	fmt.Println("  minúscula = não exportado (privado ao pacote)")
	fmt.Println("  Acrônimos em CAPS: ID, URL, HTTP, JSON")
	fmt.Println("  Getter: .Name() não .GetName()")

	fmt.Println("\n--- 6. Imports ---")
	fmt.Println("  Padrão:  import \"fmt\"")
	fmt.Println("  Alias:   import myfmt \"fmt\"")
	fmt.Println("  Blank:   import _ \"driver/pq\" (só init)")

	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("Lição: Pacotes são a unidade de encapsulamento em Go.")
	fmt.Println("A regra da maiúscula/minúscula é simples e poderosa.")
	fmt.Println("init() roda antes de main() — use com moderação.")
}
