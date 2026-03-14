// Exercicio 07 — gRPC Service Design
// Dificuldade: Dificil
//
// OBJETIVO:
// Projetar um servico gRPC completo para gerenciar Tasks.
//
// REQUISITOS:
//
// 1. Definir o arquivo .proto (task_service.proto):
//    Mensagens:
//    - Task: id, title, description, status (enum), created_at, updated_at
//    - CreateTaskRequest: title, description
//    - CreateTaskResponse: task
//    - GetTaskRequest: id
//    - ListTasksRequest: page_size, page_token, filter_status
//    - ListTasksResponse: tasks (repeated), next_page_token, total_count
//    - UpdateTaskRequest: id, title, description, status
//    - DeleteTaskRequest: id
//    - DeleteTaskResponse: success (bool)
//
//    Servico TaskService:
//    - CreateTask(CreateTaskRequest) returns (CreateTaskResponse)
//    - GetTask(GetTaskRequest) returns (Task)
//    - ListTasks(ListTasksRequest) returns (ListTasksResponse)
//    - UpdateTask(UpdateTaskRequest) returns (Task)
//    - DeleteTask(DeleteTaskRequest) returns (DeleteTaskResponse)
//    - WatchTasks(ListTasksRequest) returns (stream Task) // Server streaming
//
// 2. Implementar o servidor (simulado, sem protoc):
//    - Struct taskServer com mapa in-memory
//    - Implementar todos os RPCs
//    - Usar codigos de erro gRPC corretos:
//      * NotFound para GetTask de ID inexistente
//      * InvalidArgument para titulo vazio
//      * AlreadyExists para ID duplicado
//
// 3. Implementar interceptors:
//    - LoggingInterceptor: loga method, duracao, erro
//    - AuthInterceptor: verifica header "authorization" (simulado)
//    - RecoveryInterceptor: recupera panics e retorna Internal error
//
// 4. No main():
//    - Criar servidor
//    - Executar operacoes CRUD via chamadas diretas
//    - Mostrar interceptors em acao
//
// DESAFIO EXTRA:
// - Implementar paginacao real no ListTasks
// - Adicionar campo metadata (map<string, string>) ao Task
// - Simular server streaming (WatchTasks)

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 07 — Projete o servico gRPC!")
	fmt.Println("Veja os comentarios no codigo para requisitos.")
	fmt.Println("")
	fmt.Println("Dica: comece pelo .proto, depois implemente o server")
}
