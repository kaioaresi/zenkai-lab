# Golang PDF Agents — Analysis & Improvement Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Analisar o curso Go Mastery usando 10 PDFs de referência via agentes paralelos e produzir um plano de melhorias concreto.

**Architecture:** 10 agentes paralelos (um por PDF) leem o curso e produzem relatórios individuais de lacunas. Um agente moderador sequencial consolida os relatórios e produz o plano de melhorias final com mudanças específicas por arquivo.

**Tech Stack:** Claude Code Agent tool (general-purpose), Read tool para PDFs e arquivos Markdown, Write tool para relatórios.

---

## Caminhos de Referência

- **PDFs:** `/home/aresi/Documentos/livros/livros/golang/`
- **Curso:** `/home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/`
- **Output:** `/home/aresi/projetos/zenkai-lab/docs/analise-golang-pdfs/`

---

### Task 1: Criar diretório de output

**Files:**
- Create: `docs/analise-golang-pdfs/` (diretório)

**Step 1: Criar o diretório**

```bash
mkdir -p /home/aresi/projetos/zenkai-lab/docs/analise-golang-pdfs
```

**Step 2: Verificar criação**

```bash
ls /home/aresi/projetos/zenkai-lab/docs/
```
Expected: `analise-golang-pdfs` listado.

**Step 3: Commit**

```bash
git add docs/analise-golang-pdfs/.gitkeep
git commit -m "chore: create output dir for golang pdf analysis"
```

---

### Task 2: Disparar 10 agentes PDF em paralelo

**REQUIRED SUB-SKILL:** Use `superpowers:dispatching-parallel-agents` para este task.

Disparar todos os 10 agentes numa única chamada paralela. Cada agente usa o prompt abaixo adaptado para seu PDF.

**Files:**
- Create: `docs/analise-golang-pdfs/agent-01-go-for-devops.md`
- Create: `docs/analise-golang-pdfs/agent-02-data-types.md`
- Create: `docs/analise-golang-pdfs/agent-03-dependency-injection.md`
- Create: `docs/analise-golang-pdfs/agent-04-efficient-golang-code.md`
- Create: `docs/analise-golang-pdfs/agent-05-error-handling.md`
- Create: `docs/analise-golang-pdfs/agent-06-go-from-the-beginning.md`
- Create: `docs/analise-golang-pdfs/agent-07-golang-cheat-sheet.md`
- Create: `docs/analise-golang-pdfs/agent-08-golang-em-20-minutos.md`
- Create: `docs/analise-golang-pdfs/agent-09-testes-em-go.md`
- Create: `docs/analise-golang-pdfs/agent-10-loops-in-go.md`

**Prompt base para cada agente (substituir NOME_PDF, CAMINHO_PDF e NOME_OUTPUT):**

```
Você é um especialista em Golang e pedagogia técnica. Sua tarefa é analisar
o curso Go Mastery e identificar lacunas em relação ao PDF de referência.

## PDF de referência
Leia o PDF: CAMINHO_PDF

## Curso a analisar
Leia todos os arquivos abaixo do curso Go Mastery:
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/PLANO-TREINAMENTO.md
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/README.md
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/fase-00-o-despertar-do-gopher/README.md
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/fase-01-os-alicerces/README.md
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/fase-02-as-estruturas-de-poder/README.md
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/fase-03-o-arsenal/README.md
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/fase-04-a-modularidade/README.md
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/fase-05-a-concorrencia/README.md
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/fase-06-o-teste/README.md
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/fase-07-a-rede/README.md
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/fase-07b-o-guardiao-dos-dados/README.md
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/fase-09-a-arquitetura/README.md
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/fase-10-o-mestre/README.md
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/fase-11-o-engenheiro-de-plataforma/README.md
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/desafios/README.md

## Sua tarefa
Após ler o PDF e o curso, produza um relatório em Markdown com EXATAMENTE
esta estrutura e salve em:
/home/aresi/projetos/zenkai-lab/docs/analise-golang-pdfs/NOME_OUTPUT

---

# Análise: NOME_PDF

## 1. Tópicos Cobertos no PDF
Lista dos principais tópicos e conceitos presentes no PDF.

## 2. Lacunas Identificadas no Curso
Para cada lacuna, informe:
- **Tópico ausente ou raso:** descrição
- **Localização no PDF:** capítulo/seção/página aproximada
- **Fase do curso afetada:** fase-XX ou "nenhuma fase cobre"
- **Severidade:** Alta / Média / Baixa

## 3. Qualidade Pedagógica
Avaliação comparativa entre a abordagem didática do PDF e do curso:
- Uso de exemplos práticos
- Progressão de dificuldade
- Exercícios e projetos

## 4. Recomendações Específicas
Lista de mudanças sugeridas com arquivo exato do curso a modificar.
```

**Mapeamento PDF → Output:**

