# Fase 04 — A Modularidade do Código

> **Pergunta Gatilho:** "Como um projeto com 435 arquivos Go consegue ser organizado sem virar um espaguete?"

## Analogia Feynman

Pense em uma cidade. Se todas as casas, hospitais, escolas e fábricas estivessem na mesma rua, seria um caos. Uma cidade organizada tem **bairros**: residencial, comercial, industrial. Cada bairro tem suas regras e seus limites.

Packages em Go são como bairros. O `internal/` é como um bairro privado — só moradores da cidade (seu projeto) podem acessar. O `cmd/` é a recepção — o ponto de entrada para visitantes. E o `go.mod` é o mapa da cidade, dizendo exatamente de quais outras cidades (dependências) você importa coisas.

> **Para DevOps/SRE/Platform Engineers:**
> Todo projeto de infra segue a mesma estrutura: `cmd/` para entrypoints, `internal/` para lógica, `pkg/` para bibliotecas reutilizáveis. Operators, providers, exporters — todos seguem esse padrão.

## Conceitos Fundamentais

### Packages

```go
// Arquivo: mathutil/calc.go
package mathutil  // Nome do package = nome do diretório

// Exportado (maiúscula) — acessível fora do package
func Somar(a, b int) int {
    return a + b
}

// Não exportado (minúscula) — privado ao package
func validar(n int) bool {
    return n >= 0
}
```

### Estrutura de Projeto Profissional

```
meu-projeto/
├── go.mod                    # Definição do módulo
├── go.sum                    # Checksums de dependências
├── main.go                   # Entry point simples
├── cmd/                      # Entry points (um por binário)
│   ├── serve.go             # Comando "serve"
│   ├── scan.go              # Comando "scan"
│   └── version.go           # Comando "version"
├── internal/                 # Código PRIVADO (Go enforce!)
│   ├── model/               # Modelos de dados
│   │   ├── resource.go
│   │   └── finding.go
│   ├── collector/            # Lógica de coleta
│   │   ├── collector.go     # Interface
│   │   └── registry.go      # Registry de collectors
│   ├── api/                  # API HTTP
│   │   ├── ports/           # Interfaces (contratos)
│   │   ├── adapters/        # Implementações
│   │   └── handlers/        # HTTP handlers
│   ├── config/              # Configuração
│   └── util/                # Utilitários
├── pkg/                      # Código PÚBLICO (outros podem importar)
├── Makefile
└── Dockerfile
```

### Go Modules

```bash
# Inicializar módulo
go mod init github.com/usuario/meu-projeto

# Adicionar dependência
go get github.com/spf13/cobra@latest

# Limpar dependências não usadas
go mod tidy

# Verificar integridade
go mod verify

# Listar dependências
go list -m all
```

### go.mod

```go
module github.com/usuario/meu-projeto

go 1.24

require (
    github.com/spf13/cobra v1.8.0
    github.com/spf13/viper v1.18.0
    go.uber.org/zap v1.27.0
)
```

### Package internal/

```go
// internal/ é ESPECIAL em Go — o compilador IMPEDE importação externa

// ✅ Pode importar (dentro do mesmo módulo)
import "github.com/usuario/meu-projeto/internal/model"

// ❌ NÃO pode importar (de outro módulo)
// import "github.com/usuario/meu-projeto/internal/model"
// → erro de compilação!
```

### Init Functions

```go
package collector

import "fmt"

// init() executa automaticamente quando o package é importado
// Ordem: variáveis de package → init() → main()
func init() {
    fmt.Println("Package collector inicializado")
    // Registrar collectors padrão
    registerDefaultCollectors()
}

// Múltiplos init() são permitidos (executam na ordem do arquivo)
```

### Documentação com godoc

```go
// Package mathutil fornece funções matemáticas utilitárias.
//
// Este package implementa operações comuns como soma, média
// e validação de números.
package mathutil

// Somar retorna a soma de dois inteiros.
//
// Exemplo:
//
//	resultado := mathutil.Somar(2, 3)
//	fmt.Println(resultado) // 5
func Somar(a, b int) int {
    return a + b
}
```

```bash
# Visualizar documentação
go doc mathutil
go doc mathutil.Somar

# Servir documentação web
go install golang.org/x/tools/cmd/godoc@latest
godoc -http=:6060
```

### Reflect — Introspecção em Runtime

```go
import "reflect"

type Servidor struct {
    Host   string `json:"host" validate:"required"`
    Port   int    `json:"port" validate:"gte=1,lte=65535"`
    Ativo  bool   `json:"ativo"`
}

srv := Servidor{Host: "localhost", Port: 8080, Ativo: true}

// TypeOf e ValueOf
t := reflect.TypeOf(srv)
v := reflect.ValueOf(srv)

fmt.Println(t.Name())      // "Servidor"
fmt.Println(t.NumField())  // 3

// Iterar campos da struct
for i := 0; i < t.NumField(); i++ {
    field := t.Field(i)
    value := v.Field(i)
    tag := field.Tag.Get("json")
    fmt.Printf("Campo: %s, Tipo: %s, Valor: %v, Tag JSON: %s\n",
        field.Name, field.Type, value, tag)
}

// CUIDADO: reflect é lento e quebra type safety.
// Use apenas quando realmente necessário (ex: ORMs, serialização).
```

