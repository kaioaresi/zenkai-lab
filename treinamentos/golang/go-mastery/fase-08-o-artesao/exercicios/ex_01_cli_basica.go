// Exercício 01 — CLI Básica com Cobra
// Dificuldade: Fácil
//
// OBJETIVO:
// Criar uma CLI com 3 subcomandos usando cobra:
//   1. version  → exibe versão, build date, Go version
//   2. help     → (automático do cobra, mas customize a mensagem)
//   3. info     → exibe informações do sistema (hostname, OS, arch)
//
// SETUP: go get github.com/spf13/cobra
//
// REQUISITOS:
// - Root command com descrição da ferramenta
// - Subcomando version com alias "ver"
// - Subcomando info que usa os.Hostname() e runtime.GOOS/GOARCH
// - Flag persistente --verbose (-v) que mostra detalhes extras
// - Porta: N/A (não é servidor)
//
// EXEMPLO DE SAÍDA:
//   $ go run ex_01_cli_basica.go version
//   mytool v0.1.0
//   Build: 2025-01-15
//
//   $ go run ex_01_cli_basica.go info
//   Hostname: meu-pc
//   OS:       linux
//   Arch:     amd64
//
//   $ go run ex_01_cli_basica.go info -v
//   Hostname:  meu-pc
//   OS:        linux
//   Arch:      amd64
//   NumCPU:    8
//   GoVersion: go1.24
//   PID:       12345
//
// DICAS:
// - Use runtime.GOOS, runtime.GOARCH, runtime.NumCPU()
// - os.Hostname() retorna (string, error)
// - os.Getpid() retorna o PID do processo
// - runtime.Version() retorna a versão do Go

package main

func main() {
	// TODO: Implemente aqui
}
