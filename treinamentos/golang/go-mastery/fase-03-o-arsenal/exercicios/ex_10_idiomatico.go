// =============================================================================
// Exercício 10 — Refatoração Idiomática
// =============================================================================
//
// Dificuldade: Médio
//
// Você recebeu código Go funcional mas NÃO idiomático de um colega.
// Sua missão: refatorar cada função para Go idiomático sem alterar o comportamento.
//
// Regras:
// - Cada função tem uma versão "original" que funciona mas não é idiomática
// - Crie a versão idiomática na função correspondente marcada com TODO
// - O comportamento deve ser IDÊNTICO (mesmos inputs → mesmos outputs)
// - Use: strings.EqualFold, slices.Contains, early return, append spread
//
// Dicas:
// - strings.EqualFold(a, b) compara sem case sensitivity e sem alocação
// - slices.Contains(slice, elem) substitui loops de busca
// - Guard clauses (early return) eliminam if-else aninhados
// - append(a, b...) substitui loops de cópia
//
// Teste: go run ex_10_idiomatico.go
// =============================================================================

package main

import (
	"fmt"
)

// =============================================================================
// 1. Refatore: use strings.EqualFold
// =============================================================================

// Original — funciona mas aloca memória desnecessariamente
func findServiceOriginal(services []string, target string) int {
	count := 0
	for _, s := range services {
		// strings.ToLower em cada iteração = muita alocação
		if len(s) == len(target) {
			match := true
			for i := 0; i < len(s); i++ {
				c1 := s[i]
				c2 := target[i]
				if c1 >= 'A' && c1 <= 'Z' {
					c1 += 32
				}
				if c2 >= 'A' && c2 <= 'Z' {
					c2 += 32
				}
				if c1 != c2 {
					match = false
					break
				}
			}
			if match {
				count++
			}
		}
	}
	return count
}

// TODO: Refatore usando strings.EqualFold
func findServiceIdiomatico(services []string, target string) int {
	// TODO: Implemente aqui
	// Dica: strings.EqualFold(a, b) faz comparação case-insensitive
	_ = services
	_ = target
	return 0
}

// =============================================================================
// 2. Refatore: use slices.Contains + early return
// =============================================================================

// Original — funciona mas é verboso e tem nesting desnecessário
func validateConfigOriginal(env, region, tier string) error {
	validEnvs := []string{"dev", "staging", "prod"}
	validRegions := []string{"us-east-1", "us-west-2", "eu-west-1", "sa-east-1"}
	validTiers := []string{"free", "pro", "enterprise"}

	envValid := false
	for _, e := range validEnvs {
		if e == env {
			envValid = true
			break
		}
	}

	if envValid {
		regionValid := false
		for _, r := range validRegions {
			if r == region {
				regionValid = true
				break
			}
		}

		if regionValid {
			tierValid := false
			for _, t := range validTiers {
				if t == tier {
					tierValid = true
					break
				}
			}

			if tierValid {
				return nil
			} else {
				return fmt.Errorf("tier inválido: %s", tier)
			}
		} else {
			return fmt.Errorf("região inválida: %s", region)
		}
	} else {
		return fmt.Errorf("ambiente inválido: %s", env)
	}
}

// TODO: Refatore usando slices.Contains + early return (guard clauses)
func validateConfigIdiomatico(env, region, tier string) error {
	// TODO: Implemente aqui
	// Dica: slices.Contains(validEnvs, env) + guard clauses
	_ = env
	_ = region
	_ = tier
	return nil
}

// =============================================================================
// 3. Refatore: use append spread + slices functions
// =============================================================================

// Original — funciona mas faz merges e dedup de forma manual e verbosa
func mergeAndDedup(lists ...[]string) []string {
	// Merge manual
	var all []string
	for _, list := range lists {
		for _, item := range list {
			all = append(all, item)
		}
	}

	// Dedup manual
	seen := make(map[string]bool)
	var result []string
	for _, item := range all {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}
	return result
}

// TODO: Refatore o merge usando append spread
// O dedup pode continuar com map (não tem stdlib para isso)
func mergeAndDedupIdiomatico(lists ...[]string) []string {
	// TODO: Implemente aqui
	// Dica: para merge, use append(all, list...) em vez de loop interno
	_ = lists
	return nil
}

