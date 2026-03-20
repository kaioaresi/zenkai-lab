// Exercicio 08 — Terraform Resource CRUD
// Dificuldade: Medio
//
// OBJETIVO:
// Implementar o ciclo CRUD completo para o resource "internal_project"
// definido no ex_07, usando um "banco" em memoria como backend.
//
// REQUISITOS:
// 1. Criar um "banco de dados" em memoria (map[string]Project)
//    que simula a API interna da empresa
//
// 2. Implementar os 4 metodos do resource:
//    - Create: Gerar ID unico, salvar no map, preencher campos computed
//    - Read: Buscar no map pelo ID. Se nao existir, remover do state
//    - Update: Atualizar campos no map, manter o ID
//    - Delete: Remover do map
//
// 3. Implementar validacoes:
//    - "environment" deve ser um de: dev, staging, production
//    - "name" deve ter entre 3 e 50 caracteres
//    - "team" nao pode ser vazio
//
// 4. O Create deve preencher automaticamente:
//    - id: UUID gerado
//    - created_at: timestamp atual em formato RFC3339
//
// 5. Implementar ImportState para suportar "terraform import"
//
// DICA:
// - Use resp.Diagnostics.AddError() para reportar erros de validacao
// - Para gerar UUID: fmt.Sprintf("proj-%d", time.Now().UnixNano())
// - ImportState recebe o ID e deve popular o state via Read
// - Use resource.ImportStatePassthroughID para import simples
//
// REFERENCIA:
// Veja lab_02_terraform.go (secao CRUD) para exemplos de cada metodo.

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 08 — Implemente o Terraform Resource CRUD!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")

	// TODO: Criar banco em memoria (map)
	// TODO: Implementar Create com validacoes
	// TODO: Implementar Read com tratamento de recurso nao encontrado
	// TODO: Implementar Update mantendo ID
	// TODO: Implementar Delete
	// TODO: Implementar ImportState
	// TODO: Testar simulando terraform plan/apply/destroy
}
