// Lab 04 — Operações com Arquivos em Go
// Objetivo: Dominar leitura/escrita de arquivos, bufio, filepath.Walk, os.Stat
//
// Execute: go run lab_04_arquivos.go

package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	fmt.Println("=== Operações com Arquivos em Go ===\n")

	// Criar diretório temporário para os exemplos
	tmpDir, err := os.MkdirTemp("", "lab04_*")
	if err != nil {
		fmt.Printf("Erro ao criar dir temp: %v\n", err)
		return
	}
	defer os.RemoveAll(tmpDir) // Limpar tudo ao final
	fmt.Printf("  Dir temporário: %s\n", tmpDir)

	// ============================================================
	// 1. os.WriteFile / os.ReadFile — Simples e direto
	// ============================================================

	fmt.Println("\n--- 1. WriteFile / ReadFile (simples) ---")

	conteudo := []byte("Olá, Go!\nSegunda linha.\nTerceira linha.\n")
	filePath := filepath.Join(tmpDir, "simples.txt")

	// Escrever arquivo inteiro de uma vez
	err = os.WriteFile(filePath, conteudo, 0644) // 0644 = rw-r--r--
	if err != nil {
		fmt.Printf("  Erro ao escrever: %v\n", err)
		return
	}
	fmt.Printf("  Escrito: %s (%d bytes)\n", filePath, len(conteudo))

	// Ler arquivo inteiro de uma vez
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("  Erro ao ler: %v\n", err)
		return
	}
	fmt.Printf("  Lido: %d bytes\n", len(data))
	fmt.Printf("  Conteúdo:\n")
	for i, line := range strings.Split(string(data), "\n") {
		if line != "" {
			fmt.Printf("    %d: %s\n", i+1, line)
		}
	}

	// ============================================================
	// 2. os.Open + bufio.Scanner — Leitura linha por linha
	// ============================================================

	fmt.Println("\n--- 2. bufio.Scanner (linha por linha) ---")

	// Primeiro criar um arquivo maior
	bigFilePath := filepath.Join(tmpDir, "logs.txt")
	writeLogFile(bigFilePath)

	// Ler linha por linha (eficiente para arquivos grandes)
	file, err := os.Open(bigFilePath) // Open abre somente para leitura
	if err != nil {
		fmt.Printf("  Erro ao abrir: %v\n", err)
		return
	}
	defer file.Close() // SEMPRE fechar com defer!

	scanner := bufio.NewScanner(file)
	lineNum := 0
	errorCount := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if strings.Contains(line, "ERROR") {
			errorCount++
			fmt.Printf("  Linha %d: %s\n", lineNum, line)
		}
	}
	// Verificar erro do scanner (importante!)
	if err := scanner.Err(); err != nil {
		fmt.Printf("  Erro de leitura: %v\n", err)
	}
	fmt.Printf("  Total: %d linhas, %d erros\n", lineNum, errorCount)

	// ============================================================
	// 3. os.Create + bufio.Writer — Escrita com buffer
	// ============================================================

	fmt.Println("\n--- 3. bufio.Writer (escrita com buffer) ---")

	outPath := filepath.Join(tmpDir, "output.txt")
	outFile, err := os.Create(outPath) // Create: escrita, cria ou trunca
	if err != nil {
		fmt.Printf("  Erro ao criar: %v\n", err)
		return
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)
	for i := 1; i <= 5; i++ {
		fmt.Fprintf(writer, "Linha %d: dados processados\n", i)
	}
	writer.Flush() // IMPORTANTE: flush para garantir que tudo foi escrito
	fmt.Printf("  Escrito: %s\n", outPath)

	// Verificar
	verifyData, _ := os.ReadFile(outPath)
	fmt.Printf("  Conteúdo:\n%s", indentText(string(verifyData), "    "))

	// ============================================================
	// 4. os.OpenFile — Modo append e permissões
	// ============================================================

	fmt.Println("\n--- 4. OpenFile (append) ---")

	appendPath := filepath.Join(tmpDir, "append.txt")

	// Criar com conteúdo inicial
	os.WriteFile(appendPath, []byte("Linha 1\n"), 0644)

	// Abrir em modo append
	f, err := os.OpenFile(appendPath, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("  Erro: %v\n", err)
		return
	}
	fmt.Fprintln(f, "Linha 2 (append)")
	fmt.Fprintln(f, "Linha 3 (append)")
	f.Close()

	appendData, _ := os.ReadFile(appendPath)
	fmt.Printf("  Conteúdo após append:\n%s", indentText(string(appendData), "    "))

	// ============================================================
	// 5. os.Stat — Informações do arquivo
	// ============================================================

	fmt.Println("\n--- 5. os.Stat (informações) ---")

	info, err := os.Stat(bigFilePath)
	if err != nil {
		fmt.Printf("  Erro: %v\n", err)
		return
	}
	fmt.Printf("  Nome:       %s\n", info.Name())
	fmt.Printf("  Tamanho:    %d bytes\n", info.Size())
	fmt.Printf("  Permissões: %s\n", info.Mode())
	fmt.Printf("  Modificado: %s\n", info.ModTime().Format("2006-01-02 15:04:05"))
	fmt.Printf("  É diretório? %t\n", info.IsDir())

	// Verificar se arquivo existe
	_, err = os.Stat(filepath.Join(tmpDir, "naoexiste.txt"))
	if os.IsNotExist(err) {
		fmt.Println("  naoexiste.txt: não existe (os.IsNotExist)")
	}

	// ============================================================
	// 6. filepath.Walk — Percorrer diretórios
	// ============================================================

	fmt.Println("\n--- 6. filepath.Walk (percorrer diretórios) ---")

	// Criar estrutura de diretórios para percorrer
	createDirStructure(tmpDir)

	err = filepath.Walk(tmpDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err // Propagar erros
		}
		// Caminho relativo para exibição
		rel, _ := filepath.Rel(tmpDir, path)
		if rel == "." {
			return nil
		}

		indent := strings.Repeat("  ", strings.Count(rel, string(os.PathSeparator)))
		if info.IsDir() {
			fmt.Printf("    %s[DIR] %s/\n", indent, info.Name())
		} else {
			fmt.Printf("    %s%s (%d bytes)\n", indent, info.Name(), info.Size())
		}
		return nil
	})
	if err != nil {
		fmt.Printf("  Erro no Walk: %v\n", err)
	}

	// ============================================================
	// 7. filepath.WalkDir — Versão mais eficiente (Go 1.16+)
	// ============================================================

	fmt.Println("\n--- 7. filepath.WalkDir (eficiente, Go 1.16+) ---")

	var goFiles []string
	filepath.WalkDir(tmpDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && filepath.Ext(path) == ".go" {
			goFiles = append(goFiles, path)
		}
		return nil
	})
	fmt.Printf("  Arquivos .go encontrados: %d\n", len(goFiles))
	for _, f := range goFiles {
		rel, _ := filepath.Rel(tmpDir, f)
		fmt.Printf("    %s\n", rel)
	}

	// ============================================================
	// 8. PADRÃO defer f.Close()
	// ============================================================

	fmt.Println("\n--- 8. Padrão defer f.Close() ---")
	fmt.Println("  func processFile(path string) error {")
	fmt.Println("      f, err := os.Open(path)")
	fmt.Println("      if err != nil {")
	fmt.Println("          return err  // retorna ANTES do defer")
	fmt.Println("      }")
	fmt.Println("      defer f.Close()  // fecha quando função retorna")
	fmt.Println("      // ... processar f ...")
	fmt.Println("      return nil")
	fmt.Println("  }")
	fmt.Println("  REGRA: Open → verificar err → defer Close()")

	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("Lição: Use os.ReadFile/WriteFile para arquivos pequenos.")
	fmt.Println("Use bufio.Scanner/Writer para arquivos grandes.")
	fmt.Println("SEMPRE defer f.Close() após abrir com sucesso.")
}

