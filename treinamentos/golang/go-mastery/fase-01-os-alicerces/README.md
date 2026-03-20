# Fase 01 — Os Alicerces da Linguagem

> **Pergunta Gatilho:** "Se Go tem apenas UM tipo de loop, como ele consegue fazer tudo que `for`, `while` e `do-while` fazem em outras linguagens?"

## Analogia Feynman

Pense no controle de fluxo como um mapa rodoviário. Em Java, você tem 5 tipos diferentes de veículos para percorrer esse mapa (for, while, do-while, for-each, enhanced for). Em Go, você tem **um canivete suíço**: o `for`. Ele muda de forma dependendo de como você usa, mas é sempre o mesmo instrumento. Isso é a filosofia Go: **uma forma óbvia de fazer cada coisa**.

Funções em Go são como caixas de ferramentas que podem devolver **várias ferramentas ao mesmo tempo** (múltiplos retornos) — enquanto na maioria das linguagens, a caixa só devolve uma coisa por vez.

> **Para DevOps/SRE/Platform Engineers:**
> Parsing de YAML/JSON para configs, validação de inputs de pipeline, conversão de tipos ao ler métricas de /proc — tudo começa aqui. Os fundamentos são o alicerce de toda automação que você vai construir.

## Conceitos Fundamentais

### Sistema de Tipos

```go
// Tipos primitivos
var inteiro int = 42              // int, int8, int16, int32, int64
var decimal float64 = 3.14        // float32, float64
var texto string = "Go é top"
var ativo bool = true
var letra byte = 'A'              // alias para uint8
var emoji rune = '🐹'             // alias para int32 (Unicode)

// Zero values — Go inicializa tudo!
var i int       // 0
var f float64   // 0.0
var s string    // "" (string vazia)
var b bool      // false

// Type conversion (explícita, nunca implícita)
var x int = 42
var y float64 = float64(x)        // Obrigatório converter
var z int = int(y)
```

### Controle de Fluxo

```go
// if/else — parênteses são proibidos!
if idade >= 18 {
    fmt.Println("Maior de idade")
} else if idade >= 16 {
    fmt.Println("Vota facultativamente")
} else {
    fmt.Println("Menor de idade")
}

// if com inicialização (padrão Go idiomático)
if err := fazerAlgo(); err != nil {
    fmt.Println("Erro:", err)
}

// switch — sem break necessário (Go faz break automático)
switch dia {
case "segunda", "terça", "quarta", "quinta", "sexta":
    fmt.Println("Dia útil")
case "sábado", "domingo":
    fmt.Println("Fim de semana")
default:
    fmt.Println("Dia inválido")
}

// switch sem expressão (substitui if/else longo)
switch {
case nota >= 9:
    fmt.Println("A")
case nota >= 7:
    fmt.Println("B")
case nota >= 5:
    fmt.Println("C")
default:
    fmt.Println("F")
}

// for — o ÚNICO loop do Go
// Formato clássico
for i := 0; i < 10; i++ {
    fmt.Println(i)
}

// Formato while
for condição {
    // repete enquanto true
}

// Formato infinito
for {
    // loop infinito (use break para sair)
}

// for range
for i, v := range slice {
    fmt.Printf("Índice: %d, Valor: %v\n", i, v)
}

// Ignorar índice
for _, v := range slice {
    fmt.Println(v)
}

// for range over int (Go 1.22+) — substitui for i := 0; i < n; i++
for i := range 10 {
    fmt.Println(i)  // 0, 1, 2, ..., 9
}

// Range over function (Go 1.23+) — Iterators
// Go 1.23 introduziu iterators via range over functions
// Útil para iteração lazy e composição

// iter.Seq[V] = func(yield func(V) bool)
func Fibonacci() iter.Seq[int] {
    return func(yield func(int) bool) {
        a, b := 0, 1
        for {
            if !yield(a) { return }
            a, b = b, a+b
        }
    }
}

for n := range Fibonacci() {
    if n > 100 { break }
    fmt.Println(n)
}
```

### Go Moderno — Features Recentes

