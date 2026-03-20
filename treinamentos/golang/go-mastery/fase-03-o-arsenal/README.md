# Fase 03 — O Arsenal Completo

> **Pergunta Gatilho:** "Por que Go trata erros como valores em vez de usar try/catch como todo mundo?"

## Analogia Feynman

Em linguagens com exceções, um erro é como um alarme de incêndio: quando dispara, interrompe tudo e todo mundo precisa parar para lidar com ele. O problema? Alarmes falsos fazem você ignorar os reais.

Em Go, um erro é como um **relatório de inspeção**: a função termina, te entrega o resultado E o relatório. Você é OBRIGADO a ler o relatório antes de usar o resultado. Parece burocrático? Sim. Mas quando você tem um sistema com 435 arquivos Go em produção (como o infra-vision-analyzer), saber exatamente onde cada erro pode ocorrer e como ele é tratado vale ouro.

> **Para DevOps/SRE/Platform Engineers:**
> Seu dia-a-dia: parsear logs, processar métricas, ler `/proc/meminfo`, transformar JSON de APIs. `io.Reader`/`io.Writer` é a base de tudo — de `kubectl exec` a `terraform plan`.

## Conceitos Fundamentais

### Slices em Profundidade

```go
// Slice = referência para array subjacente (length + capacity + pointer)
s := make([]int, 5, 10)    // len=5, cap=10
s = append(s, 42)           // len=6, cap=10

// Slice de slice (compartilham memória!)
original := []int{1, 2, 3, 4, 5}
sub := original[1:3]        // [2, 3] — aponta pro mesmo array!
sub[0] = 99                 // original agora é [1, 99, 3, 4, 5]

// Cópia segura
copia := make([]int, len(original))
copy(copia, original)        // Agora são independentes

// Slice tricks
// Remover elemento no índice i
s = append(s[:i], s[i+1:]...)

// Inserir elemento na posição i
s = append(s[:i], append([]T{elem}, s[i:]...)...)

// Filtrar in-place (sem alocação)
n := 0
for _, v := range s {
    if condicao(v) {
        s[n] = v
        n++
    }
}
s = s[:n]

// slices package (Go 1.21+) — operações comuns em slices
import "slices"

slices.Sort(nums)                    // Sort in-place
slices.Contains(names, "Go")        // Contains
idx := slices.Index(names, "Go")    // Find index
slices.Reverse(nums)                // Reverse in-place
sorted := slices.Sorted(iter)       // From iterator (Go 1.23+)
```

### Maps

```go
// Criação
m := make(map[string]int)
m["go"] = 2009
m["python"] = 1991
m["java"] = 1995

// Literal
linguagens := map[string]int{
    "go":     2009,
    "python": 1991,
    "java":   1995,
}

// Acesso seguro (comma ok pattern)
ano, ok := linguagens["go"]
if !ok {
    fmt.Println("Linguagem não encontrada")
}

// Deletar
delete(linguagens, "java")

// Iterar (ordem NÃO garantida!)
for lang, ano := range linguagens {
    fmt.Printf("%s: %d\n", lang, ano)
}

// Map de maps (nested)
config := map[string]map[string]string{
    "database": {
        "host": "localhost",
        "port": "5432",
    },
}

// maps package (Go 1.21+) — operações comuns em maps
import "maps"

maps.Keys(m)        // All keys (retorna iter.Seq[K])
maps.Values(m)      // All values (retorna iter.Seq[V])
maps.Clone(m)       // Shallow copy
maps.Equal(m1, m2)  // Compare
```

### Strings, Bytes e Runes

