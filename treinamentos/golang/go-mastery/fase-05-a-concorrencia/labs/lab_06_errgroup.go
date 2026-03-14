// Lab 06 — errgroup (golang.org/x/sync/errgroup)
// Objetivo: Dominar errgroup para concorrência com tratamento de erros integrado
// WaitGroup é como um grupo de operários que você conta na saída — mas se um
// deles se machuca, ninguém avisa ninguém. errgroup é o mesmo grupo, mas agora
// com um supervisor: se qualquer operário reportar um problema, o supervisor
// pode cancelar todo o resto e reportar o primeiro erro. É WaitGroup + erros +
// cancelamento automático — tudo em um pacote só.
//
// Execute: go run lab_06_errgroup.go
// Requer: go get golang.org/x/sync

package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

// ============================================================
// 1. errgroup.Group — o básico: Go() e Wait()
// ============================================================
// errgroup.Group é como sync.WaitGroup, mas cada goroutine pode
// retornar um erro. Wait() retorna o PRIMEIRO erro encontrado.
func exemploBasico() {
	fmt.Println("--- 1. errgroup Básico: Go() e Wait() ---")

	var g errgroup.Group

	// Cada chamada g.Go() lança uma goroutine e rastreia seu erro
	// Diferente de WaitGroup: não precisa de Add/Done manual!
	g.Go(func() error {
		fmt.Println("  [Tarefa 1] Processando...")
		time.Sleep(100 * time.Millisecond)
		fmt.Println("  [Tarefa 1] Concluída com sucesso")
		return nil // Sem erro
	})

	g.Go(func() error {
		fmt.Println("  [Tarefa 2] Processando...")
		time.Sleep(150 * time.Millisecond)
		fmt.Println("  [Tarefa 2] Concluída com sucesso")
		return nil
	})

	g.Go(func() error {
		fmt.Println("  [Tarefa 3] Processando...")
		time.Sleep(80 * time.Millisecond)
		// Simula um erro
		return fmt.Errorf("tarefa 3 falhou: conexão recusada")
	})

	// Wait() espera TODAS as goroutines terminarem e retorna o PRIMEIRO erro
	if err := g.Wait(); err != nil {
		fmt.Printf("  Erro capturado: %v\n", err)
	} else {
		fmt.Println("  Todas as tarefas concluídas com sucesso!")
	}
	// IMPORTANTE: Wait() sempre espera TODAS terminarem, mesmo se uma errar.
	// O erro retornado é o primeiro que ocorreu (ordem não determinística).
}

// ============================================================
// 2. errgroup.WithContext — cancelamento automático no primeiro erro
// ============================================================
// Quando uma goroutine falha, o context é cancelado automaticamente.
// Isso permite que as outras goroutines detectem o cancelamento via
// ctx.Done() e parem de trabalhar — evita desperdício de recursos.
func exemploWithContext() {
	fmt.Println("\n--- 2. errgroup.WithContext — Cancelamento Automático ---")

	g, ctx := errgroup.WithContext(context.Background())

	// Tarefa longa que verifica cancelamento
	g.Go(func() error {
		for i := 1; i <= 10; i++ {
			select {
			case <-ctx.Done():
				fmt.Printf("  [Longa] Cancelada na iteração %d: %v\n", i, ctx.Err())
				return ctx.Err()
			default:
				fmt.Printf("  [Longa] Iteração %d/10...\n", i)
				time.Sleep(100 * time.Millisecond)
			}
		}
		return nil
	})

	// Tarefa que falha rapidamente — cancela o context para todas as outras
	g.Go(func() error {
		time.Sleep(250 * time.Millisecond)
		fmt.Println("  [Rápida] Falhando agora!")
		return fmt.Errorf("erro crítico na tarefa rápida")
	})

	if err := g.Wait(); err != nil {
		fmt.Printf("  Resultado: %v\n", err)
		fmt.Println("  (A tarefa longa foi cancelada automaticamente!)")
	}
}

