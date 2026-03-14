// Exercício 04 — Pipeline de 3 Estágios
// Dificuldade: Médio
//
// OBJETIVO:
// Construir um pipeline de 3 estágios conectados por channels:
//
// 1. GERAR: Produzir N números aleatórios entre 1 e 50
// 2. QUADRADO: Elevar cada número ao quadrado
// 3. FILTRAR: Manter apenas os que são > 100
//
// ARQUITETURA:
//   [Gerar] → chan → [Quadrado] → chan → [Filtrar > 100] → chan → [Imprimir]
//
// REQUISITOS TÉCNICOS:
// - Cada estágio é uma goroutine que retorna <-chan int
// - Use close() para sinalizar fim dos dados
// - Use range para consumir os channels
// - O gerador deve usar math/rand para números aleatórios
// - Imprima o fluxo de cada valor pelos estágios
// - DEVE passar "go run -race" sem warnings
//
// FUNÇÕES SUGERIDAS:
//
// func gerar(count int) <-chan int { ... }
// func quadrado(in <-chan int) <-chan int { ... }
// func filtrarMaiores(in <-chan int, limite int) <-chan int { ... }
//
// EXEMPLO DE SAÍDA:
// === Pipeline de 3 Estágios ===
//
// Gerando 20 números aleatórios...
//
// [Gerar]    → 7
// [Quadrado] 7 → 49
// [Filtrar]  49 descartado (≤ 100)
// [Gerar]    → 15
// [Quadrado] 15 → 225
// [Filtrar]  225 ✓ (> 100)
// [Resultado] 225
// ...
//
// === Resumo ===
// Gerados: 20
// Após quadrado: 20
// Após filtro (> 100): 8
// Soma dos resultados: 3452
//
// Execute: go run ex_04_pipeline.go

package main

func main() {
	// TODO: Implemente aqui
	//
	// 1. Implemente gerar() — produz N números aleatórios, fecha o channel
	// 2. Implemente quadrado() — lê do input, eleva ao quadrado, envia
	// 3. Implemente filtrarMaiores() — só deixa passar valores > limite
	// 4. Conecte os estágios no main
	// 5. Consuma o resultado final e exiba estatísticas
}
