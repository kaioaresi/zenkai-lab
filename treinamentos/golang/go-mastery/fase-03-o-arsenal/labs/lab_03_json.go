// Lab 03 — JSON em Go
// Objetivo: Dominar encoding/json — Marshal, Unmarshal, struct tags,
// JSON dinâmico, streams, e marshaling customizado
//
// Execute: go run lab_03_json.go

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// ============================================================
// TIPOS PARA DEMONSTRAÇÃO
// ============================================================

// User demonstra struct tags JSON
type User struct {
	ID        int      `json:"id"`
	Nome      string   `json:"nome"`
	Email     string   `json:"email,omitempty"` // omitempty: omite se vazio
	Senha     string   `json:"-"`               // "-": NUNCA serializa
	Idade     int      `json:"idade,omitempty"`
	Hobbies   []string `json:"hobbies,omitempty"`
	Endereço  *Address `json:"endereco,omitempty"`
}

type Address struct {
	Rua    string `json:"rua"`
	Cidade string `json:"cidade"`
	UF     string `json:"uf"`
}

// Money demonstra MarshalJSON/UnmarshalJSON customizados
type Money struct {
	Amount   int64  // centavos
	Currency string
}

func (m Money) MarshalJSON() ([]byte, error) {
	// Serializa como "R$ 42,50" em vez de {"amount":4250,"currency":"BRL"}
	reais := m.Amount / 100
	centavos := m.Amount % 100
	s := fmt.Sprintf("%s %d,%02d", m.Currency, reais, centavos)
	return json.Marshal(s) // json.Marshal em string adiciona aspas
}

func (m *Money) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	// Parse "BRL 42,50"
	var currency string
	var reais, centavos int64
	_, err := fmt.Sscanf(s, "%s %d,%d", &currency, &reais, &centavos)
	if err != nil {
		return fmt.Errorf("formato inválido: %s", s)
	}
	m.Currency = currency
	m.Amount = reais*100 + centavos
	return nil
}

// Product usa Money para demonstrar marshal customizado
type Product struct {
	Nome  string `json:"nome"`
	Preço Money  `json:"preco"`
}

