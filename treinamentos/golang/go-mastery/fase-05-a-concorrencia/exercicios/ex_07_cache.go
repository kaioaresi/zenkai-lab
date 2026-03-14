// Exercício 07 — Cache Thread-Safe
// Dificuldade: Difícil
//
// OBJETIVO:
// Implementar um cache thread-safe com:
//
// 1. Operações Get, Set, Delete
// 2. TTL (Time-To-Live) para expiração automática
// 3. sync.RWMutex para leitura concorrente (múltiplos leitores, um escritor)
// 4. Goroutine de limpeza periódica (garbage collection)
//
// REQUISITOS TÉCNICOS:
// - sync.RWMutex: RLock para Get, Lock para Set/Delete
// - TTL por item (cada item tem seu tempo de expiração)
// - Goroutine de cleanup que roda periodicamente
// - Método Count() para saber quantos itens ativos
// - DEVE passar "go run -race" sem warnings
//
// STRUCTS SUGERIDOS:
//
// type CacheItem struct {
//     Value     interface{}
//     ExpiresAt time.Time
// }
//
// type Cache struct {
//     mu    sync.RWMutex
//     items map[string]CacheItem
//     defaultTTL time.Duration
//     stopCleanup chan struct{}
// }
//
// FUNÇÕES SUGERIDAS:
//
// func NewCache(defaultTTL time.Duration, cleanupInterval time.Duration) *Cache { ... }
// func (c *Cache) Set(key string, value interface{}, ttl ...time.Duration) { ... }
// func (c *Cache) Get(key string) (interface{}, bool) { ... }
// func (c *Cache) Delete(key string) { ... }
// func (c *Cache) Count() int { ... }
// func (c *Cache) cleanup() { ... }   // goroutine de limpeza
// func (c *Cache) Close() { ... }     // para a goroutine de limpeza
//
// EXEMPLO DE SAÍDA:
// === Cache Thread-Safe ===
//
// --- Operações Básicas ---
// Set("user:1", "Alice", TTL=2s)
// Get("user:1") → "Alice" (found=true)
// Count: 1
//
// --- Expiração ---
// Set("temp", "dados", TTL=500ms)
// Get("temp") → "dados" (found=true)
// ... aguardando 600ms ...
// Get("temp") → (found=false) — expirou!
//
// --- Concorrência ---
// Iniciando 10 goroutines de leitura e 5 de escrita...
// Total de operações: 15000
// Race conditions: 0
//
// Execute: go run ex_07_cache.go

package main

func main() {
	// TODO: Implemente aqui
	//
	// 1. Implemente a struct Cache com RWMutex
	// 2. Implemente Get (RLock), Set (Lock), Delete (Lock)
	// 3. Verifique expiração no Get (retorna false se expirou)
	// 4. Implemente goroutine de cleanup periódico
	// 5. Teste com múltiplas goroutines concorrentes
	// 6. Verifique com "go run -race"
}
