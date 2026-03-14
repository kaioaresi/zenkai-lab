// Exercício 08 — REST API Completa (Projeto)
// Dificuldade: Difícil
//
// OBJETIVO:
// Construir uma API REST completa de gerenciamento de tarefas (Task Manager)
// combinando todos os conceitos da Fase 07.
//
// ENDPOINTS:
//   POST   /api/tasks         → Cria tarefa (201)
//   GET    /api/tasks         → Lista tarefas, filtro por ?status=done|pending (200)
//   GET    /api/tasks/{id}    → Busca por ID (200/404)
//   PUT    /api/tasks/{id}    → Atualiza tarefa (200/404)
//   DELETE /api/tasks/{id}    → Remove tarefa (204/404)
//   GET    /api/tasks/stats   → Estatísticas (total, done, pending) (200)
//
// MIDDLEWARE STACK (nesta ordem):
//   1. Recovery      — captura panics
//   2. RequestID     — gera X-Request-ID
//   3. Logging       — loga method, path, status, duration
//   4. Auth          — valida header X-API-Key (simples, sem JWT)
//
// STRUCT:
// type Task struct {
//     ID          int       `json:"id"`
//     Title       string    `json:"title"`
//     Description string    `json:"description"`
//     Status      string    `json:"status"` // pending, in_progress, done
//     Priority    int       `json:"priority"` // 1-5
//     CreatedAt   time.Time `json:"created_at"`
//     UpdatedAt   time.Time `json:"updated_at"`
// }
//
// REQUISITOS:
// - Armazenamento em memória com map + sync.RWMutex
// - Validação de input (title obrigatório, priority 1-5)
// - Status codes REST corretos
// - Graceful shutdown com timeout de 30s
// - Resposta de erro padronizada: {"error":"msg","code":404}
// - Porta: 9008
//
// VALIDAÇÃO:
// - title: obrigatório, 3-200 caracteres
// - priority: 1-5 (default: 3)
// - status: pending, in_progress, done (default: pending)
//
// EXEMPLO:
//   curl -H "X-API-Key: minha-chave" -X POST http://localhost:9008/api/tasks \
//     -d '{"title":"Estudar Go","priority":5}'
//   → 201 {"id":1,"title":"Estudar Go","status":"pending","priority":5,...}
//
//   curl -H "X-API-Key: minha-chave" http://localhost:9008/api/tasks/stats
//   → 200 {"total":5,"pending":3,"in_progress":1,"done":1}
//
// DICAS:
// - Combine os patterns dos labs 02 (middleware), 03 (CRUD), 04 (shutdown)
// - Use http.NewServeMux ou chi para roteamento
// - Teste com: go run -race ex_08_rest_api.go

package main

func main() {
	// TODO: Implemente aqui
}
