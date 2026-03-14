// Lab 05 — Security Basics
// Objetivo: JWT manual com HMAC, auth middleware, security headers,
//           sanitização, TLS e rate limiting
//
// Execute: go run lab_05_security.go
// Teste:
//   curl -X POST http://localhost:8085/login -d '{"username":"admin","password":"secret"}'
//   curl -H "Authorization: Bearer <token>" http://localhost:8085/api/protected
//   curl http://localhost:8085/api/protected  (sem token → 401)
//
// NOTA: Para TLS, gere certificados de teste:
//   openssl req -x509 -newkey rsa:2048 -keyout key.pem -out cert.pem -days 365 -nodes -subj "/CN=localhost"

package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ============================================================
// 1. JWT Manual com HMAC-SHA256
// ============================================================

// Segredo para assinar tokens — em produção, use variável de ambiente!
var jwtSecret = []byte("meu-segredo-super-secreto-nao-use-em-producao")

// JWTHeader é o header padrão do JWT
type JWTHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

// JWTPayload contém os claims do token
type JWTPayload struct {
	Sub  string `json:"sub"`  // subject (username)
	Role string `json:"role"` // role do usuário
	Iat  int64  `json:"iat"`  // issued at (timestamp)
	Exp  int64  `json:"exp"`  // expiration (timestamp)
}

// base64URLEncode codifica para base64url (sem padding)
func base64URLEncode(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

// base64URLDecode decodifica base64url
func base64URLDecode(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(s)
}

// generateJWT cria um token JWT assinado com HMAC-SHA256
func generateJWT(username, role string, ttl time.Duration) (string, error) {
	// Header
	header := JWTHeader{Alg: "HS256", Typ: "JWT"}
	headerJSON, _ := json.Marshal(header)
	headerB64 := base64URLEncode(headerJSON)

	// Payload
	now := time.Now()
	payload := JWTPayload{
		Sub:  username,
		Role: role,
		Iat:  now.Unix(),
		Exp:  now.Add(ttl).Unix(),
	}
	payloadJSON, _ := json.Marshal(payload)
	payloadB64 := base64URLEncode(payloadJSON)

	// Signature: HMAC-SHA256(header.payload, secret)
	message := headerB64 + "." + payloadB64
	mac := hmac.New(sha256.New, jwtSecret)
	mac.Write([]byte(message))
	signature := base64URLEncode(mac.Sum(nil))

	// Token: header.payload.signature
	token := message + "." + signature
	return token, nil
}

// validateJWT valida um token JWT e retorna o payload
func validateJWT(tokenStr string) (*JWTPayload, error) {
	// Dividir em 3 partes
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("token inválido: formato incorreto")
	}

	headerB64, payloadB64, signatureB64 := parts[0], parts[1], parts[2]

	// Verificar assinatura
	message := headerB64 + "." + payloadB64
	mac := hmac.New(sha256.New, jwtSecret)
	mac.Write([]byte(message))
	expectedSig := base64URLEncode(mac.Sum(nil))

	if !hmac.Equal([]byte(signatureB64), []byte(expectedSig)) {
		return nil, fmt.Errorf("token inválido: assinatura não confere")
	}

	// Decodificar payload
	payloadJSON, err := base64URLDecode(payloadB64)
	if err != nil {
		return nil, fmt.Errorf("token inválido: payload corrompido")
	}

	var payload JWTPayload
	if err := json.Unmarshal(payloadJSON, &payload); err != nil {
		return nil, fmt.Errorf("token inválido: payload mal formatado")
	}

	// Verificar expiração
	if time.Now().Unix() > payload.Exp {
		return nil, fmt.Errorf("token expirado")
	}

	return &payload, nil
}

// ============================================================
// 2. Auth Middleware
// ============================================================

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extrair token do header Authorization: Bearer <token>
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeErr(w, http.StatusUnauthorized, "token não fornecido")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			writeErr(w, http.StatusUnauthorized, "formato inválido, use: Bearer <token>")
			return
		}

		payload, err := validateJWT(parts[1])
		if err != nil {
			writeErr(w, http.StatusUnauthorized, err.Error())
			return
		}

		// Adiciona info do usuário ao header para os handlers downstream
		r.Header.Set("X-User", payload.Sub)
		r.Header.Set("X-Role", payload.Role)

		next.ServeHTTP(w, r)
	})
}

// ============================================================
// 3. Security Headers Middleware
// ============================================================

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Previne sniffing de MIME type
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// Previne clickjacking
		w.Header().Set("X-Frame-Options", "DENY")
		// Ativa XSS protection do browser
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		// Força HTTPS (em produção)
		w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		// Content Security Policy básico
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		// Controla referrer
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		next.ServeHTTP(w, r)
	})
}

// ============================================================
// 4. Rate Limiting por IP
// ============================================================

