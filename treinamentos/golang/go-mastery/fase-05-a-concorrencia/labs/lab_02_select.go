// Lab 02 — Select Statement
// Objetivo: Entender o select para multiplexação de channels
// O select é como um switch para channels — espera o primeiro que estiver pronto.
//
// Execute: go run lab_02_select.go

package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("=== Select Statement ===\n")

	// ============================================================
	// 1. Select BÁSICO — múltiplos channels
	// ============================================================
	fmt.Println("--- Select Básico ---")

	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "mensagem do channel 1"
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "mensagem do channel 2"
	}()

	// select espera o PRIMEIRO channel que estiver pronto
	// Se ambos estiverem prontos ao mesmo tempo, escolhe aleatoriamente
	for i := 0; i < 2; i++ {
		select {
		case msg := <-ch1:
			fmt.Printf("  Recebeu de ch1: %s\n", msg)
		case msg := <-ch2:
			fmt.Printf("  Recebeu de ch2: %s\n", msg)
		}
	}

	// ============================================================
	// 2. Select com TIMEOUT — time.After
	// ============================================================
	fmt.Println("\n--- Select com Timeout ---")

	lento := make(chan string)

	go func() {
		// Simula operação que demora 2 segundos
		time.Sleep(2 * time.Second)
		lento <- "resposta lenta"
	}()

	select {
	case msg := <-lento:
		fmt.Printf("  Recebeu: %s\n", msg)
	case <-time.After(500 * time.Millisecond):
		// time.After retorna um channel que recebe após a duração
		fmt.Println("  TIMEOUT! Operação demorou demais (> 500ms)")
	}

	// ============================================================
	// 3. Select com DEFAULT — não-bloqueante
	// ============================================================
	fmt.Println("\n--- Select com Default (Non-Blocking) ---")

	rapido := make(chan string, 1)

	// Tentativa 1: channel vazio → cai no default
	select {
	case msg := <-rapido:
		fmt.Printf("  Recebeu: %s\n", msg)
	default:
		fmt.Println("  Nenhuma mensagem disponível (non-blocking)")
	}

	// Envia algo e tenta de novo
	rapido <- "dados prontos"

	// Tentativa 2: channel tem dados → recebe
	select {
	case msg := <-rapido:
		fmt.Printf("  Recebeu: %s\n", msg)
	default:
		fmt.Println("  Nenhuma mensagem disponível")
	}

	// Envio non-blocking (útil quando channel pode estar cheio)
	cheio := make(chan int, 1)
	cheio <- 42 // Preenche o buffer

	select {
	case cheio <- 99:
		fmt.Println("  Enviou 99 com sucesso")
	default:
		fmt.Println("  Channel cheio! Envio descartado (non-blocking)")
	}

	// ============================================================
	// 4. Select em LOOP — padrão Hub (como WebSocket Hub)
	// ============================================================
	fmt.Println("\n--- Select em Loop (Hub Pattern) ---")

	// Simula um hub que recebe eventos de múltiplas fontes
	// Similar ao padrão usado em WebSocket hubs do infra-vision-analyzer
	mensagens := make(chan string, 5)
	registros := make(chan string, 5)
	erros := make(chan error, 5)
	done := make(chan struct{}) // Channel para sinalizar shutdown

	// Simula fontes de eventos
	go func() {
		msgs := []string{"login:user1", "ação:user2", "logout:user3"}
		for _, m := range msgs {
			time.Sleep(time.Duration(rand.Intn(150)+50) * time.Millisecond)
			mensagens <- m
		}
	}()

	go func() {
		regs := []string{"novo:client-A", "novo:client-B"}
		for _, r := range regs {
			time.Sleep(time.Duration(rand.Intn(200)+100) * time.Millisecond)
			registros <- r
		}
	}()

	// Após 1 segundo, sinaliza shutdown
	go func() {
		time.Sleep(1 * time.Second)
		close(done) // Fechar o channel faz <-done retornar imediatamente
	}()

	// Loop do Hub — processa eventos até receber done
	contadorEventos := 0
loop:
	for {
		select {
		case msg := <-mensagens:
			contadorEventos++
			fmt.Printf("  [Hub] Mensagem: %s\n", msg)

		case reg := <-registros:
			contadorEventos++
			fmt.Printf("  [Hub] Registro: %s\n", reg)

		case err := <-erros:
			contadorEventos++
			fmt.Printf("  [Hub] ERRO: %v\n", err)

		case <-done:
			// done channel fechado → hora de parar
			fmt.Printf("  [Hub] Shutdown! Processou %d eventos\n", contadorEventos)
			break loop // break rotulado para sair do for, não do select
		}
	}

	// ============================================================
	// 5. Done channel para GRACEFUL SHUTDOWN
	// ============================================================
	fmt.Println("\n--- Done Channel (Graceful Shutdown) ---")

	quit := make(chan struct{})
	resultados := make(chan int)

	// Worker que respeita done channel
	go func() {
		defer close(resultados)
		for i := 1; ; i++ {
			select {
			case <-quit:
				fmt.Printf("  Worker: recebeu sinal de parada após %d iterações\n", i-1)
				return
			case resultados <- i * i:
				time.Sleep(100 * time.Millisecond)
			}
		}
	}()

	// Recebe alguns resultados e depois para
	for i := 0; i < 5; i++ {
		val, ok := <-resultados
		if ok {
			fmt.Printf("  Resultado: %d\n", val)
		}
	}

	// Sinaliza parada
	close(quit)
	time.Sleep(50 * time.Millisecond) // Dá tempo do worker imprimir

	fmt.Println("\n✓ Todos os padrões de select demonstrados!")
}
