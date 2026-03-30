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

func charAleatorio(charset string) (byte, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
	if err != nil {
		return 0, err
	}
	return charset[n.Int64()], nil
}

func shuffler(bt []byte) ([]byte, error) {
	for i := len(bt) - 1; i > 0; i-- {
		randIdx, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return []byte{}, err
		}

		j := int(randIdx.Int64())

		bt[i], bt[j] = bt[j], bt[i]
	}
	return bt, nil
}

func gerarSenha(tamanho int) (string, error) {
	if tamanho < 4 {
		return "", fmt.Errorf("error: minimo de 4 caracter!")
	}

	pwdBuffer := make([]byte, 0, tamanho)

	for _, v := range []string{maiusculas, minusculas, digitos, especiais} {
		randomChar, err := charAleatorio(v)
		if err != nil {
			return "", err
		}
		pwdBuffer = append(pwdBuffer, randomChar)
	}

	allChars := maiusculas + minusculas + digitos + especiais

	for i := 0; i < (tamanho - 4); i++ {
		c, err := charAleatorio(allChars)
		if err != nil {
			return "", err
		}
		pwdBuffer = append(pwdBuffer, c)
	}

	if _, err := shuffler(pwdBuffer); err != nil {
		return "", err
	}

	return string(pwdBuffer), nil
}

func main() {
	fmt.Println("=== Exercício: Gerador de Senhas ===")
	tamanhos := []int{8, 16, 32, 3}
	for _, tam := range tamanhos {
		senha, err := gerarSenha(tam)
		if err != nil {
			fmt.Printf("  Erro (tam=%d): %v\n", tam, err)
			continue
		}
		fmt.Printf("  Senha (%d): %s\n", tam, senha)
	}

	fmt.Println("5 senhas de 16 caracteres:")
	for i := 0; i < 5; i++ {
		senha, _ := gerarSenha(16)
		fmt.Printf("    %d: %s\n", i+1, senha)
	}
}
