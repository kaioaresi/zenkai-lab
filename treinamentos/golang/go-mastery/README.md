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

## Perfil Alvo

Otimizado para **DevOps, SRE e Engenheiros de Plataforma** que querem dominar Go para construir ferramentas internas e contribuir para o ecossistema cloud-native (Kubernetes, Terraform, Prometheus).

## Filosofia

Este treinamento foi construído com uma premissa: **você não aprende Go lendo sobre Go, você aprende Go escrevendo Go.** Cada fase tem labs guiados, exercícios progressivos e um projeto integrador conectado ao ecossistema real de engenharia.

O projeto [infra-vision-analyzer](https://github.com/aresi/infra-vision-analyzer) é nossa referência de código production-ready. Ao final deste treinamento, você terá repertório para entender, contribuir e construir projetos desse calibre.

## Metodologia

| Componente | Proporção | Descrição |
|-----------|-----------|-----------|
| Teoria | 20% | Conceitos explicados com analogias do mundo real |
| Labs Guiados | 30% | Código comentado passo a passo para acompanhar |
| Exercícios | 30% | Desafios práticos com requisitos claros |
| Projeto de Fase | 20% | Mini-projeto que integra tudo da fase |

## Pré-requisitos

- Lógica de programação básica
- Terminal/linha de comando básico
- Git básico
- Vontade de errar, debugar e aprender

## Stack Tecnológica

| Ferramenta | Versão | Propósito |
|-----------|--------|-----------|
| Go | 1.24+ | Linguagem principal |
| Git | 2.x+ | Controle de versão |
| VS Code / GoLand | Última | IDE recomendada |
| Docker | 24+ | Containerização |
| golangci-lint | 1.x | Linting |

## Jornada de Aprendizado

| Faixa | Fases | Foco |
|------|-------|------|
| Iniciante | 00, 01, 02 | setup, tipos, structs, interfaces |
| Intermediário | 03, 04, 05 | coleções, modularidade, concorrência |
| Avançado | 06, 07, 07b, 08 | testes, HTTP, banco, CLIs |
| Mestre | 09, 10 | arquitetura, produção, observabilidade |
| Mestre+ | 11 | platform engineering, Kubernetes, Terraform, Prometheus |

## Fases do Treinamento

| # | Fase | Nível | Exercícios | Projeto |
|---|------|-------|-----------|---------|
| 00 | [O Despertar do Gopher](fase-00-o-despertar-do-gopher/) | Iniciante | 6 | CLI Calculator |
| 01 | [Os Alicerces](fase-01-os-alicerces/) | Iniciante | 9 | Data Validator |
| 02 | [As Estruturas de Poder](fase-02-as-estruturas-de-poder/) | Iniciante | 8 | Inventory System |
| 03 | [O Arsenal Completo](fase-03-o-arsenal/) | Intermediário | 10 | Log Parser |
| 04 | [A Modularidade do Código](fase-04-a-modularidade/) | Intermediário | 9 | Multi-Package App |
| 05 | [A Grande Concorrência](fase-05-a-concorrencia/) | Intermediário | 11 | Pipeline Processor |
| 06 | [O Teste é Lei](fase-06-o-teste/) | Avançado | 10 | Test Suite Completa |
| 07 | [A Rede Digital](fase-07-a-rede/) | Avançado | 10 | REST API Completa |
| 07b | [O Guardião dos Dados](fase-07b-o-guardiao-dos-dados/) | Avançado | 8 | API + Banco |
| 08 | [O Artesão de CLIs](fase-08-o-artesao/) | Avançado | 7 | CLI Tool Profissional |
| 09 | [A Arquitetura Limpa](fase-09-a-arquitetura/) | Mestre | 7 | Hexagonal App |
| 10 | [O Mestre Completo](fase-10-o-mestre/) | Mestre | 12 | Production Deploy |
| 11 | [O Engenheiro de Plataforma](fase-11-o-engenheiro-de-plataforma/) | Mestre+ | 21 | Platform Toolkit |
| F | [Desafio Final Clássico](desafio-final/) | Mestre | 1 | Mini System Analyzer |

**Total: 129+ exercícios práticos**

## Banco de Desafios Finais

Além do [Desafio Final clássico](desafio-final/), o treinamento agora inclui um [Banco de Desafios Finais](desafios/) com 10 trilhas de projeto.

Recomendação de conclusão:

1. Concluir no mínimo 2 desafios.
2. Concluir pelo menos 1 desafio de dificuldade `4/5` ou superior.
3. Usar o [guia de avaliação](avaliacao/) para revisão técnica final.

## Referências Oficiais

- [Go Official Documentation](https://go.dev/doc/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example](https://gobyexample.com/)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Go Blog](https://go.dev/blog/)
- [Go Standard Library](https://pkg.go.dev/std)
- Projeto Referência: [infra-vision-analyzer](https://github.com/aresi/infra-vision-analyzer)

## Como Usar Este Treinamento

1. Siga a ordem das fases.
2. Digite o código dos labs em vez de copiar e colar.
3. Faça todos os exercícios antes de avançar.
4. Consulte a documentação oficial quando travar.
5. Complete o projeto de cada fase antes de passar para a próxima.
6. Use `go vet`, `go fmt` e `golangci-lint` desde o início.
7. Ao final, escolha os desafios em [desafios/](desafios/) para consolidar o domínio.

---

*"A jornada de mil milhas começa com um único `go run`."*
