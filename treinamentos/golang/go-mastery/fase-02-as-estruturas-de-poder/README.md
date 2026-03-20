# Fase 02 — As Estruturas de Poder

> **Pergunta Gatilho:** "Se Go não tem herança nem classes, como é possível construir sistemas complexos e reutilizáveis?"

## Analogia Feynman

Imagine que linguagens com herança são como uma árvore genealógica: o avô passa suas características pro pai, que passa pro filho. Se o avô tem um problema, todos herdam. Em Go, o modelo é diferente — é como montar um robô com peças LEGO. Cada peça (struct) faz uma coisa. Você **compõe** peças para criar algo maior. Se uma peça tem defeito, troca sem afetar as outras.

**Interfaces em Go** são como tomadas elétricas: qualquer aparelho que tenha o plugue certo funciona. Você não precisa "declarar" que é compatível — se implementa os métodos, satisfaz a interface. Isso é **duck typing com segurança de tipos**.

> **Para DevOps/SRE/Platform Engineers:**
> Kubernetes é construído sobre interfaces. `runtime.Object`, `client.Client`, `Reconciler` — tudo é interface. Composição sobre herança é o padrão dominante em todo o ecossistema. Entender isso é pré-requisito para ler o source de qualquer ferramenta cloud-native.

## Conceitos Fundamentais

### Structs

```go
// Definição
type Pessoa struct {
    Nome  string
    Idade int
    Email string
}

// Inicialização
p1 := Pessoa{Nome: "Gopher", Idade: 15, Email: "go@go.dev"}
p2 := Pessoa{"Gopher", 15, "go@go.dev"} // Ordem dos campos (evite)

// Acesso
fmt.Println(p1.Nome) // "Gopher"

// Structs anônimas (úteis para testes)
config := struct {
    Host string
    Port int
}{"localhost", 8080}
```

### Embedding (Composição)

```go
// Em vez de herança, Go usa COMPOSIÇÃO
type BaseResource struct {
    ResourceID string
    Provider   string
    Region     string
    CreatedAt  time.Time
}

// EC2Instance "herda" campos e métodos de BaseResource
type EC2Instance struct {
    BaseResource              // Embedding (sem nome = promoção de campos)
    InstanceType string
    State        string
    PublicIP     string
}

// Acesso direto aos campos promovidos
instance := EC2Instance{
    BaseResource: BaseResource{
        ResourceID: "i-123",
        Provider:   "aws",
        Region:     "us-east-1",
    },
    InstanceType: "t3.micro",
    State:        "running",
}
fmt.Println(instance.ResourceID) // Acesso direto! Não precisa instance.BaseResource.ResourceID
```

### Métodos

```go
// Value receiver — não modifica o original
func (p Pessoa) Apresentar() string {
    return fmt.Sprintf("Olá, eu sou %s e tenho %d anos", p.Nome, p.Idade)
}

// Pointer receiver — MODIFICA o original
func (p *Pessoa) Aniversario() {
    p.Idade++
}

// Quando usar ponteiro?
// 1. Quando precisa modificar o struct
// 2. Quando o struct é grande (evita cópia)
// 3. Para consistência: se UM método usa ponteiro, TODOS devem usar
```

### Ponteiros

```go
// & = endereço de | * = valor no endereço
x := 42
p := &x          // p aponta para x
fmt.Println(*p)  // 42 (desreferencia)
*p = 100         // modifica x através do ponteiro
fmt.Println(x)   // 100

// Go NÃO tem aritmética de ponteiros (segurança!)
// p++ ← NÃO COMPILA

// new() aloca e retorna ponteiro
ptr := new(int)  // *int apontando para 0
```

### Interfaces

```go
// Interface = contrato de comportamento
type Shape interface {
    Area() float64
    Perimeter() float64
}

// Circulo satisfaz Shape IMPLICITAMENTE
type Circle struct {
    Radius float64
}

func (c Circle) Area() float64 {
    return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
    return 2 * math.Pi * c.Radius
}

// Retângulo também satisfaz Shape
type Rectangle struct {
    Width, Height float64
}

func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}

// Função que aceita QUALQUER Shape
func PrintInfo(s Shape) {
    fmt.Printf("Área: %.2f, Perímetro: %.2f\n", s.Area(), s.Perimeter())
}

// Uso
PrintInfo(Circle{Radius: 5})
PrintInfo(Rectangle{Width: 10, Height: 5})
```

