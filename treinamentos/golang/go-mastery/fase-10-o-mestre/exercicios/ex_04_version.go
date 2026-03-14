// Exercicio 04 — Version Injection
// Dificuldade: Facil
//
// OBJETIVO:
// Modificar esta aplicacao para aceitar injecao de versao via -ldflags.
//
// REQUISITOS:
// 1. Definir variaveis no package-level:
//    - Version string = "dev"
//    - GitCommit string = "unknown"
//    - BuildDate string = "unknown"
//
// 2. Criar struct VersionInfo com campos:
//    - Version, GitCommit, BuildDate string
//    - GoVersion, OS, Arch string (usar runtime package)
//
// 3. Criar metodo String() que formata versao para humanos
//
// 4. Criar metodo JSON() que retorna JSON indentado
//
// 5. Verificar os.Args:
//    - Se "--version" ou "-v": imprimir versao e sair
//    - Se "--version-json": imprimir JSON e sair
//    - Senao: imprimir aplicacao normal
//
// TESTE:
//   go run ex_04_version.go
//   go run ex_04_version.go --version
//   go run -ldflags "-X main.Version=v2.0.0 -X main.GitCommit=abc123" ex_04_version.go -v
//
// DESAFIO EXTRA:
// - Adicionar endpoint HTTP /version que retorna JSON
// - Registrar versao como metrica do Prometheus

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 04 — Implemente version injection!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")
}