```go
// errors.Join (Go 1.20+) — combinar múltiplos erros
err1 := errors.New("connection failed")
err2 := errors.New("timeout")
combined := errors.Join(err1, err2)
// errors.Is funciona em cada erro individual
errors.Is(combined, err1)  // true
errors.Is(combined, err2)  // true
```

### Funções

```go
// Função básica
func somar(a, b int) int {
    return a + b
}

// Múltiplos retornos — o SUPERPODER
func dividir(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("divisão por zero")
    }
    return a / b, nil
}

// Named returns
func retangulo(largura, altura float64) (area, perimetro float64) {
    area = largura * altura
    perimetro = 2 * (largura + altura)
    return // naked return (usa os nomes)
}

// Variadic functions
func soma(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}
// soma(1, 2, 3) → 6

// Funções como valores (first-class)
multiplicar := func(a, b int) int {
    return a * b
}
resultado := multiplicar(3, 4) // 12

// Closures
func contador() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}
c := contador()
c() // 1
c() // 2
c() // 3
```

### defer, panic, recover

```go
// defer — executa ao sair da função (LIFO)
func lerArquivo(nome string) {
    f, err := os.Open(nome)
    if err != nil {
        log.Fatal(err)
    }
    defer f.Close() // Fecha o arquivo quando a função terminar

    // ... usar o arquivo
}

// panic — erro irrecuperável (use com moderação!)
func validar(idade int) {
    if idade < 0 {
        panic("idade não pode ser negativa")
    }
}

// recover — capturar panic (dentro de defer)
func executarSeguro(fn func()) {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("Recuperado de panic:", r)
        }
    }()
    fn()
}
```

## Labs

| # | Lab | Arquivo | Conceito |
|---|-----|---------|----------|
| 00 | Tipos e Conversões | [lab_00_tipos.go](labs/lab_00_tipos.go) | Sistema de tipos, zero values |
| 01 | Controle de Fluxo | [lab_01_controle.go](labs/lab_01_controle.go) | if, switch, for |
| 02 | Funções Avançadas | [lab_02_funcoes.go](labs/lab_02_funcoes.go) | Multi-return, closures |
| 03 | Defer e Recover | [lab_03_defer.go](labs/lab_03_defer.go) | defer, panic, recover |

## Exercícios

| # | Exercício | Arquivo | Dificuldade |
|---|-----------|---------|-------------|
| 01 | Palíndromo Unicode | [ex_01_palindromo.go](exercicios/ex_01_palindromo.go) | Médio |
| 02 | FizzBuzz com Switch | [ex_02_fizzbuzz.go](exercicios/ex_02_fizzbuzz.go) | Fácil |
| 03 | Gerador de Senha | [ex_03_senha.go](exercicios/ex_03_senha.go) | Médio |
| 04 | Divisão Segura | [ex_04_divisao.go](exercicios/ex_04_divisao.go) | Fácil |
| 05 | Map/Filter/Reduce | [ex_05_funcional.go](exercicios/ex_05_funcional.go) | Difícil |
| 06 | Fibonacci Memo | [ex_06_fibonacci.go](exercicios/ex_06_fibonacci.go) | Médio |
| 07 | Interpretador | [ex_07_interpretador.go](exercicios/ex_07_interpretador.go) | Difícil |
| 08 | **Projeto: Data Validator** | [ex_08_data_validator.go](exercicios/ex_08_data_validator.go) | Desafio |
| 09 | Iterators (Go 1.23+) | [ex_09_iterators.go](exercicios/ex_09_iterators.go) | Médio |

## Critérios de Conclusão

- [ ] Converter entre tipos sem erros de compilação
- [ ] Usar `for` em suas 3 formas (clássico, while, range)
- [ ] Escrever funções com múltiplos retornos
- [ ] Criar e usar closures
- [ ] Usar `defer` para cleanup de recursos
- [ ] Criar iterators customizados com `iter.Seq` (Go 1.23+)
- [ ] Completar todos os 9 exercícios

## Próximo Passo

[Fase 02 — As Estruturas de Poder](../fase-02-as-estruturas-de-poder/)

---

*Referência oficial: https://go.dev/tour/flowcontrol, https://go.dev/doc/effective_go#functions*
