// Exercício 05 — JSON Serializer Avançado
// Objetivo: Serializar/deserializar structs complexas com objetos aninhados,
// slices, tipos customizados, e MarshalJSON customizado
//
// Execute: go run ex_05_json_serializer.go
//
// Requisitos:
//   1. Definir structs:
//      - Money   { Amount int64, Currency string }
//      - Address { Street, City, State, Zip string }
//      - Order   { ID, Customer string, Items []OrderItem, Total Money, CreatedAt time.Time }
//      - OrderItem { Product string, Qty int, Price Money }
//
//   2. Implementar MarshalJSON para Money:
//      Serializa como string "BRL 199,90" em vez de objeto
//
//   3. Implementar UnmarshalJSON para Money:
//      Desserializa de volta a string "BRL 199,90" para Money
//
//   4. Criar um pedido complexo, serializar para JSON indentado
//   5. Desserializar o JSON de volta e verificar igualdade
//
// Saída esperada:
//   === JSON do Pedido ===
//   {
//     "id": "ORD-001",
//     "customer": "Alice",
//     "items": [
//       { "product": "Teclado", "qty": 1, "price": "BRL 299,90" },
//       { "product": "Mouse", "qty": 2, "price": "BRL 89,90" }
//     ],
//     "total": "BRL 479,70",
//     "created_at": "2024-01-15T10:30:00Z"
//   }
//
//   === Desserializado ===
//   Pedido: ORD-001, Cliente: Alice, Total: 47970 centavos
//
// Dicas:
//   - json.Marshal(string) adiciona aspas automaticamente
//   - fmt.Sscanf para parsear "BRL 199,90"
//   - time.Time já implementa MarshalJSON nativamente
//   - Use json:"campo_name" em todas as structs

package main

import (
	"fmt"
)

// TODO: Definir tipo Money com MarshalJSON/UnmarshalJSON
// TODO: Definir Address, OrderItem, Order
// TODO: Criar pedido, serializar, deserializar, verificar

func main() {
	fmt.Println("=== JSON Serializer Avançado ===\n")

	// TODO: Criar Order com Items, Money, etc.
	// TODO: json.MarshalIndent e imprimir
	// TODO: json.Unmarshal e verificar

	fmt.Println("Implementar o serializer JSON!")
}
