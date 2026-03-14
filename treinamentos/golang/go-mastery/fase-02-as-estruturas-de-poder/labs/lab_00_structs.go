// Lab 00 — Structs e Embedding em Go
// Objetivo: Dominar structs, embedding (composição), tags e comparação
// Inspirado no pattern BaseResource do infra-vision-analyzer
//
// Execute: go run lab_00_structs.go

package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// ============================================================
// 1. STRUCT BÁSICO
// ============================================================

// Servidor representa uma máquina na infraestrutura
type Servidor struct {
	Nome      string
	IP        string
	Porta     int
	Ativo     bool
	CriadoEm time.Time
}

// ============================================================
// 2. STRUCT COM TAGS (json, yaml, etc.)
// ============================================================

// Recurso representa um recurso cloud com tags JSON
type Recurso struct {
	ID        string            `json:"id"`
	Tipo      string            `json:"type"`
	Regiao    string            `json:"region"`
	Tags      map[string]string `json:"tags,omitempty"`
	Custo     float64           `json:"cost"`
	Ativo     bool              `json:"active"`
	CriadoEm time.Time         `json:"created_at"`
}

// ============================================================
// 3. EMBEDDING — Composição (inspirado em BaseResource)
// ============================================================

// BaseResource é o "pai" embarcado — todo recurso tem esses campos
type BaseResource struct {
	ID        string
	Tipo      string
	Provedor  string
	Regiao    string
	Tags      map[string]string
	CriadoEm time.Time
}

// Resumo retorna descrição do recurso base
func (b BaseResource) Resumo() string {
	return fmt.Sprintf("[%s] %s (%s/%s)", b.ID, b.Tipo, b.Provedor, b.Regiao)
}

// TemTag verifica se o recurso tem uma tag específica
func (b BaseResource) TemTag(chave string) bool {
	_, ok := b.Tags[chave]
	return ok
}

// EC2Instance "herda" de BaseResource via embedding
type EC2Instance struct {
	BaseResource          // embedding (não é herança, é composição!)
	InstanceType string
	AMI          string
	Estado       string
}

// S3Bucket "herda" de BaseResource
type S3Bucket struct {
	BaseResource
	Publico    bool
	Versionado bool
	Tamanho    int64 // bytes
}

// ============================================================
// 4. STRUCT ANÔNIMO
// ============================================================

// Usado para tipos one-off, testes ou configuração temporária

// ============================================================
// 5. STRUCT COMPARAÇÃO
// ============================================================

// Ponto é comparável (todos os campos são comparáveis)
type Ponto struct {
	X, Y int
}

// NaoComparavel contém slice (não pode usar ==)
type NaoComparavel struct {
	Nome   string
	Dados  []int // slices não são comparáveis!
}