```go
// string = sequência imutável de bytes
s := "Olá, 世界"
fmt.Println(len(s))           // 13 bytes (não 7 caracteres!)

// Iterar por runes (caracteres Unicode)
for i, r := range s {
    fmt.Printf("Posição %d: %c (U+%04X)\n", i, r, r)
}

// Conversões
bytes := []byte(s)             // string → []byte
runes := []rune(s)             // string → []rune
fmt.Println(len(runes))       // 7 (caracteres reais)

// Pacote strings
strings.Contains("Gopher", "Go")      // true
strings.HasPrefix("Gopher", "Go")     // true
strings.Split("a,b,c", ",")           // ["a", "b", "c"]
strings.Join([]string{"a","b"}, "-")   // "a-b"
strings.ToUpper("go")                  // "GO"
strings.TrimSpace("  go  ")            // "go"
strings.ReplaceAll("foo bar", " ", "_") // "foo_bar"

// Pacote strconv
i, _ := strconv.Atoi("42")            // string → int
s = strconv.Itoa(42)                   // int → string
f, _ := strconv.ParseFloat("3.14", 64) // string → float64
```

### Error Handling Idiomático

```go
// Padrão básico: SEMPRE verifique erros
result, err := fazerAlgo()
if err != nil {
    return fmt.Errorf("falha ao fazer algo: %w", err)  // wrap com %w
}

// Sentinel errors (erros conhecidos)
var (
    ErrNotFound   = errors.New("not found")
    ErrValidation = errors.New("validation error")
    ErrInternal   = errors.New("internal error")
)

// Verificar sentinel errors
if errors.Is(err, ErrNotFound) {
    // tratar não encontrado
}

// Custom error type (como AppError do infra-vision-analyzer)
type AppError struct {
    Code       string
    Message    string
    HTTPStatus int
    Err        error
}

func (e *AppError) Error() string {
    return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
    return e.Err
}

// Construtores de erro
func ErrNotFoundf(resource string) *AppError {
    return &AppError{
        Code:       "NOT_FOUND",
        Message:    fmt.Sprintf("%s not found", resource),
        HTTPStatus: 404,
    }
}

// Verificar tipo de erro com errors.As
var appErr *AppError
if errors.As(err, &appErr) {
    fmt.Printf("Código: %s, Status: %d\n", appErr.Code, appErr.HTTPStatus)
}

// errors.Join (Go 1.20+) — combinar múltiplos erros
func validateAll(fields ...string) error {
    var errs []error
    for _, f := range fields {
        if err := validate(f); err != nil {
            errs = append(errs, err)
        }
    }
    return errors.Join(errs...)  // nil se nenhum erro
}
```

### JSON

```go
// Struct com tags JSON
type Servidor struct {
    Host     string `json:"host"`
    Port     int    `json:"port"`
    Ativo    bool   `json:"ativo"`
    Interno  string `json:"-"`                    // Ignorado no JSON
    Opcional string `json:"opcional,omitempty"`    // Omitido se vazio
}

// Marshal (Go → JSON)
srv := Servidor{Host: "localhost", Port: 8080, Ativo: true}
data, err := json.Marshal(srv)
// {"host":"localhost","port":8080,"ativo":true}

// Marshal com indentação
data, err = json.MarshalIndent(srv, "", "  ")

// Unmarshal (JSON → Go)
var srv2 Servidor
err = json.Unmarshal(data, &srv2)

// JSON dinâmico (quando não conhece a estrutura)
var resultado map[string]any
json.Unmarshal(data, &resultado)
```

### Trabalhando com Arquivos

```go
// Ler arquivo inteiro
data, err := os.ReadFile("config.json")

// Escrever arquivo
err = os.WriteFile("output.txt", []byte("conteúdo"), 0644)

// Ler linha por linha (eficiente para arquivos grandes)
file, err := os.Open("logs.txt")
if err != nil {
    log.Fatal(err)
}
defer file.Close()

scanner := bufio.NewScanner(file)
for scanner.Scan() {
    linha := scanner.Text()
    fmt.Println(linha)
}

if err := scanner.Err(); err != nil {
    log.Fatal(err)
}

// Criar e escrever
file, err := os.Create("output.txt")
defer file.Close()
writer := bufio.NewWriter(file)
writer.WriteString("linha 1\n")
writer.Flush()
```

### io.Reader e io.Writer — A Base de Todo I/O em Go

