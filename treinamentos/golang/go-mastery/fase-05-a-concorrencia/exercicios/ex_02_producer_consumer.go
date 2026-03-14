// Exercício 02 — Producer-Consumer
// Dificuldade: Médio
//
// OBJETIVO:
// Implementar o padrão producer-consumer com:
//
// 1. 3 produtores gerando itens (simulados) e enviando para um channel buffered
// 2. 2 consumidores lendo do channel e processando os itens
// 3. Usar sync.WaitGroup para aguardar todos terminarem
// 4. Exibir qual produtor gerou e qual consumidor processou cada item
//
// REQUISITOS TÉCNICOS:
// - Channel buffered (tamanho 5)
// - 3 goroutines produtoras (cada uma gera 4 itens)
// - 2 goroutines consumidoras
// - sync.WaitGroup para produtores e consumidores separados
// - Fechar o channel quando TODOS os produtores terminarem
// - Consumidores usam range para ler até o channel fechar
// - DEVE passar "go run -race" sem warnings
//
// STRUCTS SUGERIDOS:
//
// type Item struct {
//     ID         int
//     ProducerID int
//     Value      string
//     CreatedAt  time.Time
// }
//
// FUNÇÕES SUGERIDAS:
//
// func producer(id int, items chan<- Item, wg *sync.WaitGroup) { ... }
// func consumer(id int, items <-chan Item, wg *sync.WaitGroup) { ... }
//
// EXEMPLO DE SAÍDA:
// === Producer-Consumer ===
// Iniciando 3 produtores e 2 consumidores...
//
// [Produtor 1] Gerou item 1: "produto-1-1"
// [Consumidor 2] Processou item 1 do Produtor 1 (levou 123ms)
// [Produtor 2] Gerou item 2: "produto-2-1"
// [Produtor 3] Gerou item 3: "produto-3-1"
// [Consumidor 1] Processou item 2 do Produtor 2 (levou 89ms)
// ...
//
// === Resumo ===
// Total produzido: 12 itens
// Total consumido: 12 itens
//
// Execute: go run ex_02_producer_consumer.go

package main

func main() {
	// TODO: Implemente aqui
	//
	// 1. Crie o channel buffered de Item
	// 2. Inicie 3 produtores com goroutines
	// 3. Inicie 2 consumidores com goroutines
	// 4. Use WaitGroup separado para produtores
	// 5. Quando produtores terminarem, feche o channel
	// 6. Aguarde consumidores terminarem
	// 7. Exiba resumo
}
