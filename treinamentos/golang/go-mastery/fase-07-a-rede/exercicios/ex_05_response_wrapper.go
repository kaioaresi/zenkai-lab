// Exercício 05 — ResponseWriter Wrapper
// Dificuldade: Médio
//
// OBJETIVO:
// Criar um ResponseWriter wrapper completo que capture:
// - Status code da resposta
// - Total de bytes escritos
// - Tempo de resposta
// E usar em um middleware de métricas.
//
// REQUISITOS:
// - O wrapper deve implementar http.ResponseWriter
// - Capturar status code via WriteHeader
// - Contar bytes via Write
// - Calcular duração no middleware
// - Exibir métricas como JSON em endpoint /metrics
// - Acumular estatísticas globais:
//   - Total de requests
//   - Média de tempo de resposta
//   - Total de bytes enviados
//   - Contagem por status code (200, 404, 500, etc.)
// - Porta: 9005
//
// STRUCT SUGERIDO:
// type metricsWriter struct {
//     http.ResponseWriter
//     statusCode   int
//     bytesWritten int
//     startTime    time.Time
// }
//
// type Metrics struct {
//     mu             sync.Mutex
//     TotalRequests  int64
//     TotalBytes     int64
//     TotalDuration  time.Duration
//     StatusCounts   map[int]int64
// }
//
// EXEMPLO DE SAÍDA:
//   curl http://localhost:9005/metrics
//   {
//     "total_requests": 42,
//     "total_bytes": 12345,
//     "avg_response_ms": 1.5,
//     "status_counts": {"200": 38, "404": 4}
//   }
//
// DICAS:
// - Use sync.Mutex para proteger as métricas globais
// - O status padrão é 200 se WriteHeader não for chamado
// - Não esqueça de chamar o ResponseWriter original em Write e WriteHeader

package main

func main() {
	// TODO: Implemente aqui
}
