// Exercício 10 — Projeto: Pipeline Processor (ETL Concorrente)
// Dificuldade: Desafio
//
// OBJETIVO:
// Construir um sistema de ETL (Extract-Transform-Load) concorrente que:
//
// 1. EXTRACT: Lê dados de um "source" (gera dados simulados)
// 2. TRANSFORM: Processa/transforma os dados (3 estágios em pipeline)
// 3. LOAD: Salva os resultados em um "destination" (imprime/arquivo)
//
// ARQUITETURA:
//
//   [Generator] → chan → [Validator] → chan → [Enricher] → chan → [Writer]
//       ↑                    ↑                   ↑                  ↑
//    1 goroutine         N workers            N workers          1 goroutine
//
// REQUISITOS TÉCNICOS:
//
// 1. Pipeline de 4 estágios conectados por channels
// 2. Worker pool nos estágios de Transform (Validator + Enricher)
// 3. Context com timeout (cancelar se demorar mais de 30s)
// 4. Graceful shutdown (CTRL+C deve parar tudo limpo)
// 5. Métricas em tempo real:
//    - Records processados por estágio
//    - Records por segundo
//    - Erros por estágio
//    - Tempo médio por record
// 6. DEVE passar "go run -race" sem warnings
//
// ESTÁGIOS:
//
// Generator (Extract):
//   - Gera N records simulados (structs com dados)
//   - Envia para channel de saída
//   - Fecha channel quando terminar
//
// Validator (Transform 1):
//   - Recebe records, valida campos obrigatórios
//   - Descarta inválidos (log + métrica)
//   - Passa válidos para próximo estágio
//   - Pool de 3 workers
//
// Enricher (Transform 2):
//   - Recebe records válidos
//   - "Enriquece" com dados adicionais (simular lookup)
//   - Pool de 3 workers
//
// Writer (Load):
//   - Recebe records enriquecidos
//   - "Salva" (imprime formatado ou escreve em arquivo)
//   - Coleta métricas finais
//
// STRUCTS SUGERIDOS:
//
// type Record struct {
//     ID        int
//     Name      string
//     Email     string
//     Status    string
//     Score     float64
//     CreatedAt time.Time
//     Metadata  map[string]string
// }
//
// type PipelineMetrics struct {
//     mu              sync.Mutex
//     Generated       int64
//     Validated       int64
//     ValidationErrors int64
//     Enriched        int64
//     Written         int64
//     StartTime       time.Time
// }
//
// type PipelineConfig struct {
//     RecordCount     int
//     ValidatorWorkers int
//     EnricherWorkers  int
//     BufferSize       int
//     Timeout          time.Duration
// }
//
// EXEMPLO DE SAÍDA:
// === Pipeline Processor ===
// Config: 1000 records, 3 validators, 3 enrichers, timeout=30s
//
// [Generator]  Gerados: 1000 records
// [Validator]  Válidos: 823, Inválidos: 177
// [Enricher]   Enriquecidos: 823
// [Writer]     Escritos: 823
//
// === Métricas ===
// Tempo total:      2.34s
// Records/segundo:  351.28
// Taxa de sucesso:  82.3%
// Tempo médio:      2.84ms/record
//
// DICAS:
// - Use context.WithTimeout e context.WithCancel
// - signal.Notify(quit, syscall.SIGINT) para CTRL+C
// - atomic.AddInt64 ou sync.Mutex para métricas
// - Feche channels na ordem correta (upstream → downstream)
// - Teste com "go run -race"

package main

func main() {
	// TODO: Implemente aqui
}