// rateLimiter armazena contadores por IP
type rateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitorInfo
	limit    int           // max requests
	window   time.Duration // janela de tempo
}

type visitorInfo struct {
	count    int
	windowStart time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	rl := &rateLimiter{
		visitors: make(map[string]*visitorInfo),
		limit:    limit,
		window:   window,
	}
	// Goroutine para limpar entradas antigas a cada minuto
	go func() {
		for {
			time.Sleep(1 * time.Minute)
			rl.cleanup()
		}
	}()
	return rl
}

func (rl *rateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	for ip, v := range rl.visitors {
		if now.Sub(v.windowStart) > rl.window {
			delete(rl.visitors, ip)
		}
	}
}

func (rl *rateLimiter) allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	v, exists := rl.visitors[ip]

	if !exists || now.Sub(v.windowStart) > rl.window {
		// Nova janela
		rl.visitors[ip] = &visitorInfo{count: 1, windowStart: now}
		return true
	}

	if v.count >= rl.limit {
		return false
	}

	v.count++
	return true
}

func (rl *rateLimiter) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extrair IP (sem porta)
		ip := r.RemoteAddr
		if idx := strings.LastIndex(ip, ":"); idx != -1 {
			ip = ip[:idx]
		}

		if !rl.allow(ip) {
			w.Header().Set("Retry-After", "60")
			writeErr(w, http.StatusTooManyRequests, "limite de requisições excedido")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// ============================================================
// 5. Input Sanitization
// ============================================================

// stripHTMLTags remove tags HTML de uma string (sanitização básica)
func stripHTMLTags(s string) string {
	var result strings.Builder
	inTag := false

	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			result.WriteRune(r)
		}
	}
	return result.String()
}

// ============================================================
// 6. Helpers
// ============================================================

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// ============================================================
// 7. Handlers
// ============================================================

// loginHandler autentica e retorna JWT
func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "use POST")
		return
	}

	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		writeErr(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	// Sanitizar input
	creds.Username = stripHTMLTags(creds.Username)

	// Validação simples (em produção, use bcrypt para senhas!)
	users := map[string]struct{ password, role string }{
		"admin": {"secret", "admin"},
		"user":  {"123456", "viewer"},
	}

	u, ok := users[creds.Username]
	if !ok || u.password != creds.Password {
		writeErr(w, http.StatusUnauthorized, "credenciais inválidas")
		return
	}

	// Gerar token com 1h de validade
	token, err := generateJWT(creds.Username, u.role, 1*time.Hour)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "erro ao gerar token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"token":   token,
		"expires": time.Now().Add(1 * time.Hour).Format(time.RFC3339),
		"type":    "Bearer",
	})
}

// protectedHandler requer autenticação
func protectedHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Header.Get("X-User")
	role := r.Header.Get("X-Role")

	writeJSON(w, http.StatusOK, map[string]string{
		"message": fmt.Sprintf("Bem-vindo, %s!", user),
		"user":    user,
		"role":    role,
	})
}

// sanitizeDemo demonstra sanitização de input
func sanitizeDemo(w http.ResponseWriter, r *http.Request) {
	input := r.URL.Query().Get("text")
	if input == "" {
		input = "<script>alert('xss')</script>Hello <b>World</b>!"
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"original":  input,
		"sanitized": stripHTMLTags(input),
	})
}

// ============================================================
// 8. Main
// ============================================================

func main() {
	fmt.Println("=== Security Basics ===")
	fmt.Println()

	// Rate limiter: 20 requests por minuto por IP
	limiter := newRateLimiter(20, 1*time.Minute)

	mux := http.NewServeMux()

	// Rotas públicas
	mux.HandleFunc("/login", loginHandler)
	mux.HandleFunc("/sanitize", sanitizeDemo)

	// Rotas protegidas (auth middleware)
	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("/api/protected", protectedHandler)
	mux.Handle("/api/", authMiddleware(protectedMux))

	// Stack: rate limiter → security headers → rotas
	handler := limiter.middleware(securityHeaders(mux))

	fmt.Println("Rotas:")
	fmt.Println("  POST /login                  → Obter JWT token")
	fmt.Println("  GET  /api/protected          → Rota protegida (requer Bearer token)")
	fmt.Println("  GET  /sanitize?text=<input>  → Demo de sanitização")
	fmt.Println()
	fmt.Println("Usuários de teste:")
	fmt.Println("  admin / secret  (role: admin)")
	fmt.Println("  user  / 123456  (role: viewer)")
	fmt.Println()
	fmt.Println("Rate limit: 20 req/min por IP")
	fmt.Println()

	// Para TLS (descomentar e fornecer certificados):
	// log.Fatal(http.ListenAndServeTLS(":8443", "cert.pem", "key.pem", handler))

	addr := ":8085"
	fmt.Printf("Servidor rodando em http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}
