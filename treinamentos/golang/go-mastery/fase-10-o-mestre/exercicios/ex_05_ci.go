// Exercicio 05 — Pipeline CI/CD com GitHub Actions
// Dificuldade: Dificil
//
// OBJETIVO:
// Escrever um workflow GitHub Actions completo para um projeto Go.
//
// REQUISITOS DO WORKFLOW (.github/workflows/ci.yml):
//
// 1. Triggers:
//    - push para branches: main, develop
//    - pull_request para branch: main
//
// 2. Job "lint":
//    - ubuntu-latest
//    - actions/checkout@v4
//    - actions/setup-go@v5 com go-version 1.24
//    - golangci/golangci-lint-action@v6
//
// 3. Job "test":
//    - ubuntu-latest
//    - go test -v -race -coverprofile=coverage.out ./...
//    - Upload coverage com codecov/codecov-action@v4
//
// 4. Job "build":
//    - Depende de lint e test (needs: [lint, test])
//    - Matrix strategy: linux/amd64, linux/arm64, darwin/arm64
//    - Build com ldflags injetando versao
//    - Upload binarios como artifacts
//
// 5. Job "docker":
//    - Depende de build
//    - So roda em push para main (if: github.ref == 'refs/heads/main')
//    - Build e push para GHCR
//    - Tags: sha, latest
//
// ENTREGA:
// Crie o arquivo .github/workflows/ci.yml
// Valide localmente com: act (https://github.com/nektos/act)
//
// DESAFIO EXTRA:
// - Adicionar job de security scan (govulncheck)
// - Adicionar deploy automatico para staging
// - Adicionar notificacao Slack em caso de falha

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 05 — Escreva o pipeline CI/CD!")
	fmt.Println("Veja os comentarios no codigo para requisitos.")
	fmt.Println("")
	fmt.Println("Crie: .github/workflows/ci.yml")
	fmt.Println("Valide com: https://rhysd.github.io/actionlint/")
}
