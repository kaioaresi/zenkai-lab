// Exercício 07 — TestMain (ESQUELETO)
//
// TODO: Implemente TestMain e os testes abaixo.
//
// Execute: go test -v ex_07_testmain.go ex_07_testmain_test.go

package main

import (
	"os"
	"testing"
)

// Variável de pacote para compartilhar o tempDir entre testes
var testDataDir string

// TestMain é chamado ANTES de qualquer teste rodar.
// É o ponto de entrada para setup e teardown globais.
func TestMain(m *testing.M) {
	// TODO: Implemente setup e teardown
	//
	// === SETUP ===
	// 1. Criar diretório temporário:
	//    dir, err := os.MkdirTemp("", "ex07_test_*")
	//
	// 2. Criar arquivos de teste (seed data):
	//    os.WriteFile(filepath.Join(dir, "sample.txt"), []byte("conteúdo"), 0644)
	//    - sample.txt: arquivo com 5 linhas de texto
	//    - data.csv: arquivo CSV com cabeçalho e 3 linhas
	//    - empty.txt: arquivo vazio
	//
	// 3. Salvar em testDataDir:
	//    testDataDir = dir
	//
	// === RODAR TESTES ===
	// code := m.Run()
	//
	// === TEARDOWN ===
	// os.RemoveAll(testDataDir)
	//
	// os.Exit(code)

	// Placeholder: remove quando implementar
	code := m.Run()
	os.Exit(code)
}

func TestCountLines(t *testing.T) {
	// TODO: Testar CountLines com os arquivos criados no setup
	// filepath.Join(testDataDir, "sample.txt") deve ter 5 linhas
	// filepath.Join(testDataDir, "empty.txt") deve ter 0 linhas
}

func TestCountWords(t *testing.T) {
	// TODO: Testar CountWords com os arquivos de teste
}

func TestFindInFile(t *testing.T) {
	// TODO: Testar FindInFile buscando palavras específicas
}

func TestCountLines_FileNotFound(t *testing.T) {
	// TODO: Testar com arquivo inexistente → deve retornar erro
}