```go
// As duas interfaces mais importantes do Go:
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

// Tudo implementa Reader/Writer: arquivos, rede, buffers, compressão...
// Isso permite COMPOR operações de I/O como blocos LEGO.
```

### Composição de Readers e Writers

```go
// io.Copy — copiar de qualquer Reader para qualquer Writer
src, _ := os.Open("entrada.txt")
dst, _ := os.Create("saida.txt")
defer src.Close()
defer dst.Close()
io.Copy(dst, src) // Copia todo o conteúdo

// io.TeeReader — ler e espiar ao mesmo tempo (como tee no Unix)
body := strings.NewReader("dados importantes")
var log bytes.Buffer
tee := io.TeeReader(body, &log)
io.ReadAll(tee)
// Agora log também tem "dados importantes"

// io.MultiReader — concatenar múltiplos readers
header := strings.NewReader("HEADER\n")
content, _ := os.Open("dados.txt")
footer := strings.NewReader("\nFOOTER")
combined := io.MultiReader(header, content, footer)
io.Copy(os.Stdout, combined) // Imprime tudo em sequência

// io.MultiWriter — escrever para múltiplos destinos
file, _ := os.Create("log.txt")
multi := io.MultiWriter(os.Stdout, file) // Terminal + arquivo
fmt.Fprintln(multi, "Vai para os dois!")

// io.Pipe — conectar um Writer a um Reader (síncrono)
pr, pw := io.Pipe()
go func() {
    fmt.Fprintln(pw, "dados pelo pipe")
    pw.Close()
}()
data, _ := io.ReadAll(pr)
```

### bytes.Buffer — Reader/Writer em Memória

```go
// bytes.Buffer implementa io.Reader, io.Writer, io.ByteReader, etc.
var buf bytes.Buffer
buf.WriteString("Hello, ")
buf.WriteString("Gopher!")
fmt.Println(buf.String()) // "Hello, Gopher!"

// Usar como Writer para json.Encoder
var jsonBuf bytes.Buffer
json.NewEncoder(&jsonBuf).Encode(map[string]int{"idade": 15})
fmt.Println(jsonBuf.String()) // {"idade":15}

// Usar como Reader para json.Decoder
var resultado map[string]int
json.NewDecoder(&jsonBuf).Decode(&resultado)
```

## Go Idiomático — Escrevendo Como um Gopher

### Analogia

> Imagine dois carpinteiros: ambos fazem a mesma mesa, mas um usa 20 movimentos
> e o outro usa 10. O resultado é idêntico, mas o segundo é um mestre.
> Go idiomático é sobre usar os movimentos certos.

### Comparação de strings sem case sensitivity

```go
// ❌ Aloca 2 strings novas na memória
if strings.ToLower(a) == strings.ToLower(b) {
    // ...
}

// ✅ Zero alocação — compara byte a byte com fold
if strings.EqualFold(a, b) {
    // ...
}
```

### Verificar se elemento existe em slice

```go
// ❌ Loop manual para busca simples
found := false
for _, v := range hosts {
    if v == target {
        found = true
        break
    }
}

// ✅ Go 1.21+ — uma linha, intenção clara
if slices.Contains(hosts, target) {
    // ...
}
```

### Early return sobre if-else aninhado

```go
// ❌ Pirâmide da perdição
func process(data []byte) (Result, error) {
    if len(data) > 0 {
        if isValid(data) {
            result, err := parse(data)
            if err == nil {
                return result, nil
            } else {
                return Result{}, err
            }
        } else {
            return Result{}, ErrInvalid
        }
    } else {
        return Result{}, ErrEmpty
    }
}

// ✅ Guard clauses — fluxo linear, fácil de ler
func process(data []byte) (Result, error) {
    if len(data) == 0 {
        return Result{}, ErrEmpty
    }
    if !isValid(data) {
        return Result{}, ErrInvalid
    }
    return parse(data)
}
```

### Merge de slices eficiente

```go
// ❌ Loop desnecessário
for _, v := range second {
    first = append(first, v)
}

// ✅ Spread operator — uma operação
first = append(first, second...)
```

