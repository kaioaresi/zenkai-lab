// Lab 03 — Builder Pattern com Fluent API
// Objetivo: Construir objetos complexos passo a passo com validacao,
// similar ao FindingBuilder do infra-vision-analyzer.
//
// Execute: go run lab_03_builder.go

package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// ============================================================
// 1. DOMAIN — Struct complexa (muitos campos)
// ============================================================

// Severity representa a severidade de um finding
type Severity string

const (
	SeverityCritical Severity = "CRITICAL"
	SeverityHigh     Severity = "HIGH"
	SeverityMedium   Severity = "MEDIUM"
	SeverityLow      Severity = "LOW"
	SeverityInfo     Severity = "INFO"
)

// Finding representa uma descoberta de seguranca
// Struct complexa com muitos campos — candidato perfeito para Builder
type Finding struct {
	ID           string
	Title        string
	Description  string
	Severity     Severity
	ResourceID   string
	ResourceType string
	ResourceName string
	Category     string
	Remediation  string
	References   []string
	Tags         map[string]string
	CreatedAt    time.Time
}

func (f Finding) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Finding: %s\n", f.ID))
	sb.WriteString(fmt.Sprintf("  Title:        %s\n", f.Title))
	sb.WriteString(fmt.Sprintf("  Severity:     %s\n", f.Severity))
	sb.WriteString(fmt.Sprintf("  Category:     %s\n", f.Category))
	sb.WriteString(fmt.Sprintf("  Resource:     %s (%s) — %s\n", f.ResourceName, f.ResourceType, f.ResourceID))
	sb.WriteString(fmt.Sprintf("  Description:  %s\n", f.Description))
	sb.WriteString(fmt.Sprintf("  Remediation:  %s\n", f.Remediation))
	if len(f.References) > 0 {
		sb.WriteString(fmt.Sprintf("  References:   %s\n", strings.Join(f.References, ", ")))
	}
	if len(f.Tags) > 0 {
		sb.WriteString("  Tags:         ")
		for k, v := range f.Tags {
			sb.WriteString(fmt.Sprintf("%s=%s ", k, v))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// ============================================================
// 2. BUILDER — Construcao fluente com validacao
// ============================================================

// FindingBuilder constroi um Finding passo a passo
type FindingBuilder struct {
	finding Finding
	errors  []error
}

// NewFinding cria um builder com valores padrao
func NewFinding(id string) *FindingBuilder {
	return &FindingBuilder{
		finding: Finding{
			ID:        id,
			Severity:  SeverityInfo,
			Tags:      make(map[string]string),
			CreatedAt: time.Now(),
		},
	}
}

// WithTitle define o titulo
func (b *FindingBuilder) WithTitle(title string) *FindingBuilder {
	if title == "" {
		b.errors = append(b.errors, errors.New("title cannot be empty"))
	}
	b.finding.Title = title
	return b
}

// WithDescription define a descricao
func (b *FindingBuilder) WithDescription(desc string) *FindingBuilder {
	b.finding.Description = desc
	return b
}

// WithSeverity define a severidade
func (b *FindingBuilder) WithSeverity(s Severity) *FindingBuilder {
	b.finding.Severity = s
	return b
}

// WithResource define o recurso associado
func (b *FindingBuilder) WithResource(id, resourceType, name string) *FindingBuilder {
	if id == "" {
		b.errors = append(b.errors, errors.New("resource ID cannot be empty"))
	}
	b.finding.ResourceID = id
	b.finding.ResourceType = resourceType
	b.finding.ResourceName = name
	return b
}

// WithCategory define a categoria
func (b *FindingBuilder) WithCategory(category string) *FindingBuilder {
	b.finding.Category = category
	return b
}

// WithRemediation define a remediacao sugerida
func (b *FindingBuilder) WithRemediation(remediation string) *FindingBuilder {
	b.finding.Remediation = remediation
	return b
}

// WithReference adiciona uma referencia
func (b *FindingBuilder) WithReference(ref string) *FindingBuilder {
	b.finding.References = append(b.finding.References, ref)
	return b
}

// WithTag adiciona uma tag
func (b *FindingBuilder) WithTag(key, value string) *FindingBuilder {
	b.finding.Tags[key] = value
	return b
}

// Build valida e retorna o Finding ou erro
func (b *FindingBuilder) Build() (Finding, error) {
	// Validacoes adicionais
	if b.finding.Title == "" {
		b.errors = append(b.errors, errors.New("title is required"))
	}
	if b.finding.ResourceID == "" {
		b.errors = append(b.errors, errors.New("resource is required"))
	}

	if len(b.errors) > 0 {
		return Finding{}, fmt.Errorf("build failed: %w", errors.Join(b.errors...))
	}

	return b.finding, nil
}

// ============================================================
// 3. DEMONSTRACAO
// ============================================================

func main() {
	fmt.Println("=== Builder Pattern com Fluent API ===\n")

	// --- Exemplo 1: Builder com method chaining ---
	fmt.Println("--- Exemplo 1: Finding completo ---")
	finding, err := NewFinding("f-001").
		WithTitle("Security Group permite acesso irrestrito").
		WithDescription("A Security Group sg-abc123 permite ingress 0.0.0.0/0 na porta 22 (SSH)").
		WithSeverity(SeverityHigh).
		WithResource("sg-abc123", "AWS::EC2::SecurityGroup", "web-server-sg").
		WithCategory("network-security").
		WithRemediation("Restrinja o acesso SSH ao IP do bastion host ou VPN").
		WithReference("https://docs.aws.amazon.com/vpc/latest/userguide/VPC_SecurityGroups.html").
		WithReference("CIS AWS Benchmark 5.2").
		WithTag("environment", "production").
		WithTag("team", "platform").
		Build()

	if err != nil {
		fmt.Printf("  ERRO: %v\n", err)
	} else {
		fmt.Println(finding)
	}

	// --- Exemplo 2: Finding simples ---
	fmt.Println("--- Exemplo 2: Finding minimo ---")
	finding2, err := NewFinding("f-002").
		WithTitle("Bucket S3 publico").
		WithSeverity(SeverityCritical).
		WithResource("bucket-logs", "AWS::S3::Bucket", "company-logs").
		Build()

	if err != nil {
		fmt.Printf("  ERRO: %v\n", err)
	} else {
		fmt.Println(finding2)
	}

	// --- Exemplo 3: Build com erro de validacao ---
	fmt.Println("--- Exemplo 3: Validacao falha ---")
	_, err = NewFinding("f-003").
		WithTitle(""). // titulo vazio
		WithSeverity(SeverityMedium).
		// Sem resource
		Build()

	if err != nil {
		fmt.Printf("  ERRO (esperado): %v\n", err)
	}

	fmt.Println("\n" + "---------------------------------------------")
	fmt.Println("PONTO CHAVE — Builder Pattern:")
	fmt.Println("  1. Fluent API: cada metodo retorna *Builder (method chaining)")
	fmt.Println("  2. Build() valida tudo e retorna (T, error)")
	fmt.Println("  3. Erros acumulam durante a construcao")
	fmt.Println("  4. Campos opcionais: basta nao chamar o metodo")
	fmt.Println("  5. Imutabilidade: Build() retorna valor, nao ponteiro")
}
