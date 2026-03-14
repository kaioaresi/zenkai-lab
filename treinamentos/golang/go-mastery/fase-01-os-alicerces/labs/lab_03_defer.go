// Lab 03 — Defer, Panic e Recover em Go
// Objetivo: Entender defer (LIFO), cleanup patterns, panic/recover
//
// Execute: go run lab_03_defer.go

package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// ============================================================
// 1. DEFER — Ordem LIFO (Last In, First Out)
// ============================================================

func demonstrarOrdemDefer() {
	fmt.Println("--- 1. Ordem Defer (LIFO) ---")

	fmt.Println("  Registrando defers...")
	defer fmt.Println("  defer 1 (primeiro registrado, último executado)")
	defer fmt.Println("  defer 2")
	defer fmt.Println("  defer 3 (último registrado, primeiro executado)")

	fmt.Println("  Fim da função")
	fmt.Println("  (agora os defers executam em ordem reversa:)")
}

// ============================================================
// 2. DEFER PARA LIMPEZA DE RECURSOS (file cleanup)
// ============================================================

func demonstrarCleanup() {
	fmt.Println("\n--- 2. Defer para Cleanup ---")

	// Criar arquivo temporário
	tmpFile := "/tmp/go_lab_defer_test.txt"
	f, err := os.Create(tmpFile)
	if err != nil {
		fmt.Printf("  Erro ao criar arquivo: %v\n", err)
		return
	}
	// PADRÃO: abrir recurso → defer fechar IMEDIATAMENTE
	defer func() {
		f.Close()
		os.Remove(tmpFile) // limpar arquivo temporário
		fmt.Println("  [defer] Arquivo fechado e removido")
	}()

	// Usar o arquivo normalmente
	f.WriteString("Hello from Go defer lab!\n")
	fmt.Printf("  Arquivo criado: %s\n", tmpFile)

	// Verificar que o arquivo existe
	info, err := os.Stat(tmpFile)
	if err == nil {
		fmt.Printf("  Tamanho: %d bytes\n", info.Size())
	}

	fmt.Println("  Saindo da função (defer vai limpar)...")
}

// ============================================================
// 3. DEFER PARA MEDIR TEMPO DE EXECUÇÃO
// ============================================================

// medirTempo retorna uma função que, quando chamada via defer,
// calcula e imprime a duração
func medirTempo(nome string) func() {
	inicio := time.Now()
	fmt.Printf("  [timer] %s: iniciando...\n", nome)
	return func() {
		duracao := time.Since(inicio)
		fmt.Printf("  [timer] %s: concluído em %v\n", nome, duracao)
	}
}

func operacaoLenta() {
	defer medirTempo("operacaoLenta")()
	// ↑ Note o () no final! Isso invoca medirTempo imediatamente
	// mas a função RETORNADA é que fica no defer

	// Simular trabalho
	time.Sleep(100 * time.Millisecond)
	fmt.Println("  Processando...")
	time.Sleep(50 * time.Millisecond)
}

func demonstrarMedicaoTempo() {
	fmt.Println("\n--- 3. Defer para Medir Tempo ---")
	operacaoLenta()
}

// ============================================================
// 4. DEFER E VALORES CAPTURADOS
// ============================================================

func demonstrarCaptura() {
	fmt.Println("\n--- 4. Defer e Valores Capturados ---")

	// Valor capturado NO MOMENTO do defer (por argumento)
	x := 10
	defer fmt.Printf("  Capturado por argumento: x=%d (valor no momento do defer)\n", x)
	x = 20
	fmt.Printf("  x atual: %d\n", x)

	// Valor capturado por referência (closure)
	y := 100
	defer func() {
		fmt.Printf("  Capturado por closure: y=%d (valor no momento da execução)\n", y)
	}()
	y = 200
	fmt.Printf("  y atual: %d\n", y)
}

// ============================================================
// 5. PANIC E RECOVER
// ============================================================

// funcaoArriscada simula um panic
func funcaoArriscada() {
	fmt.Println("  Entrando em funcaoArriscada...")
	panic("algo deu muito errado!")
	// Código após panic NUNCA executa (mas defers sim!)
}

// funcaoSegura usa recover para capturar panics
func funcaoSegura() {
	// recover DEVE estar em um defer para funcionar
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  [recover] Panic capturado: %v\n", r)
			fmt.Println("  [recover] Programa continua normalmente!")
		}
	}()

	funcaoArriscada()
	fmt.Println("  Esta linha nunca executa") // panic interrompe
}

func demonstrarPanicRecover() {
	fmt.Println("\n--- 5. Panic e Recover ---")

	// Sem recover, panic mata o programa.
	// Com recover em defer, podemos capturar e continuar.
	funcaoSegura()

	// Programa continua após recover
	fmt.Println("  Programa segue após o recover!")
}

// ============================================================
// 6. PADRÃO: safeGo — goroutine que não crasha o programa
// ============================================================

func safeExecute(nome string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  [safeExecute] %s falhou: %v\n", nome, r)
		}
	}()
	fn()
}

func demonstrarSafeExecute() {
	fmt.Println("\n--- 6. Padrão SafeExecute ---")

	safeExecute("tarefa1", func() {
		fmt.Println("  tarefa1: executou com sucesso")
	})

	safeExecute("tarefa2", func() {
		panic("tarefa2 explodiu!")
	})

	safeExecute("tarefa3", func() {
		fmt.Println("  tarefa3: executou mesmo após tarefa2 falhar")
	})
}

// ============================================================
// 7. DEFER COM LOOP (cuidado!)
// ============================================================

func demonstrarDeferLoop() {
	fmt.Println("\n--- 7. Defer com Loop (cuidado!) ---")

	// ERRADO: defers acumulam até o fim da função (vazamento de recursos)
	fmt.Println("  Exemplo ruim (defer em loop acumula):")
	fmt.Println("  for _, f := range files { defer f.Close() } // NÃO FAÇA!")

	// CORRETO: usar função auxiliar para limitar escopo do defer
	fmt.Println("  Correto: usar função auxiliar:")
	processarArquivo := func(nome string) error {
		fmt.Printf("    processando %s... ", nome)
		// f, err := os.Open(nome)
		// defer f.Close() // fecha ao sair DESTA função
		fmt.Println("ok (defer fecha aqui)")
		return nil
	}

	arquivos := []string{"config.yaml", "data.json", "log.txt"}
	for _, arq := range arquivos {
		if err := processarArquivo(arq); err != nil {
			fmt.Printf("    erro: %v\n", err)
		}
	}
}

func main() {
	fmt.Println("=== Defer, Panic e Recover em Go ===\n")

	demonstrarOrdemDefer()
	demonstrarCleanup()
	demonstrarMedicaoTempo()
	demonstrarCaptura()
	demonstrarPanicRecover()
	demonstrarSafeExecute()
	demonstrarDeferLoop()

	fmt.Println("\n" + strings.Repeat("─", 55))
	fmt.Println("Lição: defer é LIFO — use para cleanup de recursos.")
	fmt.Println("panic/recover é para erros IRRECUPERÁVEIS (não para fluxo normal).")
	fmt.Println("Padrão: abrir recurso → defer fechar IMEDIATAMENTE.")
}