### Check erro + valor em uma linha

```go
// ✅ Escopo do val limitado ao if
if val, err := strconv.Atoi(s); err == nil {
    fmt.Println(val)
}
```

> **Fonte:** Efficient Golang Code (PDF)

---

## Conexão com infra-vision-analyzer

- **`AppError`** com `Code`, `Message`, `HTTPStatus`, `Unwrap()` — tratamento profissional de erros
- **`errors.Is` e `errors.As`** — usado para distinguir tipos de erro nos handlers
- **`WrapError`** — utilitário para envolver erros com contexto
- **JSON tags** — todos os models usam tags `json:` para serialização
- **`map[string]interface{}`** — usado em `Metadata()` dos recursos

## Labs

| # | Lab | Arquivo | Conceito |
|---|-----|---------|----------|
| 00 | Slices Deep Dive | [lab_00_slices.go](labs/lab_00_slices.go) | Slices, append, copy |
| 01 | Maps | [lab_01_maps.go](labs/lab_01_maps.go) | Maps, comma ok |
| 02 | Error Handling | [lab_02_errors.go](labs/lab_02_errors.go) | Custom errors, wrap |
| 03 | JSON | [lab_03_json.go](labs/lab_03_json.go) | Marshal, unmarshal |
| 04 | Arquivos | [lab_04_arquivos.go](labs/lab_04_arquivos.go) | Read, write, scanner |
| 05 | I/O Composition | [lab_05_io.go](labs/lab_05_io.go) | Reader, Writer, Pipe, Buffer |
| 06 | Go Idiomático | [lab_06_idiomatico.go](labs/lab_06_idiomatico.go) | Padrões idiomáticos, benchmarks |

## Exercícios

| # | Exercício | Arquivo | Dificuldade |
|---|-----------|---------|-------------|
| 01 | Stack e Queue Genéricas | [ex_01_stack_queue.go](exercicios/ex_01_stack_queue.go) | Médio |
| 02 | Word Counter | [ex_02_word_counter.go](exercicios/ex_02_word_counter.go) | Médio |
| 03 | ValidationError | [ex_03_validation_error.go](exercicios/ex_03_validation_error.go) | Difícil |
| 04 | CSV Parser | [ex_04_csv_parser.go](exercicios/ex_04_csv_parser.go) | Médio |
| 05 | JSON Serializer | [ex_05_json_serializer.go](exercicios/ex_05_json_serializer.go) | Médio |
| 06 | Mini Grep | [ex_06_mini_grep.go](exercicios/ex_06_mini_grep.go) | Difícil |
| 07 | Error Chain | [ex_07_error_chain.go](exercicios/ex_07_error_chain.go) | Difícil |
| 08 | **Projeto: Log Parser** | [ex_08_log_parser.go](exercicios/ex_08_log_parser.go) | Desafio |
| 09 | I/O Compose | [ex_09_io_compose.go](exercicios/ex_09_io_compose.go) | Médio |
| 10 | Refatoração Idiomática | [ex_10_idiomatico.go](exercicios/ex_10_idiomatico.go) | Médio |

## Critérios de Conclusão

- [ ] Manipular slices: append, copy, slice tricks
- [ ] Usar maps com comma ok pattern
- [ ] Iterar strings por runes (não bytes)
- [ ] Criar custom error types com `Error()` e `Unwrap()`
- [ ] Usar `errors.Is` e `errors.As` corretamente
- [ ] Serializar/deserializar JSON com tags
- [ ] Ler e escrever arquivos com `bufio`
- [ ] Compor io.Reader/io.Writer para operações de I/O
- [ ] Escrever Go idiomático: early return, EqualFold, slices.Contains
- [ ] Completar todos os 10 exercícios

## Próximo Passo

[Fase 04 — A Modularidade](../fase-04-a-modularidade/)

---

*Referência oficial: https://go.dev/blog/slices-intro, https://go.dev/blog/error-handling-and-go*
