// Exercício 07 — Terraform Provider Basico
// Dificuldade: Fácil
//
// OBJETIVO:
// Criar a estrutura básica de um Terraform provider chamado "internal"
// que gerência recursos internos da empresa (ex: projetos, equipes).
//
// REQUISITOS:
// 1. Definir o provider "internal" com schema:
//    - api_url (Required, string) — URL da API interna
//    - token (Required, Sensitive, string) — Token de autenticação
//    - timeout (Optional, int, default 30) — Timeout em segundos
//
// 2. Definir um resource "internal_project" com schema:
//    - id (Computed, string)
//    - name (Required, string)
//    - description (Optional, string)
//    - team (Required, string) — Nome da equipe responsável
//    - environment (Required, string) — dev, staging, production
//    - tags (Optional, list of strings)
//    - created_at (Computed, string)
//
// 3. Implementar apenas os métodos Metadata() e Schema() para
//    o provider é o resource (sem CRUD real).
//
// 4. Criar um main() que demonstre a estrutura criada,
//    imprimindo os campos e tipos de cada schema.
//
// DICA:
// - Provider usa github.com/hashicorp/terraform-plugin-framework/provider/schema
// - Resource usa github.com/hashicorp/terraform-plugin-framework/resource/schema
// - Sensitive=true esconde o valor no plan/state
// - Computed=true significa que o Terraform calcula o valor (não o usuario)
//
// REFERENCIA:
// Veja lab_02_terraform.go para a estrutura completa de um provider.

package main

import "fmt"

func main() {
	fmt.Println("Exercício 07 — Implemente o Terraform Provider Basico!")
	fmt.Println("Veja os comentarios no código para instruções.")

	// TODO: Definir struct InternalProvider
	// TODO: Implementar Metadata() e Schema()
	// TODO: Definir struct ProjectResource e ProjectModel
	// TODO: Implementar Metadata() e Schema() do resource
	// TODO: Demonstrar a estrutura no main()
}
