# Fase 05 — A Grande Concorrência

> **Pergunta Gatilho:** "Se threads do sistema operacional são tão pesadas, como Go consegue rodar milhares de goroutines em uma máquina comum?"

## Analogia Feynman

Imagine um restaurante. O modelo **thread** é como ter um garçom para cada mesa — eficiente com poucas mesas, mas com 10.000 mesas você precisa de 10.000 garçons (impossível). O modelo **goroutine** é como ter 10 garçons super-eficientes que se revezam entre 10.000 mesas. Quando um garçom está esperando a cozinha preparar um prato, ele atende outra mesa em vez de ficar parado.

**Channels** são como o balcão de pedidos entre o salão e a cozinha: garçons colocam pedidos, cozinheiros retiram. Ninguém precisa gritar pelo restaurante. E o **select** é como um garçom olhando para 3 balcões ao mesmo tempo e atendendo o primeiro que tiver algo pronto.

> **Para DevOps/SRE/Platform Engineers:**
> Watch loops de operators, reconciliation concorrente, parallel health checks, fan-out para múltiplos clusters, rate limiting de API calls — concorrência é o coração de toda ferramenta de plataforma.

## Conceitos Fundamentais

### Goroutines

```go
// Goroutine = "go" + chamada de função
// Custo: ~2KB de stack (vs ~1MB de uma thread OS)
func main() {
    go processar("tarefa-1")  // Inicia goroutine
    go processar("tarefa-2")  // Outra goroutine
    go processar("tarefa-3")  // Mais uma

    // PROBLEMA: main() pode terminar antes das goroutines!
    time.Sleep(time.Second) // Solução ruim — nunca use em produção
}

func processar(nome string) {
    fmt.Printf("Processando %s\n", nome)
}
```

### sync.WaitGroup (Sincronização)

```go
func main() {
    var wg sync.WaitGroup

    urls := []string{
        "https://go.dev",
        "https://pkg.go.dev",
        "https://go.dev/blog",
    }

    for _, url := range urls {
        wg.Add(1)  // +1 goroutine para esperar
        go func(u string) {
            defer wg.Done()  // -1 quando terminar
            resp, err := http.Get(u)
            if err != nil {
                fmt.Printf("Erro: %s\n", err)
                return
            }
            defer resp.Body.Close()
            fmt.Printf("%s → %d\n", u, resp.StatusCode)
        }(url)
    }

    wg.Wait()  // Espera TODAS terminarem
    fmt.Println("Todas as requisições completadas")
}
```

### Channels

```go
// Unbuffered channel — síncrono (bloqueia até alguém ler/escrever)
ch := make(chan string)

go func() {
    ch <- "mensagem"  // Envia (bloqueia até alguém ler)
}()

msg := <-ch  // Recebe (bloqueia até alguém enviar)

// Buffered channel — assíncrono (bloqueia quando cheio)
ch := make(chan string, 100)  // Buffer de 100 mensagens
ch <- "msg1"  // Não bloqueia (buffer tem espaço)
ch <- "msg2"  // Não bloqueia

// Channels direcionais (type safety)
func produtor(out chan<- int) {    // Só envia
    out <- 42
}

func consumidor(in <-chan int) {   // Só recebe
    valor := <-in
    fmt.Println(valor)
}

// Fechar channel (sinaliza que não há mais dados)
close(ch)

// Iterar até fechar
for msg := range ch {
    fmt.Println(msg)
}
```

### Select (Multiplexação)

```go
// select = switch para channels
func main() {
    ch1 := make(chan string)
    ch2 := make(chan string)

    go func() {
        time.Sleep(100 * time.Millisecond)
        ch1 <- "resultado de ch1"
    }()
    go func() {
        time.Sleep(200 * time.Millisecond)
        ch2 <- "resultado de ch2"
    }()

    // Espera o PRIMEIRO que estiver pronto
    select {
    case msg := <-ch1:
        fmt.Println(msg)
    case msg := <-ch2:
        fmt.Println(msg)
    case <-time.After(1 * time.Second):
        fmt.Println("Timeout!")
    }
}

// Select em loop (como o WebSocket Hub do infra-vision-analyzer)
func (h *Hub) run() {
    for {
        select {
        case reg := <-h.register:
            // Registrar cliente
        case unreg := <-h.unregister:
            // Remover cliente
        case msg := <-h.broadcast:
            // Enviar para todos
        case <-h.done:
            return  // Shutdown graceful
        }
    }
}
```

### Patterns de Concorrência

#### Worker Pool

