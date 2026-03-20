# Fase 07 — A Rede Digital

> **Pergunta Gatilho:** "Por que Go se tornou a linguagem preferida para construir APIs e microserviços?"

## Analogia Feynman

Imagine que `net/http` é como um restaurante básico: tem cozinha, salão e garçons. Funciona, mas se você quiser um restaurante sofisticado com sommelier, maître e decoração temática, precisa adicionar. O `chi` router é como contratar um gerente profissional que organiza garçons (handlers), define regras da casa (middleware) e gerencia reservas (rotas) — sem trocar a cozinha.

**Middleware** é como uma esteira de aeroporto: seu pacote (request) passa por vários checkpoints (logging, auth, rate limiting) antes de chegar ao destino (handler). Cada checkpoint pode inspecionar, modificar ou rejeitar o pacote.

> **Para DevOps/SRE/Platform Engineers:**
> Webhooks de admission, APIs internas de plataforma, health/readiness probes, endpoints de métricas — HTTP é a lingua franca da infra moderna.

## Conceitos Fundamentais

### net/http Básico

```go
// Servidor simples
func main() {
    // Handler function
    http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]string{
            "message": "Hello, Gopher!",
        })
    })

    // Iniciar servidor
    fmt.Println("Servidor rodando em :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

### Handler Interface

```go
// A interface mais importante do net/http
type Handler interface {
    ServeHTTP(w http.ResponseWriter, r *http.Request)
}

// Struct que implementa Handler
type HealthHandler struct {
    version string
}

func (h *HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{
        "status":  "ok",
        "version": h.version,
    })
}

// HandlerFunc — adapter (função → Handler)
http.Handle("/health", &HealthHandler{version: "1.0"})
http.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("pong"))
})
```

### Go 1.22+ ServeMux — Method Matching e Wildcards

```go
// Antes do Go 1.22, http.ServeMux era muito básico.
// Agora suporta method matching e path parameters!

mux := http.NewServeMux()

// Method matching
mux.HandleFunc("GET /api/items", listItems)
mux.HandleFunc("POST /api/items", createItem)

// Wildcards (path parameters!)
mux.HandleFunc("GET /api/items/{id}", getItem)
mux.HandleFunc("DELETE /api/items/{id}", deleteItem)

// Acessar path parameter
func getItem(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")  // novo em Go 1.22!
    // ...
}

// Wildcard que captura o restante do path
mux.HandleFunc("GET /files/{path...}", serveFile)

// Com isso, para muitos projetos você NÃO precisa do Chi!
// Use Chi quando precisar de: middleware stack, route groups, regex routes
```

### Chi Router

```go
import "github.com/go-chi/chi/v5"

func NewRouter(logger *zap.Logger, store Store) *chi.Mux {
    r := chi.NewRouter()

    // Middleware stack (como infra-vision-analyzer)
    r.Use(LoggingMiddleware(logger))
    r.Use(SecurityMiddleware())
    r.Use(CORSMiddleware())

    // Rotas agrupadas
    r.Route("/api/v1", func(r chi.Router) {
        // Itens
        r.Route("/items", func(r chi.Router) {
            r.Get("/", listItems)          // GET /api/v1/items
            r.Post("/", createItem)        // POST /api/v1/items
            r.Route("/{id}", func(r chi.Router) {
                r.Get("/", getItem)        // GET /api/v1/items/{id}
                r.Put("/", updateItem)     // PUT /api/v1/items/{id}
                r.Delete("/", deleteItem)  // DELETE /api/v1/items/{id}
            })
        })

        // Health
        r.Get("/health", healthCheck)
    })

    return r
}
```

### Handler Pattern Profissional

```go
// Handler como struct com dependências injetadas
// (exatamente como infra-vision-analyzer faz)
type ItemHandler struct {
    logger *zap.Logger
    store  ItemStore  // Interface, não implementação
}

func NewItemHandler(logger *zap.Logger, store ItemStore) *ItemHandler {
    return &ItemHandler{logger: logger, store: store}
}

func (h *ItemHandler) List(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    items, err := h.store.List(ctx)
    if err != nil {
        h.logger.Error("falha ao listar items", zap.Error(err))
        writeError(w, http.StatusInternalServerError, "internal error")
        return
    }

    writeJSON(w, http.StatusOK, items)
}

func (h *ItemHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")

    item, err := h.store.Get(r.Context(), id)
    if err != nil {
        if errors.Is(err, ErrNotFound) {
            writeError(w, http.StatusNotFound, "item not found")
            return
        }
        writeError(w, http.StatusInternalServerError, "internal error")
        return
    }

    writeJSON(w, http.StatusOK, item)
}

// Helpers de resposta
func writeJSON(w http.ResponseWriter, status int, data any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
    writeJSON(w, status, map[string]string{"error": message})
}
```

### Middleware Pattern

```go
// Middleware = func(next http.Handler) http.Handler
// (mesmo pattern do infra-vision-analyzer)

