// Exercicio 06 — Projeto: Hexagonal App Completa
// Dificuldade: Desafio
//
// OBJETIVO:
// Construir uma aplicacao hexagonal completa de notificacoes,
// integrando TODOS os patterns aprendidos nesta fase.
//
// ARQUITETURA:
//
//   ┌─────────────────────────────────────────────┐
//   │              CLI Handler (Adapter IN)        │
//   └──────────────────┬──────────────────────────┘
//                      │
//   ┌──────────────────▼──────────────────────────┐
//   │          NotificationService (Core)          │
//   │  - SendNotification(ctx, req) error          │
//   │  - ListSent(ctx) ([]Notification, error)     │
//   └──────┬──────────────────┬───────────────────┘
//          │                  │
//   ┌──────▼──────┐   ┌──────▼──────┐
//   │  Notifier   │   │  Store      │
//   │  (Port OUT) │   │  (Port OUT) │
//   └──────┬──────┘   └──────┬──────┘
//          │                  │
//   ┌──────▼──────┐   ┌──────▼──────┐
//   │  3 Adapters │   │MemoryStore  │
//   │  Email/SMS/ │   │  (Adapter)  │
//   │  Push       │   │             │
//   └─────────────┘   └─────────────┘
//
// REQUISITOS:
//
// 1. DOMAIN:
//    - Notification struct: ID, Channel, To, Subject, Body, SentAt, Status
//    - NotificationRequest struct: Channel, To, Subject, Body
//    - Sentinel errors: ErrInvalidChannel, ErrSendFailed, ErrNotFound
//
// 2. PORTS:
//    - Notifier interface: Send(ctx, to string, msg Message) error
//    - NotificationStore interface (com ISP):
//      * StoreWriter: Save(ctx, notification *Notification) error
//      * StoreReader: FindAll(ctx) ([]*Notification, error)
//                     FindByChannel(ctx, channel string) ([]*Notification, error)
//      * NotificationStore: StoreWriter + StoreReader
//
// 3. ADAPTERS (OUT):
//    - EmailNotifier, SMSNotifier, PushNotifier (todos implementam Notifier)
//    - MemoryNotificationStore (implementa NotificationStore)
//
// 4. FACTORY:
//    - NotifierFactory com cache (GetOrCreate por channel name)
//    - Registrar os 3 notifiers
//    - Thread-safe com double-check locking
//
// 5. CORE SERVICE:
//    - NotificationService:
//      * Recebe factory + store por DI
//      * SendNotification: busca notifier pela factory, envia, salva no store
//      * ListSent: lista do store
//
// 6. ADAPTER (IN):
//    - CLIHandler: interface de usuario via terminal
//      * HandleSend(channel, to, subject, body)
//      * HandleList()
//      * HandleListByChannel(channel)
//
// 7. COMPOSICAO (main):
//    - Criar todos os adapters
//    - Registrar na factory
//    - Criar service com DI
//    - Criar handler
//    - Executar cenarios:
//      * Enviar email, SMS e push
//      * Listar todos os enviados
//      * Filtrar por canal
//      * Tentar canal invalido (deve dar erro)
//
// BUILDER (bonus):
//    - Usar Builder pattern para criar Notification
//
// DICA:
// Comece pelas interfaces (ports), depois implemente os adapters,
// depois o service, por fim o handler. A composicao vem no main().

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 06 — Projeto: Implemente a Hexagonal App completa!")
	fmt.Println("Veja os comentarios no codigo para a arquitetura e requisitos.")
}
