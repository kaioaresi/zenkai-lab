// Exercicio 06 — Multi-Package Project (Projeto)
// Objetivo: Reorganizar exercícios anteriores em uma estrutura profissional
// com cmd/, internal/, pkg/ e Makefile
//
// Execute: go run ex_06_multi_package.go (imprime instruções)
//
// Requisitos:
//   1. Criar a seguinte estrutura de projeto:
//
//     go-toolkit/
//     ├── go.mod                         (module github.com/user/go-toolkit)
//     ├── Makefile
//     ├── cmd/
//     │   ├── grep/
//     │   │   └── main.go               (mini grep — ex_06 Fase 03)
//     │   ├── logparser/
//     │   │   └── main.go               (log parser — ex_08 Fase 03)
//     │   └── wordcount/
//     │       └── main.go               (word counter — ex_02 Fase 03)
//     ├── internal/
//     │   ├── validator/
//     │   │   ├── validator.go           (funções de validação)
//     │   │   └── validator_test.go
//     │   └── config/
//     │       └── config.go             (configuração interna)
//     ├── pkg/
//     │   ├── mathutil/
//     │   │   ├── mathutil.go            (Abs, Max, Min, Clamp, IsPrime)
//     │   │   └── mathutil_test.go
//     │   ├── stringutil/
//     │   │   ├── stringutil.go          (Reverse, Truncate, WordCount)
//     │   │   └── stringutil_test.go
//     │   └── collections/
//     │       ├── stack.go               (Stack[T] — ex_01 Fase 03)
//     │       ├── queue.go               (Queue[T] — ex_01 Fase 03)
//     │       └── collections_test.go
//     └── README.md
//
//   2. Makefile com targets:
//      - build:  go build ./cmd/...
//      - test:   go test ./... -v
//      - lint:   go vet ./...
//      - clean:  rm -rf bin/
//      - all:    lint test build
//
//   3. Cada pacote deve ter:
//      - Documentação godoc
//      - Pelo menos 3 testes
//      - Funções exportadas com comentários
//
//   4. Os binários em cmd/ devem usar pacotes de pkg/ e internal/
//
// Dicas:
//   - go mod init github.com/user/go-toolkit
//   - mkdir -p cmd/{grep,logparser,wordcount}
//   - mkdir -p internal/{validator,config}
//   - mkdir -p pkg/{mathutil,stringutil,collections}
//   - Reutilize código dos exercícios anteriores!
//   - go build -o bin/grep ./cmd/grep/

package main

import "fmt"

func main() {
	fmt.Println("=== Projeto Multi-Package ===\n")

	fmt.Println("Objetivo: Organizar código em estrutura profissional Go.\n")

	fmt.Println("Estrutura alvo:")
	tree := `
  go-toolkit/
  ├── Makefile
  ├── cmd/
  │   ├── grep/main.go          ← Mini grep
  │   ├── logparser/main.go     ← Log parser
  │   └── wordcount/main.go     ← Word counter
  ├── internal/
  │   ├── validator/             ← Validação (privado)
  │   └── config/                ← Config (privado)
  └── pkg/
      ├── mathutil/              ← Math utils (público)
      ├── stringutil/            ← String utils (público)
      └── collections/           ← Stack, Queue (público)`
	fmt.Println(tree)

	fmt.Println("\nMakefile sugerido:")
	makefile := `
  .PHONY: all build test lint clean

  all: lint test build

  build:
      go build -o bin/grep ./cmd/grep/
      go build -o bin/logparser ./cmd/logparser/
      go build -o bin/wordcount ./cmd/wordcount/

  test:
      go test ./... -v -cover

  lint:
      go vet ./...

  clean:
      rm -rf bin/`
	fmt.Println(makefile)

	fmt.Println("\nPassos:")
	fmt.Println("  1. Crie a estrutura de diretórios")
	fmt.Println("  2. Mova código dos exercícios anteriores")
	fmt.Println("  3. Ajuste package names e imports")
	fmt.Println("  4. Adicione testes para cada pacote")
	fmt.Println("  5. Execute: make all")
}