// Logging middleware
func LoggingMiddleware(logger *zap.Logger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()

            // Wrapper para capturar status code
            wrapped := &responseWriter{ResponseWriter: w, statusCode: 200}

            next.ServeHTTP(wrapped, r)

            logger.Info("HTTP request",
                zap.String("method", r.Method),
                zap.String("path", r.URL.Path),
                zap.Int("status", wrapped.statusCode),
                zap.Duration("duration", time.Since(start)),
            )
        })
    }
}

// ResponseWriter wrapper (pattern do infra-vision-analyzer)
type responseWriter struct {
    http.ResponseWriter
    statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
    rw.statusCode = code
    rw.ResponseWriter.WriteHeader(code)
}

// Rate limiting middleware
func RateLimitMiddleware(rps int) func(http.Handler) http.Handler {
    limiter := rate.NewLimiter(rate.Limit(rps), rps)
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            if !limiter.Allow() {
                writeError(w, http.StatusTooManyRequests, "rate limit exceeded")
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}
```

### Input Validation

```go
import "github.com/go-playground/validator/v10"

var validate = validator.New()

type CreateItemRequest struct {
    Name        string `json:"name" validate:"required,min=3,max=100"`
    Description string `json:"description" validate:"max=500"`
    Priority    int    `json:"priority" validate:"gte=1,lte=5"`
    Email       string `json:"email" validate:"required,email"`
}

func (h *ItemHandler) Create(w http.ResponseWriter, r *http.Request) {
    var req CreateItemRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeError(w, http.StatusBadRequest, "invalid JSON")
        return
    }

    if err := validate.Struct(req); err != nil {
        writeError(w, http.StatusBadRequest, err.Error())
        return
    }

    // ... criar item
}
```

### Graceful Shutdown

```go
func main() {
    srv := &http.Server{
        Addr:    ":8080",
        Handler: NewRouter(),
    }

    // Iniciar em goroutine
    go func() {
        fmt.Println("Servidor iniciado em :8080")
        if err := srv.ListenAndServe(); err != http.ErrServerClosed {
            log.Fatalf("Erro: %v", err)
        }
    }()

    // Esperar sinal de shutdown
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    fmt.Println("Desligando servidor...")

    // Dar 30s para requests em andamento terminarem
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    if err := srv.Shutdown(ctx); err != nil {
        log.Fatalf("Shutdown forçado: %v", err)
    }

    fmt.Println("Servidor desligado com sucesso")
}
```

### Segurança Web

#### JWT Authentication Middleware

```go
import "github.com/golang-jwt/jwt/v5"

func AuthMiddleware(secret []byte) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            tokenStr := r.Header.Get("Authorization")
            if tokenStr == "" || !strings.HasPrefix(tokenStr, "Bearer ") {
                writeError(w, http.StatusUnauthorized, "missing token")
                return
            }
            tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")

            token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
                if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
                    return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
                }
                return secret, nil
            })
            if err != nil || !token.Valid {
                writeError(w, http.StatusUnauthorized, "invalid token")
                return
            }

            // Adicionar claims ao context
            claims := token.Claims.(jwt.MapClaims)
            ctx := context.WithValue(r.Context(), "user", claims["sub"])
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```

#### TLS/HTTPS

```go
// Servidor com TLS
srv := &http.Server{
    Addr:    ":443",
    Handler: router,
    TLSConfig: &tls.Config{
        MinVersion: tls.VersionTLS12,
        CipherSuites: []uint16{
            tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
            tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
        },
    },
}
log.Fatal(srv.ListenAndServeTLS("cert.pem", "key.pem"))
```

#### Security Headers Middleware

```go
func SecurityHeadersMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("X-Content-Type-Options", "nosniff")
        w.Header().Set("X-Frame-Options", "DENY")
        w.Header().Set("X-XSS-Protection", "1; mode=block")
        w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
        w.Header().Set("Content-Security-Policy", "default-src 'self'")
        w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
        next.ServeHTTP(w, r)
    })
}
```

#### Input Sanitization Beyond Struct Tags

```go
import "html"

// Sanitizar input antes de processar
func sanitizeInput(s string) string {
    s = strings.TrimSpace(s)
    s = html.EscapeString(s)        // Previne XSS
    return s
}

// SQL injection — NUNCA concatene strings em queries!
// ❌ db.Query("SELECT * FROM users WHERE id = " + id)
// ✅ db.Query("SELECT * FROM users WHERE id = $1", id)
```

### WebSocket

```go
import "github.com/gorilla/websocket"

// Upgrader transforma HTTP em conexão WebSocket
var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
    CheckOrigin: func(r *http.Request) bool {
        return true // Em produção, valide a origem!
    },
}

