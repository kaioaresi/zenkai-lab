// Exercício 02 — CRUD API com Chi Router
// Dificuldade: Médio
//
// OBJETIVO:
// Criar uma API CRUD completa para gerenciar "Contatos" usando chi router.
//
// SETUP: go get github.com/go-chi/chi/v5
//
// ENDPOINTS:
// 1. GET    /api/contacts       → Lista todos os contatos (200)
// 2. POST   /api/contacts       → Cria novo contato (201)
// 3. GET    /api/contacts/{id}  → Busca por ID (200 ou 404)
// 4. PUT    /api/contacts/{id}  → Atualiza contato (200 ou 404)
// 5. DELETE /api/contacts/{id}  → Remove contato (204 ou 404)
//
// STRUCT:
// type Contact struct {
//     ID    int    `json:"id"`
//     Name  string `json:"name"`
//     Email string `json:"email"`
//     Phone string `json:"phone"`
// }
//
// REQUISITOS:
// - Use chi.NewRouter() e r.Route para agrupar rotas
// - Use chi.URLParam(r, "id") para path params
// - Armazenamento em memória com map + sync.Mutex
// - Validação: name e email são obrigatórios
// - Status codes REST corretos
// - Porta: 9002
//
// EXEMPLO:
// curl -X POST http://localhost:9002/api/contacts \
//   -d '{"name":"Alice","email":"alice@go.dev","phone":"11999990000"}'
// → 201 {"id":1,"name":"Alice","email":"alice@go.dev","phone":"11999990000"}
//
// DICAS:
// - chi.URLParam retorna string, converta com strconv.Atoi
// - Use sync.RWMutex: RLock para leitura, Lock para escrita
// - json.NewDecoder(r.Body).Decode(&input) para ler JSON do body

package main

func main() {
	// TODO: Implemente aqui
}
