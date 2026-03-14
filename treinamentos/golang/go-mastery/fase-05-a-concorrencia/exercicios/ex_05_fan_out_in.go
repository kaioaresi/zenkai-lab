// Exercício 05 — Fan-Out / Fan-In
// Dificuldade: Difícil
//
// OBJETIVO:
// Implementar o padrão fan-out/fan-in:
//
// Fan-Out: distribuir trabalho para 5 workers (goroutines)
// Fan-In:  juntar resultados de todos os workers em um único channel
//
// ARQUITETURA:
//                    ┌→ [Worker 1] →┐
//                    ├→ [Worker 2] →┤
//   [Gerador] → ch → ├→ [Worker 3] →├→ [Merge] → resultado
//                    ├→ [Worker 4] →┤
//                    └→ [Worker 5] →┘
//
// REQUISITOS TÉCNICOS:
// - 1 gerador produzindo jobs
// - 5 workers processando concorrentemente (fan-out)
// - 1 função merge que combina todos os channels em um (fan-in)
// - Use sync.WaitGroup para saber quando todos os workers terminaram
// - Cada worker simula processamento com tempo variável
// - DEVE passar "go run -race" sem warnings
//
// FUNÇÕES SUGERIDAS:
//
// func gerador(nums ...int) <-chan int { ... }
// func worker(id int, in <-chan int) <-chan int { ... }
// func fanIn(channels ...<-chan int) <-chan int { ... }
//
// DICA: A função fanIn recebe N channels e retorna 1 channel.
// Para cada channel de entrada, inicia uma goroutine que copia
// os valores para o channel de saída. Usa WaitGroup para fechar
// o channel de saída quando todos terminarem.
//
// EXEMPLO DE SAÍDA:
// === Fan-Out / Fan-In ===
// Distribuindo 20 jobs para 5 workers...
//
// [Worker 3] processou 7 → 49 (132ms)
// [Worker 1] processou 2 → 4 (89ms)
// [Worker 5] processou 15 → 225 (201ms)
// ...
//
// Resultados (ordem de conclusão):
// 49, 4, 225, 16, 100, ...
//
// Total: 20 resultados processados
//
// Execute: go run ex_05_fan_out_in.go

package main

func main() {
	// TODO: Implemente aqui
	//
	// 1. Implemente gerador() — produz valores
	// 2. Implemente worker() — recebe de um channel, processa, envia resultado
	// 3. Implemente fanIn() — combina múltiplos channels em um
	// 4. No main: gere dados, crie 5 workers (fan-out), combine com fanIn (fan-in)
	// 5. Consuma e imprima os resultados
}
