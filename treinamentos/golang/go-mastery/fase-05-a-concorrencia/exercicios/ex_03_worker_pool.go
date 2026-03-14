// Exercício 03 — Worker Pool
// Dificuldade: Difícil
//
// OBJETIVO:
// Implementar um worker pool configurável que:
//
// 1. Receba uma lista de URLs para "processar" (simular download)
// 2. Distribua os downloads entre N workers
// 3. Cada worker processe jobs do channel compartilhado
// 4. Colete todos os resultados com status (sucesso/falha)
// 5. Exiba estatísticas no final:
//    - Total de jobs processados
//    - Quantos sucesso/falha
//    - Tempo total e tempo médio por job
//    - Qual worker processou mais jobs
//
// REQUISITOS TÉCNICOS:
// - Use channels buffered para jobs e results
// - Use sync.WaitGroup para sincronização
// - Workers devem ser goroutines que leem do channel de jobs
// - Feche o channel de jobs quando todos forem enviados
// - Use goroutine separada para fechar o channel de results
// - Simule falha aleatória em ~20% dos downloads
// - DEVE passar "go run -race" sem warnings
//
// REFERÊNCIA:
// Veja como DocumentProcessingConfig no infra-vision-analyzer
// configura WorkerCount e WorkerQueueSize
//
// STRUCT SUGERIDO:
//
// type DownloadJob struct {
//     ID  int
//     URL string
// }
//
// type DownloadResult struct {
//     JobID    int
//     URL      string
//     WorkerID int
//     Status   string  // "success" ou "error"
//     Size     int     // bytes simulados
//     Duration time.Duration
//     Error    error
// }
//
// type PoolConfig struct {
//     Workers   int
//     QueueSize int
// }
//
// EXEMPLO DE SAÍDA:
// === Worker Pool - URL Downloader ===
// Config: 5 workers, 20 jobs
//
// [Worker 3] URL https://api.example.com/1 → success (234ms, 4521 bytes)
// [Worker 1] URL https://api.example.com/2 → error: connection timeout
// ...
//
// === Estatísticas ===
// Total processados: 20
// Sucesso: 16 (80%)
// Falha: 4 (20%)
// Tempo médio: 245ms
// Worker mais ativo: Worker 3 (6 jobs)

package main

func main() {
	// TODO: Implemente aqui
}
