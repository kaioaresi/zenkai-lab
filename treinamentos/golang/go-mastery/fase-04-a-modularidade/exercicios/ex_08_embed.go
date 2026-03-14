// Exercicio 08 — //go:embed: Config e SQL Schema
// Objetivo: Usar //go:embed para embutir config.yaml template e SQL schema
// no binário, e servir arquivos embutidos
//
// Execute:
//   1. Criar os arquivos necessários (veja abaixo)
//   2. go run ex_08_embed.go
//
// Requisitos:
//   1. Criar arquivo config.yaml.template:
//        server:
//          host: "{{HOST}}"
//          port: {{PORT}}
//        database:
//          url: "{{DB_URL}}"
//          max_conns: {{DB_MAX_CONNS}}
//        log:
//          level: "{{LOG_LEVEL}}"
//
//   2. Criar arquivo schema.sql:
//        CREATE TABLE IF NOT EXISTS users (
//            id SERIAL PRIMARY KEY,
//            name VARCHAR(100) NOT NULL,
//            email VARCHAR(255) UNIQUE NOT NULL,
//            created_at TIMESTAMP DEFAULT NOW()
//        );
//        CREATE TABLE IF NOT EXISTS posts (
//            id SERIAL PRIMARY KEY,
//            user_id INT REFERENCES users(id),
//            title VARCHAR(200) NOT NULL,
//            body TEXT,
//            created_at TIMESTAMP DEFAULT NOW()
//        );
//
//   3. Embutir com //go:embed:
//        //go:embed config.yaml.template
//        var configTemplate string
//
//        //go:embed schema.sql
//        var sqlSchema string
//
//   4. Implementar:
//      - func renderConfig(values map[string]string) string
//        → substituir {{KEY}} pelos valores do map
//
//      - func printSchema()
//        → exibir o SQL schema embutido
//
//      - func serveEmbedded()
//        → iniciar HTTP server que serve o config e schema
//        → GET /config → retorna config renderizado
//        → GET /schema → retorna SQL schema
//
// Saida esperada:
//   === Embed: Config e Schema ===
//
//   --- Config Template ---
//   server:
//     host: "localhost"
//     port: 8080
//   database:
//     url: "postgres://localhost/mydb"
//     max_conns: 10
//   log:
//     level: "info"
//
//   --- SQL Schema ---
//   CREATE TABLE IF NOT EXISTS users (
//   ...
//
//   --- HTTP Server ---
//   Servindo em :8080
//   GET /config  → config renderizado
//   GET /schema  → SQL schema
//
// Dicas:
//   - strings.ReplaceAll para substituir placeholders
//   - http.HandleFunc para rotas
//   - Para testar sem arquivos: use strings constantes primeiro
//   - //go:embed requer que os arquivos existam no mesmo diretório
//   - Para embed.FS com diretório: //go:embed static/*

package main

import (
	"fmt"
)

// TODO: Criar config.yaml.template e schema.sql no mesmo diretório

// TODO: //go:embed config.yaml.template
// TODO: var configTemplate string

// TODO: //go:embed schema.sql
// TODO: var sqlSchema string

// TODO: func renderConfig(values map[string]string) string { ... }

// TODO: func serveEmbedded() { ... }

func main() {
	fmt.Println("=== Embed: Config e Schema ===\n")

	fmt.Println("Instruções:")
	fmt.Println("1. Crie config.yaml.template com placeholders {{KEY}}")
	fmt.Println("2. Crie schema.sql com CREATE TABLE statements")
	fmt.Println("3. Use //go:embed para embutir ambos")
	fmt.Println("4. Implemente renderConfig para substituir placeholders")
	fmt.Println("5. (Bônus) Sirva via HTTP com http.HandleFunc")

	fmt.Println("\nExemplo de config.yaml.template:")
	fmt.Println(`  server:
    host: "{{HOST}}"
    port: {{PORT}}
  database:
    url: "{{DB_URL}}"`)

	fmt.Println("\nExemplo de renderização:")
	// TODO: Renderizar config com valores e imprimir
	// values := map[string]string{
	//     "HOST":         "localhost",
	//     "PORT":         "8080",
	//     "DB_URL":       "postgres://localhost/mydb",
	//     "DB_MAX_CONNS": "10",
	//     "LOG_LEVEL":    "info",
	// }
	// fmt.Println(renderConfig(values))

	fmt.Println("\nImplementar embed de config e schema!")
}
