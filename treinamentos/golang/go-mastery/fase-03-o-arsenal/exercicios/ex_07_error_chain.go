// Exercício 07 — Cadeia de Erros (Error Chain)
// Objetivo: Construir uma cadeia de erros em 3 camadas (Handler → Service → Repository)
// Cada camada adiciona contexto via wrapping. Demonstrar unwrap completo.
//
// Execute: go run ex_07_error_chain.go
//
// Requisitos:
//   1. Erros Sentinela:
//      - var ErrNotFound    = errors.New("not found")
//      - var ErrDBTimeout   = errors.New("database timeout")
//      - var ErrUnauthorized = errors.New("unauthorized")
//
//   2. Erro Customizado:
//      - type ServiceError struct { Operation, Message string, Err error }
//      - Implementar Error() e Unwrap()
//
//   3. Camada Repository:
//      - func findUserByID(id int) (User, error)
//      - id=0 → ErrDBTimeout, id negativo → ErrNotFound
//      - Wrapa com fmt.Errorf("repo.findUser(id=%d): %w", id, err)
//
//   4. Camada Service:
//      - func getUserProfile(id int) (Profile, error)
//      - Wrapa em ServiceError com operação e contexto
//
//   5. Camada Handler:
//      - func handleGetProfile(id int) — simula HTTP handler
//      - Usa errors.Is para mapear para HTTP status
//      - Usa errors.As para extrair ServiceError
//
//   6. Demonstrar percorrer a cadeia inteira com errors.Unwrap em loop
//
// Saída esperada:
//   === Caso 1: Usuário encontrado ===
//   HTTP 200: {"name":"Alice","email":"alice@go.dev"}
//
//   === Caso 2: Não encontrado ===
//   HTTP 404: recurso não encontrado
//   Cadeia: handler → service(getUserProfile) → repo → not found
//
//   === Caso 3: Timeout ===
//   HTTP 503: serviço indisponível
//   ServiceError: operation=getUserProfile
//
// Dicas:
//   - errors.Is percorre toda a cadeia automaticamente
//   - errors.As extrai o primeiro tipo que casar na cadeia
//   - Use for err != nil { err = errors.Unwrap(err) } para percorrer

package main

import (
	"fmt"
)

// TODO: Definir erros sentinela
// TODO: Definir ServiceError
// TODO: Implementar camada Repository
// TODO: Implementar camada Service
// TODO: Implementar camada Handler
// TODO: Demonstrar unwrap da cadeia completa

func main() {
	fmt.Println("=== Cadeia de Erros ===\n")

	// TODO: Testar caso sucesso (id=42)
	// TODO: Testar caso not found (id=-1)
	// TODO: Testar caso timeout (id=0)
	// TODO: Percorrer cadeia com Unwrap

	fmt.Println("Implementar a cadeia de erros!")
}
