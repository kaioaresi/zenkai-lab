// Exercicio 05 — Projeto: Integrar API REST com Banco de Dados
// Dificuldade: Desafio
//
// OBJETIVO:
// Integrar a camada de banco de dados (desta fase) com a API REST
// da Fase 07, criando uma aplicação completa com persistência.
//
// SETUP:
//   go get github.com/mattn/go-sqlite3
//   go get github.com/go-chi/chi/v5
//
// REQUISITOS:
// 1. Modelo Task com campos: ID, Title, Status, CreatedAt
//
// 2. Camada Repository:
//    - Interface TaskRepository (Create, FindByID, FindAll, Update, Delete)
//    - Implementação com SQLite
//
// 3. Camada Handler (HTTP):
//    - POST   /api/tasks       — criar task
//    - GET    /api/tasks       — listar todas
//    - GET    /api/tasks/{id}  — buscar por ID
//    - PUT    /api/tasks/{id}  — atualizar
//    - DELETE /api/tasks/{id}  — remover
//    - PUT    /api/tasks/{id}/complete — marcar como concluída
//
// 4. Middleware de logging (método, path, status, duração)
//
// 5. Graceful shutdown com signal.Notify
//
// 6. Connection pool configurado para produção
//
// ARQUITETURA:
//   main() → configura DB + cria repo + cria handler → chi.Router → http.Server
//
// DICA:
// - Use o pattern de handler struct com repo injetado
// - writeJSON e writeError helpers para respostas
// - Teste com curl:
//   curl -X POST localhost:8080/api/tasks -d '{"title":"Aprender Go"}'
//   curl localhost:8080/api/tasks

package main

import "fmt"

// TODO: Defina o modelo Task

// TODO: Defina a interface TaskRepository

// TODO: Implemente sqliteTaskRepo

// TODO: Implemente TaskHandler struct com métodos HTTP

// TODO: Implemente helpers writeJSON e writeError

// TODO: Configure o router chi com rotas e middleware

// TODO: Implemente graceful shutdown

func main() {
	fmt.Println("Exercicio 05 — API REST + Database")
	fmt.Println("Integre banco de dados com API HTTP")
	fmt.Println("Combine os conceitos das Fases 07 e 07b")
	// TODO: Abrir banco, configurar pool
	// TODO: Criar tabelas
	// TODO: Montar repo → handler → router → server
	// TODO: Graceful shutdown
}
