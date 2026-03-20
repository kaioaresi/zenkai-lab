# Fase 06 — O Teste é Lei

> **Pergunta Gatilho:** "Por que Go tem testing built-in na linguagem em vez de depender de frameworks externos?"

## Analogia Feynman

Imagine que você é um engenheiro civil. Você pode construir uma ponte e torcer para que aguente, ou pode **testar cada viga antes de instalar**. Em Go, o testing é como um laboratório de materiais que vem junto com a fábrica — não é um add-on, é parte do processo.

**Table-driven tests** são como uma planilha de QA: na coluna A você coloca a entrada, na coluna B o resultado esperado. Um loop testa todas as linhas. Se adicionar um novo caso? Adiciona uma linha na planilha, não uma nova função de teste.

**Benchmarks** são como um cronômetro de Fórmula 1: medem performance com precisão de nanossegundos para que você saiba exatamente qual implementação é mais rápida.

> **Para DevOps/SRE/Platform Engineers:**
> Testar infra é diferente: `fake.NewSimpleClientset()` para K8s, `envtest` para operators, testcontainers para bancos, httptest para webhooks. Se você não testa, você não deploya.

## Conceitos Fundamentais

### Teste Básico

```go
// Arquivo: calc.go
package calc

func Somar(a, b int) int {
    return a + b
}

// Arquivo: calc_test.go (SEMPRE _test.go)
package calc

import "testing"

func TestSomar(t *testing.T) {
    resultado := Somar(2, 3)
    if resultado != 5 {
        t.Errorf("Somar(2, 3) = %d; esperado 5", resultado)
    }
}
```

```bash
go test ./...              # Roda todos os testes
go test -v ./...           # Verbose
go test -run TestSomar     # Roda teste específico
go test -count=1 ./...     # Sem cache
```

### Table-Driven Tests (Padrão Ouro)

```go
// Padrão usado extensivamente no infra-vision-analyzer
func TestSomar(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {name: "positivos", a: 2, b: 3, expected: 5},
        {name: "negativos", a: -1, b: -2, expected: -3},
        {name: "zero", a: 0, b: 0, expected: 0},
        {name: "misto", a: -5, b: 10, expected: 5},
        {name: "grande", a: 1000000, b: 1, expected: 1000001},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            resultado := Somar(tt.a, tt.b)
            if resultado != tt.expected {
                t.Errorf("Somar(%d, %d) = %d; esperado %d",
                    tt.a, tt.b, resultado, tt.expected)
            }
        })
    }
}
```

### Testes Paralelos

```go
func TestOperacoes(t *testing.T) {
    t.Parallel()  // Este teste roda em paralelo com outros

    tests := []struct {
        name string
        fn   func() int
        want int
    }{
        {"soma", func() int { return Somar(1, 2) }, 3},
        {"mult", func() int { return Multiplicar(3, 4) }, 12},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            t.Parallel()  // Sub-testes também em paralelo
            got := tt.fn()
            if got != tt.want {
                t.Errorf("%s() = %d; want %d", tt.name, got, tt.want)
            }
        })
    }
}
```

### Test Helpers

```go
func TestHandler(t *testing.T) {
    // Helper reduz repetição
    store := setupTestStore(t)
    createTestData(t, store, 5)

    // ... teste real
}

// t.Helper() faz o erro apontar para quem chamou, não para o helper
func setupTestStore(t *testing.T) *MemoryStore {
    t.Helper()
    store := NewMemoryStore()
    if store == nil {
        t.Fatal("Falha ao criar store")
    }
    return store
}

func createTestData(t *testing.T, store *MemoryStore, count int) {
    t.Helper()
    for i := 0; i < count; i++ {
        err := store.Create(fmt.Sprintf("item-%d", i))
        if err != nil {
            t.Fatalf("Falha ao criar item %d: %v", i, err)
        }
    }
}
```

### Testando com Interfaces (Dependency Injection)

```go
// Interface no production code
type Repository interface {
    Get(id string) (*Item, error)
    Save(item *Item) error
}

// Implementação fake para testes
type FakeRepository struct {
    items map[string]*Item
    err   error  // Permite simular erros
}

func (f *FakeRepository) Get(id string) (*Item, error) {
    if f.err != nil {
        return nil, f.err
    }
    item, ok := f.items[id]
    if !ok {
        return nil, ErrNotFound
    }
    return item, nil
}

func (f *FakeRepository) Save(item *Item) error {
    if f.err != nil {
        return f.err
    }
    f.items[item.ID] = item
    return nil
}

// Teste usando fake
func TestService_GetItem(t *testing.T) {
    repo := &FakeRepository{
        items: map[string]*Item{
            "1": {ID: "1", Name: "Test"},
        },
    }
    service := NewService(repo)  // Injetar dependência

    item, err := service.GetItem("1")
    if err != nil {
        t.Fatalf("erro inesperado: %v", err)
    }
    if item.Name != "Test" {
        t.Errorf("nome = %q; esperado %q", item.Name, "Test")
    }
}
```

