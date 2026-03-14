// Exercício 07 — TestMain para Setup/Teardown Global
// Dificuldade: Médio
//
// OBJETIVO:
// Usar TestMain para preparar o ambiente de teste globalmente:
// 1. Criar diretório temporário
// 2. Criar arquivos de dados de teste (seed data)
// 3. Rodar os testes
// 4. Limpar tudo ao final (teardown)
//
// REQUISITOS:
// 1. Implementar FileProcessor que lê e processa arquivos
// 2. Criar ex_07_testmain_test.go com TestMain
// 3. No TestMain: criar temp dir, seed files, rodar testes, cleanup
// 4. Usar variável de pacote para compartilhar o tempDir entre testes
//
// Execute: go test -v ex_07_testmain.go ex_07_testmain_test.go

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ============================================================
// FileProcessor — processa arquivos de texto
// ============================================================

// CountLines conta as linhas de um arquivo
func CountLines(filepath string) (int, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	count := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		count++
	}
	return count, scanner.Err()
}

// CountWords conta as palavras de um arquivo
func CountWords(filepath string) (int, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return 0, err
	}

	words := strings.Fields(string(data))
	return len(words), nil
}

// FindInFile busca uma string no arquivo e retorna as linhas que contêm
func FindInFile(filepath, search string) ([]string, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var results []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, search) {
			results = append(results, line)
		}
	}
	return results, scanner.Err()
}

func main() {
	fmt.Println("=== Exercício 07 — TestMain ===")
	fmt.Println("1. Implemente ex_07_testmain_test.go com TestMain")
	fmt.Println("2. Use os.MkdirTemp para criar diretório temporário")
	fmt.Println("3. Crie arquivos de teste no setup")
	fmt.Println("4. Limpe tudo no teardown")
	fmt.Println()
	fmt.Println("Execute: go test -v ex_07_testmain.go ex_07_testmain_test.go")
}