### //go:embed — Embeddando Arquivos no Binário (Go 1.16+)

```go
import "embed"

// Embeddar um único arquivo
//go:embed version.txt
var version string

// Embeddar múltiplos arquivos
//go:embed templates/*.html
var templates embed.FS

// Embeddar arquivo como bytes
//go:embed logo.png
var logo []byte

// Usar embed.FS (implements fs.FS)
func main() {
    data, _ := templates.ReadFile("templates/index.html")
    fmt.Println(string(data))

    // Servir arquivos embeddados via HTTP
    http.Handle("/static/", http.FileServer(http.FS(templates)))
}
```

### Build Tags / Build Constraints

```go
// Novo formato (Go 1.17+):
//go:build linux && amd64

// Formato antigo (ainda suportado):
// +build linux,amd64

// Exemplos:
//go:build !windows          // Tudo exceto Windows
//go:build linux || darwin    // Linux OU macOS
//go:build integration        // Tag customizada para testes de integração

// Usar tag customizada:
// go test -tags=integration ./...
// go build -tags=debug .
```

### go generate

```bash
# go generate executa comandos especificados em comentários //go:generate

# Exemplo no código:
//go:generate stringer -type=Status
//go:generate mockgen -source=ports/store.go -destination=mocks/store_mock.go

# Executar:
go generate ./...
```

## Conexão com infra-vision-analyzer

O projeto de referência exemplifica organização profissional:
- **`cmd/`** — cada comando CLI é um arquivo separado (`serve.go`, `scan.go`, `version.go`)
- **`internal/`** — todo código core protegido de importação externa
- **`internal/api/ports/`** — 25+ interfaces definindo contratos
- **`internal/api/adapters/`** — implementações concretas
- **`internal/collector/`** — collectors com registry pattern
- **`internal/model/`** — modelos de dados compartilhados
- **`internal/config/`** — configuração centralizada

## Labs

| # | Lab | Arquivo | Conceito |
|---|-----|---------|----------|
| 00 | Criando Packages | [lab_00_packages.go](labs/lab_00_packages.go) | Export, import |
| 01 | Go Modules | [lab_01_modules.go](labs/lab_01_modules.go) | go mod, dependências |
| 02 | Internal Package | [lab_02_internal.go](labs/lab_02_internal.go) | Encapsulamento |
| 03 | Documentação | [lab_03_godoc.go](labs/lab_03_godoc.go) | godoc, exemplos |
| 04 | Reflect | [lab_04_reflect.go](labs/lab_04_reflect.go) | TypeOf, ValueOf, tags |
| 05 | Embed | [lab_05_embed.go](labs/lab_05_embed.go) | //go:embed, embed.FS |

## Exercícios

| # | Exercício | Arquivo | Dificuldade |
|---|-----------|---------|-------------|
| 01 | Package mathutil | [ex_01_mathutil.go](exercicios/ex_01_mathutil.go) | Fácil |
| 02 | Refatorar Log Parser | [ex_02_refatorar.go](exercicios/ex_02_refatorar.go) | Difícil |
| 03 | Internal Validator | [ex_03_internal.go](exercicios/ex_03_internal.go) | Médio |
| 04 | Dependência Externa | [ex_04_dependencia.go](exercicios/ex_04_dependencia.go) | Fácil |
| 05 | Documentação Completa | [ex_05_documentacao.go](exercicios/ex_05_documentacao.go) | Médio |
| 06 | **Projeto: Multi-Package App** | [ex_06_multi_package.go](exercicios/ex_06_multi_package.go) | Desafio |
| 07 | Struct Tag Reader | [ex_07_reflect.go](exercicios/ex_07_reflect.go) | Médio |
| 08 | Embed Config | [ex_08_embed.go](exercicios/ex_08_embed.go) | Fácil |
| 09 | Build Tags | [ex_09_build_tags.go](exercicios/ex_09_build_tags.go) | Médio |

## Critérios de Conclusão

- [ ] Criar e importar packages customizados
- [ ] Entender exportação via maiúscula/minúscula
- [ ] Usar `go mod init`, `go get`, `go mod tidy`
- [ ] Aplicar pattern `internal/` para encapsulamento
- [ ] Organizar código na estrutura cmd/internal/pkg
- [ ] Usar `reflect` para inspecionar structs e tags
- [ ] Embeddar arquivos com `//go:embed`
- [ ] Usar build tags para compilação condicional
- [ ] Completar todos os 9 exercícios

## Próximo Passo

[Fase 05 — A Grande Concorrência](../fase-05-a-concorrencia/)

---

*Referência oficial: https://go.dev/doc/modules/, https://go.dev/blog/using-go-modules*
