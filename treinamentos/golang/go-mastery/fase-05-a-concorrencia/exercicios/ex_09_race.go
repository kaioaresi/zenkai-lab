// Exercício 09 — Encontre e Corrija as Race Conditions
// Dificuldade: Difícil
//
// OBJETIVO:
// O código abaixo tem MÚLTIPLAS race conditions intencionais.
// Sua tarefa é encontrar e corrigir TODAS elas.
//
// COMO TESTAR:
//   go run -race ex_09_race.go
//
// O código DEVE compilar e rodar sem nenhum warning do race detector.
//
// DICAS:
// - Use sync.Mutex ou sync.RWMutex para proteger dados compartilhados
// - Use atomic para contadores simples
// - Use channels para comunicação entre goroutines
// - Existem pelo menos 4 race conditions neste código

package main

import (
	"fmt"
	"sync"
	"time"
)

// BUG 1: contador compartilhado sem proteção
var contador int

// BUG 2: mapa compartilhado sem proteção
var resultados = make(map[int]string)

// BUG 3: slice compartilhado sem proteção
var logs []string

func incrementar(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 1000; i++ {
		// TODO: proteger este acesso
		contador++
	}
}

func escreverMapa(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	// TODO: proteger este acesso
	time.Sleep(time.Duration(id) * time.Millisecond)
	resultados[id] = fmt.Sprintf("resultado-%d", id)
}

func adicionarLog(msg string, wg *sync.WaitGroup) {
	defer wg.Done()
	// TODO: proteger este acesso
	logs = append(logs, msg)
}

// BUG 4: struct com campo compartilhado sem proteção
type Estatisticas struct {
	Total    int
	Sucesso  int
	Falha    int
}

var stats Estatisticas

func registrarSucesso(wg *sync.WaitGroup) {
	defer wg.Done()
	// TODO: proteger estes acessos
	stats.Total++
	stats.Sucesso++
}

func registrarFalha(wg *sync.WaitGroup) {
	defer wg.Done()
	// TODO: proteger estes acessos
	stats.Total++
	stats.Falha++
}

func main() {
	fmt.Println("=== Race Condition Fix ===")
	fmt.Println("Execute com: go run -race ex_09_race.go\n")

	var wg sync.WaitGroup

	// Teste 1: Contador
	fmt.Println("--- Teste 1: Contador ---")
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go incrementar(&wg)
	}
	wg.Wait()
	fmt.Printf("Contador: %d (esperado: 5000)\n\n", contador)

	// Teste 2: Mapa
	fmt.Println("--- Teste 2: Mapa ---")
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go escreverMapa(i, &wg)
	}
	wg.Wait()
	fmt.Printf("Mapa tem %d entradas (esperado: 10)\n\n", len(resultados))

	// Teste 3: Slice
	fmt.Println("--- Teste 3: Slice ---")
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go adicionarLog(fmt.Sprintf("log-%d", i), &wg)
	}
	wg.Wait()
	fmt.Printf("Logs: %d entradas (esperado: 20)\n\n", len(logs))

	// Teste 4: Struct
	fmt.Println("--- Teste 4: Struct ---")
	for i := 0; i < 100; i++ {
		wg.Add(1)
		if i%3 == 0 {
			go registrarFalha(&wg)
		} else {
			go registrarSucesso(&wg)
		}
	}
	wg.Wait()
	fmt.Printf("Stats: Total=%d, Sucesso=%d, Falha=%d\n", stats.Total, stats.Sucesso, stats.Falha)
	fmt.Printf("Esperado: Total=100, Sucesso=66, Falha=34\n\n")

	// TODO: Após corrigir, execute:
	//   go run -race ex_09_race.go
	// Deve rodar sem nenhum "DATA RACE" warning!
	fmt.Println("Se nenhum 'DATA RACE' apareceu, parabéns! Todas as races foram corrigidas.")
}
