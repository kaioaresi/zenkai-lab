# Fase 02 — As Estruturas de Poder

> **Pergunta Gatilho:** "Se Go não tem herança nem classes, como é possível construir sistemas complexos e reutilizáveis?"

## Analogia Feynman

Imagine que linguagens com herança são como uma árvore genealógica: o avô passa suas características pro pai, que passa pro filho. Se o avô tem um problema, todos herdam. Em Go, o modelo é diferente — é como montar um robô com peças LEGO. Cada peça (struct) faz uma coisa. Você **compõe** peças para criar algo maior. Se uma peça tem defeito, troca sem afetar as outras.

**Interfaces em Go** são como tomadas elétricas: qualquer aparelho que tenha o plugue certo funciona. Você não precisa "declarar" que é compatível — se implementa os métodos, satisfaz a interface. Isso é **duck typing com segurança de tipos**.

> **Para DevOps/SRE/Platform Engineers:**
> Kubernetes é construído sobre interfaces. `runtime.Object`, `client.Client`, `Reconciler` — tudo é interface. Composição sobre herança é o padrão dominante em todo o ecossistema. Entender isso é pré-requisito para ler o source de qualquer ferramenta cloud-native.

## Conceitos Fundamentais

### Structs

#### Camada 1 — O essencial

Struct agrupa campos relacionados em um único tipo. É a unidade básica de modelagem de dados em Go — o equivalente ao "objeto" de outras linguagens, mas sem herança acoplada.

```go
type Pessoa struct {
    Nome  string
    Idade int
    Email string
}

// Inicialização com campos nomeados (resiste a refactor na ordem)
p := Pessoa{Nome: "Gopher", Idade: 15, Email: "go@go.dev"}
fmt.Println(p.Nome) // "Gopher"
```

> "A struct is a complex data type capable of holding many fields. It can also be extended to hold behaviour." — *Go, from the beginning*, p. 56

#### Camada 2 — Como funciona por dentro

- **Inicialização nomeada vs posicional**: `Pessoa{Nome: "X", Idade: 1}` é preferível a `Pessoa{"X", 1, ""}` — sobrevive a um campo novo no meio do struct.
- **Zero value é sempre válido**: `var p Pessoa` cria um struct com cada campo no zero value (`""`, `0`, `nil`). Go não tem construtor — se você precisa de invariantes, escreva uma função `NewPessoa(...)`.
- **Structs anônimas** servem para config inline, payloads de teste ou respostas ad-hoc sem poluir o namespace com tipos descartáveis.

```go
// Zero value — utilizável imediatamente
var zero Pessoa
fmt.Println(zero) // {0  }

// Struct anônima inline (ótimo para tabelas de teste)
config := struct {
    Host string
    Port int
}{Host: "localhost", Port: 8080}
```

> "Structs are by their very nature just data fields that describe something complex. You can add behaviour to it though by creating functions that operate on a struct." — *Go, from the beginning*, p. 59

#### Camada 3 — Trade-offs e pegadinhas

- **Comparabilidade com `==`** só funciona se *todos* os campos forem comparáveis. Um `[]string`, `map[...]` ou `func` dentro do struct derruba a comparação em tempo de compilação.
- **Exportação por caixa**: `Nome` (exportado) é visível fora do pacote, `nome` (não exportado) não. Não existe `private`/`public` — é a caixa da primeira letra.
- **Tags** (`json:"nome"`, `db:"user_name"`) são strings de metadados lidas por reflexão. Serializadores, ORMs e validadores dependem delas; sem tag, `encoding/json` usa o nome do campo como chave.

```go
type Usuario struct {
    ID    int    `json:"id" db:"user_id"`
    Nome  string `json:"name"`
    senha string // não exportado — invisível fora do pacote e para encoding/json
}
```

> "Go's type system is deceptively simple. Behind its minimalist surface lies a robust, strict, and nuanced type system that—if misunderstood—can lead to confusion, unexpected bugs, or even performance bottlenecks." — *Data Types in Golang*, p. 2

**Leitura sugerida:** *Go, from the beginning* — capítulo "Structs" (p. 56-61) para o tour completo; *Data Types in Golang* (p. 7) para o mapa rápido dos tipos compostos.

### Embedding (Composição)

#### Camada 1 — O essencial

No lugar de herança, Go oferece **embedding**: um struct contém outro como campo *sem nome*. Os campos e métodos do tipo embutido são **promovidos** e acessíveis como se pertencessem ao externo. Composição sobre herança, com açúcar sintático.