// writeLogFile cria um arquivo de log de exemplo
func writeLogFile(path string) {
	f, _ := os.Create(path)
	defer f.Close()

	logs := []string{
		"2024-01-15 10:00:01 INFO  Server started on :8080",
		"2024-01-15 10:00:05 INFO  Connected to database",
		"2024-01-15 10:01:12 WARN  Slow query detected (2.3s)",
		"2024-01-15 10:02:30 ERROR Failed to process request: timeout",
		"2024-01-15 10:03:45 INFO  Health check OK",
		"2024-01-15 10:05:00 ERROR Connection refused: redis:6379",
		"2024-01-15 10:05:01 WARN  Retrying connection...",
		"2024-01-15 10:05:02 INFO  Reconnected to Redis",
		"2024-01-15 10:10:00 INFO  Graceful shutdown initiated",
		"2024-01-15 10:10:01 INFO  Server stopped",
	}
	for _, line := range logs {
		fmt.Fprintln(f, line)
	}
}

// createDirStructure cria diretórios e arquivos para demonstrar Walk
func createDirStructure(base string) {
	dirs := []string{"src", "src/handlers", "src/models", "config"}
	for _, d := range dirs {
		os.MkdirAll(filepath.Join(base, d), 0755)
	}
	files := map[string]string{
		"src/main.go":            "package main\n",
		"src/handlers/user.go":   "package handlers\n",
		"src/models/user.go":     "package models\n",
		"config/config.yaml":     "port: 8080\n",
	}
	for name, content := range files {
		os.WriteFile(filepath.Join(base, name), []byte(content), 0644)
	}
}

// indentText adiciona prefixo a cada linha
func indentText(text, prefix string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = prefix + line
		}
	}
	return strings.Join(lines, "\n")
}
