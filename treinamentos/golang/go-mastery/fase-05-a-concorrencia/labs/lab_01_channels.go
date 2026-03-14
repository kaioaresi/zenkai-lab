// Lab 01 — Channels
// Objetivo: Entender channels unbuffered, buffered e direcionais
//
// Execute: go run lab_01_channels.go

package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== Channels ===\n")

	// ============================================================
	// 1. Channel UNBUFFERED (síncrono)
	// ============================================================
	fmt.Println("--- Unbuffered Channel ---")

	ch := make(chan string) // Sem buffer

	go func() {
		fmt.Println("  Goroutine: preparando mensagem...")
		time.Sleep(200 * time.Millisecond)
		ch <- "Hello from goroutine!" // Bloqueia até alguém ler
		fmt.Println("  Goroutine: mensagem enviada!")
	}()

	fmt.Println("  Main: esperando mensagem...")
	msg := <-ch // Bloqueia até alguém enviar
	fmt.Printf("  Main: recebeu: %q\n\n", msg)

	// ============================================================
	// 2. Channel BUFFERED (assíncrono)
	// ============================================================
	fmt.Println("--- Buffered Channel ---")

	buffered := make(chan int, 3) // Buffer de 3 elementos

	// Enviar SEM bloquear (buffer tem espaço)
	buffered <- 10
	buffered <- 20
	buffered <- 30
	fmt.Printf("  Enviou 3 valores, len=%d, cap=%d\n", len(buffered), cap(buffered))

	// buffered <- 40 ← BLOQUEARIA! Buffer cheio

	// Receber
	fmt.Printf("  Recebeu: %d\n", <-buffered)
	fmt.Printf("  Recebeu: %d\n", <-buffered)
	fmt.Printf("  Recebeu: %d\n\n", <-buffered)

	// ============================================================
	// 3. Channel DIRECIONAL (type safety)
	// ============================================================
	fmt.Println("--- Channels Direcionais ---")

	numeros := make(chan int, 10)

	// Produtor: só envia (chan<-)
	go produtor(numeros)

	// Consumidor: só recebe (<-chan)
	consumidor(numeros)

	// ============================================================
	// 4. RANGE sobre channel
	// ============================================================
	fmt.Println("\n--- Range sobre Channel ---")

	gerador := make(chan int)
	go func() {
		for i := 1; i <= 5; i++ {
			gerador <- i * i // Envia quadrados
		}
		close(gerador) // IMPORTANTE: fechar para range terminar!
	}()

	// range itera até o channel ser fechado
	for valor := range gerador {
		fmt.Printf("  Quadrado: %d\n", valor)
	}

	// ============================================================
	// 5. Verificar se channel foi fechado
	// ============================================================
	fmt.Println("\n--- Verificar Channel Fechado ---")

	ch2 := make(chan string, 2)
	ch2 <- "primeiro"
	ch2 <- "segundo"
	close(ch2)

	// Comma ok pattern
	for {
		valor, ok := <-ch2
		if !ok {
			fmt.Println("  Channel fechado!")
			break
		}
		fmt.Printf("  Valor: %s (ok=%t)\n", valor, ok)
	}
}

// produtor só pode ENVIAR no channel
func produtor(out chan<- int) {
	for i := 1; i <= 5; i++ {
		out <- i
	}
	close(out) // Produtor fecha quando termina
}

// consumidor só pode RECEBER do channel
func consumidor(in <-chan int) {
	for n := range in {
		fmt.Printf("  Consumiu: %d\n", n)
	}
}