```go
type BaseResource struct {
    ResourceID string
    Provider   string
    Region     string
    CreatedAt  time.Time
}

// EC2Instance embute BaseResource (sem nome = promoção)
type EC2Instance struct {
    BaseResource
    InstanceType string
    State        string
    PublicIP     string
}

instance := EC2Instance{
    BaseResource: BaseResource{ResourceID: "i-123", Provider: "aws", Region: "us-east-1"},
    InstanceType: "t3.micro",
    State:        "running",
}
fmt.Println(instance.ResourceID) // acesso direto — sem instance.BaseResource.ResourceID
```

> "We can also embed a struct in another struct." — *Go, from the beginning*, p. 58

#### Camada 2 — Como funciona por dentro

- **Campo com nome implícito**: o nome do campo é o nome do *tipo* embutido. `instance.BaseResource` ainda funciona — útil para desambiguar acesso quando há conflito.
- **Shadowing**: se o externo declara um campo com o mesmo nome de um promovido, o externo "esconde" o embutido. Para alcançar o embutido, use o caminho completo (`instance.BaseResource.ResourceID`).
- **Embedding de interfaces**: compõe contratos. `io.ReadWriter` da stdlib é literalmente `io.Reader` + `io.Writer` embutidos.

```go
type ReadWriter interface {
    io.Reader
    io.Writer
}
```

> "Note how we omit the name for the field and just type Address, this means the field name and field type will be the same name." — *Go, from the beginning*, p. 58

#### Camada 3 — Trade-offs e pegadinhas

- **Embedding é "has-a", não "is-a"**: apesar da ergonomia parecida com herança, `EC2Instance` *contém* um `BaseResource` — não é um subtipo. Polimorfismo em Go vem de interfaces, não de embedding.
- **Serialização JSON**: o tipo embutido aparece sob o nome do tipo (`"BaseResource": {...}`) a menos que você use um campo com nome explícito. Campos não exportados continuam invisíveis ao `encoding/json` mesmo quando promovidos.
- **Mudanças no embutido vazam pra quem embute**: adicionar ou renomear campos em `BaseResource` muda a API pública de todo struct que o embute. Trate tipos embutidos como dependências contratuais — versione com cuidado.

