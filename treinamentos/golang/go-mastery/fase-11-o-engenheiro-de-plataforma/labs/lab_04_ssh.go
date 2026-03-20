// Lab 04 — Automação de Infra com SSH
// Objetivo: Aprender a conectar em servidores remotos via SSH programaticamente,
// executar comandos e transferir arquivos usando Go.
//
// Pré-requisitos:
//   - go get golang.org/x/crypto/ssh
//   - go get github.com/pkg/sftp
//   - Um servidor SSH acessível (pode ser localhost com sshd rodando)
//
// ATENCAO: Este lab usa InsecureIgnoreHostKey para simplificar.
// Em produção, SEMPRE use known_hosts para verificar a identidade do servidor.
//
// Execute: go run lab_04_ssh.go

package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// ============================================================
// PASSO 1: Métodos de autenticação
// ============================================================

// connectWithKey conecta usando chave privada SSH (mais seguro)
func connectWithKey(host, user, keyPath string) (*ssh.Client, error) {
	// Ler a chave privada do disco
	key, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler chave privada %s: %w", keyPath, err)
	}

	// Parsear a chave privada
	// Suporta: RSA, ECDSA, Ed25519
	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("erro ao parsear chave: %w", err)
	}

	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(signer), // Autenticação por chave pública
		},
		// ATENCAO: Em produção, use ssh.FixedHostKey() ou knownhosts.New()
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}

	fmt.Printf("[SSH] Conectando em %s@%s com chave %s...\n", user, host, keyPath)
	return ssh.Dial("tcp", host+":22", config)
}

// connectWithPassword conecta usando usuario e senha (menos seguro)
func connectWithPassword(host, user, password string) (*ssh.Client, error) {
	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.Password(password), // Autenticação por senha
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}

	fmt.Printf("[SSH] Conectando em %s@%s com senha...\n", user, host)
	return ssh.Dial("tcp", host+":22", config)
}

// ============================================================
// PASSO 2: Executar comandos remotos
// ============================================================

// runCommand executa um comando e retorna o output
func runCommand(client *ssh.Client, cmd string) (string, error) {
	// Cada comando precisa de uma NOVA sessão
	// Uma sessão so pode executar um comando
	session, err := client.NewSession()
	if err != nil {
		return "", fmt.Errorf("erro ao criar sessão: %w", err)
	}
	defer session.Close()

	fmt.Printf("[CMD] Executando: %s\n", cmd)

	// CombinedOutput captura stdout + stderr
	output, err := session.CombinedOutput(cmd)
	return string(output), err
}

// runCommandStreaming executa e faz streaming do output em tempo real
func runCommandStreaming(client *ssh.Client, cmd string) error {
	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("erro ao criar sessão: %w", err)
	}
	defer session.Close()

	// Redirecionar stdout e stderr para o terminal local
	session.Stdout = os.Stdout
	session.Stderr = os.Stderr

	fmt.Printf("[CMD-STREAM] Executando: %s\n", cmd)
	return session.Run(cmd)
}

// runMultipleCommands executa varios comandos em sequência
// Concatena com && para parar no primeiro erro
func runMultipleCommands(client *ssh.Client, commands []string) (string, error) {
	combined := strings.Join(commands, " && ")
	return runCommand(client, combined)
}

// ============================================================
// PASSO 3: Transferencia de arquivos com SFTP
// ============================================================

// uploadFile envia um arquivo local para o servidor remoto
func uploadFile(client *ssh.Client, localPath, remotePath string) error {
	// Criar cliente SFTP sobre a conexão SSH existente
	sftpClient, err := sftp.NewClient(client)
	if err != nil {
		return fmt.Errorf("erro ao criar cliente SFTP: %w", err)
	}
	defer sftpClient.Close()

	// Abrir arquivo local
	srcFile, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("erro ao abrir arquivo local %s: %w", localPath, err)
	}
	defer srcFile.Close()

	// Criar arquivo remoto
	dstFile, err := sftpClient.Create(remotePath)
	if err != nil {
		return fmt.Errorf("erro ao criar arquivo remoto %s: %w", remotePath, err)
	}
	defer dstFile.Close()

	// Copiar conteúdo
	bytes, err := io.Copy(dstFile, srcFile)
	if err != nil {
		return fmt.Errorf("erro ao copiar arquivo: %w", err)
	}

	fmt.Printf("[SFTP] Upload: %s → %s (%d bytes)\n", localPath, remotePath, bytes)
	return nil
}

// downloadFile baixa um arquivo do servidor remoto
func downloadFile(client *ssh.Client, remotePath, localPath string) error {
	sftpClient, err := sftp.NewClient(client)
	if err != nil {
		return fmt.Errorf("erro ao criar cliente SFTP: %w", err)
	}
	defer sftpClient.Close()

	// Abrir arquivo remoto
	srcFile, err := sftpClient.Open(remotePath)
	if err != nil {
		return fmt.Errorf("erro ao abrir arquivo remoto %s: %w", remotePath, err)
	}
	defer srcFile.Close()

	// Criar arquivo local
	dstFile, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("erro ao criar arquivo local %s: %w", localPath, err)
	}
	defer dstFile.Close()

	bytes, err := io.Copy(dstFile, srcFile)
	if err != nil {
		return fmt.Errorf("erro ao copiar arquivo: %w", err)
	}

	fmt.Printf("[SFTP] Download: %s → %s (%d bytes)\n", remotePath, localPath, bytes)
	return nil
}