```go
func workerPool(jobs <-chan int, results chan<- int, numWorkers int) {
    var wg sync.WaitGroup

    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func(workerID int) {
            defer wg.Done()
            for job := range jobs {  // Recebe até channel fechar
                resultado := processarJob(job)
                results <- resultado
            }
        }(i)
    }

    wg.Wait()
    close(results)
}

func main() {
    jobs := make(chan int, 100)
    results := make(chan int, 100)

    // Iniciar 5 workers
    go workerPool(jobs, results, 5)

    // Enviar 50 jobs
    for i := 0; i < 50; i++ {
        jobs <- i
    }
    close(jobs)

    // Coletar resultados
    for r := range results {
        fmt.Println(r)
    }
}
```

#### Pipeline

```go
// Estágio 1: Gerar números
func gerar(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for _, n := range nums {
            out <- n
        }
    }()
    return out
}

// Estágio 2: Dobrar
func dobrar(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for n := range in {
            out <- n * 2
        }
    }()
    return out
}

// Estágio 3: Filtrar pares
func filtrarPares(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for n := range in {
            if n%2 == 0 {
                out <- n
            }
        }
    }()
    return out
}

// Pipeline: gerar → dobrar → filtrar
func main() {
    pipeline := filtrarPares(dobrar(gerar(1, 2, 3, 4, 5)))
    for v := range pipeline {
        fmt.Println(v)  // 2, 4, 6, 8, 10
    }
}
```

#### Fan-Out / Fan-In

```go
// Fan-Out: distribuir trabalho para N goroutines
func fanOut(in <-chan int, n int) []<-chan int {
    channels := make([]<-chan int, n)
    for i := 0; i < n; i++ {
        channels[i] = worker(in)
    }
    return channels
}

// Fan-In: coletar resultados de múltiplos channels
func fanIn(channels ...<-chan int) <-chan int {
    var wg sync.WaitGroup
    merged := make(chan int)

    for _, ch := range channels {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for v := range c {
                merged <- v
            }
        }(ch)
    }

    go func() {
        wg.Wait()
        close(merged)
    }()

    return merged
}
```

### Sincronização

#### sync.Mutex e sync.RWMutex

```go
// Mutex — acesso exclusivo (1 escritor OU 1 leitor)
type SafeCounter struct {
    mu    sync.Mutex
    count map[string]int
}

func (c *SafeCounter) Increment(key string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.count[key]++
}

// RWMutex — múltiplos leitores OU 1 escritor
// (como ServiceFactory do infra-vision-analyzer)
type Cache struct {
    mu   sync.RWMutex
    data map[string]string
}

func (c *Cache) Get(key string) (string, bool) {
    c.mu.RLock()           // Múltiplos podem ler simultaneamente
    defer c.mu.RUnlock()
    val, ok := c.data[key]
    return val, ok
}

func (c *Cache) Set(key, value string) {
    c.mu.Lock()            // Exclusivo para escrita
    defer c.mu.Unlock()
    c.data[key] = value
}

// Double-Check Locking (pattern avançado)
func (c *Cache) GetOrCreate(key string, create func() string) string {
    c.mu.RLock()
    if val, ok := c.data[key]; ok {
        c.mu.RUnlock()
        return val
    }
    c.mu.RUnlock()

    c.mu.Lock()
    defer c.mu.Unlock()
    // Verificar novamente (outra goroutine pode ter criado)
    if val, ok := c.data[key]; ok {
        return val
    }
    val := create()
    c.data[key] = val
    return val
}
```

#### sync.Once

```go
var (
    instance *Database
    once     sync.Once
)

func GetDB() *Database {
    once.Do(func() {
        instance = &Database{} // Executado EXATAMENTE uma vez
    })
    return instance
}
```

### errgroup (golang.org/x/sync/errgroup)

```go
// errgroup = WaitGroup + tratamento de erros + cancelamento automático
// Pacote: golang.org/x/sync/errgroup

// Básico: Go() lança goroutine, Wait() retorna o primeiro erro
var g errgroup.Group

g.Go(func() error {
    return buscarDoBanco()
})
g.Go(func() error {
    return chamarAPI()
})

if err := g.Wait(); err != nil {
    log.Fatal(err) // Primeiro erro encontrado
}

// WithContext: cancela todas as goroutines quando uma falha
g, ctx := errgroup.WithContext(context.Background())

g.Go(func() error {
    // Se esta falhar, ctx é cancelado para todas as outras
    return operacaoCritica(ctx)
})
g.Go(func() error {
    // Verifica cancelamento via ctx.Done()
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
        return operacaoSecundaria(ctx)
    }
})

// SetLimit: controla concorrência máxima (como semáforo)
var gLimited errgroup.Group
gLimited.SetLimit(5) // Máximo 5 goroutines simultâneas

for _, url := range urls {
    url := url
    gLimited.Go(func() error {
        return fetch(url)
    })
}
gLimited.Wait()
```

### Context

