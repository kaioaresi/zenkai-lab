// Exercício 02 — Builder Pattern
//
// Objetivo:
//   Implementar o padrão Builder para construir um struct Alert complexo.
//   Inspirado no FindingBuilder do infra-vision-analyzer.
//
// Requisitos:
//   - Struct Alert com: Title, Severity, Source, Message, Tags, Timestamp
//   - AlertBuilder com métodos fluentes (retornam *AlertBuilder)
//   - Métodos: WithTitle, WithSeverity, WithSource, WithMessage, WithTag
//   - Build() retorna (Alert, error) — validar campos obrigatórios
//   - Severities válidas: "low", "medium", "high", "critical"
//
// Saída esperada:
//   Alert{Title:"CPU Alta", Severity:"high", Source:"monitor",
//         Tags:map[env:prod], ...}
//   Erro: título é obrigatório
//   Erro: severidade inválida: "extreme"
//
// Dicas:
//   - Builder armazena estado parcial e valida no Build()
//   - Cada método With* retorna o próprio builder (method chaining)
//   - Use time.Now() para Timestamp padrão
//   - Tags: map[string]string inicializado lazy (no primeiro WithTag)
//
// Execute: go run ex_02_builder.go

package main

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Alert representa um alerta de infraestrutura
type Alert struct {
	Title     string
	Severity  string
	Source    string
	Message   string
	Tags      map[string]string
	Timestamp time.Time
}

// AlertBuilder constrói Alerts passo a passo
type AlertBuilder struct {
	// TODO: Adicionar campos internos para armazenar estado
	title     string
	severity  string
	source    string
	message   string
	tags      map[string]string
	Timestamp time.Time
}

// NewAlertBuilder cria um novo builder
func NewAlertBuilder() *AlertBuilder {
	return &AlertBuilder{}
}

// WithTitle define o título do alerta
func (b *AlertBuilder) WithTitle(title string) *AlertBuilder {
	b.title = title
	return b
}

// WithSeverity define a severidade
func (b *AlertBuilder) WithSeverity(severity string) *AlertBuilder {
	// TODO: Armazenar severity e retornar b
	b.severity = severity
	return b
}

// WithSource define a fonte do alerta
func (b *AlertBuilder) WithSource(source string) *AlertBuilder {
	// TODO: Armazenar source e retornar b
	b.source = source
	return b
}

// WithMessage define a mensagem detalhada
func (b *AlertBuilder) WithMessage(msg string) *AlertBuilder {
	// TODO: Armazenar message e retornar b
	b.message = msg
	return b
}

// WithTag adiciona uma tag (chave-valor)
func (b *AlertBuilder) WithTag(key, value string) *AlertBuilder {
	// TODO: Inicializar map se nil, adicionar tag, retornar b
	if b.tags == nil {
		b.tags = make(map[string]string)
	}

	b.tags[key] = value

	return b
}

// Build valida e constrói o Alert final
func (b *AlertBuilder) Build() (Alert, error) {
	// TODO: 1. Validar que Title não está vazio
	// TODO: 2. Validar que Severity é válida ("low","medium","high","critical")
	// TODO: 3. Definir valores padrão (Source="unknown", Timestamp=time.Now())
	// TODO: 4. Construir e retornar Alert

	if b.title == "" {
		return Alert{}, fmt.Errorf("Erro: título é obrigatório")
	}
	var severities = []string{"low", "medium", "high", "critical"}
	if !slices.Contains(severities, strings.ToLower(b.severity)) {
		return Alert{}, fmt.Errorf("Erro: severidade inválida: '%s'", b.severity)
	}

	source := b.source
	if source == "" {
		b.source = "unknown"
	}

	if b.Timestamp.IsZero() {
		b.Timestamp = time.Now()
	}

	return Alert{Title: b.title, Message: b.message, Severity: b.severity, Source: b.source, Timestamp: b.Timestamp, Tags: b.tags}, nil
}

func main() {
	fmt.Println("=== Exercício: Builder Pattern ===")

	// Caso 1: Builder com todos os campos
	alert1, err := NewAlertBuilder().
		WithTitle("CPU acima de 90%").
		WithSeverity("high").
		WithSource("cloudwatch").
		WithMessage("Instância i-abc123 com CPU a 95% por 5 minutos").
		WithTag("env", "prod").
		WithTag("team", "platform").
		Build()

	if err != nil {
		fmt.Printf("  Erro: %v\n", err)
	} else {
		fmt.Printf("  Alert: %+v\n", alert1)
	}

	// Caso 2: Sem título (deve falhar)
	_, err = NewAlertBuilder().
		WithSeverity("low").
		Build()
	fmt.Printf("  Sem título: %v\n", err)

	// Caso 3: Severidade inválida (deve falhar)
	_, err = NewAlertBuilder().
		WithTitle("Teste").
		WithSeverity("extreme").
		Build()
	fmt.Printf("  Severidade inválida: %v\n", err)

	// Caso 4: Campos mínimos (defaults aplicados)
	alert4, err := NewAlertBuilder().
		WithTitle("Disco cheio").
		WithSeverity("critical").
		Build()
	if err == nil {
		fmt.Printf("  Mínimo: Title=%s, Source=%s\n", alert4.Title, alert4.Source)
	}
}
