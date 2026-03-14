# Go Mastery - De Zero a Profissional

```
   ____         __  __           _
  / ___| ___   |  \/  | __ _ ___| |_ ___ _ __ _   _
 | |  _ / _ \  | |\/| |/ _` / __| __/ _ \ '__| | | |
 | |_| | (_) | | |  | | (_| \__ \ ||  __/ |  | |_| |
  \____|\___/  |_|  |_|\__,_|___/\__\___|_|   \__, |
                                               |___/
```

> "Se você não consegue explicar algo de forma simples, você não entendeu bem o suficiente." — Richard Feynman

## Filosofia

Este treinamento foi construído com uma premissa: **você não aprende Go lendo sobre Go, você aprende Go escrevendo Go.** Cada fase tem no mínimo 5 desafios práticos que simulam problemas reais de engenharia de software.

O projeto [infra-vision-analyzer](https://github.com/aresi/infra-vision-analyzer) é nossa referência de código production-ready. Ao final deste treinamento, você terá as habilidades para entender, contribuir e construir projetos desse calibre.

## Metodologia

| Componente | Proporção | Descrição |
|-----------|-----------|-----------|
| Teoria | 20% | Conceitos explicados com analogias do mundo real (Método Feynman) |
| Labs Guiados | 30% | Código comentado passo-a-passo para acompanhar |
| Exercícios | 30% | Desafios práticos com requisitos claros |
| Projeto de Fase | 20% | Mini-projeto que integra tudo da fase |

## Pré-requisitos

- Lógica de programação básica (qualquer linguagem)
- Terminal/linha de comando básico
- Git básico
- Vontade de errar, debugar e aprender

## Stack Tecnológica

| Ferramenta | Versão | Propósito |
|-----------|--------|-----------|
| Go | 1.24+ | Linguagem principal |
| Git | 2.x+ | Controle de versão |
| VS Code / GoLand | Última | IDE recomendada |
| Docker | 24+ | Containerização (fases avançadas) |
| golangci-lint | 1.x | Linting (fases intermediárias+) |

## Jornada de Aprendizado

```
                    ╔══════════════════════════════════╗
                    ║    GO MASTERY - JORNADA COMPLETA ║
                    ╚══════════════════════════════════╝

    ┌─────────────────────── INICIANTE ───────────────────────┐
    │                                                          │
    │  Fase 00                Fase 01              Fase 02     │
    │  O Despertar            Os Alicerces         Estruturas  │
    │  do Gopher              da Linguagem         de Poder    │
    │  ┌──────────┐          ┌──────────┐         ┌──────────┐│
    │  │ Why Go?  │ -------> │ Tipos    │ ------> │ Structs  ││
    │  │ Setup    │          │ Funções  │         │ Methods  ││
    │  │ Hello    │          │ Controle │         │ Pointers ││
    │  │ World    │          │ de Fluxo │         │Interface ││
    │  └──────────┘          └──────────┘         └──────────┘│
    └──────────────────────────────────────────────────────────┘
                                  │
                                  ▼
    ┌─────────────────── INTERMEDIÁRIO ───────────────────────┐
    │                                                          │
    │  Fase 03                Fase 04              Fase 05     │
    │  O Arsenal              A Modularidade       A Grande    │
    │  Completo               do Código            Concorrência│
    │  ┌──────────┐          ┌──────────┐         ┌──────────┐│
    │  │ Slices   │ -------> │ Packages │ ------> │Goroutines││
    │  │ Maps     │          │ Modules  │         │ Channels ││
    │  │ Strings  │          │ go mod   │         │ Select   ││
    │  │ Errors   │          │ internal │         │ Patterns ││
    │  └──────────┘          └──────────┘         └──────────┘│
    └──────────────────────────────────────────────────────────┘
                                  │
                                  ▼
    ┌───────────────────── AVANÇADO ──────────────────────────┐
    │                                                          │
    │  Fase 06                Fase 07              Fase 07b     │
    │  O Teste                A Rede               O Guardião   │
    │  é Lei                  Digital              dos Dados     │
    │  ┌──────────┐          ┌──────────┐         ┌──────────┐ │
    │  │ Testing  │ -------> │ net/http │ ------> │database/ ││
    │  │ Bench    │          │ REST API │         │ sql      ││
    │  │ Mocks    │          │ Middlew. │         │ sqlx/pgx ││
    │  │ Table    │          │ Security │         │ Migrate  ││
    │  └──────────┘          └──────────┘         └──────────┘ │
    │                                                    │      │
    └────────────────────────────────────────────────────│──────┘
                                  │                      │
                                  ▼                      ▼
    ┌───────────────────── AVANÇADO+ ───────────────────────────┐
    │                                                          │
    │  Fase 08                                                  │
    │  O Artesão                                                │
    │  de CLIs                                                  │
    │  ┌──────────┐                                            │
    │  │ Cobra    │                                            │
    │  │ Viper    │                                            │
    │  │ Zap      │                                            │
    │  │ Config   │                                            │
    │  └──────────┘                                            │
    └──────────────────────────────────────────────────────────┘
                                  │
                                  ▼
    ┌────────────────────── MESTRE ───────────────────────────┐
    │                                                          │
    │  Fase 09                Fase 10              DESAFIO     │
    │  A Arquitetura          O Mestre             FINAL       │
    │  Limpa                  Completo                         │
    │  ┌──────────┐          ┌──────────┐         ┌──────────┐│
    │  │ Hexagon  │ -------> │ Docker   │ ------> │ MINI     ││
    │  │ DDD      │          │ CI/CD    │         │ INFRA    ││
    │  │ Patterns │          │ Profile  │         │ VISION   ││
    │  │ Ports    │          │ Deploy   │         │ ANALYZER ││
    │  └──────────┘          └──────────┘         └──────────┘│
    └──────────────────────────────────────────────────────────┘
```

## Fases do Treinamento

| # | Fase | Nível | Exercícios | Projeto |
|---|------|-------|-----------|---------|
| 00 | [O Despertar do Gopher](fase-00-o-despertar-do-gopher/) | Iniciante | 6 | CLI Calculator |
| 01 | [Os Alicerces](fase-01-os-alicerces/) | Iniciante | 8 | Data Validator |
| 02 | [Estruturas de Poder](fase-02-as-estruturas-de-poder/) | Iniciante | 8 | Inventory System |
| 03 | [O Arsenal](fase-03-o-arsenal/) | Intermediário | 9 | Log Parser |
| 04 | [A Modularidade](fase-04-a-modularidade/) | Intermediário | 9 | Multi-Package App |
| 05 | [A Grande Concorrência](fase-05-a-concorrencia/) | Intermediário | 10 | Pipeline Processor |
| 06 | [O Teste é Lei](fase-06-o-teste/) | Avançado | 8 | Test Suite Completa |
| 07 | [A Rede Digital](fase-07-a-rede/) | Avançado | 9 | REST API Completa |
| 07b | [O Guardião dos Dados](fase-07b-o-guardiao-dos-dados/) | Avançado | 8 | API + Banco |
| 08 | [O Artesão de CLIs](fase-08-o-artesao/) | Avançado | 7 | CLI Tool Profissional |
| 09 | [A Arquitetura Limpa](fase-09-a-arquitetura/) | Mestre | 6 | Hexagonal App |
| 10 | [O Mestre Completo](fase-10-o-mestre/) | Mestre | 9 | Production Deploy |
| F | [Desafio Final](desafio-final/) | Mestre | 1 | Mini Infra Vision |

**Total: 110+ exercícios práticos**

## Referências Oficiais

- [Go Official Documentation](https://go.dev/doc/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example](https://gobyexample.com/)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Go Blog](https://go.dev/blog/)
- [Go Standard Library](https://pkg.go.dev/std)
- Projeto Referência: [infra-vision-analyzer](https://github.com/aresi/infra-vision-analyzer)

## Como Usar Este Treinamento

1. **Siga a ordem das fases** — cada uma constrói sobre a anterior
2. **Digite o código dos labs** — não copie e cole, digite. Seu cérebro aprende diferente quando seus dedos trabalham
3. **Faça TODOS os exercícios** — é onde o aprendizado real acontece
4. **Quando travar, leia a documentação oficial** — não o Stack Overflow
5. **Complete o projeto de cada fase** antes de avançar
6. **Use `go vet`, `go fmt` e `golangci-lint`** desde o início

---

*"A jornada de mil milhas começa com um único `go run`."*
