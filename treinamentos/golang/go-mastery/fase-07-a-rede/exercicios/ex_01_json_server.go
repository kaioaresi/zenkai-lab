// Exercício 01 — JSON Server
// Dificuldade: Fácil
//
// OBJETIVO:
// Criar um servidor HTTP com 3 endpoints que retornam JSON estruturado:
//
// 1. GET /api/time     → retorna hora atual com timezone
// 2. GET /api/info     → retorna info do servidor (nome, versão, uptime)
// 3. GET /api/headers  → retorna os headers do request como JSON
//
// REQUISITOS:
// - Todas as respostas devem ter Content-Type: application/json
// - Use encoding/json para serialização
// - Defina structs para cada tipo de resposta
// - Porta: 9001
//
// EXEMPLO DE SAÍDA:
//
// curl http://localhost:9001/api/time
// {"current_time":"2025-01-15T14:30:00-03:00","timezone":"Local","unix":1736960200}
//
// curl http://localhost:9001/api/info
// {"name":"go-exercise-server","version":"0.1.0","uptime":"2m30s"}
//
// curl http://localhost:9001/api/headers
// {"headers":{"User-Agent":"curl/8.5.0","Accept":"*/*"}}
//
// DICAS:
// - Use time.Now().Format(time.RFC3339) para formatar a hora
// - r.Header é um map[string][]string
// - json.NewEncoder(w).Encode(v) escreve JSON direto no ResponseWriter

package main

func main() {
	// TODO: Implemente aqui
}
