// Exercício 09 — Terraform Provider Tests
// Dificuldade: Difícil
//
// OBJETIVO:
// Escrever testes de aceitação (acceptance tests) para o Terraform provider
// criado nos exercícios 07 e 08.
//
// REQUISITOS:
// 1. Implementar testes de aceitação usando o framework do Terraform:
//    a) TestAccProjectResource_basic — criar um projeto básico
//    b) TestAccProjectResource_update — criar e depois atualizar
//    c) TestAccProjectResource_import — testar terraform import
//    d) TestAccProjectResource_validation — testar validações de schema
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
// 4. Implementar teste de validação que verifica:
//    - Erro quando environment e invalido
//    - Erro quando name tem menos de 3 caracteres
//
// 5. Criar um providerFactory para injetar o provider nos testes
//
// DICA:
// - Testes de aceitação usam resource.Test() do terraform-plugin-testing
// - Config e escrita como HCL em strings Go (template literals)
// - resource.TestCheckResourceAttr verifica campos do state
// - resource.TestCheckResourceAttrSet verifica que um campo existe
// - Use t.Parallel() para rodar testes em paralelo
// - A convenção e prefixar testes com TestAcc
//
// REFERENCIA:
// Veja lab_02_terraform.go (seção de testes) e a documentação do
// github.com/hashicorp/terraform-plugin-testing

package main

import "fmt"

func main() {
	fmt.Println("Exercício 09 — Implemente os Terraform Provider Tests!")
	fmt.Println("Veja os comentarios no código para instruções.")

	// TODO: Definir providerFactory
	// TODO: Implementar TestAccProjectResource_basic
	// TODO: Implementar TestAccProjectResource_update com múltiplos steps
	// TODO: Implementar TestAccProjectResource_import
	// TODO: Implementar TestAccProjectResource_validation
	// TODO: Implementar funcoes auxiliares de check
}
