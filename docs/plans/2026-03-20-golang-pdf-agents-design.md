# Design: Sistema Multi-Agente para Análise e Melhoria do Curso Go Mastery

**Data:** 2026-03-20
**Status:** Aprovado

## Objetivo

Validar e melhorar o curso **Go Mastery** (`treinamentos/golang/go-mastery/`) usando 10 PDFs de referência sobre Golang como fonte de análise. O output é um relatório de lacunas + plano de ação concreto com mudanças específicas nos arquivos do curso.

## Arquitetura

Sistema de dois estágios:

1. **Fase 1 — Análise Paralela:** 10 agentes rodando simultaneamente, um por PDF, analisando o curso contra o conteúdo do PDF.
2. **Fase 2 — Moderação:** Um agente moderador lê todos os relatórios + o curso e produz o plano final consolidado.

## PDFs Analisados (fontes de referência)

| # | Arquivo |
|---|---------|
| 01 | `9781801818896-go-for-devops.pdf` |
| 02 | `data-types-in-golang.pdf` |
| 03 | `dependency-injection-in-golang.pdf` |
| 04 | `efficient-golang-code.pdf` |
| 05 | `error-handling-in-golang.pdf` |
| 06 | `go-from-the-beginning-from-o-to-hero.pdf` |
| 07 | `golang-cheat-sheet-by-golang-dojo.pdf` |
| 08 | `golang-em-20-minutos.pdf` |
| 09 | `ill-6219-2019-07-20t084253-testes-em-go-tdc2019.pdf` |
| 10 | `loops-in-go.pdf` |

## Comportamento dos Agentes PDF

Cada agente recebe seu PDF + o curso Go Mastery e produz um relatório estruturado com:

- **Tópicos cobertos** no PDF
- **Lacunas identificadas** — tópicos presentes no PDF que estão ausentes ou rasos no curso
- **Qualidade pedagógica** — avaliação de exemplos, exercícios e progressão didática
- **Citações específicas** — fase/arquivo do curso onde cada gap existe

Output: `docs/analise-golang-pdfs/agent-XX-<nome>.md`

## Comportamento do Agente Moderador

Recebe os 10 relatórios individuais + o curso e produz:

- **Relatório consolidado** de lacunas (deduplicado, priorizado)
- **Plano de ação** com mudanças específicas: arquivo, seção, o que adicionar/modificar
- **Ranking de prioridade** — impacto alto / médio / baixo

Output: `docs/analise-golang-pdfs/PLANO-MELHORIAS.md`

## Estrutura de Output

```
zenkai-lab/docs/analise-golang-pdfs/
├── agent-01-go-for-devops.md
├── agent-02-data-types.md
├── agent-03-dependency-injection.md
├── agent-04-efficient-golang-code.md
├── agent-05-error-handling.md
├── agent-06-go-from-the-beginning.md
├── agent-07-golang-cheat-sheet.md
├── agent-08-golang-em-20-minutos.md
├── agent-09-testes-em-go.md
├── agent-10-loops-in-go.md
└── PLANO-MELHORIAS.md
```

## Curso de Referência

- **Localização:** `treinamentos/golang/go-mastery/`
- **Fases:** 00 a 11 (12 fases no total)
- **Metodologia:** Feynman + Project-Based Learning
- **Duração:** 14-18 semanas, Zero ao Profissional