### Mock Clock (como infra-vision-analyzer)

```go
// Interface para abstração do tempo
type Clock interface {
    Now() time.Time
    After(d time.Duration) <-chan time.Time
}

// Implementação real
type RealClock struct{}

func (RealClock) Now() time.Time                         { return time.Now() }
func (RealClock) After(d time.Duration) <-chan time.Time  { return time.After(d) }

// Mock para testes
type MockClock struct {
    mu  sync.Mutex
    now time.Time
}

func NewMockClock(t time.Time) *MockClock {
    return &MockClock{now: t}
}

func (c *MockClock) Now() time.Time {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.now
}

func (c *MockClock) Advance(d time.Duration) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.now = c.now.Add(d)
}

// Teste que controla o tempo
func TestCacheExpiry(t *testing.T) {
    clock := NewMockClock(time.Now())
    cache := NewCache(clock, 5*time.Minute)

    cache.Set("key", "value")
    clock.Advance(6 * time.Minute)  // Avança 6 minutos

    _, ok := cache.Get("key")
    if ok {
        t.Error("item deveria ter expirado")
    }
}
```

### httptest

```go
func TestHealthHandler(t *testing.T) {
    // Criar request fake
    req := httptest.NewRequest("GET", "/health", nil)
    // Criar response recorder
    w := httptest.NewRecorder()

    // Chamar handler
    HealthHandler(w, req)

    // Verificar response
    resp := w.Result()
    if resp.StatusCode != http.StatusOK {
        t.Errorf("status = %d; esperado %d", resp.StatusCode, http.StatusOK)
    }

    body, _ := io.ReadAll(resp.Body)
    if !strings.Contains(string(body), "ok") {
        t.Errorf("body = %s; esperado conter 'ok'", body)
    }
}

// Testar servidor completo
func TestAPIIntegration(t *testing.T) {
    srv := httptest.NewServer(NewRouter())
    defer srv.Close()

    resp, err := http.Get(srv.URL + "/api/v1/items")
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        t.Errorf("status = %d; esperado 200", resp.StatusCode)
    }
}
```

### Coverage

```bash
go test -cover ./...                     # Coverage resumido
go test -coverprofile=coverage.out ./... # Gerar perfil
go tool cover -html=coverage.out         # Visualizar no browser
go tool cover -func=coverage.out         # Coverage por função
```

### Benchmarks

```go
func BenchmarkSomar(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Somar(100, 200)
    }
}

// Benchmark com setup
func BenchmarkBuscaSlice(b *testing.B) {
    slice := make([]int, 10000)
    for i := range slice {
        slice[i] = i
    }
    b.ResetTimer()  // Não conta o setup

    for i := 0; i < b.N; i++ {
        Contains(slice, 9999)
    }
}

// Comparar implementações
func BenchmarkBuscaLinear(b *testing.B) { /* ... */ }
func BenchmarkBuscaBinaria(b *testing.B) { /* ... */ }
func BenchmarkBuscaMap(b *testing.B) { /* ... */ }
```

```bash
go test -bench=. -benchmem ./...
# BenchmarkSomar-8    1000000000    0.28 ns/op    0 B/op    0 allocs/op
```

### Fuzzing (Go 1.18+)

```go
func FuzzParsearEntrada(f *testing.F) {
    // Seed corpus (exemplos iniciais)
    f.Add("42")
    f.Add("-1")
    f.Add("3.14")
    f.Add("")
    f.Add("abc")

    f.Fuzz(func(t *testing.T, input string) {
        // Go gera inputs aleatórios baseados no seed
        resultado, err := ParsearEntrada(input)
        if err != nil {
            return  // Erros são aceitáveis
        }
        // Verificar invariantes
        if resultado < 0 {
            t.Errorf("resultado negativo para input %q: %d", input, resultado)
        }
    })
}
```

```bash
go test -fuzz=FuzzParsearEntrada -fuzztime=30s
```

### TestMain (Setup/Teardown Global)

