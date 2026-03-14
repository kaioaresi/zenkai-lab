// Exercício 07 — CLI Tool Completa (Projeto)
// Dificuldade: Difícil
//
// OBJETIVO:
// Construir uma CLI completa que lista informações do sistema,
// combinando todos os conceitos da Fase 08.
//
// FUNCIONALIDADES:
//   1. Listar info do sistema: hostname, OS, arch, uptime, IPs
//   2. Suportar formatos: --format json|yaml|table
//   3. Flag --verbose para informações extras
//   4. Suporte a arquivo de configuração (defaults)
//
// SUBCOMANDOS:
//   sysinfo info     → mostra informações do sistema
//   sysinfo version  → mostra versão da ferramenta
//   sysinfo config   → mostra configuração atual
//
// FLAGS:
//   --format, -f    string   formato de saída (default: "table")
//   --verbose, -v   bool     informações extras (IPs, CPU count, Go version)
//   --config, -c    string   arquivo de configuração (default: "config.yaml")
//
// INFORMAÇÕES DO SISTEMA:
// Básicas:
//   - Hostname (os.Hostname)
//   - OS (runtime.GOOS)
//   - Architecture (runtime.GOARCH)
//   - Go Version (runtime.Version)
//
// Verbose (--verbose):
//   - Número de CPUs (runtime.NumCPU)
//   - PID (os.Getpid)
//   - Working Directory (os.Getwd)
//   - IPs de rede (net.InterfaceAddrs)
//   - Variáveis de ambiente relevantes (HOME, USER, SHELL)
//
// EXEMPLO DE SAÍDA (table):
//   === System Info ===
//   PROPERTY       VALUE
//   --------       -----
//   Hostname       meu-pc
//   OS             linux
//   Architecture   amd64
//   Go Version     go1.24
//
// EXEMPLO DE SAÍDA (table + verbose):
//   === System Info ===
//   PROPERTY       VALUE
//   --------       -----
//   Hostname       meu-pc
//   OS             linux
//   Architecture   amd64
//   Go Version     go1.24
//   CPUs           8
//   PID            12345
//   Working Dir    /home/user/project
//   IP Addresses   192.168.1.10, 10.0.0.1
//   User           user
//   Shell          /bin/zsh
//
// EXEMPLO DE SAÍDA (json):
//   {"hostname":"meu-pc","os":"linux","arch":"amd64","go_version":"go1.24"}
//
// DICAS:
// - Use cobra para CLI, viper para config, zap para logging interno
// - net.InterfaceAddrs() retorna []net.Addr
// - os.Getenv("HOME"), os.Getenv("USER"), os.Getenv("SHELL")
// - Combine os patterns dos labs 00 (cobra), 01 (viper), 03 (output)
// - Teste: go run ex_07_cli_tool.go info --format json | jq .

package main

func main() {
	// TODO: Implemente aqui
}
