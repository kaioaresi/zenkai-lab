// Exercicio 19 — Webhook Receiver
// Dificuldade: Facil
//
// OBJETIVO:
// Criar um servidor que recebe webhooks de multiplas fontes (GitHub, GitLab,
// Alertmanager) com verificacao HMAC e roteamento por tipo de evento.
//
// REQUISITOS:
// 1. Implementar verificacao HMAC-SHA256 para webhooks:
//    - GitHub: header X-Hub-Signature-256, formato "sha256=..."
//    - GitLab: header X-Gitlab-Token (comparacao direta)
//    - Generico: header Authorization com Bearer token
//
// 2. Implementar handlers para cada fonte:
//    a) /webhooks/github — aceitar eventos push e pull_request
//    b) /webhooks/gitlab — aceitar eventos push e merge_request
//    c) /webhooks/alertmanager — aceitar alertas (formato AlertManager)
//
// 3. Para cada evento recebido, logar:
//    - Fonte (github, gitlab, alertmanager)
//    - Tipo de evento
//    - Timestamp
//    - Payload resumido (sem dados sensiveis)
//
// 4. Implementar rate limiting:
//    - Maximo 100 requests por minuto por IP
//    - Retornar 429 Too Many Requests quando excedido
//
// 5. Implementar endpoint /health que retorna 200
//
// DICA:
// - crypto/hmac e crypto/sha256 para verificacao HMAC
// - hmac.Equal() e seguro contra timing attacks
// - Para rate limiting, use um map[string][]time.Time (simplificado)
//   ou golang.org/x/time/rate
// - io.ReadAll(r.Body) para ler o body completo
//
// REFERENCIA:
// Veja lab_06_chatops.go para exemplos de webhook handlers.

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 19 — Implemente o Webhook Receiver!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")

	// TODO: Implementar verifyHMAC() para cada fonte
	// TODO: Implementar handler GitHub (/webhooks/github)
	// TODO: Implementar handler GitLab (/webhooks/gitlab)
	// TODO: Implementar handler Alertmanager (/webhooks/alertmanager)
	// TODO: Implementar rate limiting middleware
	// TODO: Iniciar servidor na porta 8080
}