func main() {
	fmt.Println("=== JSON em Go ===\n")

	// ============================================================
	// 1. MARSHAL — Struct → JSON
	// ============================================================

	fmt.Println("--- 1. Marshal (Struct → JSON) ---")

	user := User{
		ID:    1,
		Nome:  "Alice",
		Email: "alice@go.dev",
		Senha: "super-secreta", // NÃO aparece no JSON (json:"-")
		Idade: 30,
		Hobbies: []string{"Go", "Linux", "Café"},
		Endereço: &Address{
			Rua:    "Rua dos Gophers, 42",
			Cidade: "São Paulo",
			UF:     "SP",
		},
	}

	// Marshal compacto
	jsonBytes, err := json.Marshal(user)
	if err != nil {
		fmt.Printf("  Erro: %v\n", err)
		return
	}
	fmt.Printf("  Compacto:  %s\n", jsonBytes)

	// MarshalIndent — legível
	jsonPretty, _ := json.MarshalIndent(user, "  ", "  ")
	fmt.Printf("  Indentado:\n  %s\n", jsonPretty)

	// omitempty em ação
	userMinimal := User{ID: 2, Nome: "Bob"}
	jsonMin, _ := json.MarshalIndent(userMinimal, "  ", "  ")
	fmt.Printf("  Minimal (omitempty):\n  %s\n", jsonMin)

	// ============================================================
	// 2. UNMARSHAL — JSON → Struct
	// ============================================================

	fmt.Println("\n--- 2. Unmarshal (JSON → Struct) ---")

	jsonStr := `{
		"id": 3,
		"nome": "Carol",
		"email": "carol@go.dev",
		"idade": 28,
		"hobbies": ["Rust", "Kubernetes"],
		"campo_extra": "ignorado pelo Go"
	}`

	var decoded User
	err = json.Unmarshal([]byte(jsonStr), &decoded)
	if err != nil {
		fmt.Printf("  Erro: %v\n", err)
		return
	}
	fmt.Printf("  Decoded: %+v\n", decoded)
	fmt.Printf("  Nome: %s, Email: %s\n", decoded.Nome, decoded.Email)
	fmt.Printf("  campo_extra: ignorado silenciosamente (sem campo na struct)\n")

	// ============================================================
	// 3. JSON DINÂMICO — map[string]any
	// ============================================================

	fmt.Println("\n--- 3. JSON Dinâmico (map[string]any) ---")

	dynamicJSON := `{
		"tipo": "evento",
		"dados": {
			"nome": "deploy",
			"timestamp": 1700000000,
			"tags": ["prod", "v2"]
		},
		"sucesso": true
	}`

	var result map[string]any
	json.Unmarshal([]byte(dynamicJSON), &result)

	fmt.Printf("  tipo:    %v (%T)\n", result["tipo"], result["tipo"])
	fmt.Printf("  sucesso: %v (%T)\n", result["sucesso"], result["sucesso"])

	// Acessar nested — precisa de type assertion
	dados, ok := result["dados"].(map[string]any)
	if ok {
		fmt.Printf("  dados.nome: %v\n", dados["nome"])
		// Números em JSON dinâmico são sempre float64!
		fmt.Printf("  dados.timestamp: %v (tipo: %T — sempre float64!)\n",
			dados["timestamp"], dados["timestamp"])
	}

	// ============================================================
	// 4. ENCODER/DECODER — Para streams (io.Reader/io.Writer)
	// ============================================================

	fmt.Println("\n--- 4. Encoder/Decoder (Streams) ---")

	// Encoder escreve em um io.Writer
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetIndent("", "  ")

	encoder.Encode(User{ID: 4, Nome: "Dave", Email: "dave@go.dev"})
	fmt.Printf("  Encoded para buffer:\n  %s", buf.String())

	// Decoder lê de um io.Reader
	reader := strings.NewReader(`{"id":5,"nome":"Eve"}`)
	decoder := json.NewDecoder(reader)

	var userFromStream User
	decoder.Decode(&userFromStream)
	fmt.Printf("  Decoded de stream: %+v\n", userFromStream)

	// Decoder com múltiplos objetos (NDJSON)
	ndjson := `{"nome":"A"}
{"nome":"B"}
{"nome":"C"}`
	dec := json.NewDecoder(strings.NewReader(ndjson))
	fmt.Print("  NDJSON: ")
	for dec.More() {
		var u User
		dec.Decode(&u)
		fmt.Printf("%s ", u.Nome)
	}
	fmt.Println()

	// ============================================================
	// 5. MARSHAL/UNMARSHAL CUSTOMIZADO
	// ============================================================

	fmt.Println("\n--- 5. MarshalJSON/UnmarshalJSON Customizado ---")

	produto := Product{
		Nome:  "Teclado Mecânico",
		Preço: Money{Amount: 35990, Currency: "BRL"},
	}

	jsonProd, _ := json.MarshalIndent(produto, "  ", "  ")
	fmt.Printf("  Produto serializado:\n  %s\n", jsonProd)

	// Deserializar de volta
	var prodDecoded Product
	json.Unmarshal(jsonProd, &prodDecoded)
	fmt.Printf("  Produto desserializado: %+v\n", prodDecoded)
	fmt.Printf("  Preço em centavos: %d\n", prodDecoded.Preço.Amount)

	// ============================================================
	// 6. SLICE DE STRUCTS
	// ============================================================

	fmt.Println("\n--- 6. Slice de Structs ---")

	users := []User{
		{ID: 1, Nome: "Alice", Email: "alice@go.dev"},
		{ID: 2, Nome: "Bob"},
		{ID: 3, Nome: "Carol", Hobbies: []string{"Go"}},
	}

	jsonArray, _ := json.MarshalIndent(users, "  ", "  ")
	fmt.Printf("  Array JSON:\n  %s\n", jsonArray)

	// Unmarshal array
	var decodedUsers []User
	json.Unmarshal(jsonArray, &decodedUsers)
	fmt.Printf("  Decoded %d usuários\n", len(decodedUsers))

	// ============================================================
	// 7. json.RawMessage — Parsing parcial
	// ============================================================

	fmt.Println("\n--- 7. json.RawMessage (Parsing Parcial) ---")

	envelope := `{"type":"user","payload":{"id":1,"nome":"Alice"}}`

	var msg struct {
		Type    string          `json:"type"`
		Payload json.RawMessage `json:"payload"` // mantém como JSON bruto
	}
	json.Unmarshal([]byte(envelope), &msg)

	fmt.Printf("  Type: %s\n", msg.Type)
	fmt.Printf("  Payload (bruto): %s\n", msg.Payload)

	// Agora parse o payload baseado no type
	if msg.Type == "user" {
		var u User
		json.Unmarshal(msg.Payload, &u)
		fmt.Printf("  Payload parsed: %+v\n", u)
	}

	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("Lição: encoding/json é poderoso com struct tags.")
	fmt.Println("Use omitempty e \"-\" para controlar serialização.")
	fmt.Println("MarshalJSON/UnmarshalJSON para formatos customizados.")
}