### Interface Vazia e Type Assertions

```go
// any = alias para interface{} (Go 1.18+)
func processar(valor any) {
    // Type assertion
    str, ok := valor.(string)
    if ok {
        fmt.Println("É string:", str)
    }

    // Type switch
    switch v := valor.(type) {
    case int:
        fmt.Println("Inteiro:", v)
    case string:
        fmt.Println("String:", v)
    case bool:
        fmt.Println("Booleano:", v)
    default:
        fmt.Printf("Tipo desconhecido: %T\n", v)
    }
}
```

### Generics (Go 1.18+)

```go
// Função genérica
func Contains[T comparable](slice []T, item T) bool {
    for _, v := range slice {
        if v == item {
            return true
        }
    }
    return false
}

// Uso
Contains([]int{1, 2, 3}, 2)       // true
Contains([]string{"a", "b"}, "c") // false

// Constraint customizada
type Number interface {
    ~int | ~float64 | ~int64
}

func Sum[T Number](nums []T) T {
    var total T
    for _, n := range nums {
        total += n
    }
    return total
}
```

### Stringer Interface

```go
// fmt.Stringer — controle como seu tipo é impresso
type Servidor struct {
    Host string
    Port int
}

func (s Servidor) String() string {
    return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

srv := Servidor{"localhost", 8080}
fmt.Println(srv) // "localhost:8080" (chama String() automaticamente)
```

## Conexão com infra-vision-analyzer

O projeto de referência usa intensamente estes conceitos:
- **`model.Resource` interface** — abstração para qualquer recurso cloud
- **`BaseResource` embedding** — compartilha campos comuns entre EC2, S3, RDS
- **`FindingBuilder`** — builder pattern com methods encadeados
- **`Collector` interface** — contrato para coletores de diferentes serviços AWS
- **Type assertions** — `resource.(*awsmodel.S3Bucket)` para conversão segura

## Labs

| # | Lab | Arquivo | Conceito |
|---|-----|---------|----------|
| 00 | Structs e Embedding | [lab_00_structs.go](labs/lab_00_structs.go) | Structs, composição |
| 01 | Métodos | [lab_01_metodos.go](labs/lab_01_metodos.go) | Value vs pointer receivers |
| 02 | Interfaces | [lab_02_interfaces.go](labs/lab_02_interfaces.go) | Interfaces implícitas |
| 03 | Generics | [lab_03_generics.go](labs/lab_03_generics.go) | Type parameters |

## Exercícios

| # | Exercício | Arquivo | Dificuldade |
|---|-----------|---------|-------------|
| 01 | Sistema de Formas | [ex_01_formas.go](exercicios/ex_01_formas.go) | Médio |
| 02 | Builder Pattern | [ex_02_builder.go](exercicios/ex_02_builder.go) | Difícil |
| 03 | Conta Bancária | [ex_03_conta.go](exercicios/ex_03_conta.go) | Médio |
| 04 | Animais com Embedding | [ex_04_animais.go](exercicios/ex_04_animais.go) | Médio |
| 05 | Stringer Custom | [ex_05_stringer.go](exercicios/ex_05_stringer.go) | Fácil |
| 06 | Type Switch Pagamentos | [ex_06_pagamentos.go](exercicios/ex_06_pagamentos.go) | Médio |
| 07 | Utilitários Genéricos (Map/Filter/Reduce + mais) | [ex_07_generics.go](exercicios/ex_07_generics.go) | Médio |
| 08 | **Projeto: Inventory System** | [ex_08_inventory.go](exercicios/ex_08_inventory.go) | Desafio |

## Critérios de Conclusão

- [ ] Criar structs com embedding e usar campos promovidos
- [ ] Entender quando usar value vs pointer receiver
- [ ] Definir e implementar interfaces
- [ ] Usar type assertions e type switches com segurança
- [ ] Implementar `fmt.Stringer` em pelo menos 2 tipos
- [ ] Usar generics para funções reutilizáveis
- [ ] Completar todos os 8 exercícios

## Próximo Passo

[Fase 03 — O Arsenal Completo](../fase-03-o-arsenal/)

---

*Referência oficial: https://go.dev/tour/methods, https://go.dev/doc/effective_go#interfaces*
