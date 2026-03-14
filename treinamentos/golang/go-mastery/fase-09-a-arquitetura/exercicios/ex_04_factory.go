// Exercicio 04 — Factory com Cache e Double-Check Locking
// Dificuldade: Dificil
//
// OBJETIVO:
// Implementar uma Factory que cria conexoes sob demanda e
// reutiliza do cache, com thread-safety via double-check locking.
//
// REQUISITOS:
// 1. Definir interface DBConnection:
//    - Ping(ctx) error
//    - Execute(ctx, query string) (string, error)
//    - Close() error
//
// 2. Definir struct DBConfig:
//    - Driver string (postgres, mysql, sqlite)
//    - Host, Database string
//    - Port int
//    - CacheKey() string
//
// 3. Implementar simulatedDB que satisfaz DBConnection:
//    - Construtor simula delay de 200ms (conexao real)
//    - Ping() retorna nil
//    - Execute() retorna "resultado de <query>"
//    - Close() marca como fechada
//
// 4. Implementar DBFactory:
//    - connections map[string]DBConnection
//    - mu sync.RWMutex
//    - GetOrCreate(ctx, config DBConfig) (DBConnection, error)
//      * Usar double-check locking (RLock -> check -> RUnlock -> Lock -> check again -> create)
//    - Close() error — fecha todas as conexoes
//
// 5. No main():
//    - Criar factory
//    - GetOrCreate com config "postgres" — deve criar
//    - GetOrCreate com MESMA config — deve reutilizar (cache hit)
//    - GetOrCreate com config "mysql" — deve criar nova
//    - Lancar 20 goroutines pedindo mesma config simultaneamente
//    - Verificar que apenas 1 conexao foi criada
//    - Fechar factory
//
// DESAFIO EXTRA:
// - Adicionar TTL (time-to-live) para conexoes no cache
// - Implementar health check periodico das conexoes

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 04 — Implemente a Factory com cache!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")
}
