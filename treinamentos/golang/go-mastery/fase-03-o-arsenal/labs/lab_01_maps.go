// Lab 01 — Maps em Go
// Objetivo: Dominar maps — tabelas hash nativas de Go
// Criação, CRUD, comma ok, iteração, maps como sets, contagem de frequência
//
// Execute: go run lab_01_maps.go

package main

import (
	"fmt"
	"sort"
	"strings"
)

func main() {
	fmt.Println("=== Maps em Go ===\n")

	// ============================================================
	// 1. CRIAÇÃO: make e literal
	// ============================================================

	fmt.Println("--- 1. Criação de Maps ---")

	// Com make
	idades := make(map[string]int)
	idades["Alice"] = 30
	idades["Bob"] = 25
	fmt.Printf("  make:    %v\n", idades)

	// Literal
	capitais := map[string]string{
		"Brasil":    "Brasília",
		"Argentina": "Buenos Aires",
		"Chile":     "Santiago",
	}
	fmt.Printf("  literal: %v\n", capitais)

	// Map nil — leitura OK, escrita PANIC
	var nilMap map[string]int
	fmt.Printf("  nil map: %v (isNil=%t, len=%d)\n", nilMap, nilMap == nil, len(nilMap))
	// nilMap["x"] = 1  // PANIC: assignment to entry in nil map

	// ============================================================
	// 2. CRUD — Create, Read, Update, Delete
	// ============================================================

	fmt.Println("\n--- 2. Operações CRUD ---")

	users := map[string]int{
		"alice": 30,
		"bob":   25,
	}

	// Create / Update (mesma sintaxe)
	users["carol"] = 28 // create
	users["bob"] = 26   // update
	fmt.Printf("  Após create/update: %v\n", users)

	// Read
	idade := users["alice"]
	fmt.Printf("  Read alice: %d\n", idade)

	// Read chave inexistente → zero value (não erro!)
	fantasma := users["zzzz"]
	fmt.Printf("  Read inexistente: %d (zero value, não erro!)\n", fantasma)

	// Delete
	delete(users, "bob")
	fmt.Printf("  Após delete bob: %v\n", users)

	// Delete chave inexistente — sem erro
	delete(users, "naoexiste")

	// ============================================================
	// 3. COMMA OK PATTERN — Verificar existência
	// ============================================================

	fmt.Println("\n--- 3. Comma Ok Pattern ---")

	scores := map[string]int{"go": 95, "python": 88}

	// Sem comma ok: não sabemos se 0 é valor real ou ausência
	val := scores["java"]
	fmt.Printf("  scores[\"java\"] = %d (é zero value ou existe?)\n", val)

	// Com comma ok: ok indica se a chave existe
	val, ok := scores["java"]
	fmt.Printf("  scores[\"java\"] = %d, ok=%t (NÃO existe)\n", val, ok)

	val, ok = scores["go"]
	fmt.Printf("  scores[\"go\"]   = %d, ok=%t (existe!)\n", val, ok)

	// Padrão idiomático
	if v, exists := scores["python"]; exists {
		fmt.Printf("  Python encontrado: %d\n", v)
	}

	// ============================================================
	// 4. ITERAÇÃO — Ordem aleatória!
	// ============================================================

	fmt.Println("\n--- 4. Iteração (ordem aleatória!) ---")

	langs := map[string]int{"Go": 2009, "Rust": 2010, "Python": 1991, "Java": 1995}

	// Range — ordem é ALEATÓRIA por design (segurança)
	fmt.Println("  Iteração 1:")
	for k, v := range langs {
		fmt.Printf("    %s: %d\n", k, v)
	}

	// Para ordem determinística: ordenar as chaves
	fmt.Println("  Iteração ordenada:")
	keys := make([]string, 0, len(langs))
	for k := range langs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("    %s: %d\n", k, langs[k])
	}

	// ============================================================
	// 5. MAPS ANINHADOS
	// ============================================================

	fmt.Println("\n--- 5. Maps Aninhados ---")

	// Map de maps
	alunos := map[string]map[string]float64{
		"Alice": {"math": 9.5, "go": 10.0},
		"Bob":   {"math": 7.0, "go": 8.5},
	}

	for nome, notas := range alunos {
		fmt.Printf("  %s: %v\n", nome, notas)
	}

	// Cuidado: inner map precisa ser inicializado!
	alunos["Carol"] = map[string]float64{} // Inicializar primeiro!
	alunos["Carol"]["go"] = 9.0
	fmt.Printf("  Carol adicionada: %v\n", alunos["Carol"])

	// ============================================================
	// 6. MAP COMO SET
	// ============================================================

	fmt.Println("\n--- 6. Map como Set ---")

	// Go não tem set nativo — use map[T]bool ou map[T]struct{}
	// struct{} ocupa 0 bytes (mais eficiente)
	visitados := map[string]struct{}{}

	// Adicionar
	visitados["pagina1"] = struct{}{}
	visitados["pagina2"] = struct{}{}
	visitados["pagina1"] = struct{}{} // duplicata ignorada

	// Verificar pertinência
	if _, existe := visitados["pagina1"]; existe {
		fmt.Println("  pagina1 já foi visitada")
	}
	if _, existe := visitados["pagina3"]; !existe {
		fmt.Println("  pagina3 NÃO foi visitada")
	}

	fmt.Printf("  Total visitados: %d\n", len(visitados))

	// Alternativa com map[T]bool (mais legível)
	tags := map[string]bool{}
	tags["go"] = true
	tags["concurrency"] = true
	if tags["go"] {
		fmt.Println("  Tag 'go' presente (com bool)")
	}

	// ============================================================
	// 7. CONTAGEM DE FREQUÊNCIA DE PALAVRAS
	// ============================================================

	fmt.Println("\n--- 7. Contagem de Frequência ---")

	texto := "go é simples go é rápido go é concorrente go é go"
	palavras := strings.Fields(texto)

	freq := make(map[string]int)
	for _, p := range palavras {
		freq[p]++ // zero value de int é 0, então incremento funciona direto
	}

	// Ordenar por frequência (decrescente)
	type par struct {
		palavra string
		contagem int
	}
	pares := make([]par, 0, len(freq))
	for k, v := range freq {
		pares = append(pares, par{k, v})
	}
	sort.Slice(pares, func(i, j int) bool {
		return pares[i].contagem > pares[j].contagem
	})

	for _, p := range pares {
		barra := strings.Repeat("█", p.contagem)
		fmt.Printf("  %-12s %2d %s\n", p.palavra, p.contagem, barra)
	}

	// ============================================================
	// 8. MAPS COM STRUCTS COMO VALUE
	// ============================================================

	fmt.Println("\n--- 8. Maps com Structs ---")

	type Pessoa struct {
		Nome  string
		Idade int
	}

	cadastro := map[string]Pessoa{
		"001": {Nome: "Alice", Idade: 30},
		"002": {Nome: "Bob", Idade: 25},
	}

	// NÃO pode modificar campo de struct dentro do map diretamente
	// cadastro["001"].Idade = 31  // ERRO de compilação!

	// Solução: copiar, modificar, reatribuir
	p := cadastro["001"]
	p.Idade = 31
	cadastro["001"] = p
	fmt.Printf("  Alice atualizada: %+v\n", cadastro["001"])

	// Ou usar map de ponteiros
	cadastro2 := map[string]*Pessoa{
		"001": {Nome: "Carol", Idade: 28},
	}
	cadastro2["001"].Idade = 29 // Funciona com ponteiro!
	fmt.Printf("  Carol (ponteiro): %+v\n", cadastro2["001"])

	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("Lição: Maps são referências (como slices).")
	fmt.Println("Sempre use comma ok para verificar existência.")
	fmt.Println("Iteração é aleatória — ordene as chaves se necessário.")
}