// Handler que faz o upgrade
func wsHandler(w http.ResponseWriter, r *http.Request) {
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Printf("Erro no upgrade: %v", err)
        return
    }
    defer conn.Close()

    for {
        // Ler mensagem do cliente
        msgType, msg, err := conn.ReadMessage()
        if err != nil {
            break // cliente desconectou
        }
        // Ecoar mensagem de volta (echo server)
        conn.WriteMessage(msgType, msg)
    }
}

// Hub pattern — broadcast para múltiplos clientes
// Cada cliente tem goroutines separadas para read e write.
// O Hub centraliza o broadcast via channels, garantindo thread-safety.
```

#### OWASP Top 10 — Checklist para Go

```
1. Injection          → Use parameterized queries, nunca concatene SQL
2. Broken Auth        → JWT com expiração, bcrypt para senhas
3. Sensitive Data     → TLS obrigatório, nunca logue senhas/tokens
4. XXE               → Go encoding/xml é seguro por padrão
5. Broken Access      → Middleware de autorização por rota
6. Misconfiguration   → Headers de segurança, desabilitar debug em prod
7. XSS               → html.EscapeString(), Content-Security-Policy
8. Deserialization    → Validar JSON input com struct tags
9. Components         → go mod audit, Dependabot
10. Logging           → Logging estruturado, sem dados sensíveis
```

## Conexão com infra-vision-analyzer

- **Chi router** — roteamento com grupos e middleware stack
- **Handler structs** — `DeepScanHandler`, `FindingHandler` com DI
- **Middleware chain** — logging, security, CORS, rate limiting
- **`responseWriter` wrapper** — captura status code para logging
- **`go-playground/validator`** — validação de input
- **WebSocket** — `websocket.Handler` para updates em tempo real
- **Graceful shutdown** — `signal.Notify` + `srv.Shutdown`

## Labs

| # | Lab | Arquivo | Conceito |
|---|-----|---------|----------|
| 00 | HTTP Básico | [lab_00_http.go](labs/lab_00_http.go) | net/http, handlers |
| 01 | Chi Router | [lab_01_chi.go](labs/lab_01_chi.go) | Roteamento, params |
| 02 | Middleware | [lab_02_middleware.go](labs/lab_02_middleware.go) | Middleware pattern |
| 03 | JSON API | [lab_03_json_api.go](labs/lab_03_json_api.go) | CRUD completo |
| 04 | Graceful Shutdown | [lab_04_shutdown.go](labs/lab_04_shutdown.go) | Signals, context |
| 05 | Security | [lab_05_security.go](labs/lab_05_security.go) | JWT, TLS, headers |
| 06 | WebSocket | [lab_06_websocket.go](labs/lab_06_websocket.go) | Upgrade, broadcast, conexões |

## Exercícios

| # | Exercício | Arquivo | Dificuldade |
|---|-----------|---------|-------------|
| 01 | Servidor JSON | [ex_01_json_server.go](exercicios/ex_01_json_server.go) | Fácil |
| 02 | CRUD com Chi | [ex_02_crud_chi.go](exercicios/ex_02_crud_chi.go) | Médio |
| 03 | Logging Middleware | [ex_03_logging.go](exercicios/ex_03_logging.go) | Médio |
| 04 | Rate Limiter | [ex_04_rate_limiter.go](exercicios/ex_04_rate_limiter.go) | Difícil |
| 05 | ResponseWriter Wrapper | [ex_05_response_wrapper.go](exercicios/ex_05_response_wrapper.go) | Médio |
| 06 | Input Validation | [ex_06_validation.go](exercicios/ex_06_validation.go) | Médio |
| 07 | Graceful Shutdown | [ex_07_graceful.go](exercicios/ex_07_graceful.go) | Difícil |
| 08 | **Projeto: REST API** | [ex_08_rest_api.go](exercicios/ex_08_rest_api.go) | Desafio |
| 09 | Security Middleware | [ex_09_security.go](exercicios/ex_09_security.go) | Difícil |
| 10 | WebSocket Notificações | [ex_10_websocket.go](exercicios/ex_10_websocket.go) | Difícil |

## Critérios de Conclusão

- [ ] Criar servidor HTTP com `net/http`
- [ ] Usar `chi` router com rotas agrupadas
- [ ] Implementar handlers como structs com DI
- [ ] Construir middleware chain (logging + auth)
- [ ] Validar input com tags
- [ ] Implementar graceful shutdown
- [ ] Testar handlers com `httptest`
- [ ] Implementar JWT authentication middleware
- [ ] Configurar security headers
- [ ] Implementar servidor WebSocket com broadcast
- [ ] Completar todos os 10 exercícios

## Próximo Passo

[Fase 08 — O Artesão de CLIs](../fase-08-o-artesao/)

---

*Referência oficial: https://pkg.go.dev/net/http, https://go.dev/doc/articles/wiki/*