```go
func TestMain(m *testing.M) {
    // Setup global (antes de todos os testes)
    db := setupDatabase()

    // Rodar testes
    code := m.Run()

    // Teardown global (depois de todos os testes)
    db.Close()

    os.Exit(code)
}
```

## Testify — Assertions Profissionais

### Por que testify?

O `testing.T` nativo é poderoso, mas verboso para assertions complexas. `testify/assert` e `testify/require` são o padrão de facto em projetos Go profissionais.

### assert vs require

```go
import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestCreateUser(t *testing.T) {
    svc := NewUserService(fakeRepo)
    user, err := svc.Create(ctx, "alice", "alice@example.com")

    // require: PARA na primeira falha (use para pré-condições)
    require.NoError(t, err)
    require.NotNil(t, user)

    // assert: CONTINUA executando (use para validações independentes)
    assert.Equal(t, "alice", user.Name)
    assert.Equal(t, "alice@example.com", user.Email)
    assert.NotEmpty(t, user.ID)
    assert.WithinDuration(t, time.Now(), user.CreatedAt, time.Second)
}
```

**Regra:** `require` para o que impede o teste de continuar, `assert` para validações independentes.

### Assertions úteis

```go
assert.Contains(t, logs, "deploy started")     // substring
assert.Len(t, pods, 3)                          // tamanho
assert.Empty(t, errors)                          // vazio
assert.ElementsMatch(t, expected, actual)        // mesmos elementos, qualquer ordem
assert.JSONEq(t, expectedJSON, actualJSON)       // JSON semanticamente igual
assert.ErrorIs(t, err, ErrNotFound)             // error chain
assert.ErrorContains(t, err, "connection refused") // mensagem de erro
```

---

## gomock — Mocking com Code Generation

### Por que gomock?

Mocks manuais (como ensinado antes) funcionam para interfaces pequenas. Para interfaces com muitos métodos ou quando você precisa verificar **como** o mock foi chamado (quantas vezes, com quais argumentos, em qual ordem), gomock é a ferramenta certa.

### Instalação

```bash
go install go.uber.org/mock/mockgen@latest
```

### Gerando mocks

```bash
# A partir de uma interface no arquivo
mockgen -source=internal/ports/repository.go -destination=internal/mocks/mock_repository.go -package=mocks
```

### Usando no teste

```go
import (
    "testing"
    "go.uber.org/mock/gomock"
    "github.com/stretchr/testify/assert"
    "myapp/internal/mocks"
)

func TestServiceCreate(t *testing.T) {
    ctrl := gomock.NewController(t)

    mockRepo := mocks.NewMockUserRepository(ctrl)

    // Expectativa: Save deve ser chamado 1 vez com esses args
    mockRepo.EXPECT().
        Save(gomock.Any(), gomock.Eq(expectedUser)).
        Return(nil).
        Times(1)

    svc := NewUserService(mockRepo)
    err := svc.Create(context.Background(), expectedUser)
    assert.NoError(t, err)
}
```

### Matchers úteis

```go
gomock.Any()           // qualquer valor
gomock.Eq(value)       // valor exato
gomock.Nil()           // nil
gomock.Not(value)      // diferente de
gomock.InOrder(...)    // chamadas em ordem específica
```

---

## Testes por Camada — Repository, Service, Controller

### Estratégia

| Camada | O que testar | Como testar |
|--------|-------------|-------------|
| **Repository** | Queries, CRUD, edge cases | In-memory fake ou testcontainers |
| **Service** | Lógica de negócio, validações | gomock para repository |
| **Controller/Handler** | HTTP status, response body, headers | httptest + gomock para service |

### Exemplo: teste de service com gomock

```go
func TestDeployService_Rollback(t *testing.T) {
    ctrl := gomock.NewController(t)
    mockRepo := mocks.NewMockDeployRepository(ctrl)

    // Setup: deploy atual e anterior existem
    current := &Deploy{ID: "d2", Version: "v2", Active: true}
    previous := &Deploy{ID: "d1", Version: "v1", Active: false}

    mockRepo.EXPECT().GetActive(gomock.Any(), "api").Return(current, nil)
    mockRepo.EXPECT().GetPrevious(gomock.Any(), "api").Return(previous, nil)
    mockRepo.EXPECT().Deactivate(gomock.Any(), "d2").Return(nil)
    mockRepo.EXPECT().Activate(gomock.Any(), "d1").Return(nil)

    svc := NewDeployService(mockRepo)
    err := svc.Rollback(context.Background(), "api")

    require.NoError(t, err)
}
```

