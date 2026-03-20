// Exercicio 09 — Terraform Provider Tests
// Dificuldade: Dificil
//
// OBJETIVO:
// Escrever testes de aceitacao (acceptance tests) para o Terraform provider
// criado nos exercicios 07 e 08.
//
// REQUISITOS:
// 1. Implementar testes de aceitacao usando o framework do Terraform:
//    a) TestAccProjectResource_basic — criar um projeto basico
//    b) TestAccProjectResource_update — criar e depois atualizar
//    c) TestAccProjectResource_import — testar terraform import
//    d) TestAccProjectResource_validation — testar validacoes de schema
//
// 2. Cada teste deve ter:
//    - Config HCL como string Go
//    - Check functions para validar o state
//    - Multiplos steps para testar o ciclo de vida completo
//
// 3. Implementar funcoes auxiliares:
//    - testAccCheckProjectExists — verifica se o projeto existe no "banco"
//    - testAccCheckProjectDestroy — verifica se o projeto foi removido
//    - testAccPreCheck — verifica pre-requisitos do teste
//
// 4. Implementar teste de validacao que verifica:
//    - Erro quando environment e invalido
//    - Erro quando name tem menos de 3 caracteres
//
// 5. Criar um providerFactory para injetar o provider nos testes
//
// DICA:
// - Testes de aceitacao usam resource.Test() do terraform-plugin-testing
// - Config e escrita como HCL em strings Go (template literals)
// - resource.TestCheckResourceAttr verifica campos do state
// - resource.TestCheckResourceAttrSet verifica que um campo existe
// - Use t.Parallel() para rodar testes em paralelo
// - A convencao e prefixar testes com TestAcc
//
// REFERENCIA:
// Veja lab_02_terraform.go (secao de testes) e a documentacao do
// github.com/hashicorp/terraform-plugin-testing

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 09 — Implemente os Terraform Provider Tests!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")

	// TODO: Definir providerFactory
	// TODO: Implementar TestAccProjectResource_basic
	// TODO: Implementar TestAccProjectResource_update com multiplos steps
	// TODO: Implementar TestAccProjectResource_import
	// TODO: Implementar TestAccProjectResource_validation
	// TODO: Implementar funcoes auxiliares de check
}
