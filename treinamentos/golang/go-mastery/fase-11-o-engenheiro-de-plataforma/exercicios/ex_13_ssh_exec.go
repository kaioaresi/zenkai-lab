// Exercício 13 — SSH Command Executor
// Dificuldade: Fácil
//
// OBJETIVO:
// Criar um executor de comandos SSH que conecta em um servidor remoto
// e executa uma lista de comandos, exibindo o output de cada um.
//
// REQUISITOS:
// 1. Implementar função connect(host, user, keyPath) que retorna *ssh.Client
//    - Suportar autenticação por chave privada
//    - Timeout de 10 segundos
//    - HostKeyCallback pode ser InsecureIgnoreHostKey (para o exercício)
//
// 2. Implementar função exec(client, command) que retorna (output, error)
//    - Criar nova sessão para cada comando
//    - Capturar stdout e stderr separadamente
//    - Retornar exit code junto com o output
//
// 3. Implementar função execMultiple(client, commands) que:
//    - Executa cada comando em sequência
//    - Para se um comando falhar (exit code != 0)
//    - Retorna um slice de resultados {Command, Output, Error, ExitCode}
//
// 4. No main(), demonstrar executando comandos básicos:
//    - hostname
//    - uptime
//    - df -h
//    - free -m
//    - cat /etc/os-release
//
// DICA:
// - Cada sessão SSH so pode executar UM comando
// - Use session.CombinedOutput() para capturar stdout+stderr
// - O exit code pode ser obtido do erro: err.(*ssh.ExitError).ExitStatus()
// - Para testar sem servidor, simule com prints dos comandos
//
// REFERENCIA:
// Veja lab_04_ssh.go para exemplos de conexão e execução.

package main

import "fmt"

func main() {
	fmt.Println("Exercício 13 — Implemente o SSH Command Executor!")
	fmt.Println("Veja os comentarios no código para instruções.")

	// TODO: Implementar connect()
	// TODO: Implementar exec() com captura de stdout/stderr
	// TODO: Implementar execMultiple() com tratamento de erros
	// TODO: Demonstrar executando lista de comandos
}
