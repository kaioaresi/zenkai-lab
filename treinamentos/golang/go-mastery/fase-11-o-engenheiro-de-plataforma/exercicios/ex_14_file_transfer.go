// Exercicio 14 — SSH File Transfer
// Dificuldade: Medio
//
// OBJETIVO:
// Criar uma ferramenta de transferencia de arquivos via SFTP com suporte
// a upload, download, listagem de diretorio e barra de progresso.
//
// REQUISITOS:
// 1. Implementar funcoes SFTP:
//    a) upload(client, localPath, remotePath) — enviar arquivo
//    b) download(client, remotePath, localPath) — baixar arquivo
//    c) listDir(client, remotePath) — listar diretorio remoto
//    d) mkdir(client, remotePath) — criar diretorio remoto
//    e) remove(client, remotePath) — remover arquivo remoto
//
// 2. Implementar barra de progresso para upload/download:
//    - Mostrar porcentagem, bytes transferidos e velocidade
//    - Formato: [=====>    ] 60%  3.2MB/5.3MB  1.5MB/s
//    - Usar io.TeeReader ou io.Writer wrapper para rastrear progresso
//
// 3. Suportar transferencia de diretorios recursivamente:
//    - uploadDir(client, localDir, remoteDir)
//    - downloadDir(client, remoteDir, localDir)
//    - Manter a estrutura de diretorios
//
// 4. Implementar verificacao de integridade:
//    - Calcular SHA256 do arquivo local e remoto
//    - Comparar apos transferencia para garantir integridade
//
// 5. Tratar erros de permissao, espaco em disco e conexao
//
// DICA:
// - Use github.com/pkg/sftp para operacoes SFTP
// - io.TeeReader(reader, writer) duplica o stream para dois destinos
// - Para progresso, crie um Writer que conta bytes e atualiza o display
// - sftpClient.Stat(path) retorna informacoes do arquivo remoto
// - Use sftpClient.Walk() para percorrer diretorios recursivamente
//
// REFERENCIA:
// Veja lab_04_ssh.go (secao SFTP) para exemplos basicos.

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 14 — Implemente o SSH File Transfer!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")

	// TODO: Implementar funcoes SFTP basicas
	// TODO: Implementar ProgressWriter para barra de progresso
	// TODO: Implementar transferencia recursiva de diretorios
	// TODO: Implementar verificacao SHA256
	// TODO: Demonstrar com exemplos
}
