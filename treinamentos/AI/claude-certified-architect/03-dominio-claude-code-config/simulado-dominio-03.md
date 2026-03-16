# Simulado Dominio 3 - Claude Code & Configuration

> 8 questoes cobrindo: CLAUDE.md (3.1), Commands/Skills (3.2), Path-Specific (3.3), Plan Mode (3.4), Refinement (3.5), CI/CD (3.6)

**Tempo sugerido**: 12 minutos
**Meta**: Acertar 7/8 (87%+)

---

## Questao 1 - CLAUDE.md (TS 3.1)

Onde o Claude Code procura arquivos CLAUDE.md? Selecione a opcao que lista TODOS os locais validos.

- A) Apenas na raiz do projeto
- B) Raiz do projeto e diretorios pais ate a raiz do filesystem
- C) Raiz do projeto, diretorios pais ate a raiz do filesystem, e `~/.claude/CLAUDE.md`
- D) Apenas na raiz do projeto e no home do usuario

<details>
<summary>Resposta</summary>

**C)** O Claude Code carrega CLAUDE.md de tres fontes: (1) o arquivo na raiz do projeto (e subdiretorios se path-specific), (2) diretorios pais subindo ate `/` (para instrucoes de organizacao), e (3) `~/.claude/CLAUDE.md` para instrucoes pessoais globais. Todas as tres fontes sao mescladas.

**Topic Sheet**: 3.1 - CLAUDE.md

</details>

---

## Questao 2 - CLAUDE.md (TS 3.1)

Qual CLAUDE.md esta melhor estruturado para um projeto TypeScript?

**A)**
```markdown
Use TypeScript. Trate erros. Escreva testes.
Siga boas praticas.
```

**B)**
```markdown
# Projeto
API REST com Express + PostgreSQL em TypeScript.

# Convencoes
- Imports: absolutos com @/ prefix
- Erros: sempre usar classes custom (HttpError, ValidationError)
- Testes: Jest, fixtures em test/fixtures/

# Exemplos
- Input: novo endpoint -> Output: controller + service + test + migration
- Input: funcao async -> Output: sempre try/catch com erro tipado
```

- A) Opcao A - concisa e direta
- B) Opcao B - estruturada com contexto e exemplos
- C) Ambas sao equivalentes
- D) Nenhuma, CLAUDE.md nao aceita Markdown

<details>
<summary>Resposta</summary>

**B)** Um CLAUDE.md eficaz tem: contexto do projeto, convencoes especificas (nao genericas), e exemplos concretos de input/output. A opcao A e vaga demais - "siga boas praticas" nao diz QUAIS praticas. CLAUDE.md aceita Markdown normalmente (D esta errado).

**Topic Sheet**: 3.1 - CLAUDE.md

</details>

---

## Questao 3 - Commands/Skills (TS 3.2)

Um time quer padronizar como todos os devs criam novos componentes React. Qual abordagem e mais adequada?

- A) Escrever instrucoes detalhadas no CLAUDE.md
- B) Criar um custom slash command `/create-component` com template e instrucoes
- C) Cada dev cria seu proprio script
- D) Usar apenas o Bash tool com um script shell

<details>
<summary>Resposta</summary>

**B)** Custom slash commands sao ideais para operacoes repetitivas e padronizadas dentro do time. Eles encapsulam tanto o template quanto as instrucoes, garantindo consistencia. CLAUDE.md (A) fornece contexto geral mas nao e acionavel como um comando. Scripts individuais (C) nao sao padronizados. Bash (D) funciona mas perde a integracao com o Claude.

**Topic Sheet**: 3.2 - Commands & Skills

</details>

---

## Questao 4 - Path-Specific Config (TS 3.3)

Um monorepo tem `frontend/` (React) e `backend/` (Go). Como configurar instrucoes diferentes para cada parte?

- A) Dois CLAUDE.md separados na raiz do projeto
- B) Um CLAUDE.md na raiz com todas as instrucoes
- C) `frontend/CLAUDE.md` com instrucoes React e `backend/CLAUDE.md` com instrucoes Go
- D) Usar condicoes if/else dentro do CLAUDE.md

<details>
<summary>Resposta</summary>

**C)** Path-specific CLAUDE.md: coloque um CLAUDE.md em cada subdiretorio. Quando Claude trabalha em arquivos de `frontend/`, le automaticamente `frontend/CLAUDE.md`. Mesmo para `backend/`. Dois na raiz (A) nao e possivel. Tudo junto (B) polui o contexto. If/else (D) nao e suportado.

**Topic Sheet**: 3.3 - Path-Specific Configuration

</details>

---

## Questao 5 - Plan Mode (TS 3.4)

Quando o plan mode (shift+tab) e mais valioso?

