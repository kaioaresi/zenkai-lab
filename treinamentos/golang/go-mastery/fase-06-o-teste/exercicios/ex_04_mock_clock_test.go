// Exercício 04 — Mock Clock (ESQUELETO DE TESTES)
//
// TODO: Implemente MockClock e os testes.
//
// Execute: go test -v ex_04_mock_clock.go ex_04_mock_clock_test.go

package main

import "testing"

// ============================================================
// MockClock — controla o tempo nos testes
// ============================================================

// TODO: Implemente o MockClock
//
// type MockClock struct {
//     current time.Time
// }
//
// func NewMockClock(t time.Time) *MockClock { ... }
// func (m *MockClock) Now() time.Time { return m.current }
// func (m *MockClock) Advance(d time.Duration) { m.current = m.current.Add(d) }

// ============================================================
// Testes
// ============================================================

func TestTimedCache_SetAndGet(t *testing.T) {
	// TODO: Criar MockClock, criar TimedCache
	// Set um valor, Get deve retornar (value, true)
}

func TestTimedCache_Expiration(t *testing.T) {
	// TODO: Criar MockClock, criar cache com TTL=5min
	// Set um valor
	// Get → deve retornar (value, true) — ainda não expirou
	// mock.Advance(6 * time.Minute) — avança 6 minutos
	// Get → deve retornar (nil, false) — expirou!
}

func TestTimedCache_CustomTTL(t *testing.T) {
	// TODO: Testar SetWithTTL com TTL diferente do default
}

func TestTimedCache_Count(t *testing.T) {
	// TODO: Testar que Count só conta entradas não expiradas
	// Set 3 itens com TTLs diferentes
	// Avançar o tempo parcialmente
	// Count deve refletir apenas os não expirados
}
