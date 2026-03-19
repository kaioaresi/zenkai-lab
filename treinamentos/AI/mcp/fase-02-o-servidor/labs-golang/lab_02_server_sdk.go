/*
LAB 2: Servidor MCP com SDK mcp-go
====================================
Objetivo: Construir um servidor MCP real usando o SDK mcp-go,
          com tools tipadas, schema correto e error handling.

Setup:
  go mod init mcp-lab-02
  go get github.com/mark3labs/mcp-go@latest

Rodar:
  go run lab_02_server_sdk.go

Conectar ao Claude Code (.mcp.json):
  {
    "mcpServers": {
      "lab02": {
        "command": "go",
        "args": ["run", "<caminho>/lab_02_server_sdk.go"]
      }
    }
  }

Feynman: "Implemente, conecte ao Claude Code, e explique o que aparece
          em 'Tools' sem olhar para o código."
*/
package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"strings"
	"unicode"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	// Cria o servidor MCP com metadados
	s := server.NewMCPServer(
		"lab02-server",
		"1.0.0",
		server.WithToolCapabilities(false), // false = lista de tools não muda dinamicamente
	)

	// =============================================
	// TOOL 1: calculadora
	// =============================================
	// O schema define EXATAMENTE o que o Claude vai enviar.
	// Se omitir um campo "required", o Claude pode não enviar.
	s.AddTool(
		mcp.NewTool("calcular",
			mcp.WithDescription("Realiza operações matemáticas básicas entre dois números"),
			mcp.WithNumber("a",
				mcp.Required(),
				mcp.Description("Primeiro operando"),
			),
			mcp.WithNumber("b",
				mcp.Required(),
				mcp.Description("Segundo operando"),
			),
			mcp.WithString("operacao",
				mcp.Required(),
				mcp.Description("Operação: soma, subtracao, multiplicacao, divisao, potencia"),
				mcp.Enum("soma", "subtracao", "multiplicacao", "divisao", "potencia"),
			),
		),
		handleCalcular,
	)

	// =============================================
	// TOOL 2: analisar_texto
	// =============================================
	s.AddTool(
		mcp.NewTool("analisar_texto",
			mcp.WithDescription("Analisa um texto e retorna estatísticas: palavras, caracteres, frases, idioma estimado"),
			mcp.WithString("texto",
				mcp.Required(),
				mcp.Description("Texto a ser analisado"),
			),
		),
		handleAnalisarTexto,
	)

	// =============================================
	// TOOL 3: converter_unidade
	// =============================================
	s.AddTool(
		mcp.NewTool("converter_unidade",
			mcp.WithDescription("Converte entre unidades de medida (temperatura, distância, peso)"),
			mcp.WithNumber("valor",
				mcp.Required(),
				mcp.Description("Valor a converter"),
			),
			mcp.WithString("de",
				mcp.Required(),
				mcp.Description("Unidade de origem: celsius, fahrenheit, kelvin, km, miles, kg, lbs"),
			),
			mcp.WithString("para",
				mcp.Required(),
				mcp.Description("Unidade de destino: celsius, fahrenheit, kelvin, km, miles, kg, lbs"),
			),
		),
		handleConverterUnidade,
	)

	log.Println("Servidor MCP lab02 iniciado via stdio...")
	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("Erro ao servir stdio: %v", err)
	}
}

// ========================================
// HANDLERS
// ========================================

func handleCalcular(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	a, err := req.RequireFloat("a")
	if err != nil {
		return mcp.NewToolResultError("'a' deve ser um número"), nil
	}
	b, err := req.RequireFloat("b")
	if err != nil {
		return mcp.NewToolResultError("'b' deve ser um número"), nil
	}
	op, err := req.RequireString("operacao")
	if err != nil {
		return mcp.NewToolResultError("'operacao' é obrigatória"), nil
	}

	var resultado float64
	switch op {
	case "soma":
		resultado = a + b
	case "subtracao":
		resultado = a - b
	case "multiplicacao":
		resultado = a * b
	case "divisao":
		if b == 0 {
			return mcp.NewToolResultError("divisão por zero não é permitida"), nil
		}
		resultado = a / b
	case "potencia":
		resultado = math.Pow(a, b)
	default:
		return mcp.NewToolResultError(fmt.Sprintf("operacao '%s' não suportada", op)), nil
	}

	// Formata o resultado evitando notação científica desnecessária
	texto := fmt.Sprintf("%.2f %s %.2f = %.6g", a, opSymbol(op), b, resultado)
	return mcp.NewToolResultText(texto), nil
}

func opSymbol(op string) string {
	switch op {
	case "soma":
		return "+"
	case "subtracao":
		return "-"
	case "multiplicacao":
		return "×"
	case "divisao":
		return "÷"
	case "potencia":
		return "^"
	}
	return op
}