### Exemplo: teste de handler com httptest

```go
func TestDeployHandler_List(t *testing.T) {
    ctrl := gomock.NewController(t)
    mockSvc := mocks.NewMockDeployService(ctrl)

    deploys := []Deploy{{ID: "d1", Version: "v1"}}
    mockSvc.EXPECT().List(gomock.Any(), "api").Return(deploys, nil)

    handler := NewDeployHandler(mockSvc)
    req := httptest.NewRequest("GET", "/deploys?service=api", nil)
    rec := httptest.NewRecorder()

    handler.List(rec, req)

    assert.Equal(t, http.StatusOK, rec.Code)
    assert.Contains(t, rec.Body.String(), "v1")
}
```

> **Fonte:** Testes em Go — Do básico ao avançado (Mercado Livre, 2019)

---

## Conexão com infra-vision-analyzer

- **122 arquivos de teste** — testing é levado a sério
- **Table-driven tests** — `TestFindingHandler_ListFindings` com struct de casos
- **`t.Parallel()`** — sub-testes rodando em paralelo
- **`MockClock`** — abstração de tempo para testes determinísticos
- **In-memory stores** — `memory.Store` como fake para testes de handlers
- **Test helpers** — `createTestScanWithFindings(t, store, "scan-1", 5)`
- **Integration tests** — `integration_test.go` testando stack HTTP completa

## Labs

| # | Lab | Arquivo | Conceito |
|---|-----|---------|----------|
| 00 | Teste Básico: Calculadora | [lab_00_calc.go](labs/lab_00_calc.go) | testing, t.Error |
| 01 | Table-Driven: Validadores | [lab_01_validator.go](labs/lab_01_validator.go) | t.Run, struct |
| 02 | Mocks: Service | [lab_02_service.go](labs/lab_02_service.go) | Interface mocking |
| 03 | HTTP Testing: Handlers | [lab_03_handler.go](labs/lab_03_handler.go) | httptest |
| 04 | Benchmark: Busca | [lab_04_search.go](labs/lab_04_search.go) | b.N, benchmem |
| 05 | Testify | [lab_05_testify.go](labs/lab_05_testify.go) | assert, require, suite |
| 06 | gomock | [lab_06_gomock.go](labs/lab_06_gomock.go) | mockgen, EXPECT, matchers |

## Exercícios

| # | Exercício | Arquivo | Dificuldade |
|---|-----------|---------|-------------|
| 01 | Table-Driven CPF | [ex_01_table_cpf.go](exercicios/ex_01_table_cpf.go) | Médio |
| 02 | Benchmark Busca | [ex_02_benchmark_busca.go](exercicios/ex_02_benchmark_busca.go) | Médio |
| 03 | Mock Repository | [ex_03_mock_repo.go](exercicios/ex_03_mock_repo.go) | Difícil |
| 04 | MockClock | [ex_04_mock_clock.go](exercicios/ex_04_mock_clock.go) | Difícil |
| 05 | httptest Handler | [ex_05_httptest.go](exercicios/ex_05_httptest.go) | Médio |
| 06 | Fuzz Parser | [ex_06_fuzz.go](exercicios/ex_06_fuzz.go) | Difícil |
| 07 | TestMain | [ex_07_testmain.go](exercicios/ex_07_testmain.go) | Médio |
| 08 | **Projeto: Test Suite** | [ex_08_test_suite.go](exercicios/ex_08_test_suite.go) | Desafio |
| 09 | Testify + gomock | [ex_09_testify_gomock.go](exercicios/ex_09_testify_gomock.go) | Difícil |
| 10 | Testes por Camada | [ex_10_layer_tests.go](exercicios/ex_10_layer_tests.go) | Desafio |

## Critérios de Conclusão

- [ ] Escrever table-driven tests com 5+ casos
- [ ] Usar `t.Run` e `t.Parallel`
- [ ] Criar mocks baseados em interfaces
- [ ] Testar HTTP handlers com `httptest`
- [ ] Escrever benchmarks e interpretar resultados
- [ ] Alcançar 80%+ de coverage em um package
- [ ] Usar `go test -race` sem warnings
- [ ] Usar testify assert/require em testes
- [ ] Gerar mocks com gomock e verificar chamadas
- [ ] Escrever testes por camada (repo, service, handler)
- [ ] Completar todos os 10 exercícios

## Próximo Passo

[Fase 07 — A Rede Digital](../fase-07-a-rede/)

---

*Referência oficial: https://pkg.go.dev/testing, https://go.dev/blog/subtests*
