// Exercício 02 — CLI com Subcomando Scan
// Dificuldade: Médio
//
// OBJETIVO:
// Criar uma CLI com subcomando "scan" que aceita flags e simula scan de infra.
//
// SETUP: go get github.com/spf13/cobra
//
// SUBCOMANDOS:
//   scan     → executa scan com flags
//   report   → mostra relatório do último scan (simulado)
//
// FLAGS DO SCAN:
//   --region, -r   string   região da cloud (default: "us-east-1")
//   --format, -f   string   formato de saída: table, json (default: "table")
//   --timeout, -t  int      timeout em segundos (default: 60)
//   --verbose, -v  bool     saída detalhada
//
// REQUISITOS:
// - Validar que region não está vazio
// - Validar que format é "table" ou "json"
// - Simular scan com 5-8 recursos (EC2, RDS, S3, Lambda, etc.)
// - Mostrar progresso: [1/8] Scanning EC2...
// - Ao final, mostrar resumo: X recursos, Y alertas
// - Se --format json, mostrar resultado como JSON
//
// EXEMPLO DE SAÍDA:
//   $ go run ex_02_subcomandos.go scan --region eu-west-1 --timeout 30
//   === Scan de Infraestrutura ===
//   Região:  eu-west-1
//   Timeout: 30s
//
//   [1/5] Scanning EC2 instances...  2 found
//   [2/5] Scanning RDS databases...  1 found
//   [3/5] Scanning S3 buckets...     3 found
//   [4/5] Scanning Lambda functions... 4 found
//   [5/5] Scanning IAM roles...      2 found
//
//   Resumo: 12 recursos, 1 alerta
//
// DICAS:
// - Use cobra.Command com RunE para retornar erro em validação
// - time.Sleep(200ms) entre cada etapa para simular
// - cmd.Flags().GetString("region") para acessar flags no RunE

package main

func main() {
	// TODO: Implemente aqui
}
