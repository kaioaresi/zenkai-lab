// Exercicio 01 — Notification Ports
// Dificuldade: Medio
//
// OBJETIVO:
// Definir ports (interfaces) para um sistema de notificacao.
//
// REQUISITOS:
// 1. Definir a interface Notifier com metodo:
//    Send(ctx context.Context, to string, message Message) error
//
// 2. Definir o struct Message com campos:
//    - Subject string
//    - Body    string
//    - IsHTML  bool
//
// 3. Definir configs especificas para cada canal:
//    - EmailConfig: Host, Port, Username, Password, From
//    - SMSConfig: APIKey, From (numero de telefone)
//    - PushConfig: AppID, APIKey, Platform (ios/android)
//
// 4. Definir interface NotifierFactory:
//    CreateNotifier(config any) (Notifier, error)
//
// 5. No main(), criar instancias de cada config e imprimir
//    para mostrar que sao tipos validos.
//
// DICA:
// Pense nas ports como CONTRATOS — elas nao sabem como
// o email sera enviado, apenas que SERA enviado.
//
// REFERENCIA:
// Veja como ports/scanner.go define Scanner interface
// no infra-vision-analyzer.

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 01 — Implemente os ports de notificacao!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")
}
