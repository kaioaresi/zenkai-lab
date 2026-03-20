# Fase 00 — O Despertar do Gopher

> **Pergunta Gatilho:** "Por que o Google criou uma linguagem nova quando já existiam C++, Java e Python?"

## Analogia Feynman

Imagine que você está construindo uma casa. C++ é como ter uma caixa de ferramentas completa mas sem manual — poderoso, mas você pode se machucar. Java é como uma construtora que te obriga a preencher 47 formulários antes de colocar um prego. Python é como LEGO — rápido para montar, mas tente construir um prédio de 50 andares.

**Go é como um kit de construção modular**: peças simples, manual claro, e projetado para que 100 pedreiros trabalhem juntos sem derrubar a obra. Foi criado porque o Google tinha milhares de desenvolvedores compilando milhões de linhas de C++ e esperando 45 minutos pelo build. Go compila em segundos.

## Por que Go?

| Problema | Solução do Go |
|----------|---------------|
| Compilação lenta (C++) | Compilação em segundos |
| Código verboso (Java) | Sintaxe minimalista |
| Sem tipos (Python) | Tipagem estática forte |
| Concorrência complexa (threads) | Goroutines nativas |
| Dependency hell | Go Modules integrado |
| Deploy complexo | Binário estático único |

> **Para DevOps/SRE/Platform Engineers:**
> Go é a linguagem do ecossistema cloud-native. Docker, Kubernetes, Terraform, Prometheus, Vault, etcd, Consul, Istio, Jaeger, CRI-O, containerd — todos escritos em Go. Aprender Go é aprender a ler, contribuir e construir as ferramentas que você usa todo dia.

## Conceitos Fundamentais

### Estrutura de um programa Go

```go
package main          // Todo programa executável é package main

import "fmt"          // Importação de packages

func main() {         // Ponto de entrada — sempre func main()
    fmt.Println("Fala, Gopher!")
}
```

**Regras de ouro:**
- Todo arquivo Go pertence a um `package`
- `package main` + `func main()` = programa executável
- Imports não usados = erro de compilação (Go não aceita lixo)
- `go fmt` formata seu código automaticamente — sem guerras de estilo

### Variáveis e Tipos

```go
// Declaração explícita
var nome string = "Gopher"
var idade int = 15

// Declaração curta (dentro de funções)
linguagem := "Go"    // Go infere o tipo
pi := 3.14159        // float64
ativo := true        // bool

// Constantes
const versao = "1.24"

// iota — enumerador automático
const (
    Segunda = iota  // 0
    Terca           // 1
    Quarta          // 2
    Quinta          // 3
    Sexta           // 4
)
```

### Entrada e Saída

```go
// Saída formatada
fmt.Println("Texto simples")
fmt.Printf("Nome: %s, Idade: %d\n", nome, idade)
fmt.Printf("Pi: %.2f\n", pi)

// Entrada do usuário
var input string
fmt.Print("Digite seu nome: ")
fmt.Scanf("%s", &input)    // & = endereço da variável
```

### Comandos Essenciais

```bash
go run main.go          # Compila e executa
go build -o app main.go # Compila para binário
go fmt ./...            # Formata todo o código
go vet ./...            # Detecta erros comuns
go doc fmt.Println      # Documentação no terminal
```

## Labs

| # | Lab | Arquivo | Conceito |
|---|-----|---------|----------|
| 00 | Hello Gopher | [lab_00_hello.go](labs/lab_00_hello.go) | Estrutura básica, fmt |
| 01 | Variáveis | [lab_01_variaveis.go](labs/lab_01_variaveis.go) | var, :=, tipos, const |
| 02 | Formatação | [lab_02_formatacao.go](labs/lab_02_formatacao.go) | Printf, formatação |
| 03 | Entrada | [lab_03_entrada.go](labs/lab_03_entrada.go) | Scanf, input do usuário |

## Exercícios

| # | Exercício | Arquivo | Dificuldade |
|---|-----------|---------|-------------|
| 01 | Hello Personalizado | [ex_01_hello_custom.go](exercicios/ex_01_hello_custom.go) | Fácil |
| 02 | Calculadora de IMC | [ex_02_imc.go](exercicios/ex_02_imc.go) | Fácil |
| 03 | Conversor de Temperatura | [ex_03_temperatura.go](exercicios/ex_03_temperatura.go) | Fácil |
| 04 | Tabuada Formatada | [ex_04_tabuada.go](exercicios/ex_04_tabuada.go) | Médio |
| 05 | Juros Compostos | [ex_05_juros.go](exercicios/ex_05_juros.go) | Médio |
| 06 | **Projeto: CLI Calculator** | [ex_06_cli_calculator.go](exercicios/ex_06_cli_calculator.go) | Desafio |

## Critérios de Conclusão

- [ ] Executar `go run` e `go build` com sucesso
- [ ] Entender a diferença entre `var` e `:=`
- [ ] Usar `fmt.Printf` com pelo menos 5 verbos de formatação
- [ ] Ler input do usuário com `fmt.Scanf`
- [ ] Completar todos os 6 exercícios
- [ ] Código formatado com `go fmt`

## Próximo Passo

Quando completar todos os exercícios, avance para a [Fase 01 — Os Alicerces](../fase-01-os-alicerces/).

---

*Referência oficial: https://go.dev/doc/tutorial/getting-started*