func handleAnalisarTexto(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	texto, err := req.RequireString("texto")
	if err != nil || strings.TrimSpace(texto) == "" {
		return mcp.NewToolResultError("'texto' não pode estar vazio"), nil
	}

	palavras := len(strings.Fields(texto))
	chars := len([]rune(texto))
	charsNoEspaco := len([]rune(strings.ReplaceAll(texto, " ", "")))

	// Conta frases (terminadas em . ! ?)
	frases := 0
	for _, r := range texto {
		if r == '.' || r == '!' || r == '?' {
			frases++
		}
	}
	if frases == 0 && palavras > 0 {
		frases = 1
	}

	// Estimativa simples de idioma por presença de caracteres especiais
	idioma := estimarIdioma(texto)

	tempoLeitura := float64(palavras) / 200.0 // ~200 palavras/min

	resultado := fmt.Sprintf(`Análise do texto:
- Palavras: %d
- Caracteres (total): %d
- Caracteres (sem espaço): %d
- Frases: %d
- Idioma estimado: %s
- Tempo de leitura: %.1f minutos
- Densidade lexical: %.1f palavras/frase`,
		palavras, chars, charsNoEspaco, frases, idioma, tempoLeitura,
		float64(palavras)/float64(frases),
	)

	return mcp.NewToolResultText(resultado), nil
}

func estimarIdioma(texto string) string {
	portugues := []string{"ção", "ões", "ão", "ã", "é", "á", "ó", "ê", "â", "ô", "para", "com", "que", "uma", "não"}
	ingles := []string{"the", "and", "that", "with", "from", "have", "this", "will", "your"}

	texto = strings.ToLower(texto)
	ptScore, enScore := 0, 0
	for _, w := range portugues {
		if strings.Contains(texto, w) {
			ptScore++
		}
	}
	for _, w := range ingles {
		if strings.Contains(texto, w) {
			enScore++
		}
	}

	// Verifica acentos (forte indicador de português)
	for _, r := range texto {
		if unicode.Is(unicode.Mn, r) {
			ptScore++
		}
	}

	if ptScore > enScore {
		return "Português"
	} else if enScore > ptScore {
		return "Inglês"
	}
	return "Indeterminado"
}

func handleConverterUnidade(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	valor, err := req.RequireFloat("valor")
	if err != nil {
		return mcp.NewToolResultError("'valor' deve ser um número"), nil
	}
	de, err := req.RequireString("de")
	if err != nil {
		return mcp.NewToolResultError("'de' é obrigatório"), nil
	}
	para, err := req.RequireString("para")
	if err != nil {
		return mcp.NewToolResultError("'para' é obrigatório"), nil
	}

	de = strings.ToLower(strings.TrimSpace(de))
	para = strings.ToLower(strings.TrimSpace(para))

	resultado, err := converter(valor, de, para)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	texto := fmt.Sprintf("%.4g %s = %.4g %s", valor, de, resultado, para)
	return mcp.NewToolResultText(texto), nil
}

func converter(valor float64, de, para string) (float64, error) {
	// Temperatura
	if isTemp(de) && isTemp(para) {
		celsius := toCelsius(valor, de)
		return fromCelsius(celsius, para), nil
	}

	// Distância
	if isDist(de) && isDist(para) {
		km := toKm(valor, de)
		return fromKm(km, para), nil
	}

	// Peso
	if isPeso(de) && isPeso(para) {
		kg := toKg(valor, de)
		return fromKg(kg, para), nil
	}

	return 0, fmt.Errorf("conversão de '%s' para '%s' não suportada", de, para)
}

func isTemp(u string) bool  { return u == "celsius" || u == "fahrenheit" || u == "kelvin" }
func isDist(u string) bool  { return u == "km" || u == "miles" || u == "metros" }
func isPeso(u string) bool  { return u == "kg" || u == "lbs" || u == "gramas" }

func toCelsius(v float64, from string) float64 {
	switch from {
	case "fahrenheit":
		return (v - 32) * 5 / 9
	case "kelvin":
		return v - 273.15
	}
	return v
}

func fromCelsius(c float64, to string) float64 {
	switch to {
	case "fahrenheit":
		return c*9/5 + 32
	case "kelvin":
		return c + 273.15
	}
	return c
}

func toKm(v float64, from string) float64 {
	if from == "miles" {
		return v * 1.60934
	}
	if from == "metros" {
		return v / 1000
	}
	return v
}

func fromKm(km float64, to string) float64 {
	if to == "miles" {
		return km / 1.60934
	}
	if to == "metros" {
		return km * 1000
	}
	return km
}

func toKg(v float64, from string) float64 {
	if from == "lbs" {
		return v * 0.453592
	}
	if from == "gramas" {
		return v / 1000
	}
	return v
}

func fromKg(kg float64, to string) float64 {
	if to == "lbs" {
		return kg / 0.453592
	}
	if to == "gramas" {
		return kg * 1000
	}
	return kg
}

