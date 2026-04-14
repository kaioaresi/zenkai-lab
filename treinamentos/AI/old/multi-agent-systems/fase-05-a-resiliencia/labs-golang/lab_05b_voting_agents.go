/*
LAB 5B: Voting Agents - Consenso por Maioria (Go)
==================================================
3 agentes analisam o mesmo emprestimo independentemente.
A decisao final e por voto majoritario.

Feynman: "Se tres pessoas olham para a mesma coisa e duas concordam,
          a chance de estarem certas e muito maior do que se
          uma pessoa sozinha decidir."
*/
package main

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"time"
)

// ========================================
// AGENTE VOTANTE
// ========================================

type Voto struct {
	Agente        string
	Decisao       string  // "APROVAR" ou "REJEITAR"
	Confianca     float64 // 0.0 a 1.0
	Justificativa string
	TempoMs       float64
}

type AgenteVotante struct {
	Nome           string
	Personalidade  string
	Peso           float64
}

func NovoAgenteVotante(nome, personalidade string, peso float64) *AgenteVotante {
	return &AgenteVotante{
		Nome:          nome,
		Personalidade: personalidade,
		Peso:          peso,
	}
}

func (a *AgenteVotante) Analisar(renda, valor float64, score, prazo int) Voto {
	inicio := time.Now()

	// Cada agente tem uma "personalidade" que influencia a analise
	parcelaEstimada := valor / float64(prazo)
	comprometimento := parcelaEstimada / renda

	var limiarScore float64
	var limiarComprometimento float64

	switch a.Personalidade {
	case "conservador":
		limiarScore = 700
		limiarComprometimento = 0.25
	case "moderado":
		limiarScore = 650
		limiarComprometimento = 0.30
	default: // agressivo
		limiarScore = 600
		limiarComprometimento = 0.35
	}

	// Simula variabilidade do LLM (pequena aleatoriedade)
	variacao := rand.Float64()*100 - 50 // -50 a +50
	scoreAjustado := float64(score) + variacao

	aprovado := scoreAjustado >= limiarScore && comprometimento <= limiarComprometimento

	confianca := (scoreAjustado - 500) / 400 * (1 - comprometimento)
	confianca = math.Min(1.0, math.Max(0.1, confianca))

	decisao := "REJEITAR"
	if aprovado {
		decisao = "APROVAR"
	}

	tempoMs := float64(time.Since(inicio).Microseconds()) / 1000.0

	justificativa := fmt.Sprintf("Score ajustado: %.0f (limiar: %.0f), Comprometimento: %.1f%% (limiar: %.0f%%)",
		scoreAjustado, limiarScore, comprometimento*100, limiarComprometimento*100)

	return Voto{
		Agente:        a.Nome,
		Decisao:       decisao,
		Confianca:     math.Round(confianca*100) / 100,
		Justificativa: justificativa,
		TempoMs:       math.Round(tempoMs*100) / 100,
	}
}

// ========================================
// SISTEMA DE VOTACAO
// ========================================

type ResultadoVotacao struct {
	Decisao      string
	Unanime      bool
	Votos        []map[string]interface{}
	PesoAprovar  float64
	PesoRejeitar float64
}

type SistemaVotacao struct {
	Agentes []*AgenteVotante
}

func NovoSistemaVotacao(agentes []*AgenteVotante) *SistemaVotacao {
	return &SistemaVotacao{Agentes: agentes}
}

