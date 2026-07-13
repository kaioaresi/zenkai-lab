package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

var secret = []byte("lab-secret-change-me")

type claims struct {
	Subject string `json:"sub"`
	Role    string `json:"role"`
	Tenant  string `json:"tenant"`
	Exp     int64  `json:"exp"`
}

type ctxKey string

func main() {
	fmt.Println("=== Lab 08: Auth Middleware ===")

	customerToken := issueToken(claims{Subject: "user-123", Role: "cliente", Tenant: "tenant-a", Exp: time.Now().Add(15 * time.Minute).Unix()})
	adminToken := issueToken(claims{Subject: "admin-1", Role: "admin", Tenant: "tenant-a", Exp: time.Now().Add(15 * time.Minute).Unix()})
	expiredToken := issueToken(claims{Subject: "old-user", Role: "admin", Tenant: "tenant-a", Exp: time.Now().Add(-time.Minute).Unix()})

	fmt.Println("Cliente token:", customerToken)
	fmt.Println("Admin token:  ", adminToken)
	fmt.Println()

	mux := http.NewServeMux()
	mux.Handle("/perfil", authMiddleware(http.HandlerFunc(profileHandler)))
	mux.Handle("/admin/produtos", authMiddleware(requireRole("admin", http.HandlerFunc(adminHandler))))

	runScenario("cliente acessa /perfil", "/perfil", customerToken, mux)
	runScenario("cliente tenta /admin", "/admin/produtos", customerToken, mux)
	runScenario("admin acessa /admin", "/admin/produtos", adminToken, mux)
	runScenario("token expirado", "/perfil", expiredToken, mux)
	runScenario("sem token", "/perfil", "", mux)
}

func issueToken(c claims) string {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payloadBytes, _ := json.Marshal(c)
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	unsigned := header + "." + payload
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(unsigned))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return unsigned + "." + signature
}

func parseToken(token string) (claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return claims{}, fmt.Errorf("token malformado")
	}

	unsigned := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(unsigned))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return claims{}, fmt.Errorf("assinatura invalida")
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return claims{}, err
	}
	var c claims
	if err := json.Unmarshal(payload, &c); err != nil {
		return claims{}, err
	}
	if time.Now().Unix() > c.Exp {
		return claims{}, fmt.Errorf("token expirado")
	}
	return c, nil
}

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		token := strings.TrimPrefix(auth, "Bearer ")
		if token == "" || token == auth {
			http.Error(w, "401 missing bearer token", http.StatusUnauthorized)
			return
		}

		c, err := parseToken(token)
		if err != nil {
			http.Error(w, "401 "+err.Error(), http.StatusUnauthorized)
			return
		}
		r.Header.Set("X-Subject", c.Subject)
		r.Header.Set("X-Role", c.Role)
		r.Header.Set("X-Tenant", c.Tenant)
		next.ServeHTTP(w, r)
	})
}

func requireRole(role string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Role") != role {
			http.Error(w, "403 role insuficiente", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func profileHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "perfil subject=%s role=%s tenant=%s", r.Header.Get("X-Subject"), r.Header.Get("X-Role"), r.Header.Get("X-Tenant"))
}

func adminHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "admin autorizado para %s", r.Header.Get("X-Subject"))
}

func runScenario(name, path, token string, handler http.Handler) {
	req, _ := http.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := &responseRecorder{header: http.Header{}}
	handler.ServeHTTP(rec, req)
	fmt.Printf("%-24s -> HTTP %d %s\n", name, rec.status, strings.TrimSpace(rec.body.String()))
}

type responseRecorder struct {
	header http.Header
	status int
	body   strings.Builder
}

func (r *responseRecorder) Header() http.Header    { return r.header }
func (r *responseRecorder) WriteHeader(status int) { r.status = status }
func (r *responseRecorder) Write(p []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.body.Write(p)
}
