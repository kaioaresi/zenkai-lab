/*
DESAFIO 5: Chaos Monkey - Testando Resiliencia (Go)
====================================================
Implemente um Chaos Monkey que injeta falhas aleatorias no sistema
e meca como ele se comporta.

Inspirado no Chaos Monkey da Netflix:
"A melhor forma de ter certeza de que seu sistema sobrevive a falhas
 e causar falhas de proposito, regularmente, em producao."

Feynman: "Nao importa quao bonita e sua teoria.
          Se ela nao sobrevive ao teste, esta errada."
*/
package main

import (
	"fmt"
	"strings"
)

// ========================================
// TIPOS DE CAOS
// ========================================

// FalhaInjetada registra uma falha injetada pelo ChaosMonkey.
type FalhaInjetada struct {
	Tipo       string
	Descricao  string
	Sobreviveu bool
}

// ChaosMonkey injeta falhas aleatorias no sistema para testar resiliencia.
//
// TODO: Implemente os metodos abaixo.
type ChaosMonkey struct {
	Intensidade     float64 // Probabilidade de injetar uma falha (0.0 a 1.0)
	FalhasInjetadas []FalhaInjetada
	Log             []string
}

func NovoChaosMonkey(intensidade float64) *ChaosMonkey {
	return &ChaosMonkey{
		Intensidade:     intensidade,
		FalhasInjetadas: []FalhaInjetada{},
		Log:             []string{},
	}
}

// MatarModelo simula a morte de um modelo LLM.
// Aumente a taxa de falha para 1.0 (100%).
//
// TODO: Implemente
// Dica: modelo.TaxaFalha = 1.0
//
// Nota: O parametro 'modelo' e do tipo *LLMSimulado do lab_05.
// Para compilar separadamente, crie a struct ou importe do lab_05.
func (c *ChaosMonkey) MatarModelo(modelo interface{}) {
	// TODO: Implemente
}

// InjetarLatencia injeta latencia extra no modelo.
// Multiplique a latencia base pelo fator.
//
// TODO: Implemente
// Dica: modelo.LatenciaBase *= fator
func (c *ChaosMonkey) InjetarLatencia(modelo interface{}, fator float64) {
	// TODO: Implemente
}

// CorromperCheckpoint corrompe o ultimo checkpoint (simula falha de disco).
//
// TODO: Implemente
// Dica: Modifique os dados do ultimo checkpoint para serem invalidos
func (c *ChaosMonkey) CorromperCheckpoint(checkpointManager interface{}) {
	// TODO: Implemente
}

// ParticionarRede simula uma particao de rede: grupoA nao consegue falar com grupoB.
//
// TODO: Implemente
// Dica: Mate todos os modelos do grupoB (TaxaFalha=1.0)
//
//	para simular que estao inacessiveis.
func (c *ChaosMonkey) ParticionarRede(modelos []interface{}, grupoA, grupoB []int) {
	// TODO: Implemente
}

// ExecutarCaos executa uma rodada de caos no pipeline.
//
// TODO: Implemente
//  1. Escolha aleatoriamente qual tipo de caos injetar
//  2. Injete a falha
//  3. Execute o pipeline normalmente
//  4. Registre se o pipeline sobreviveu ou nao
//  5. Retorne estatisticas
func (c *ChaosMonkey) ExecutarCaos(pipeline interface{}) map[string]interface{} {
	// TODO: Implemente
	return nil
}

// Relatorio gera um relatorio das falhas injetadas e resultados.
//
// TODO: Implemente
// Formato sugerido:
//
//	==============================
//	RELATORIO DO CHAOS MONKEY
//	==============================
//	Falhas injetadas: X
//	Pipeline sobreviveu: Y/X (Z%)
//	Tipos de falha:
//	  - MatarModelo: N vezes
//	  - InjetarLatencia: N vezes
//	  - CorromperCheckpoint: N vezes
//	==============================
func (c *ChaosMonkey) Relatorio() string {
	// TODO: Implemente
	return ""
}

// ========================================
// TESTE DE RESILIENCIA
// ========================================

// TesteResiliencia executa N rodadas de caos e mede a taxa de sobrevivencia.
//
// TODO: Implemente
//  1. Crie um ChaosMonkey com intensidade 0.5
//  2. Para cada rodada:
//     a. Injete caos no pipeline
//     b. Tente processar um emprestimo
//     c. Registre sucesso ou falha
//  3. Imprima o relatorio final
//
// Meta: O sistema deve sobreviver a pelo menos 80% das rodadas.
func TesteResiliencia(pipeline interface{}, numRodadas int) {
	// TODO: Implemente
}

// ========================================
// EXECUCAO
// ========================================

func main() {
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("  DESAFIO 5: CHAOS MONKEY (Go)")
	fmt.Println("  Implemente o teste de resiliencia!")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println()
	fmt.Println("  Passos:")
	fmt.Println("  1. Complete os metodos da struct ChaosMonkey")
	fmt.Println("  2. Integre com o PipelineResiliente do Lab 5")
	fmt.Println("  3. Execute TesteResiliencia() e meca a taxa de sobrevivencia")
	fmt.Println("  4. Meta: >= 80% de sobrevivencia com intensidade 0.5")
	fmt.Println()
	fmt.Println("  Dica: Importe as structs do lab_05:")
	fmt.Println("    Mova os arquivos para o mesmo pacote ou crie um modulo Go")
	fmt.Println("    com as structs PipelineResiliente, LLMSimulado, etc.")

	// TODO: Descomente quando implementar
	// pipeline := NovoPipelineResiliente()
	// TesteResiliencia(pipeline, 20)
}