```go
// Context com timeout
func buscarDados(ctx context.Context) ([]byte, error) {
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.example.com", nil)
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err  // Retorna erro se timeout
    }
    defer resp.Body.Close()
    return io.ReadAll(resp.Body)
}

// Context com cancelamento
func processar(ctx context.Context) {
    ctx, cancel := context.WithCancel(ctx)
    defer cancel()

    go func() {
        // Trabalho longo...
        select {
        case <-ctx.Done():
            fmt.Println("Cancelado:", ctx.Err())
            return
        default:
            // Continuar trabalhando
        }
    }()
}

// Context com valores (como logger do infra-vision-analyzer)
type loggerKey struct{}

func WithLogger(ctx context.Context, logger *zap.Logger) context.Context {
    return context.WithValue(ctx, loggerKey{}, logger)
}

func LoggerFromContext(ctx context.Context) *zap.Logger {
    if l, ok := ctx.Value(loggerKey{}).(*zap.Logger); ok {
        return l
    }
    return zap.NewNop()
}
```

### Race Detector

```bash
# Detectar race conditions automaticamente
go run -race main.go
go test -race ./...

# SEMPRE use em desenvolvimento e CI!
```

## Conexão com infra-vision-analyzer

- **WebSocket Hub** — goroutine única com select + channels para register/unregister/broadcast
- **Buffered channels** — `make(chan *broadcast, 1000)` para backpressure
- **sync.RWMutex** — double-check locking no `ServiceFactory`
- **sync.Map** — lock-free no `PromptCache`
- **atomic.Int64** — contadores sem lock
- **Context** — propagado por toda a stack (handler → service → repository)
- **Worker pool** — `DocumentProcessingConfig` com `WorkerCount` e `WorkerQueueSize`

## Labs

| # | Lab | Arquivo | Conceito |
|---|-----|---------|----------|
| 00 | Goroutines Básicas | [lab_00_goroutines.go](labs/lab_00_goroutines.go) | go, WaitGroup |
| 01 | Channels | [lab_01_channels.go](labs/lab_01_channels.go) | Buffered, unbuffered |
| 02 | Select | [lab_02_select.go](labs/lab_02_select.go) | Multiplexação |
| 03 | Worker Pool | [lab_03_worker_pool.go](labs/lab_03_worker_pool.go) | Pool pattern |
| 04 | Pipeline | [lab_04_pipeline.go](labs/lab_04_pipeline.go) | Stage pipeline |
| 05 | Context | [lab_05_context.go](labs/lab_05_context.go) | Timeout, cancel |
| 06 | errgroup | [lab_06_errgroup.go](labs/lab_06_errgroup.go) | Erros + concorrência |

## Exercícios

| # | Exercício | Arquivo | Dificuldade |
|---|-----------|---------|-------------|
| 01 | Download Paralelo | [ex_01_download.go](exercicios/ex_01_download.go) | Médio |
| 02 | Producer-Consumer | [ex_02_producer_consumer.go](exercicios/ex_02_producer_consumer.go) | Médio |
| 03 | Worker Pool | [ex_03_worker_pool.go](exercicios/ex_03_worker_pool.go) | Difícil |
| 04 | Pipeline 3 Estágios | [ex_04_pipeline.go](exercicios/ex_04_pipeline.go) | Difícil |
| 05 | Fan-Out/Fan-In | [ex_05_fan_out_in.go](exercicios/ex_05_fan_out_in.go) | Difícil |
| 06 | Rate Limiter | [ex_06_rate_limiter.go](exercicios/ex_06_rate_limiter.go) | Difícil |
| 07 | Cache Thread-Safe | [ex_07_cache.go](exercicios/ex_07_cache.go) | Difícil |
| 08 | Context Timeout | [ex_08_context.go](exercicios/ex_08_context.go) | Médio |
| 09 | Race Detector | [ex_09_race.go](exercicios/ex_09_race.go) | Médio |
| 10 | **Projeto: Pipeline Processor** | [ex_10_pipeline_processor.go](exercicios/ex_10_pipeline_processor.go) | Desafio |
| 11 | errgroup | [ex_11_errgroup.go](exercicios/ex_11_errgroup.go) | Médio-Difícil |

## Critérios de Conclusão

- [ ] Lançar goroutines e sincronizar com WaitGroup
- [ ] Usar channels buffered e unbuffered
- [ ] Implementar select com timeout
- [ ] Construir worker pool funcional
- [ ] Construir pipeline com 3+ estágios
- [ ] Proteger dados com Mutex/RWMutex
- [ ] Usar context para cancelamento e timeout
- [ ] Usar errgroup para concorrência com tratamento de erros
- [ ] Código passa `go run -race` sem warnings
- [ ] Completar todos os 11 exercícios

## Próximo Passo

[Fase 06 — O Teste é Lei](../fase-06-o-teste/)

---

*Referência oficial: https://go.dev/tour/concurrency, https://go.dev/blog/pipelines, https://pkg.go.dev/golang.org/x/sync/errgroup*
