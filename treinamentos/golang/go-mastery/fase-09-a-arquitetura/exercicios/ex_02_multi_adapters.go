// Exercicio 02 — Multi Adapters
// Dificuldade: Dificil
//
// OBJETIVO:
// Implementar 3 adapters que satisfazem a mesma interface Notifier.
//
// REQUISITOS:
// 1. Definir a interface Notifier:
//    Send(ctx context.Context, to string, message Message) error
//
// 2. Implementar 3 adapters:
//
//    a) EmailNotifier
//       - Campos: host, port, from string
//       - Send() imprime: "[EMAIL] De: <from> Para: <to> Assunto: <subject>"
//
//    b) SMSNotifier
//       - Campos: apiKey, from string
//       - Send() imprime: "[SMS] De: <from> Para: <to> Corpo: <body>"
//       - Se body > 160 chars, trunca e adiciona "..."
//
//    c) PushNotifier
//       - Campos: appID, platform string
//       - Send() imprime: "[PUSH] App: <appID> Para: <to> Titulo: <subject>"
//
// 3. Criar funcao NewNotifier(notifierType string, config map[string]string) (Notifier, error)
//    que retorna o adapter correto baseado no tipo.
//
// 4. No main(), criar os 3 notifiers e enviar a MESMA mensagem
//    para todos — mostrando polimorfismo em acao.
//
// 5. Criar funcao NotifyAll(notifiers []Notifier, to string, msg Message)
//    que envia para todos os notifiers.
//
// DICA:
// Todos os adapters satisfazem Notifier. Um handler que recebe
// Notifier nao sabe (e nao precisa saber) qual adapter esta usando.
//
// REFERENCIA:
// No infra-vision-analyzer, Memory Store e (futuro) PostgreSQL Store
// implementam a mesma ScanStore interface.

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 02 — Implemente os 3 adapters de notificacao!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")
}
