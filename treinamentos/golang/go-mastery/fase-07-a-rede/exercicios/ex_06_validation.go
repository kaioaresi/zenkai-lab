// Exercício 06 — Input Validation
// Dificuldade: Médio
//
// OBJETIVO:
// Implementar validação de input para uma API REST:
// - Definir struct com regras de validação
// - Validar no POST antes de salvar
// - Retornar erros detalhados por campo
//
// STRUCT COM REGRAS:
// type CreateUserRequest struct {
//     Name     string `json:"name"`     // obrigatório, min 2 chars, max 100
//     Email    string `json:"email"`    // obrigatório, deve conter @
//     Age      int    `json:"age"`      // obrigatório, entre 1 e 150
//     Password string `json:"password"` // obrigatório, min 8 chars
//     Role     string `json:"role"`     // opcional, deve ser: admin, editor, viewer
// }
//
// REQUISITOS:
// - Função validate(input) que retorna []ValidationError
// - Cada ValidationError tem: Field, Message, Value
// - POST /api/users → valida antes de criar
// - Retorna 400 com lista de erros se inválido
// - Retorna 201 com o usuário criado se válido
// - Porta: 9006
//
// EXEMPLO DE SAÍDA:
// curl -X POST http://localhost:9006/api/users -d '{"name":"A","email":"invalido","age":200}'
// {
//   "error": "validação falhou",
//   "details": [
//     {"field":"name","message":"deve ter pelo menos 2 caracteres","value":"A"},
//     {"field":"email","message":"deve conter @","value":"invalido"},
//     {"field":"age","message":"deve ser entre 1 e 150","value":200},
//     {"field":"password","message":"é obrigatório","value":""}
//   ]
// }
//
// DICAS:
// - strings.Contains(email, "@") para validar email básico
// - Crie uma struct ValidationError com os campos Field, Message, Value
// - Use interface{} para Value no JSON (pode ser string ou int)

package main

func main() {
	// TODO: Implemente aqui
}