func (s *SistemaVotacao) Votar(renda, valor float64, score, prazo int) ResultadoVotacao {
	fmt.Printf("\n  Iniciando votacao com %d agentes...\n", len(s.Agentes))
	fmt.Printf("  Dados: renda=R$%.0f | valor=R$%.0f | score=%d | prazo=%dm\n", renda, valor, score, prazo)
	fmt.Println()

	var votos []Voto

	// Simula execucao paralela (em producao, use goroutines)
	for _, agente := range s.Agentes {
		voto := agente.Analisar(renda, valor, score, prazo)
		votos = append(votos, voto)
		simbolo := "-"
		if voto.Decisao == "APROVAR" {
			simbolo = "+"
		}
		fmt.Printf("  [%s] %-20s -> %-8s (confianca: %.0f%%) | %s\n",
			simbolo, voto.Agente, voto.Decisao, voto.Confianca*100, voto.Justificativa)
	}

	// Contagem ponderada
	pesoAprovar := 0.0
	pesoRejeitar := 0.0
	contagemAprovar := 0
	contagemRejeitar := 0

	for i, voto := range votos {
		if voto.Decisao == "APROVAR" {
			pesoAprovar += voto.Confianca * s.Agentes[i].Peso
			contagemAprovar++
		} else {
			pesoRejeitar += voto.Confianca * s.Agentes[i].Peso
			contagemRejeitar++
		}
	}

	// Maioria simples
	decisaoMaioria := "REJEITAR"
	if contagemAprovar > contagemRejeitar {
		decisaoMaioria = "APROVAR"
	}

	// Consenso unanime?
	decisoes := make(map[string]bool)
	for _, v := range votos {
		decisoes[v.Decisao] = true
	}
	unanime := len(decisoes) == 1

	fmt.Printf("\n  %s\n", strings.Repeat("=", 50))
	fmt.Println("  RESULTADO DA VOTACAO:")
	fmt.Printf("  %s\n", strings.Repeat("=", 50))
	fmt.Printf("  Votos APROVAR:  %d (peso total: %.2f)\n", contagemAprovar, pesoAprovar)
	fmt.Printf("  Votos REJEITAR: %d (peso total: %.2f)\n", contagemRejeitar, pesoRejeitar)
	tipo := "(MAIORIA)"
	if unanime {
		tipo = "(UNANIME)"
	}
	fmt.Printf("  Decisao: %s %s\n", decisaoMaioria, tipo)

	var votosInfo []map[string]interface{}
	for _, v := range votos {
		votosInfo = append(votosInfo, map[string]interface{}{
			"agente":    v.Agente,
			"decisao":   v.Decisao,
			"confianca": v.Confianca,
		})
	}

	return ResultadoVotacao{
		Decisao:      decisaoMaioria,
		Unanime:      unanime,
		Votos:        votosInfo,
		PesoAprovar:  math.Round(pesoAprovar*100) / 100,
		PesoRejeitar: math.Round(pesoRejeitar*100) / 100,
	}
}

// ========================================
// EXECUCAO
// ========================================

func main() {
	rand.Seed(42)

	agentes := []*AgenteVotante{
		NovoAgenteVotante("Agente-Conservador", "conservador", 1.2),
		NovoAgenteVotante("Agente-Moderado", "moderado", 1.0),
		NovoAgenteVotante("Agente-Agressivo", "agressivo", 0.8),
	}

	sistema := NovoSistemaVotacao(agentes)

	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("  LAB 5B: VOTING AGENTS - CONSENSO POR MAIORIA (Go)")
	fmt.Println(strings.Repeat("=", 60))

	type Caso struct {
		Descricao string
		Renda     float64
		Valor     float64
		Score     int
		Prazo     int
	}

	casos := []Caso{
		{"Maria Silva - Boa candidata", 8000, 50000, 720, 36},
		{"Joao Santos - Candidato arriscado", 3500, 80000, 580, 48},
		{"Ana Oliveira - Candidata premium", 15000, 120000, 810, 60},
		{"Carlos Souza - Caso limite", 5000, 40000, 660, 36},
	}

	for _, caso := range casos {
		fmt.Printf("\n%s\n", strings.Repeat("=", 60))
		fmt.Printf("  CASO: %s\n", caso.Descricao)
		fmt.Println(strings.Repeat("=", 60))
		sistema.Votar(caso.Renda, caso.Valor, caso.Score, caso.Prazo)
	}
}
