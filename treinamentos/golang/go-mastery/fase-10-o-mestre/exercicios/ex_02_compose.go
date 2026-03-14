// Exercicio 02 — Docker Compose
// Dificuldade: Medio
//
// OBJETIVO:
// Criar um compose.yml para a aplicacao Go + PostgreSQL.
//
// REQUISITOS DO compose.yml:
// 1. Servico "app":
//    - Build do Dockerfile local (context: .)
//    - Porta: 8080:8080
//    - Variaveis de ambiente:
//      * DB_HOST=postgres
//      * DB_PORT=5432
//      * DB_USER=app
//      * DB_PASSWORD=${DB_PASSWORD:-secret}
//      * DB_NAME=tasks
//    - depends_on: postgres (condition: service_healthy)
//    - restart: unless-stopped
//
// 2. Servico "postgres":
//    - Imagem: postgres:16-alpine
//    - Variaveis: POSTGRES_DB, POSTGRES_USER, POSTGRES_PASSWORD
//    - Volume persistente para dados
//    - Healthcheck com pg_isready
//    - Porta: 5432:5432 (para debug local)
//
// 3. Volume nomeado "pgdata"
//
// 4. Network customizada "app-network"
//
// ENTREGA:
// Crie compose.yml no mesmo diretorio.
// Teste com: docker compose up -d && docker compose logs -f
//
// DESAFIO EXTRA:
// - Adicionar servico Redis para cache
// - Adicionar servico pgAdmin para admin do banco
// - Criar .env com variaveis sensiveis

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{
			"service": "task-api",
			"db_host": os.Getenv("DB_HOST"),
			"db_name": os.Getenv("DB_NAME"),
		})
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server starting on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