func main() {
	fmt.Println("=== Structs e Embedding em Go ===\n")

	// ============================================================
	// 1. Criação e acesso a structs
	// ============================================================
	fmt.Println("--- 1. Struct Básico ---")

	// Literal com campos nomeados (recomendado)
	srv1 := Servidor{
		Nome:      "web-01",
		IP:        "192.168.1.10",
		Porta:     8080,
		Ativo:     true,
		CriadoEm: time.Now(),
	}
	fmt.Printf("  srv1: %+v\n", srv1)

	// Acessar campos
	fmt.Printf("  Nome: %s, IP: %s, Porta: %d\n", srv1.Nome, srv1.IP, srv1.Porta)

	// Ponteiro para struct (acesso transparente — Go desreferencia automaticamente)
	srv2 := &Servidor{Nome: "db-01", IP: "192.168.1.20", Porta: 5432}
	fmt.Printf("  srv2.Nome = %s (via ponteiro, sem *)\n", srv2.Nome)

	// Zero value de struct: todos os campos com zero value
	var srv3 Servidor
	fmt.Printf("  Zero value: Nome=%q, Porta=%d, Ativo=%t\n",
		srv3.Nome, srv3.Porta, srv3.Ativo)

	// ============================================================
	// 2. Struct tags e JSON
	// ============================================================
	fmt.Println("\n--- 2. Struct Tags (JSON) ---")

	recurso := Recurso{
		ID:     "vpc-abc123",
		Tipo:   "VPC",
		Regiao: "us-east-1",
		Tags:   map[string]string{"env": "prod", "team": "platform"},
		Custo:  45.50,
		Ativo:  true,
	}

	// Serializar para JSON
	jsonBytes, _ := json.MarshalIndent(recurso, "  ", "  ")
	fmt.Printf("  JSON:\n  %s\n", string(jsonBytes))

	// Deserializar de JSON
	jsonStr := `{"id":"s3-xyz","type":"S3","region":"sa-east-1","cost":120.00,"active":true}`
	var r2 Recurso
	json.Unmarshal([]byte(jsonStr), &r2)
	fmt.Printf("  Parsed: ID=%s, Tipo=%s, Custo=%.2f\n", r2.ID, r2.Tipo, r2.Custo)

	// omitempty: Tags é nil, então não aparece no JSON
	r3 := Recurso{ID: "rds-001", Tipo: "RDS", Custo: 200}
	j3, _ := json.Marshal(r3)
	fmt.Printf("  omitempty (sem tags): %s\n", string(j3))

	// ============================================================
	// 3. Embedding — composição
	// ============================================================
	fmt.Println("\n--- 3. Embedding (Composição) ---")

	ec2 := EC2Instance{
		BaseResource: BaseResource{
			ID:       "i-abc123",
			Tipo:     "EC2",
			Provedor: "AWS",
			Regiao:   "us-east-1",
			Tags:     map[string]string{"env": "prod", "app": "api"},
			CriadoEm: time.Now(),
		},
		InstanceType: "t3.medium",
		AMI:          "ami-0123456789",
		Estado:       "running",
	}

	// Campos do BaseResource são "promovidos" — acesso direto!
	fmt.Printf("  ec2.ID = %s (campo promovido)\n", ec2.ID)
	fmt.Printf("  ec2.Tipo = %s\n", ec2.Tipo)
	fmt.Printf("  ec2.InstanceType = %s (campo próprio)\n", ec2.InstanceType)

	// Métodos também são promovidos
	fmt.Printf("  ec2.Resumo() = %s\n", ec2.Resumo())
	fmt.Printf("  ec2.TemTag(\"env\") = %t\n", ec2.TemTag("env"))

	// Acesso explícito ao embedded (quando necessário)
	fmt.Printf("  ec2.BaseResource.ID = %s (acesso explícito)\n", ec2.BaseResource.ID)

	// Segundo tipo com embedding
	s3 := S3Bucket{
		BaseResource: BaseResource{
			ID:       "s3-mybucket",
			Tipo:     "S3",
			Provedor: "AWS",
			Regiao:   "sa-east-1",
			Tags:     map[string]string{"env": "dev"},
		},
		Publico:    false,
		Versionado: true,
		Tamanho:    1024 * 1024 * 500, // 500 MB
	}
	fmt.Printf("  s3.Resumo() = %s\n", s3.Resumo())
	fmt.Printf("  s3.Publico = %t, Versionado = %t\n", s3.Publico, s3.Versionado)

	// ============================================================
	// 4. Struct anônimo
	// ============================================================
	fmt.Println("\n--- 4. Struct Anônimo ---")

	// Útil para configurações one-off, testes, respostas de API
	config := struct {
		Host    string
		Porta   int
		Debug   bool
		Timeout time.Duration
	}{
		Host:    "localhost",
		Porta:   8080,
		Debug:   true,
		Timeout: 30 * time.Second,
	}
	fmt.Printf("  config: %+v\n", config)

	// Slice de structs anônimos (comum em testes table-driven)
	testes := []struct {
		entrada  int
		esperado int
	}{
		{1, 1},
		{2, 4},
		{3, 9},
	}
	fmt.Printf("  testes: %v\n", testes)

	// ============================================================
	// 5. Comparação de structs
	// ============================================================
	fmt.Println("\n--- 5. Comparação de Structs ---")

	p1 := Ponto{X: 3, Y: 4}
	p2 := Ponto{X: 3, Y: 4}
	p3 := Ponto{X: 1, Y: 2}

	fmt.Printf("  p1 == p2: %t (mesmos valores)\n", p1 == p2)
	fmt.Printf("  p1 == p3: %t (valores diferentes)\n", p1 == p3)

	// Structs com slices NÃO podem usar ==
	// var nc1, nc2 NaoComparavel
	// nc1 == nc2 → ERRO de compilação!
	fmt.Println("  NaoComparavel: não pode usar == (contém slice)")
	fmt.Println("  Use reflect.DeepEqual() para structs não comparáveis")

	// Structs podem ser chaves de map (se comparáveis)
	distancias := map[Ponto]float64{
		{0, 0}: 0,
		{3, 4}: 5,
		{6, 8}: 10,
	}
	fmt.Printf("  distancias[{3,4}] = %.0f\n", distancias[Ponto{3, 4}])

	// ============================================================
	// 6. CONSTRUCTOR PATTERN (New function)
	// ============================================================
	fmt.Println("\n--- 6. Constructor Pattern ---")

	// Go não tem construtores, mas o padrão é NewXxx()
	novoServidor := func(nome, ip string, porta int) *Servidor {
		return &Servidor{
			Nome:      nome,
			IP:        ip,
			Porta:     porta,
			Ativo:     true,
			CriadoEm: time.Now(),
		}
	}

	srv := novoServidor("api-01", "10.0.1.5", 3000)
	fmt.Printf("  NewServidor: %s (%s:%d) ativo=%t\n",
		srv.Nome, srv.IP, srv.Porta, srv.Ativo)

	fmt.Println("\n" + strings.Repeat("─", 55))
	fmt.Println("Lição: Structs são o fundamento de tipos compostos em Go.")
	fmt.Println("Embedding = composição (não herança). Campos e métodos são promovidos.")
	fmt.Println("Tags controlam serialização (json, yaml, db).")
}