// =============================================================================
// 4. Refatore: escopo mínimo de variáveis
// =============================================================================

// Original — variáveis com escopo maior que o necessário
func parseHostPortOriginal(addr string) (string, int, error) {
	host := ""
	port := 0
	var err error

	parts := make([]string, 0)
	current := ""
	for _, c := range addr {
		if c == ':' {
			parts = append(parts, current)
			current = ""
		} else {
			current += string(c)
		}
	}
	parts = append(parts, current)

	if len(parts) != 2 {
		err = fmt.Errorf("formato inválido: %s (esperado host:port)", addr)
		return host, port, err
	}

	host = parts[0]
	if host == "" {
		err = fmt.Errorf("host vazio")
		return host, port, err
	}

	port = 0
	for _, c := range parts[1] {
		if c < '0' || c > '9' {
			err = fmt.Errorf("porta inválida: %s", parts[1])
			return host, port, err
		}
		port = port*10 + int(c-'0')
	}

	return host, port, nil
}

// TODO: Refatore usando strings.Cut, strconv.Atoi, early return
func parseHostPortIdiomatico(addr string) (string, int, error) {
	// TODO: Implemente aqui
	// Dica: strings.Cut(addr, ":") retorna (before, after, found)
	//       strconv.Atoi(s) converte string para int
	_ = addr
	return "", 0, nil
}

// =============================================================================
// Verificação
// =============================================================================

func main() {
	fmt.Println("=== Exercício 10: Refatoração Idiomática ===")
	fmt.Println()

	// Teste 1
	services := []string{"API-Gateway", "Auth-Service", "api-gateway", "DB-Proxy"}
	orig := findServiceOriginal(services, "api-gateway")
	idio := findServiceIdiomatico(services, "api-gateway")
	fmt.Printf("1. findService: original=%d, idiomático=%d %s\n", orig, idio, check(orig, idio))

	// Teste 2
	err1 := validateConfigOriginal("prod", "us-east-1", "pro")
	err2 := validateConfigIdiomatico("prod", "us-east-1", "pro")
	fmt.Printf("2. validateConfig (válido): original=%v, idiomático=%v %s\n", err1, err2, checkErr(err1, err2))

	err1 = validateConfigOriginal("prod", "invalid", "pro")
	err2 = validateConfigIdiomatico("prod", "invalid", "pro")
	fmt.Printf("   validateConfig (inválido): original=%q, idiomático=%q %s\n", err1, err2, checkErrMsg(err1, err2))

	// Teste 3
	l1 := []string{"host-1", "host-2"}
	l2 := []string{"host-2", "host-3"}
	l3 := []string{"host-1", "host-4"}
	r1 := mergeAndDedup(l1, l2, l3)
	r2 := mergeAndDedupIdiomatico(l1, l2, l3)
	fmt.Printf("3. mergeAndDedup: original=%v, idiomático=%v %s\n", r1, r2, checkSlice(r1, r2))

	// Teste 4
	h1, p1, e1 := parseHostPortOriginal("localhost:8080")
	h2, p2, e2 := parseHostPortIdiomatico("localhost:8080")
	fmt.Printf("4. parseHostPort: original=(%s,%d,%v), idiomático=(%s,%d,%v) %s\n",
		h1, p1, e1, h2, p2, e2, checkHostPort(h1, p1, e1, h2, p2, e2))
}

func check(a, b int) string {
	if a == b {
		return "✅"
	}
	return "❌"
}

func checkErr(a, b error) string {
	if (a == nil) == (b == nil) {
		return "✅"
	}
	return "❌"
}

func checkErrMsg(a, b error) string {
	if a == nil && b == nil {
		return "✅"
	}
	if a != nil && b != nil && a.Error() == b.Error() {
		return "✅"
	}
	return "❌"
}

func checkSlice(a, b []string) string {
	if len(a) != len(b) {
		return "❌"
	}
	for i := range a {
		if a[i] != b[i] {
			return "❌"
		}
	}
	return "✅"
}

func checkHostPort(h1 string, p1 int, e1 error, h2 string, p2 int, e2 error) string {
	if h1 == h2 && p1 == p2 && ((e1 == nil) == (e2 == nil)) {
		return "✅"
	}
	return "❌"
}
