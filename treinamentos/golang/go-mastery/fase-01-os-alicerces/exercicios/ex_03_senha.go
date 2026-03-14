// Exercício 03 — Gerador de Senhas Seguras
//
// Objetivo:
//   Gerar senhas criptograficamente seguras usando crypto/rand.
//
// Requisitos:
//   - Comprimento configurável (padrão: 16)
//   - Incluir: maiúsculas, minúsculas, dígitos, caracteres especiais
//   - Usar crypto/rand (NÃO math/rand!) para segurança
//   - Garantir que a senha contenha pelo menos 1 de cada categoria
//
// Saída esperada (exemplos — valores variam):
//   Senha (16): aB3$kL9!mN2@pQ7&
//   Senha (32): xY5#wR8&bC1!nM4$eF7@hJ0%tG6^dI2*
//
// Dicas:
//   - crypto/rand.Int(rand.Reader, big.NewInt(n)) retorna int aleatório [0, n)
//   - Defina charsets separados: upper, lower, digits, special
//   - Primeiro garanta 1 char de cada grupo, depois preencha aleatoriamente
//   - Shuffle o resultado final para não ter padrão previsível
//
// Execute: go run ex_03_senha.go

package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

const (
	maiusculas = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	minusculas = "abcdefghijklmnopqrstuvwxyz"
	digitos    = "0123456789"
	especiais  = "!@#$%&*()-_=+[]{}|;:,.<>?"
)

// charAleatorio retorna um caractere aleatório de um charset
func charAleatorio(charset string) (byte, error) {
	// TODO: Usar crypto/rand.Int para gerar índice aleatório
	// n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
	// return charset[n.Int64()], err

	_ = charset
	_ = rand.Int
	_ = big.NewInt
	return 0, nil
}

// gerarSenha gera uma senha segura com o comprimento especificado
func gerarSenha(tamanho int) (string, error) {
	// TODO: 1. Validar que tamanho >= 4 (mínimo para ter 1 de cada grupo)

	// TODO: 2. Garantir pelo menos 1 char de cada grupo (maiúscula, minúscula, dígito, especial)
	//       Adicione 1 char de cada charset ao resultado

	// TODO: 3. Preencher o restante com chars aleatórios do charset completo
	//       allChars := maiusculas + minusculas + digitos + especiais

	// TODO: 4. Embaralhar (shuffle) o resultado para não ter padrão
	//       Use crypto/rand para o shuffle também!

	// TODO: 5. Retornar a senha como string

	_ = tamanho
	return "", fmt.Errorf("não implementado")
}

func main() {
	fmt.Println("=== Exercício: Gerador de Senhas ===\n")

	tamanhos := []int{8, 16, 32}
	for _, tam := range tamanhos {
		senha, err := gerarSenha(tam)
		if err != nil {
			fmt.Printf("  Erro (tam=%d): %v\n", tam, err)
			continue
		}
		fmt.Printf("  Senha (%d): %s\n", tam, senha)
	}

	// Gerar 5 senhas de tamanho 16 para mostrar aleatoriedade
	fmt.Println("\n  5 senhas de 16 caracteres:")
	for i := 0; i < 5; i++ {
		senha, _ := gerarSenha(16)
		fmt.Printf("    %d: %s\n", i+1, senha)
	}
}
