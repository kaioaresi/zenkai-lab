// Exercício 09 — JWT Auth Flow
// Dificuldade: Difícil
//
// OBJETIVO:
// Implementar um fluxo completo de autenticação JWT:
// - Endpoint de login que retorna token
// - Endpoints protegidos que requerem token válido
// - Middleware que valida o token
//
// ENDPOINTS:
//   POST /auth/login       → Recebe username/password, retorna JWT
//   GET  /api/profile      → Retorna dados do usuário (protegido)
//   GET  /api/admin/users  → Lista usuários (protegido, role=admin)
//
// JWT (implementação manual com crypto/hmac):
// - Header: {"alg":"HS256","typ":"JWT"}
// - Payload: {"sub":"username","role":"admin","exp":timestamp}
// - Signature: HMAC-SHA256(base64(header).base64(payload), secret)
// - Token: base64(header).base64(payload).base64(signature)
//
// REQUISITOS:
// - Gerar JWT com HMAC-SHA256 (sem biblioteca externa)
// - Token expira em 1 hora
// - Middleware extrai token do header Authorization: Bearer <token>
// - Verificar assinatura e expiração
// - Rota /api/admin/* verifica role=admin
// - Usuários de teste: admin/admin123 (admin), user/user123 (viewer)
// - Porta: 9009
//
// EXEMPLO:
//   # Login
//   curl -X POST http://localhost:9009/auth/login \
//     -d '{"username":"admin","password":"admin123"}'
//   → {"token":"eyJhbGciOiJIUzI1NiIs...","expires_in":"1h"}
//
//   # Acesso protegido
//   curl -H "Authorization: Bearer eyJhbGci..." http://localhost:9009/api/profile
//   → {"user":"admin","role":"admin"}
//
//   # Sem token
//   curl http://localhost:9009/api/profile
//   → 401 {"error":"token não fornecido"}
//
//   # Role insuficiente
//   curl -H "Authorization: Bearer <user-token>" http://localhost:9009/api/admin/users
//   → 403 {"error":"permissão insuficiente"}
//
// DICAS:
// - Use crypto/hmac e crypto/sha256 para HMAC
// - Use encoding/base64.RawURLEncoding (sem padding)
// - strings.SplitN(authHeader, " ", 2) para separar "Bearer" do token
// - Veja lab_05_security.go como referência

package main

func main() {
	// TODO: Implemente aqui
}
