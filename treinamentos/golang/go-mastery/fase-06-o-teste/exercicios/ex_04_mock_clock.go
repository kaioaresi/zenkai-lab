// Exercício 04 — Mock Clock para Cache
// Dificuldade: Difícil
//
// OBJETIVO:
// Implementar uma interface Clock (como no infra-vision-analyzer)
// para tornar cache testável sem depender de time.Sleep.
//
// REQUISITOS:
// 1. Implementar Clock interface com Now() time.Time
// 2. Implementar RealClock (usa time.Now() real)
// 3. Criar ex_04_mock_clock_test.go com MockClock
// 4. Implementar TimedCache que usa Clock ao invés de time.Now()
// 5. Testar expiração do cache controlando o tempo via MockClock
//
// Execute: go test -v ex_04_mock_clock.go ex_04_mock_clock_test.go

package main

import (
	"fmt"
	"time"
)

// ============================================================
// Clock interface — abstração do tempo
// ============================================================
// Padrão usado no infra-vision-analyzer para tornar testes
// determinísticos sem precisar de time.Sleep

type Clock interface {
	Now() time.Time
}

// ============================================================
// RealClock — implementação real (para produção)
// ============================================================

type RealClock struct{}

func (RealClock) Now() time.Time {
	return time.Now()
}

// ============================================================
// TimedCache — cache que depende da interface Clock
// ============================================================

// TODO: Implemente o TimedCache usando Clock ao invés de time.Now()
//
// type CacheEntry struct {
//     Value     interface{}
//     ExpiresAt time.Time
// }
//
// type TimedCache struct {
//     clock   Clock
//     entries map[string]CacheEntry
//     defaultTTL time.Duration
// }
//
// func NewTimedCache(clock Clock, defaultTTL time.Duration) *TimedCache { ... }
// func (c *TimedCache) Set(key string, value interface{}) { ... }
// func (c *TimedCache) SetWithTTL(key string, value interface{}, ttl time.Duration) { ... }
// func (c *TimedCache) Get(key string) (interface{}, bool) { ... }
//   - Usa c.clock.Now() para verificar expiração
//   - Retorna (nil, false) se expirado
// func (c *TimedCache) Count() int { ... }
//   - Conta apenas entradas não expiradas

func main() {
	fmt.Println("=== Exercício 04 — Mock Clock ===")
	fmt.Println("1. Implemente TimedCache com Clock interface neste arquivo")
	fmt.Println("2. Crie ex_04_mock_clock_test.go com MockClock")
	fmt.Println("3. Teste expiração sem time.Sleep!")
	fmt.Println()
	fmt.Println("No teste, o MockClock permite 'avançar o tempo' instantaneamente:")
	fmt.Println("  mock.Advance(5 * time.Minute) // Avança 5 minutos")
	fmt.Println()
	fmt.Println("Execute: go test -v ex_04_mock_clock.go ex_04_mock_clock_test.go")
}
