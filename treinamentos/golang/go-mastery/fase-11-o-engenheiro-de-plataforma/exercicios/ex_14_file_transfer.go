// Exercício 14 — SSH File Transfer
// Dificuldade: Médio
//
// OBJETIVO:
// Criar uma ferramenta de transferencia de arquivos via SFTP com suporte
// a upload, download, listagem de diretório e barra de progresso.
//
// REQUISITOS:
// 1. Implementar funcoes SFTP:
//    a) upload(client, localPath, remotePath) — enviar arquivo
//    b) download(client, remotePath, localPath) — baixar arquivo
//    c) listDir(client, remotePath) — listar diretório remoto
//    d) mkdir(client, remotePath) — criar diretório remoto
//    e) remove(client, remotePath) — remover arquivo remoto
//
// 2. Implementar barra de progresso para upload/download:
//    - Mostrar porcentagem, bytes transferidos e velocidade
//    - Formato: [=====>    ] 60%  3.2MB/5.3MB  1.5MB/s
//    - Usar io.TeeReader ou io.Writer wrapper para rastrear progresso
//
// 3. Suportar transferencia de diretórios recursivamente:
//    - uploadDir(client, localDir, remoteDir)
//    - downloadDir(client, remoteDir, localDir)
//    - Manter a estrutura de diretórios
//
// 4. Implementar verificação de integridade:
//    - Calcular SHA256 do arquivo local e remoto
//    - Comparar após transferencia para garantir integridade
//
// 5. Tratar erros de permissão, espaco em disco e conexão
//
// DICA:
// - Use github.com/pkg/sftp para operações SFTP
// - io.TeeReader(reader, writer) duplica o stream para dois destinos
// - Para progresso, crie um Writer que conta bytes e atualiza o display
// - sftpClient.Stat(path) retorna informações do arquivo remoto
// - Use sftpClient.Walk() para percorrer diretórios recursivamente
//
// REFERENCIA:
// Veja lab_04_ssh.go (seção SFTP) para exemplos básicos.

package main

import "fmt"

func main() {
	fmt.Println("Exercício 14 — Implemente o SSH File Transfer!")
	fmt.Println("Veja os comentarios no código para instruções.")

	// TODO: Implementar funcoes SFTP básicas
	// TODO: Implementar ProgressWriter para barra de progresso
	// TODO: Implementar transferencia recursiva de diretórios
	// TODO: Implementar verificação SHA256
	// TODO: Demonstrar com exemplos
}