// listRemoteDir lista arquivos em um diretório remoto
func listRemoteDir(client *ssh.Client, remotePath string) error {
	sftpClient, err := sftp.NewClient(client)
	if err != nil {
		return fmt.Errorf("erro ao criar cliente SFTP: %w", err)
	}
	defer sftpClient.Close()

	entries, err := sftpClient.ReadDir(remotePath)
	if err != nil {
		return fmt.Errorf("erro ao listar diretório %s: %w", remotePath, err)
	}

	fmt.Printf("[SFTP] Conteúdo de %s:\n", remotePath)
	for _, entry := range entries {
		tipo := "arquivo"
		if entry.IsDir() {
			tipo = "diretório"
		}
		fmt.Printf("  %-10s %-40s %d bytes\n", tipo, entry.Name(), entry.Size())
	}
	return nil
}

// ============================================================
// PASSO 4: Jump Host (Bastion)
// ============================================================

// connectViaBastion conecta em um servidor alvo passando por um bastion
func connectViaBastion(bastionAddr, targetAddr, user, keyPath string) (*ssh.Client, error) {
	// 1. Conectar ao bastion
	bastionClient, err := connectWithKey(bastionAddr, user, keyPath)
	if err != nil {
		return nil, fmt.Errorf("erro ao conectar no bastion: %w", err)
	}

	// 2. Criar conexão TCP do bastion até o servidor alvo
	conn, err := bastionClient.Dial("tcp", targetAddr+":22")
	if err != nil {
		return nil, fmt.Errorf("erro ao criar tunel pelo bastion: %w", err)
	}

	// 3. Estabelecer sessão SSH sobre a conexão tunelada
	key, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, err
	}
	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, err
	}

	ncc, chans, reqs, err := ssh.NewClientConn(conn, targetAddr, &ssh.ClientConfig{
		User:            user,
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(signer)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao estabelecer SSH via bastion: %w", err)
	}

	fmt.Printf("[SSH] Conectado em %s via bastion %s\n", targetAddr, bastionAddr)
	return ssh.NewClient(ncc, chans, reqs), nil
}

// ============================================================
// PASSO 5: Executor paralelo (múltiplos servidores)
// ============================================================

// SSHResult armazena o resultado de uma execução remota
type SSHResult struct {
	Host   string
	Output string
	Error  error
}

// runOnMultipleHosts executa o mesmo comando em varios servidores simultaneamente
func runOnMultipleHosts(hosts []string, user, keyPath, cmd string) []SSHResult {
	results := make([]SSHResult, len(hosts))
	done := make(chan int, len(hosts))

	for i, host := range hosts {
		go func(idx int, h string) {
			client, err := connectWithKey(h, user, keyPath)
			if err != nil {
				results[idx] = SSHResult{Host: h, Error: err}
				done <- idx
				return
			}
			defer client.Close()

			output, err := runCommand(client, cmd)
			results[idx] = SSHResult{Host: h, Output: output, Error: err}
			done <- idx
		}(i, host)
	}

	// Esperar todos terminarem
	for range hosts {
		<-done
	}
	return results
}

func main() {
	fmt.Println("=== Lab 04: Automação de Infra com SSH ===\n")

	fmt.Println("--- Conceitos demonstrados ---")
	fmt.Println(`
  1. Autenticação por chave privada (recomendado)
  2. Autenticação por senha (menos seguro)
  3. Execucao de comandos remotos
  4. Streaming de output em tempo real
  5. Transferencia de arquivos (SFTP)
  6. Jump host / Bastion
  7. Execucao paralela em múltiplos hosts
`)

	fmt.Println("--- Exemplo de uso ---")
	fmt.Println(`
  // Conectar
  client, err := connectWithKey("192.168.1.100", "deploy", "~/.ssh/id_ed25519")
  defer client.Close()

  // Executar comando
  output, err := runCommand(client, "df -h")
  fmt.Println(output)

  // Upload de arquivo
  err = uploadFile(client, "./config.yaml", "/etc/myapp/config.yaml")

  // Multiplos comandos
  output, err = runMultipleCommands(client, []string{
      "cd /opt/myapp",
      "git pull origin main",
      "go build -o myapp .",
      "systemctl restart myapp",
  })

  // Execucao paralela em varios hosts
  results := runOnMultipleHosts(
      []string{"web1.example.com", "web2.example.com", "web3.example.com"},
      "deploy",
      "~/.ssh/id_ed25519",
      "uptime",
  )
`)

	// TODO: Descomente e configure para testar com seu servidor
	// client, err := connectWithKey("localhost", "seu-usuario", os.Getenv("HOME")+"/.ssh/id_ed25519")
	// if err != nil {
	//     log.Fatal(err)
	// }
	// defer client.Close()
	//
	// output, err := runCommand(client, "hostname && uptime && df -h")
	// if err != nil {
	//     log.Fatal(err)
	// }
	// fmt.Println(output)

	fmt.Println("\n=== Lab 04 concluído! ===")
	fmt.Println("Configure as variáveis de conexão e descomente o código para testar.")

	// Evitar warning de import não usado
	_ = log.Println
}
