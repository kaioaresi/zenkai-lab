// Exercicio 03 — Makefile Completo
// Dificuldade: Medio
//
// OBJETIVO:
// Escrever um Makefile profissional para um projeto Go.
//
// REQUISITOS DO MAKEFILE:
// O Makefile deve conter os seguintes targets:
//
// 1. build:
//    - Compilar com CGO_ENABLED=0
//    - Injetar Version, GitCommit, BuildDate via ldflags
//    - Output: bin/$(APP_NAME)
//
// 2. build-all:
//    - Cross-compile para: linux/amd64, linux/arm64, darwin/arm64, windows/amd64
//
// 3. test:
//    - go test -v -race -count=1 ./...
//
// 4. test-coverage:
//    - Gerar coverage.out e coverage.html
//    - Imprimir percentual total no terminal
//
// 5. lint:
//    - golangci-lint run ./...
//
// 6. fmt:
//    - gofmt -s -w .
//
// 7. docker:
//    - docker build com build-args de versao
//
// 8. docker-run:
//    - Build + executar container
//
// 9. clean:
//    - Remover bin/, coverage.out, coverage.html
//
// 10. help:
//     - Listar todos os targets com descricao
//     - Usar ## para comentarios que viram help
//
// 11. all (target padrao):
//     - lint + test + build
//
// VARIAVEIS:
// APP_NAME, VERSION (git describe), GIT_COMMIT (rev-parse), BUILD_DATE
//
// ENTREGA:
// Crie Makefile no mesmo diretorio. Teste com: make help && make

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 03 — Crie o Makefile profissional!")
	fmt.Println("Veja os comentarios no codigo para requisitos.")
	fmt.Println("")
	fmt.Println("Teste seu Makefile com:")
	fmt.Println("  make help   # Deve listar todos os targets")
	fmt.Println("  make        # Deve rodar lint + test + build")
	fmt.Println("  make build  # Deve compilar com ldflags")
}
