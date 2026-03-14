// Exercício 05 — Multi-Format Output
// Dificuldade: Médio
//
// OBJETIVO:
// Exibir o mesmo dataset em 3 formatos: JSON, YAML e Table alinhada.
// Aceitar flag --format para escolher o formato.
//
// DATASET:
// type Server struct {
//     Name   string  `json:"name"`
//     IP     string  `json:"ip"`
//     CPU    float64 `json:"cpu_percent"`
//     Memory int     `json:"memory_mb"`
//     Status string  `json:"status"`
// }
//
// DADOS DE EXEMPLO (pelo menos 5 servidores):
// - web-01, 10.0.1.10, 45.2%, 4096 MB, running
// - web-02, 10.0.1.11, 38.7%, 4096 MB, running
// - db-01,  10.0.2.10, 72.1%, 8192 MB, running
// - cache,  10.0.3.10, 15.5%, 2048 MB, running
// - worker, 10.0.4.10, 0.0%,  1024 MB, stopped
//
// REQUISITOS:
// - Flag --format (-f) com valores: json, yaml, table (default: table)
// - JSON: indentado com 2 espaços
// - YAML: formato manual (ou gopkg.in/yaml.v3 se disponível)
// - Table: colunas alinhadas com tabwriter ou fmt.Printf com widths
// - Resumo no final da table: total, running, stopped
//
// EXEMPLO DE SAÍDA (table):
//   NAME      IP           CPU%    MEMORY    STATUS
//   ----      --           ----    ------    ------
//   web-01    10.0.1.10    45.2    4096 MB   running
//   web-02    10.0.1.11    38.7    4096 MB   running
//   db-01     10.0.2.10    72.1    8192 MB   running
//   cache     10.0.3.10    15.5    2048 MB   running
//   worker    10.0.4.10     0.0    1024 MB   stopped
//
//   Total: 5 | Running: 4 | Stopped: 1
//
// DICAS:
// - Use text/tabwriter para alinhar colunas automaticamente
// - tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
// - Para YAML manual: fmt.Printf("- name: %s\n  ip: %s\n", ...)
// - os.Args ou flag.String para ler --format

package main

func main() {
	// TODO: Implemente aqui
}
