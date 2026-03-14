// Exercício 06 — Smart Output (Terminal vs Pipe)
// Dificuldade: Médio
//
// OBJETIVO:
// Detectar se stdout é um terminal ou pipe e escolher o formato automaticamente:
// - Terminal → table formatada com cores/indicadores
// - Pipe     → JSON (para processamento por outros programas)
//
// TESTE:
//   go run ex_06_smart.go           → table (terminal)
//   go run ex_06_smart.go | cat     → json (pipe)
//   go run ex_06_smart.go | jq .    → json processado pelo jq
//   go run ex_06_smart.go > out.json → json salvo em arquivo
//
// DADOS:
// Use o mesmo dataset de servidores do ex_05, ou crie outro.
//
// REQUISITOS:
// - Detectar terminal com: golang.org/x/term e term.IsTerminal(int(os.Stdout.Fd()))
// - Alternativa sem dependência: os.Stdout.Fd() + syscall
// - Se terminal: mostrar header, table formatada, resumo
// - Se pipe: JSON puro (sem header, sem formatação extra)
// - Flag --format para forçar formato (sobrescreve detecção)
//
// EXEMPLO (terminal):
//   === Server Status ===
//   NAME      STATUS    CPU%    MEMORY
//   web-01    [OK]      45.2    4096 MB
//   db-01     [!!]      92.1    8192 MB
//   worker    [XX]       0.0    1024 MB
//   Total: 3 servers
//
// EXEMPLO (pipe):
//   [{"name":"web-01","status":"running","cpu":45.2,"memory":4096},...]
//
// DICAS:
// - import "golang.org/x/term"
// - term.IsTerminal(int(os.Stdout.Fd())) retorna bool
// - Não imprima headers/resumo quando for pipe (poluiria o JSON)
// - json.NewEncoder(os.Stdout).Encode(data) para JSON sem trailing newline extra

package main

func main() {
	// TODO: Implemente aqui
}
