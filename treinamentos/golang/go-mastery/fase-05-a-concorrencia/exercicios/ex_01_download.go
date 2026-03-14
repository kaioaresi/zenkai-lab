// Exercício 01 — Download Paralelo de URLs
// Dificuldade: Médio
//
// OBJETIVO:
// Implementar um downloader paralelo que:
//
// 1. Receba uma lista de URLs
// 2. Faça "download" de todas concorrentemente usando goroutines
// 3. Use sync.WaitGroup para aguardar todas terminarem
// 4. Colete os resultados (status, tempo de cada download)
// 5. Compare o tempo total com execução sequencial
//
// REQUISITOS TÉCNICOS:
// - Use goroutines para paralelismo
// - Use sync.WaitGroup para sincronização
// - Use sync.Mutex ou channel para coletar resultados (evitar race condition)
// - Simule o download com time.Sleep (duração aleatória 100-500ms)
// - DEVE passar "go run -race" sem warnings
//
// STRUCTS SUGERIDOS:
//
// type DownloadResult struct {
//     URL      string
//     Status   int           // 200, 404, 500
//     Size     int           // bytes simulados
//     Duration time.Duration
//     Error    error
// }
//
// FUNÇÕES SUGERIDAS:
//
// func downloadURL(url string) DownloadResult { ... }
// func downloadSequencial(urls []string) ([]DownloadResult, time.Duration) { ... }
// func downloadParalelo(urls []string) ([]DownloadResult, time.Duration) { ... }
//
// EXEMPLO DE SAÍDA:
// === Download Paralelo ===
//
// --- Sequencial ---
// [1/8] https://api.example.com/users     → 200 (312ms, 4521 bytes)
// [2/8] https://api.example.com/products   → 200 (187ms, 8932 bytes)
// ...
// Tempo sequencial: 2.1s
//
// --- Paralelo ---
// https://api.example.com/products   → 200 (187ms, 8932 bytes)
// https://api.example.com/users      → 200 (312ms, 4521 bytes)
// ...
// Tempo paralelo: 423ms
//
// Speedup: 4.97x mais rápido!
//
// Execute: go run ex_01_download.go

package main

func main() {
	// TODO: Implemente aqui
	//
	// 1. Defina a lista de URLs (8-10 URLs)
	// 2. Implemente downloadURL() que simula um download
	// 3. Implemente downloadSequencial() — um por vez
	// 4. Implemente downloadParalelo() — todos ao mesmo tempo com goroutines + WaitGroup
	// 5. Compare os tempos e mostre o speedup
}