- A) Para corrigir um typo de uma linha
- B) Para renomear uma variavel em um arquivo
- C) Para planejar uma refatoracao que afeta multiplos arquivos e modulos
- D) Para rodar testes existentes

<details>
<summary>Resposta</summary>

**C)** Plan mode e valioso para tarefas complexas que envolvem multiplos arquivos. Ele permite que Claude analise e proponha um plano ANTES de executar, evitando mudancas parciais ou inconsistentes. Para tarefas simples (A, B) ou execucao direta (D), plan mode adiciona overhead desnecessario.

**Topic Sheet**: 3.4 - Plan Mode

</details>

---

## Questao 6 - Plan Mode (TS 3.4)

No plan mode, Claude propoe um plano de 8 passos para refatorar um modulo. Voce percebe que o passo 3 vai quebrar a compatibilidade com outro modulo. Qual a melhor acao?

- A) Deixar Claude executar e corrigir depois
- B) Rejeitar o plano inteiro e comecar do zero
- C) Dar feedback especifico sobre o passo 3 e pedir que Claude ajuste o plano antes de executar
- D) Mudar para modo normal e fazer manualmente

<details>
<summary>Resposta</summary>

**C)** O valor do plan mode e exatamente esse: revisar e ajustar ANTES de executar. Feedback especifico ("o passo 3 vai quebrar X porque Y, ajuste para Z") e mais produtivo que rejeitar tudo (B) ou corrigir depois (A). Fazer manualmente (D) despertica o potencial da ferramenta.

**Topic Sheet**: 3.4 - Plan Mode

</details>

---

## Questao 7 - Refinamento Iterativo (TS 3.5)

Voce instruiu o Claude: "Use nomes descritivos para funcoes." O resultado nao atende suas expectativas. Qual a melhor estrategia de refinamento?

- A) Repetir a mesma instrucao em letras maiusculas
- B) Adicionar 2-3 exemplos concretos: "Input: busca usuarios -> Output: `fetchActiveUsers()`, NAO `getData()`"
- C) Escrever um paragrafo mais longo explicando o que significa "descritivo"
- D) Mudar para outro modelo mais capaz

<details>
<summary>Resposta</summary>

**B)** Exemplos concretos de input/output sempre vencem descricoes em prosa. Eles eliminam ambiguidade mostrando exatamente o que voce espera. Maiusculas (A) nao mudam a compreensao. Paragrafos mais longos (C) adicionam ambiguidade, nao removem. Trocar modelo (D) nao resolve instrucoes vagas.

**Topic Sheet**: 3.5 - Iterative Refinement

</details>

---

## Questao 8 - CI/CD Integration (TS 3.6)

Qual e o MINIMO necessario para rodar Claude Code em um pipeline de CI sem que o job fique pendurado?

- A) `claude --ci-mode "analyze code"`
- B) `claude -p "analyze code"`
- C) `claude --non-interactive --batch "analyze code"`
- D) `claude --output-format json "analyze code"`

<details>
<summary>Resposta</summary>

**B)** A flag `-p` (ou `--print`) e o minimo obrigatorio para modo non-interactive. Sem ela, o Claude espera input interativo e o job pendurado. `--ci-mode` (A) e `--non-interactive --batch` (C) NAO existem. `--output-format json` (D) e para output estruturado, mas nao ativa modo non-interactive - sem `-p`, ainda pendurado.

**Topic Sheet**: 3.6 - CI/CD Integration

</details>

---

## Gabarito Rapido

| Questao | Resposta | Topic Sheet |
|---|---|---|
| 1 | C | 3.1 - CLAUDE.md |
| 2 | B | 3.1 - CLAUDE.md |
| 3 | B | 3.2 - Commands/Skills |
| 4 | C | 3.3 - Path-Specific |
| 5 | C | 3.4 - Plan Mode |
| 6 | C | 3.4 - Plan Mode |
| 7 | B | 3.5 - Refinement |
| 8 | B | 3.6 - CI/CD |

---

## Analise do Seu Resultado

- **8/8**: Excelente. Dominio 3 dominado. Siga para o Dominio 4.
- **6-7/8**: Bom. Revise os modulos das questoes erradas.
- **< 6/8**: Releia os modulos 13-18 antes de prosseguir.

### Mapa de Remediacoes

| Se errou... | Releia... |
|---|---|
| Questoes 1-2 | Modulo 13 - CLAUDE.md |
| Questao 3 | Modulo 14 - Commands & Skills |
| Questao 4 | Modulo 15 - Path-Specific Config |
| Questoes 5-6 | Modulo 16 - Plan Mode |
| Questao 7 | Modulo 17 - Refinamento Iterativo |
| Questao 8 | Modulo 18 - CI/CD Integration |

**Dica final**: Se acertou as 8 mas demorou mais de 12 minutos, pratique velocidade. No exame, tempo e recurso escasso.