> Referência: [go.dev/ref/spec#Struct_types](https://go.dev/ref/spec#Struct_types) (seção "Promoted fields" detalha regras de ambiguidade e shadowing — sem cobertura direta no acervo).

**Leitura sugerida:** *Go, from the beginning* — seção "Embedding a struct" (p. 58-59); Effective Go — seção "Embedding" para padrões idiomáticos e exemplos da stdlib.

### Métodos

```go
type Pessoa struct {
    Nome  string
    Idade int
}
```

#### Camada 1 — O essencial

Método é uma **função com receiver**: ela fica associada a um tipo e expressa
comportamento desse valor. Em Go, isso é o que transforma um struct de "só dados"
em algo que também sabe operar sobre si.

```go
func (p Pessoa) Apresentar() string {
    return fmt.Sprintf("Olá, eu sou %s e tenho %d anos", p.Nome, p.Idade)
}

func (p *Pessoa) Aniversario() {
    p.Idade++
}
```

> "A method is a function that is attached to a variable." — *Go for DevOps*, p. 45

#### Camada 2 — Como funciona por dentro

- **Value receiver (`T`)** recebe uma cópia do valor. Ótimo para leitura pura.
- **Pointer receiver (`*T`)** recebe acesso ao original. Use quando precisa mutar ou quer evitar cópia de um struct grande.
- **Regra do method set**: `T` expõe só métodos com receiver por valor; `*T` expõe os métodos por valor **e** por ponteiro.
- **Açúcar sintático**: se a variável é endereçável, Go insere `&` automaticamente em chamadas como `p.Aniversario()`.

```go
p := Pessoa{Nome: "Ada", Idade: 36}

fmt.Println(p.Apresentar()) // receiver por valor
p.Aniversario()             // Go usa &p por trás, porque p é endereçável
fmt.Println(p.Idade)        // 37
```

> "If the struct type should be a pointer, then make all methods pointer methods." — *Go for DevOps*, p. 47

#### Camada 3 — Trade-offs e pegadinhas

- **Misturar receivers confunde interface satisfaction**: se `Reset()` usa `*Contador`, então `Contador` pode deixar de satisfazer uma interface que `*Contador` satisfaz.
- **Value receiver copia**: para structs pequenos isso costuma ser barato; para structs grandes, pode doer mais que a chamada em si.
- **Nem toda mutação exige `*T`**: um método em um tipo baseado em `map` ou `slice` pode alterar o conteúdo mesmo com receiver por valor, porque o header já referencia dados compartilhados.

```go
type Contador struct{ n int }

func (c *Contador) Reset() { c.n = 0 }

type Zerador interface {
    Reset()
}

var c Contador
// var z Zerador = c  // erro: Contador não tem method set suficiente
var z Zerador = &c    // OK
_ = z
```

> "It is important to remember that a struct is not a reference type." — *Go for DevOps*, p. 46

**Leitura sugerida:** *Go for DevOps* — seção "Adding methods to a type" e "Changing a field's value in a method" (p. 45-47); *Go, from the beginning* — seção "Adding implementation to structs" (p. 59).

### Ponteiros

#### Camada 1 — O essencial

Um ponteiro guarda o **endereço de memória** de uma variável. `&x` pega o endereço; `*p` desreferencia (acessa ou escreve no valor apontado).

```go
x := 42
p := &x          // p é *int, aponta para x
fmt.Println(*p)  // 42 (desreferência)
*p = 100         // escreve no endereço → x agora é 100
fmt.Println(x)   // 100
```

> "Stores memory address of a variable." — *Data Types in Golang*, p. 8

#### Camada 2 — Como funciona por dentro

- **`new(T)` vs `&T{}`**: ambos alocam. `new(int)` retorna `*int` apontando para o zero value — útil quando você só precisa do endereço de um valor zerado. `&Pessoa{Nome: "X"}` aloca e inicializa campos simultaneamente — forma idiomática quando há valores iniciais.
- **Value receiver vs pointer receiver**: método com `(p Pessoa)` opera em cópia; `(p *Pessoa)` opera no original. Use ponteiro quando precisa mutar o struct ou quando ele é grande o suficiente para que a cópia doa.
- **Nil pointer**: desreferenciar um ponteiro `nil` causa `runtime panic (invalid memory address)`. Se a origem pode retornar nil (parsing, lookup em map, retorno de função), cheque `if p != nil` antes de usar.

```go
type Contador struct{ n int }

func (c Contador) LerCopia() int { return c.n } // lê cópia — OK pra leitura pura
func (c *Contador) Incrementar() { c.n++ }      // muta original — exige ponteiro

var p *Contador   // nil
// p.Incrementar() // ← panic: nil pointer dereference
```

> Referência: [go.dev/ref/spec#Address_operators](https://go.dev/ref/spec#Address_operators) (operadores `&` e `*` — sem cobertura direta no acervo).

#### Camada 3 — Trade-offs e pegadinhas

- **Sem aritmética de ponteiros**: `p++` ou `p + 1` não compilam. É escolha de segurança — elimina a classe de bugs de C/C++ (buffer overflow, off-by-one em memória). Quando aritmética é mesmo necessária (manipulação de bytes crus, FFI), é preciso invocar `unsafe.Pointer` explicitamente — o "explícito" sinaliza perigo.
- **Escape analysis**: o compilador decide se uma variável vive na **stack** (barato, liberada no retorno da função) ou no **heap** (mais caro, coletada pelo GC). Tomar o endereço de uma variável local e retorná-la força escape para o heap. Inspecione as decisões do compilador com `go build -gcflags="-m"`.
- **Indireção vs cópia — meça**: para structs pequenos a cópia costuma vencer (cache, sem indireção, sem GC). Para structs grandes, ponteiro evita a cópia mas paga em indireção e pressão no GC. A intuição falha com frequência aqui; `go test -bench` é a fonte da verdade.

> Referência: [Effective Go — "Pointers vs. Values"](https://go.dev/doc/effective_go#pointers_vs_values); [go.dev/ref/spec#Pointer_types](https://go.dev/ref/spec#Pointer_types) (sem cobertura direta no acervo).

**Leitura sugerida:** *Data Types in Golang* (p. 8) para a intuição inicial; Effective Go — seção "Pointers vs. Values" — para escolher receiver type na prática.

### Interfaces

```go
type Shape interface {
    Area() float64
    Perimeter() float64
}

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
```

#### Camada 1 — O essencial

Interface em Go descreve **comportamento**, não estrutura. Ela responde à pergunta
"o que esse valor sabe fazer?" em vez de "quais campos ele tem?".

```go
PrintInfo(Circle{Radius: 5})
PrintInfo(Rectangle{Width: 10, Height: 5})
```

> "An interface is meant to communicate something different, a behaviour." — *Go, from the beginning*, p. 67

#### Camada 2 — Como funciona por dentro

- Implementação é **implícita**: não existe `implements`. Se o tipo tem os métodos, ele satisfaz a interface.
- Um valor de interface guarda um par conceitual **(tipo concreto, valor concreto)**.
- A regra de **method set** volta aqui: se a interface exige um método com receiver `*T`, normalmente quem satisfaz a interface é `*T`, não `T`.

```go
type Leitor interface {
    Ler() string
}

type Documento struct{ titulo string }

func (d Documento) Ler() string { return d.titulo }

var l Leitor = Documento{titulo: "runbook"} // OK
fmt.Println(l.Ler())
```

> "values must implement every method defined in the interface." — *Go for DevOps*, p. 50

#### Camada 3 — Trade-offs e pegadinhas

- **Typed nil**: `var r *Repositorio = nil` dentro de `var x any = r` produz interface não-nil, porque o tipo concreto existe mesmo com valor nil.
- **Interface muito grande acopla demais**: prefira contratos pequenos, focados em uma capacidade.
- **Aceite interfaces, retorne structs** continua sendo um bom norte: na borda você abstrai; na saída você preserva capacidades do tipo concreto.

```go
type Repositorio struct{}

func (r *Repositorio) String() string { return "repo" }

var repo *Repositorio = nil
var v fmt.Stringer = repo

fmt.Println(repo == nil) // true
fmt.Println(v == nil)    // false
```

> Referência: [go.dev/doc/faq#nil_error](https://go.dev/doc/faq#nil_error); [go.dev/ref/spec#Method_sets](https://go.dev/ref/spec#Method_sets) (typed nil e method sets sem cobertura direta adequada no acervo).

**Leitura sugerida:** *Go, from the beginning* — capítulo "Interfaces" (p. 67-76); *Go for DevOps* — seção "Comprehending Go interfaces" (p. 49-52).

### Interface Vazia e Type Assertions

```go
func processar(valor any) {
    str, ok := valor.(string)
    if ok {
        fmt.Println("É string:", str)
    }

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

#### Camada 1 — O essencial

`any` é só um alias de `interface{}`. Ele serve quando o tipo concreto só será
conhecido em runtime. Para recuperar esse tipo, usamos **type assertion** ou
**type switch**.

```go
processar("deploy")
processar(42)
```

> "interface{} is Go's universal value container" — *Go for DevOps*, p. 51

#### Camada 2 — Como funciona por dentro

- `v, ok := x.(T)` é a forma **segura**: se o valor não for `T`, `ok` vem `false`.
- `v := x.(T)` é a forma **assertiva**: se errar o tipo, acontece panic.
- `switch v := x.(type)` é a forma idiomática quando você precisa tratar vários tipos concretos.

```go
func descrever(v any) string {
    if s, ok := v.(string); ok {
        return "string: " + s
    }

    switch x := v.(type) {
    case int:
        return fmt.Sprintf("int: %d", x)
    default:
        return fmt.Sprintf("tipo: %T", x)
    }
}
```

> "i.(string) is asserting that i is a string value." — *Go for DevOps*, p. 52

#### Camada 3 — Trade-offs e pegadinhas

- **`any` demais costuma esconder modelagem ruim**: se o conjunto de comportamentos é conhecido, interface pequena costuma ser melhor.
- **Para coleções homogêneas, generics vencem**: `[]T` preserva segurança de tipo e evita cascatas de assertion.
- **Assertion é narrowing, não conversão**: `x.(MeuTipo)` só funciona se o valor já for daquele tipo concreto por baixo.

```go
func primeiro[T any](itens []T) (T, bool) {
    if len(itens) == 0 {
        var zero T
        return zero, false
    }
    return itens[0], true
}
```

> Referência: [go.dev/ref/spec#Type_assertions](https://go.dev/ref/spec#Type_assertions); [go.dev/blog/when-generics](https://go.dev/blog/when-generics) (trade-offs entre `any`, interfaces e generics sem cobertura direta suficiente no acervo).

**Leitura sugerida:** *Go for DevOps* — subseções "The blank interface" e "Type assertion" (p. 51-52); *Go, from the beginning* — seção "Type assertions" (p. 72).

### Generics (Go 1.18+)

```go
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

#### Camada 1 — O essencial

Generics permitem escrever **um algoritmo para vários tipos** sem cair em
`interface{}`/`any` + type assertion em tempo de execução. O ganho central é
reuso com **segurança de tipo em compile time**.

```go
Contains([]int{1, 2, 3}, 2)       // true
Contains([]string{"a", "b"}, "c") // false
```

> "Generics provide a way to represent multiple types with a new feature called a type parameter" — *Go for DevOps*, p. 91

#### Camada 2 — Como funciona por dentro

- O trecho `[T comparable]` declara um **type parameter** e sua **constraint**.
- Constraint define quais operações o compilador pode permitir sobre `T`.
- `comparable` cobre tipos que aceitam `==` e `!=`; por isso ele encaixa bem em `Contains`.
- Constraints também podem ser customizadas com unions e `~`, para aceitar tipos baseados em um conjunto subjacente.

```go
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

> "type constraints are made using the interface type." — *Go for DevOps*, p. 92

#### Camada 3 — Trade-offs e pegadinhas

- **Nem todo polimorfismo pede generics**: se a variação é de comportamento, interface pequena costuma ser melhor.
- **Não use como reflexo automático**: duplicação de código parecida não basta; a API também precisa continuar legível.
- **Há gotchas de instanciação e inferência**: às vezes o compilador não consegue deduzir o tipo e você precisa explicitar `[string]`, `[int]` etc.
- **Métodos não recebem type parameters próprios**: em Go, o type parameter fica na função ou no tipo, não no método isolado.

```go
type Value[T ~string | ~bool | ~int] struct {
    val T
}

func NewValue[T ~string | ~bool | ~int](v T) Value[T] {
    return Value[T]{val: v}
}

fmt.Println(NewValue("deploy"))    // inferência: T = string
fmt.Println(NewValue[int](42))     // instanciação explícita
```

> "If your function needs a switch statement on the generic type, you should probably be using standard interfaces instead of generics." — *Go for DevOps*, p. 101

**Leitura sugerida:** *Go for DevOps* — capítulo "Generics – the new kid on the block" (p. 91-101), com foco em "Using type constraints", "Type constraints with methods" e "When to use generics"; `go.dev/blog/when-generics` para o lado mais prescritivo de design.

### Stringer Interface

```go
type Servidor struct {
    Host string
    Port int
}

func (s Servidor) String() string {
    return fmt.Sprintf("%s:%d", s.Host, s.Port)
}
```

#### Camada 1 — O essencial

`fmt.Stringer` é a interface da stdlib para dar uma representação textual legível a um
tipo. Se seu tipo implementa `String() string`, `fmt` passa a usar isso automaticamente
em impressão humana.

```go
srv := Servidor{"localhost", 8080}
fmt.Println(srv) // localhost:8080
```

> "Types that implement Stringer will have their String() method called when passed to print functions in the fmt package." — *Go for DevOps*, p. 49

#### Camada 2 — Como funciona por dentro

- `String()` é para **saída humana**, logs simples e debugging rápido.
- Isso não substitui serialização formal: `MarshalJSON`, `MarshalText` e afins continuam tendo papéis próprios.
- Stringer também é ótimo para enums e tipos de domínio, onde `2` comunica menos que `StatusRunning`.

```go
type Status int

const (
    StatusPending Status = iota
    StatusRunning
    StatusFailed
)

func (s Status) String() string {
    switch s {
    case StatusPending:
        return "pending"
    case StatusRunning:
        return "running"
    case StatusFailed:
        return "failed"
    default:
        return "unknown"
    }
}
```

> "Stringer is a real type defined in the standard library's fmt package." — *Go for DevOps*, p. 49

#### Camada 3 — Trade-offs e pegadinhas

- **Recursão infinita**: dentro de `String()`, chamar `fmt.Sprintf("%v", s)` no mesmo tipo normalmente chama `String()` de novo.
- **Custo de alocação**: em hot paths, gerar string toda hora pode pesar; às vezes é melhor log estruturado.
- **Output humano não é contrato externo**: se outra máquina consome, prefira formato estável como JSON, CSV ou protocolo definido.

```go
func (s Servidor) String() string {
    // Evita recursão: formata campos, não o próprio s com %v.
    return fmt.Sprintf("%s:%d", s.Host, s.Port)
}
```

> Referência: [pkg.go.dev/fmt#Stringer](https://pkg.go.dev/fmt#Stringer); [go.dev/doc/effective_go#formatting](https://go.dev/doc/effective_go#formatting) (pegadinhas de formatação e recursão sem cobertura direta suficiente no acervo).

**Leitura sugerida:** *Go for DevOps* — seção "Comprehending Go interfaces" (p. 49-50), especialmente a nota sobre `Stringer`; `fmt` package docs para regras de formatação da stdlib.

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