| Agente | PDF | Output |
|--------|-----|--------|
| 01 | `9781801818896-go-for-devops.pdf` | `agent-01-go-for-devops.md` |
| 02 | `data-types-in-golang.pdf` | `agent-02-data-types.md` |
| 03 | `dependency-injection-in-golang.pdf` | `agent-03-dependency-injection.md` |
| 04 | `efficient-golang-code.pdf` | `agent-04-efficient-golang-code.md` |
| 05 | `error-handling-in-golang.pdf` | `agent-05-error-handling.md` |
| 06 | `go-from-the-beginning-from-o-to-hero.pdf` | `agent-06-go-from-the-beginning.md` |
| 07 | `golang-cheat-sheet-by-golang-dojo.pdf` | `agent-07-golang-cheat-sheet.md` |
| 08 | `golang-em-20-minutos.pdf` | `agent-08-golang-em-20-minutos.md` |
| 09 | `ill-6219-2019-07-20t084253-testes-em-go-tdc2019.pdf` | `agent-09-testes-em-go.md` |
| 10 | `loops-in-go.pdf` | `agent-10-loops-in-go.md` |

**Step 1: Verificar que todos os 10 arquivos foram criados**

```bash
ls /home/aresi/projetos/zenkai-lab/docs/analise-golang-pdfs/
```
Expected: 10 arquivos `agent-0X-*.md` listados.

**Step 2: Commit**

```bash
git add docs/analise-golang-pdfs/
git commit -m "feat: add individual PDF analysis reports from 10 agents"
```

---

### Task 3: Disparar agente moderador

**Files:**
- Create: `docs/analise-golang-pdfs/PLANO-MELHORIAS.md`

**Prompt do agente moderador:**

```
Você é um arquiteto de cursos técnicos especialista em Golang. Você teve
acesso às análises de 10 especialistas, cada um analisando o curso Go Mastery
a partir de um PDF de referência diferente.

## Relatórios dos agentes
Leia todos os relatórios individuais:
- /home/aresi/projetos/zenkai-lab/docs/analise-golang-pdfs/agent-01-go-for-devops.md
- /home/aresi/projetos/zenkai-lab/docs/analise-golang-pdfs/agent-02-data-types.md
- /home/aresi/projetos/zenkai-lab/docs/analise-golang-pdfs/agent-03-dependency-injection.md
- /home/aresi/projetos/zenkai-lab/docs/analise-golang-pdfs/agent-04-efficient-golang-code.md
- /home/aresi/projetos/zenkai-lab/docs/analise-golang-pdfs/agent-05-error-handling.md
- /home/aresi/projetos/zenkai-lab/docs/analise-golang-pdfs/agent-06-go-from-the-beginning.md
- /home/aresi/projetos/zenkai-lab/docs/analise-golang-pdfs/agent-07-golang-cheat-sheet.md
- /home/aresi/projetos/zenkai-lab/docs/analise-golang-pdfs/agent-08-golang-em-20-minutos.md
- /home/aresi/projetos/zenkai-lab/docs/analise-golang-pdfs/agent-09-testes-em-go.md
- /home/aresi/projetos/zenkai-lab/docs/analise-golang-pdfs/agent-10-loops-in-go.md

## Curso a melhorar
Leia também:
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/PLANO-TREINAMENTO.md
- /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery/README.md
(e demais fases se necessário para contexto)

## Sua tarefa
Produza o arquivo PLANO-MELHORIAS.md com EXATAMENTE esta estrutura e salve em:
/home/aresi/projetos/zenkai-lab/docs/analise-golang-pdfs/PLANO-MELHORIAS.md

---

# Plano de Melhorias — Go Mastery

## Resumo Executivo
Visão geral das principais lacunas encontradas e impacto esperado das melhorias.

## Lacunas Consolidadas (sem duplicatas)

Para cada lacuna, após consolidar e deduplicar os 10 relatórios:
- **Tópico:** nome
- **Mencionado por:** agentes 01, 03, 07 (exemplo)
- **Severidade consolidada:** Alta / Média / Baixa
- **Fase(s) afetada(s):** lista de fases

## Plano de Ação Priorizado

### Prioridade Alta
Para cada item:
- **Ação:** o que fazer
- **Arquivo:** caminho exato no curso (ex: `treinamentos/golang/go-mastery/fase-05-a-concorrencia/README.md`)
- **Seção:** onde inserir/modificar
- **Conteúdo sugerido:** descrição detalhada do que adicionar

### Prioridade Média
(mesma estrutura)

### Prioridade Baixa
(mesma estrutura)

## Avaliação Pedagógica Geral
Síntese da qualidade didática atual do curso e recomendações de metodologia.
```

**Step 1: Verificar que o arquivo foi criado**

```bash
ls /home/aresi/projetos/zenkai-lab/docs/analise-golang-pdfs/PLANO-MELHORIAS.md
```
Expected: arquivo listado.

**Step 2: Commit final**

```bash
git add docs/analise-golang-pdfs/PLANO-MELHORIAS.md
git commit -m "feat: add consolidated improvement plan from moderator agent"
```

---

## Ordem de Execução

```
Task 1 (mkdir) → Task 2 (10 agentes paralelos) → Task 3 (moderador)
```

Task 2 e Task 3 são sequenciais entre si (moderador depende dos 10 relatórios).
Dentro da Task 2, todos os 10 agentes rodam em paralelo.