// ============================================================
// 3. errgroup.SetLimit — concorrência limitada (bounded)
// ============================================================
// SetLimit controla quantas goroutines rodam simultaneamente.
// É como um semáforo: no máximo N goroutines ativas ao mesmo tempo.
// Sem SetLimit, Go() lança imediatamente. Com SetLimit, Go() pode
// bloquear até que um slot fique disponível.
func exemploSetLimit() {
	fmt.Println("\n--- 3. errgroup.SetLimit — Concorrência Limitada ---")

	var g errgroup.Group
	g.SetLimit(3) // Máximo 3 goroutines simultâneas

	for i := 1; i <= 9; i++ {
		i := i // Captura da variável de loop
		g.Go(func() error {
			fmt.Printf("  [Worker %d] Iniciando (max 3 simultâneos)...\n", i)
			time.Sleep(200 * time.Millisecond)
			fmt.Printf("  [Worker %d] Concluído\n", i)
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		fmt.Printf("  Erro: %v\n", err)
	} else {
		fmt.Println("  Todos os 9 workers concluídos (max 3 por vez)")
	}
}

// ============================================================
// 4. Comparação: WaitGroup + erros manual vs errgroup
// ============================================================
// Veja como errgroup simplifica drasticamente o código!
func comparacaoWaitGroupVsErrgroup() {
	fmt.Println("\n--- 4. Comparação: WaitGroup vs errgroup ---")

	urls := []string{
		"https://httpbin.org/status/200",
		"https://httpbin.org/status/500",
		"https://httpbin.org/status/200",
	}

	// ----- JEITO ANTIGO: WaitGroup + coleta manual de erros -----
	fmt.Println("\n  [WaitGroup + mutex] Código verboso:")
	{
		var wg sync.WaitGroup
		var mu sync.Mutex
		var errs []error

		for _, url := range urls {
			wg.Add(1)
			go func(u string) {
				defer wg.Done()
				// Simula HTTP GET
				time.Sleep(50 * time.Millisecond)
				if u == "https://httpbin.org/status/500" {
					mu.Lock()
					errs = append(errs, fmt.Errorf("HTTP 500 de %s", u))
					mu.Unlock()
					return
				}
				fmt.Printf("    GET %s → 200 OK\n", u)
			}(url)
		}

		wg.Wait()

		if len(errs) > 0 {
			fmt.Printf("    Erros coletados: %v\n", errs)
		}
	}
	// 10 linhas de boilerplate: Add, Done, Mutex, slice de erros...

	// ----- JEITO NOVO: errgroup -----
	fmt.Println("\n  [errgroup] Código limpo:")
	{
		var g errgroup.Group

		for _, url := range urls {
			url := url
			g.Go(func() error {
				time.Sleep(50 * time.Millisecond)
				if url == "https://httpbin.org/status/500" {
					return fmt.Errorf("HTTP 500 de %s", url)
				}
				fmt.Printf("    GET %s → 200 OK\n", url)
				return nil
			})
		}

		if err := g.Wait(); err != nil {
			fmt.Printf("    Primeiro erro: %v\n", err)
		}
	}
	// Sem Add, sem Done, sem Mutex, sem slice. Apenas Go() e Wait().
}

// ============================================================
// 5. Exemplo real: HTTP fetches paralelos com errgroup
// ============================================================
// Cenário comum em microserviços: buscar dados de múltiplas APIs
// em paralelo, cancelar tudo se qualquer uma falhar.
func exemploHTTPFetches() {
	fmt.Println("\n--- 5. Exemplo Real: HTTP Fetches Paralelos ---")

	// URLs reais para demonstração (usamos httpbin para simular)
	endpoints := []string{
		"https://httpbin.org/delay/0",
		"https://httpbin.org/get",
		"https://httpbin.org/headers",
	}

	// Criar errgroup com context — se um fetch falhar, cancela os outros
	g, ctx := errgroup.WithContext(context.Background())

	// Limitar a 2 fetches simultâneos (respeitar rate limits da API)
	g.SetLimit(2)

	// Coletar resultados thread-safe
	type fetchResult struct {
		URL    string
		Status int
	}
	var mu sync.Mutex
	var results []fetchResult

	for _, endpoint := range endpoints {
		endpoint := endpoint // Captura
		g.Go(func() error {
			// Criar request com context para propagação de cancelamento
			req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
			if err != nil {
				return fmt.Errorf("erro criando request para %s: %w", endpoint, err)
			}

			// Timeout individual por request
			client := &http.Client{Timeout: 5 * time.Second}
			resp, err := client.Do(req)
			if err != nil {
				return fmt.Errorf("erro no GET %s: %w", endpoint, err)
			}
			defer resp.Body.Close()

			if resp.StatusCode >= 400 {
				return fmt.Errorf("HTTP %d de %s", resp.StatusCode, endpoint)
			}

			mu.Lock()
			results = append(results, fetchResult{URL: endpoint, Status: resp.StatusCode})
			mu.Unlock()

			fmt.Printf("  GET %s → %d\n", endpoint, resp.StatusCode)
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		fmt.Printf("  Fetch falhou: %v\n", err)
	} else {
		fmt.Printf("  Todos os %d fetches concluídos com sucesso!\n", len(results))
	}
}

// ============================================================
// 6. Padrão avançado: errgroup + coleta de TODOS os erros
// ============================================================
// errgroup.Wait() retorna apenas o PRIMEIRO erro. Se você precisa
// de TODOS os erros, combine errgroup com coleta manual.
func exemploColetaTodosErros() {
	fmt.Println("\n--- 6. Coletando TODOS os erros (padrão avançado) ---")

	tarefas := []struct {
		nome string
		falha bool
	}{
		{"backup-db", false},
		{"sync-cache", true},
		{"notify-users", false},
		{"update-index", true},
		{"cleanup-tmp", false},
	}

	var g errgroup.Group
	var mu sync.Mutex
	var todosErros []error

	for _, t := range tarefas {
		t := t
		g.Go(func() error {
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			if t.falha {
				err := fmt.Errorf("%s: falhou", t.nome)
				mu.Lock()
				todosErros = append(todosErros, err)
				mu.Unlock()
				return err
			}
			fmt.Printf("  [%s] OK\n", t.nome)
			return nil
		})
	}

	// Wait() retorna o primeiro erro
	firstErr := g.Wait()

	if firstErr != nil {
		fmt.Printf("  Primeiro erro (de Wait): %v\n", firstErr)
		fmt.Printf("  Total de erros coletados: %d\n", len(todosErros))
		combined := errors.Join(todosErros...)
		fmt.Printf("  Todos os erros: %v\n", combined)
	}
}

func main() {
	fmt.Println("=== Lab 06: errgroup (golang.org/x/sync/errgroup) ===\n")

	// 1. Básico: Go() e Wait()
	exemploBasico()

	// 2. WithContext: cancelamento automático
	exemploWithContext()

	// 3. SetLimit: concorrência limitada
	exemploSetLimit()

	// 4. Comparação com WaitGroup
	comparacaoWaitGroupVsErrgroup()

	// 5. Exemplo real: HTTP fetches
	// (descomente se tiver acesso à internet)
	// exemploHTTPFetches()
	fmt.Println("\n--- 5. HTTP Fetches (descomente exemploHTTPFetches() para testar) ---")
	fmt.Println("  Descomentado: usa httpbin.org para demonstrar fetches reais")

	// 6. Coleta de todos os erros
	exemploColetaTodosErros()

	fmt.Println("\n=== Resumo de boas práticas ===")
	fmt.Println("  1. Use errgroup em vez de WaitGroup quando goroutines podem falhar")
	fmt.Println("  2. Use WithContext quando o erro de uma goroutine deve cancelar as outras")
	fmt.Println("  3. Use SetLimit para controlar concorrência (ex: rate limiting)")
	fmt.Println("  4. errgroup.Wait() retorna apenas o PRIMEIRO erro")
	fmt.Println("  5. Para coletar TODOS os erros, combine errgroup com mutex + slice")
	fmt.Println("  6. Sempre verifique ctx.Done() em goroutines longas com WithContext")
}
