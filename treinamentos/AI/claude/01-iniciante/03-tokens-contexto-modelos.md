# Modulo 03 - Tokens, Contexto e Modelos

> Entenda o sistema de tokens, domine o gerenciamento de contexto e escolha o modelo certo para cada tarefa

---

## Indice

1. [O que sao Tokens](#1-o-que-sao-tokens)
2. [O que Consome Tokens](#2-o-que-consome-tokens)
3. [Input Tokens vs Output Tokens vs Thinking Tokens](#3-input-tokens-vs-output-tokens-vs-thinking-tokens)
4. [Janela de Contexto](#4-janela-de-contexto)
5. [Status Line Customizada](#5-status-line-customizada)
6. [Context Rot (Apodrecimento de Contexto)](#6-context-rot-apodrecimento-de-contexto)
7. [Auto-Compaction](#7-auto-compaction)
8. [Modelos Disponiveis](#8-modelos-disponiveis)
9. [Trocar de Modelo](#9-trocar-de-modelo)
10. [Fast Mode](#10-fast-mode)
11. [Extended Thinking](#11-extended-thinking)
12. [Custos na Pratica](#12-custos-na-pratica)
13. [Dicas para Reduzir Custos](#13-dicas-para-reduzir-custos)
14. [Lab Pratico](#14-lab-pratico)

---

## 1. O que sao Tokens

### 1.1 Definicao Simples

Tokens sao as unidades basicas que os modelos de linguagem usam para processar texto. Pense neles como "pedacos de texto" -- nem sempre uma palavra completa, as vezes um pedaco de palavra, as vezes um simbolo.

### 1.2 Analogia com Palavras

A relacao entre tokens e palavras depende do idioma:

| Idioma | Relacao Aproximada | Exemplo |
|--------|-------------------|---------|
| **Ingles** | 1 token ~ 3/4 de uma palavra | "Hello world" ~ 2 tokens |
| **Portugues** | 1 token ~ 1/2 de uma palavra | "Ola mundo" ~ 3-4 tokens |
| **Codigo** | Varia muito | `function add(a, b)` ~ 7 tokens |
| **JSON** | Muitos tokens por estrutura | `{"key": "value"}` ~ 7 tokens |

> **POR QUE PORTUGUES CONSOME MAIS**: O modelo Claude foi treinado predominantemente em ingles. Palavras em portugues frequentemente sao quebradas em mais tokens porque contem caracteres acentuados e combinacoes de letras menos comuns no treinamento. Exemplo: "autenticacao" pode ser tokenizado como "auten" + "tica" + "cao" (3 tokens), enquanto "authentication" pode ser 2 tokens.

### 1.3 Exemplos Praticos de Tokenizacao

```
Texto: "Ola, como voce esta?"
Tokens aproximados: ["Ola", ",", " como", " voce", " esta", "?"]
Total: ~6 tokens

Texto: "function calculateTotal(items) {"
Tokens aproximados: ["function", " calculate", "Total", "(", "items", ")", " {"]
Total: ~7 tokens

Texto: '{"name": "Joao", "age": 30}'
Tokens aproximados: ['{"', 'name', '":', ' "', 'Jo', 'ao', '",', ' "', 'age', '":', ' 30', '}']
Total: ~12 tokens
```

### 1.4 Por que Tokens Importam

Tokens sao importantes por tres razoes:

1. **Custo**: voce paga por token consumido (ou usa tokens da sua cota do plano)
2. **Velocidade**: mais tokens = mais tempo de processamento
3. **Capacidade**: a janela de contexto tem limite em tokens (200k)

Tudo no Claude Code e medido em tokens. Entender tokens e entender os limites e custos da ferramenta.

---

## 2. O que Consome Tokens

Dentro de uma sessao Claude Code, **tudo** consome tokens da janela de contexto. Vamos detalhar cada fonte:

### 2.1 Arquivos Lidos

Quando Claude le um arquivo, o conteudo inteiro entra na janela de contexto:

| Arquivo | Tamanho Tipico | Tokens Aproximados |
|---------|:-------------:|:------------------:|
| Arquivo TypeScript pequeno (50 linhas) | ~2 KB | ~500 tokens |
| Arquivo TypeScript medio (200 linhas) | ~8 KB | ~2.000 tokens |
| Arquivo TypeScript grande (500 linhas) | ~20 KB | ~5.000 tokens |
| `package.json` tipico | ~3 KB | ~800 tokens |
| `package-lock.json` | ~500 KB | ~125.000 tokens (!) |
| Log de erro grande | ~50 KB | ~12.500 tokens |

> **AVISO**: Um unico `package-lock.json` pode ocupar mais da metade da janela de contexto! Claude e inteligente o suficiente para nao ler arquivos desnecessarios, mas se voce pedir explicitamente, ele vai ler.

### 2.2 Outputs de Comandos

Quando Claude executa um comando, a saida entra no contexto:

| Comando | Output Tipico | Tokens Aproximados |
|---------|:------------:|:------------------:|
| `ls -la` | ~1 KB | ~250 tokens |
| `npm test` (tudo passa) | ~2 KB | ~500 tokens |
| `npm test` (falhas verbosas) | ~10 KB | ~2.500 tokens |
| `npm install` | ~5 KB | ~1.250 tokens |
| `git log --oneline -20` | ~1 KB | ~250 tokens |
| `git diff` (muitas mudancas) | ~20 KB | ~5.000 tokens |
| Build com muitos warnings | ~30 KB | ~7.500 tokens |

### 2.3 Historico da Conversa

Cada mensagem que voce envia e cada resposta de Claude ficam no contexto:

| Elemento | Tokens Aproximados |
|----------|:------------------:|
| Sua pergunta curta (1 linha) | ~20-50 tokens |
| Sua pergunta detalhada (5 linhas) | ~100-200 tokens |
| Resposta curta de Claude | ~200-500 tokens |
| Resposta detalhada de Claude | ~1.000-3.000 tokens |
| Explicacao longa com codigo | ~3.000-8.000 tokens |

A cada troca de mensagem, o historico cresce. Em uma sessao longa com muitas interacoes, o historico pode consumir a maior parte do contexto.

### 2.4 Tool Definitions

O Claude Code tem ferramentas internas (Read, Edit, Bash, Grep, Glob, etc.). A definicao dessas ferramentas consome tokens no inicio de cada sessao:

| Elemento | Tokens Aproximados |
|----------|:------------------:|
| Ferramentas built-in (~15 tools) | ~3.000-5.000 tokens |
| Cada MCP server adicional | ~500-2.000 tokens por server |
| 10 MCP servers | ~5.000-20.000 tokens |

> **NOTA**: Quando voce tem muitos MCP servers instalados, o Claude Code usa "Tool Search" automatico -- so carrega as definicoes relevantes, nao todas de uma vez.

### 2.5 CLAUDE.md e Regras

Os arquivos de instrucoes sao carregados no contexto:

| Arquivo | Tokens Aproximados |
|---------|:------------------:|
| CLAUDE.md tipico (100 linhas) | ~500-1.000 tokens |
| CLAUDE.md grande (500 linhas) | ~2.500-5.000 tokens |
| Cada arquivo em `.claude/rules/` | ~200-500 tokens |
| Instrucoes importadas via @ | Proporcional ao tamanho |

### 2.6 Resumo: Quem Consome Mais

Em uma sessao tipica, a distribuicao aproximada de tokens e:

```
+-------------------------------------------+
| Historico da conversa         40-60%       |
| Arquivos lidos                20-30%       |
| Outputs de comandos           10-20%       |
| Tool definitions               5-10%       |
| CLAUDE.md e regras              2-5%       |
+-------------------------------------------+
```

O historico da conversa e o maior consumidor. Por isso, **limpar o historico** (`/clear`) entre tarefas e a dica mais importante de otimizacao.

---

## 3. Input Tokens vs Output Tokens vs Thinking Tokens

Existem tres tipos de tokens, cada um com custo e comportamento diferente:

### 3.1 Input Tokens

Tudo que **entra** no modelo:
- Seu prompt (pergunta/instrucao)
- Historico da conversa
- Arquivos lidos
- Output de comandos executados
- Definicoes de ferramentas
- CLAUDE.md e regras
- System prompt

**Custo**: mais barato por token.

### 3.2 Output Tokens

Tudo que o modelo **gera**:
- Respostas em texto
- Edicoes de arquivos
- Comandos a executar
- Chamadas de ferramentas

**Custo**: mais caro que input tokens (tipicamente 3-5x).

### 3.3 Thinking Tokens (Extended Thinking)

Tokens de raciocinio interno quando o Extended Thinking esta ativado:
- Raciocinio passo a passo
- Avaliacao de alternativas
- Planejamento de abordagem
- Autocorrecao

**Custo**: similar a output tokens, mas nao aparecem na resposta final. Voce paga por eles mas nao os "ve" (exceto o resumo do pensamento).

### 3.4 Tabela Comparativa

| Tipo | O que e | Custo Relativo | Visivel para voce |
|------|---------|:--------------:|:-----------------:|
| **Input** | Tudo que entra no modelo | $ | Sim (e o que voce envia) |
| **Output** | Tudo que o modelo gera | $$$ | Sim (e a resposta) |
| **Thinking** | Raciocinio interno | $$$ | Parcial (resumo) |

### 3.5 Impacto Pratico

```
Cenario: Voce pede para Claude refatorar um arquivo de 200 linhas

Input tokens:
  - System prompt + tools:        ~4.000 tokens
  - CLAUDE.md:                      ~800 tokens
  - Historico anterior:           ~5.000 tokens
  - Seu prompt:                      ~50 tokens
  - Arquivo lido:                 ~2.000 tokens
  Subtotal input:                ~11.850 tokens

Thinking tokens (se ativado):
  - Raciocinio sobre a refatoracao: ~3.000 tokens

Output tokens:
  - Edicao do arquivo:              ~500 tokens
  - Resposta explicando:            ~300 tokens
  Subtotal output:                  ~800 tokens
```

Neste exemplo, o input domina o consumo. Isso e tipico -- input tokens sao a maioria.

---

## 4. Janela de Contexto

### 4.1 O que e a Janela de Contexto

A janela de contexto (context window) e a "memoria de trabalho" do Claude. Ela tem capacidade de **200.000 tokens** (200k). Tudo que Claude precisa saber para responder precisa caber nessa janela.

Analogia: imagine uma mesa de trabalho com espaco limitado. Voce pode colocar documentos, anotacoes e ferramentas na mesa, mas quando ela enche, precisa tirar algo para colocar algo novo.

### 4.2 Como Monitorar: /context

O comando `/context` mostra o uso atual da janela:

```
> /context

Context Usage:
  Total: 47,832 / 200,000 tokens (24%)

  Breakdown:
    System prompt + tools:   4,200 tokens (2%)
    CLAUDE.md:                 820 tokens (0.4%)
    Conversation history:   38,500 tokens (19%)
    Current turn:            4,312 tokens (2%)
```

### 4.3 Como Monitorar: /cost

O comando `/cost` mostra o consumo financeiro da sessao:

```
> /cost

Session Cost:
  Input tokens:    156,420  ($0.47)
  Output tokens:    12,340  ($0.19)
  Thinking tokens:   8,500  ($0.13)
  Total cost:                $0.79

  Duration: 23 minutes
  Turns: 14
```

> **NOTA**: Se voce usa plano Pro/Max (nao API key), o custo em dolares e informativo -- voce nao paga por sessao, mas sim o valor mensal do plano. O `/cost` ajuda a entender seu consumo relativo.

### 4.4 Quando se Preocupar

| Uso do Contexto | Nivel | Acao Recomendada |
|:--------------:|:-----:|-----------------|
| 0-50% | Verde | Continue normalmente |
| 50-70% | Amarelo | Considere `/compact` se a tarefa e longa |
| 70-85% | Laranja | Use `/compact` agora |
| 85-95% | Vermelho | Use `/clear` e comece nova tarefa |
| 95%+ | Critico | Auto-compaction vai acontecer (qualidade ja degradou) |

---

## 5. Status Line Customizada

### 5.1 O que e a Status Line

A status line e a barra na parte inferior da interface do Claude Code que mostra informacoes em tempo real. Voce pode personaliza-la para mostrar o que e mais importante para voce.

### 5.2 Configurar com /statusline

```
> /statusline
```

Isso abre um editor onde voce pode definir o formato da status line.

### 5.3 Variaveis Disponiveis

| Variavel | O que Mostra | Exemplo |
|----------|-------------|---------|
| `${contextPercent}` | Porcentagem da janela de contexto em uso | `42%` |
| `${contextTokens}` | Tokens usados / total | `84000/200000` |
| `${totalCost}` | Custo total da sessao em USD | `$1.23` |
| `${sessionCost}` | Custo do turno atual | `$0.05` |
| `${gitBranch}` | Branch Git atual | `feature/auth` |
| `${gitStatus}` | Status resumido do Git | `3 modified` |
| `${model}` | Modelo atual | `sonnet` |
| `${duration}` | Duracao da sessao | `15m` |
| `${turnCount}` | Numero de turnos | `7` |
| `${cwd}` | Diretorio atual | `/home/user/projeto` |
| `${permissionMode}` | Modo de permissao | `default` |

### 5.4 Exemplos de Configuracao

**Minimalista**:
```
${contextPercent} ctx | ${totalCost} | ${gitBranch}
```
Resultado: `42% ctx | $1.23 | feature/auth`

**Completa**:
```
[${model}] ${contextPercent} ctx | Cost: ${totalCost} | ${gitBranch} (${gitStatus}) | ${duration}
```
Resultado: `[sonnet] 42% ctx | Cost: $1.23 | feature/auth (3 modified) | 15m`

**Focada em custo**:
```
$${totalCost} | ${contextPercent} | Turn ${turnCount}
```
Resultado: `$1.23 | 42% | Turn 7`

### 5.5 Persistir a Configuracao

A status line configurada via `/statusline` persiste entre sessoes. Para resetar:

```
> /statusline
```

E limpe o conteudo, ou defina um novo formato.

> **DICA**: Recomendamos sempre incluir `${contextPercent}` e `${totalCost}` na status line. Sao as metricas mais importantes para manter controle.

---

## 6. Context Rot (Apodrecimento de Contexto)

### 6.1 O que e Context Rot

**Context Rot** e o fenomeno em que a qualidade das respostas de Claude degrada conforme a janela de contexto fica cheia. Quanto mais informacao acumulada, mais dificil fica para Claude focar no que e relevante.

Pense assim: imagine ler um livro de 200 paginas de uma so vez e depois responder perguntas sobre a pagina 150. Voce provavelmente vai se confundir com informacoes de outras paginas. Claude sofre o mesmo problema.

### 6.2 Por que Acontece

A janela de contexto e um buffer linear -- tudo que aconteceu na sessao esta la, misturado:

```
[System prompt] [CLAUDE.md] [Tool defs] [Turno 1: pergunta sobre auth]
[Turno 1: Claude leu 5 arquivos de auth] [Turno 1: resposta sobre auth]
[Turno 2: pergunta sobre banco de dados] [Turno 2: Claude leu 3 arquivos de DB]
[Turno 2: resposta sobre DB] [Turno 3: pergunta sobre CSS]
[Turno 3: Claude leu 4 arquivos CSS] [Turno 3: resposta sobre CSS]
... (20 turnos depois) ...
[Turno 23: voce pergunta sobre auth de novo]
```

No turno 23, os arquivos de auth do turno 1 estao enterrados sob centenas de milhares de tokens de informacao irrelevante. Claude pode:
- Esquecer detalhes do turno 1
- Misturar informacoes de tarefas diferentes
- Dar respostas genericas em vez de especificas
- Ignorar regras do CLAUDE.md (que esta la no inicio, "longe" do turno atual)

### 6.3 Sintomas do Context Rot

Fique atento a estes sinais:

| Sintoma | O que Acontece | Gravidade |
|---------|---------------|:---------:|
| **Respostas genericas** | Claude responde de forma vaga em vez de especifica | Media |
| **Ignora instrucoes** | Claude nao segue regras do CLAUDE.md ou instrucoes anteriores | Alta |
| **Loops de edicao** | Claude faz a mesma edicao repetidamente | Alta |
| **Esquece contexto** | Claude "esquece" arquivos que ja leu | Media |
| **Inventa coisas** | Claude assume estruturas que nao existem no projeto | Alta |
| **Repete perguntas** | Claude pergunta algo que voce ja respondeu | Media |
| **Erros basicos** | Erros de sintaxe ou logica que Claude nao cometeria normalmente | Alta |
| **Lentidao** | Respostas demoram mais (mais tokens para processar) | Baixa |

### 6.4 Como Prevenir

**Estrategia 1: `/clear` entre tarefas**

A estrategia mais eficaz. Quando terminar uma tarefa e for comecar outra:

```
> /clear
```

Isso limpa todo o historico. Voce comeca do zero, mas com CLAUDE.md e tool definitions intactos.

**Quando usar `/clear`**:
- Mudou de tarefa (de auth para CSS, por exemplo)
- Sessao esta com mais de 60% de contexto
- Claude comecou a dar respostas genericas
- Voce nota qualquer sintoma de context rot

**Estrategia 2: `/compact` para comprimir**

Se voce nao quer perder todo o contexto mas quer liberar espaco:

```
> /compact
```

O que `/compact` faz:
1. Pega todo o historico da conversa
2. Pede a um modelo menor para **resumir** os pontos principais
3. Substitui o historico completo pelo resumo
4. Libera tokens, tipicamente reduzindo o uso em 50-70%

**Quando usar `/compact`**:
- Voce ainda esta na mesma tarefa
- Contexto esta entre 50-70%
- Voce quer manter o "fio" da conversa

> **AVISO**: O resumo do `/compact` inevitavelmente perde detalhes. Se voce precisa de informacoes especificas de turnos anteriores, Claude pode nao lembrar apos `/compact`.

**Estrategia 3: Tarefas focadas**

A melhor prevencao e **nao misturar tarefas** em uma sessao:

```
# RUIM: sessao misturada
> Corrija o bug de login          (tarefa 1)
> Agora adicione dark mode        (tarefa 2)
> Refatore o componente de header (tarefa 3)
> Volte e ajuste o login          (tarefa 4 - volta a tarefa 1)

# BOM: sessoes focadas
Sessao 1: Corrija o bug de login -> /clear
Sessao 2: Adicione dark mode -> /clear
Sessao 3: Refatore o header
```

**Estrategia 4: Subagentes para operacoes verbosas**

Use subagentes para tarefas que geram muito output (testes, builds, pesquisa):

```
> Use um subagente para rodar todos os testes e me traga um resumo dos que falharam
```

O subagente processa os outputs volumosos em seu proprio contexto isolado. So o resumo volta para o contexto principal, economizando tokens.

---

## 7. Auto-Compaction

### 7.1 O que e Auto-Compaction

Auto-compaction e a compactacao automatica que Claude Code executa quando a janela de contexto se aproxima do limite. E a mesma operacao do `/compact`, mas acontece sem voce pedir.

### 7.2 Quando Acontece

Por padrao, a auto-compaction e ativada quando o contexto atinge aproximadamente **95%** da capacidade. Nesse ponto, Claude automaticamente:

1. Para o que esta fazendo
2. Resume o historico
3. Continua de onde parou com o historico compactado

### 7.3 Configurar o Limiar

Voce pode ajustar quando a auto-compaction acontece usando a variavel de ambiente:

```bash
# Auto-compact quando atingir 80% (em vez do padrao ~95%)
export CLAUDE_AUTOCOMPACT_PCT_OVERRIDE=80
```

Valores recomendados:

| Valor | Comportamento |
|:-----:|--------------|
| `70` | Compacta cedo -- perde contexto mais frequentemente, mas nunca degrada |
| `80` | Equilibrado -- boa opcao para sessoes longas |
| `95` | Padrao -- compacta so quando necessario |
| `100` | Nunca compacta automaticamente (nao recomendado) |

### 7.4 Configurar via settings.json

```jsonc
// .claude/settings.json ou settings.local.json
{
  "env": {
    "CLAUDE_AUTOCOMPACT_PCT_OVERRIDE": "80"
  }
}
```

### 7.5 Re-injetar Contexto Apos Compactacao

Um problema da auto-compaction e que instrucoes importantes podem ser perdidas no resumo. Voce pode usar hooks para re-injetar contexto:

```jsonc
// .claude/settings.json
{
  "hooks": {
    "SessionStart": [
      {
        "matcher": "compact",
        "hooks": [
          {
            "type": "command",
            "command": "echo 'LEMBRETE: Use Bun, nao npm. Execute bun test antes de commits. Siga as convencoes de TypeScript strict.'"
          }
        ]
      }
    ]
  }
}
```

Esse hook injeta instrucoes criticas toda vez que uma compactacao ocorre, garantindo que Claude nao "esqueca" regras importantes.

---

## 8. Modelos Disponiveis

O Claude Code suporta diferentes modelos da familia Claude, cada um com caracteristicas distintas.

### 8.1 Claude Opus 4.6 (claude-opus-4-6)

O modelo **mais capaz** da familia Claude.

| Atributo | Detalhe |
|----------|---------|
| **Model ID** | `claude-opus-4-6` |
| **Nome curto** | `opus` |
| **Forca** | Raciocinio profundo, tarefas complexas, planejamento arquitetural |
| **Janela de contexto** | 200k tokens |
| **Extended Thinking** | Suportado com effort levels (low/medium/high) |
| **Velocidade** | Mais lento (mais tokens de raciocinio) |
| **Custo** | Mais caro |
| **Quando usar** | Decisoes arquiteturais, debugging complexo, algoritmos dificeis, refatoracao massiva |

**Extended Thinking Effort Levels** (exclusivo do Opus):

| Nivel | Comportamento |
|-------|-------------|
| `low` | Raciocinio minimo -- respostas rapidas |
| `medium` | Raciocinio moderado -- equilibrio |
| `high` | Raciocinio profundo -- maximo de qualidade |

```bash
# Usar Opus com thinking alto
claude --model opus
# Dentro da sessao:
> /config thinking high
```

### 8.2 Claude Sonnet 4.6 (claude-sonnet-4-6)

O modelo **equilibrado** -- padrao recomendado para o dia a dia.

| Atributo | Detalhe |
|----------|---------|
| **Model ID** | `claude-sonnet-4-6` |
| **Nome curto** | `sonnet` |
| **Forca** | Equilibrio entre qualidade, velocidade e custo |
| **Janela de contexto** | 200k tokens |
| **Extended Thinking** | Suportado |
| **Velocidade** | Rapido |
| **Custo** | Moderado |
| **Quando usar** | A maioria das tarefas: implementacao, debugging, testes, refatoracao |

**Sonnet e o modelo padrao do Claude Code**. Para a grande maioria das tarefas de desenvolvimento, Sonnet oferece qualidade excelente com velocidade e custo razoaveis.

### 8.3 Claude Haiku 4.5 (claude-haiku-4-5)

O modelo **rapido e economico**.

| Atributo | Detalhe |
|----------|---------|
| **Model ID** | `claude-haiku-4-5` |
| **Nome curto** | `haiku` |
| **Forca** | Velocidade e baixo custo |
| **Janela de contexto** | 200k tokens |
| **Extended Thinking** | Nao suportado |
| **Velocidade** | Muito rapido |
| **Custo** | Mais barato |
| **Quando usar** | Tarefas simples, perguntas rapidas, exploracao de codebase, subagentes |

**Haiku e o modelo dos subagentes**. O subagente built-in "Explore" usa Haiku por padrao, porque explorar codebase e uma tarefa que precisa de velocidade, nao de raciocinio profundo.

### 8.4 Comparativo Lado a Lado

| Aspecto | Haiku 4.5 | Sonnet 4.6 | Opus 4.6 |
|---------|:---------:|:----------:|:--------:|
| **Qualidade** | Boa | Muito boa | Excepcional |
| **Velocidade** | Muito rapida | Rapida | Moderada |
| **Custo relativo** | $ | $$ | $$$$$ |
| **Extended Thinking** | Nao | Sim | Sim (com effort levels) |
| **Ideal para** | Tarefas simples | Dia a dia | Problemas dificeis |
| **Subagentes** | Excelente | Bom | Caro demais |
| **Implementacao** | Codigo simples | Codigo complexo | Arquitetura |
| **Debugging** | Bugs simples | Bugs medios | Bugs sutis |

### 8.5 Quando Usar Cada Modelo

```
                    Complexidade da Tarefa
    Simples ----+---- Media --------+---- Complexa
                |                   |
              Haiku              Sonnet              Opus
                |                   |                  |
    "Qual o tipo   "Implemente     "Redesenhe a
     desta          autenticacao     arquitetura
     variavel?"     JWT com          do sistema de
                    refresh token"   eventos usando
    "Renomeie                        CQRS+Event
     este campo"   "Corrija este     Sourcing"
                    race condition"
    "Liste os                       "Debugue este
     arquivos       "Adicione        memory leak
     .ts"           testes para      que so acontece
                    o modulo X"      em producao"
```

---

## 9. Trocar de Modelo

### 9.1 Via Comando /model

Dentro de uma sessao:

```
> /model

Modelos disponiveis:
  1. opus (claude-opus-4-6)
  2. sonnet (claude-sonnet-4-6) [atual]
  3. haiku (claude-haiku-4-5)

Escolha: 1

Modelo alterado para opus.
```

Ou diretamente:

```
> /model opus
> /model sonnet
> /model haiku
```

### 9.2 Via Flag --model

Ao iniciar uma sessao:

```bash
# Iniciar com Opus
claude --model opus

# Iniciar com Haiku
claude --model haiku

# Iniciar com Sonnet (padrao)
claude --model sonnet

# Usando model ID completo
claude --model claude-opus-4-6
```

### 9.3 Via /config

Para definir o modelo padrao:

```
> /config
```

Navegue ate a opcao de modelo e selecione o padrao desejado.

### 9.4 Via Variavel de Ambiente

```bash
export CLAUDE_MODEL=opus
claude  # vai iniciar com Opus
```

### 9.5 Via settings.json

```jsonc
// .claude/settings.json
{
  "model": {
    "default": "sonnet",
    "allowedModels": ["sonnet", "opus", "haiku"]
  }
}
```

O campo `allowedModels` e util em contexto enterprise para restringir quais modelos a equipe pode usar.

---

## 10. Fast Mode

### 10.1 O que e Fast Mode

O Fast Mode e um toggle que faz Claude gerar output mais rapido. Ele **nao troca o modelo** -- voce continua usando o mesmo modelo (Sonnet, Opus, etc.), mas a geracao e otimizada para velocidade.

### 10.2 Como Ativar

Dentro de uma sessao:

```
> /fast
Fast mode: ON

> /fast
Fast mode: OFF
```

E um toggle -- cada vez que voce usa `/fast`, alterna entre ligado e desligado.

### 10.3 Quando Usar

| Cenario | Fast Mode? | Motivo |
|---------|:----------:|--------|
| Tarefas simples e rapidas | Sim | Velocidade importa mais |
| Exploracao de codebase | Sim | Muitas perguntas rapidas |
| Implementacao complexa | Nao | Qualidade importa mais |
| Debugging sutil | Nao | Precisa de raciocinio cuidadoso |
| Geracao de codigo boilerplate | Sim | Codigo previsivel |
| Decisao arquitetural | Nao | Precisa de pensamento profundo |

### 10.4 Impacto

- **Velocidade**: respostas visivelmente mais rapidas
- **Qualidade**: pode ser ligeiramente menor em tarefas complexas
- **Custo**: pode ser menor (menos tokens de processamento)

---

## 11. Extended Thinking

### 11.1 O que e Extended Thinking

Extended Thinking e um recurso que permite que Claude "pense mais" antes de responder. Quando ativado, Claude gera tokens de raciocinio interno (thinking tokens) que nao aparecem na resposta final, mas melhoram significativamente a qualidade.

Analogia: e como resolver um problema de matematica mostrando todo o rascunho antes de dar a resposta final. O rascunho nao aparece, mas a resposta e melhor.

### 11.2 Como Funciona

```
Sem Extended Thinking:
  Input -> [Modelo] -> Output

Com Extended Thinking:
  Input -> [Raciocinio interno: passo 1, passo 2, ..., passo N] -> Output
```

Os tokens de raciocinio sao gerados internamente. Voce ve um resumo do pensamento (ex: "Thinking about the best approach...") mas nao o raciocinio completo.

### 11.3 Quando Usar

| Use Extended Thinking | Nao use Extended Thinking |
|----------------------|--------------------------|
| Decisoes arquiteturais complexas | Perguntas simples e rapidas |
| Debugging de bugs sutis | Renomear variaveis |
| Algoritmos dificeis | Gerar boilerplate |
| Planejamento de refatoracao massiva | Explicar codigo simples |
| Analise de seguranca | Listar arquivos |
| Code review detalhado | Formatar codigo |
| Resolver conflitos de merge complexos | Tarefas repetitivas |

### 11.4 Como Configurar

**Via /config (persistente)**:

```
> /config
```

Navegue ate "Extended Thinking" e selecione:
- Ativado/Desativado
- Effort level (para Opus): low, medium, high

**Via variavel de ambiente**:

```bash
# Definir maximo de thinking tokens
export MAX_THINKING_TOKENS=10000
```

Valores recomendados para `MAX_THINKING_TOKENS`:

| Valor | Cenario |
|:-----:|---------|
| `5000` | Raciocinio leve -- para tarefas medias |
| `10000` | Raciocinio moderado -- padrao recomendado |
| `20000` | Raciocinio profundo -- para tarefas muito complexas |
| `50000` | Raciocinio extensivo -- para problemas excepcionais |

### 11.5 Effort Levels (Opus)

O modelo Opus suporta niveis de esforco para o extended thinking:

```
> /config thinking low     # Raciocinio rapido
> /config thinking medium  # Raciocinio moderado
> /config thinking high    # Raciocinio profundo
```

| Nivel | Thinking Tokens (tipico) | Tempo Adicional | Qualidade |
|:-----:|:------------------------:|:---------------:|:---------:|
| `low` | ~1.000-3.000 | +2-5 segundos | Boa |
| `medium` | ~5.000-15.000 | +10-20 segundos | Muito boa |
| `high` | ~15.000-50.000 | +30-60 segundos | Excepcional |

### 11.6 Impacto no Custo

Extended thinking consome tokens adicionais que voce paga mas nao "ve" na resposta. O custo de thinking tokens e similar ao de output tokens.

Exemplo de impacto:

```
Sem Extended Thinking:
  Input:  10.000 tokens ($0.03)
  Output:  1.000 tokens ($0.05)
  Total:                 $0.08

Com Extended Thinking (medium):
  Input:    10.000 tokens ($0.03)
  Thinking: 10.000 tokens ($0.15)
  Output:    1.000 tokens ($0.05)
  Total:                   $0.23
```

A resposta com thinking custa ~3x mais neste exemplo, mas a qualidade pode ser significativamente melhor para tarefas complexas.

---

## 12. Custos na Pratica

### 12.1 Quanto Custa Usar Claude Code

Baseado em dados de desenvolvedores reais:

| Metrica | Valor |
|---------|:-----:|
| **Media diaria** | ~$6 USD por desenvolvedor |
| **Mediana diaria** | ~$4 USD |
| **90% dos usuarios** | < $12 USD/dia |
| **Sessao tipica** | $0.50 - $3.00 |
| **Sessao longa intensa** | $5.00 - $15.00 |

> **NOTA**: Esses valores sao para quem paga por API key. Se voce usa plano Pro ($20/mes) ou Max ($100-200/mes), o custo mensal e fixo.

### 12.2 Monitorar com /cost

O comando `/cost` e seu melhor amigo para controle de custos:

```
> /cost

Session Cost Summary:
  +-----------------+----------+---------+
  | Type            | Tokens   | Cost    |
  +-----------------+----------+---------+
  | Input           | 245,320  | $0.74   |
  | Output          |  18,450  | $0.28   |
  | Thinking        |  12,000  | $0.18   |
  +-----------------+----------+---------+
  | Total           | 275,770  | $1.20   |
  +-----------------+----------+---------+

  Session duration: 35 minutes
  Turns completed: 18
  Average cost per turn: $0.07
```

### 12.3 Custo por Modelo

Precos aproximados (podem variar):

| Modelo | Input (por 1M tokens) | Output (por 1M tokens) |
|--------|:--------------------:|:---------------------:|
| **Haiku 4.5** | $0.80 | $4.00 |
| **Sonnet 4.6** | $3.00 | $15.00 |
| **Opus 4.6** | $15.00 | $75.00 |

Isso significa que Opus e **5x mais caro** que Sonnet e **~19x mais caro** que Haiku. Use Opus com sabedoria.

### 12.4 Limitar Gastos

Para uso programatico (modo nao-interativo), voce pode definir um orcamento maximo:

```bash
# Limitar a $5.00 por execucao
claude -p "Refatore todo o modulo de auth" --max-budget-usd 5.00
```

Se o custo atingir o limite, Claude para e reporta o que conseguiu fazer.

---

## 13. Dicas para Reduzir Custos

### 13.1 Use /clear entre Tarefas

A dica mais importante. Cada `/clear` reseta o contexto, e sessoes subsequentes comecam com custo zero de historico.

```
# Tarefa 1: Bug fix
> Corrija o bug de login
> (Claude corrige)
> /clear

# Tarefa 2: Nova feature (comeca limpo!)
> Adicione dark mode
```

### 13.2 Escolha o Modelo Certo

Nao use Opus para tarefas simples:

```bash
# CARO: Opus para tarefa simples
claude --model opus
> "Renomeie a variavel x para count"

# ECONOMICO: Haiku para tarefa simples
claude --model haiku
> "Renomeie a variavel x para count"
```

### 13.3 Use Subagentes para Operacoes Verbosas

Comandos que geram muito output (como `npm test` com dezenas de testes) consomem muitos tokens. Delegue para subagentes:

```
> Use um subagente para rodar todos os testes e traga apenas um resumo dos que falharam
```

O subagente processa os 50.000 tokens de output de teste no proprio contexto. So 500 tokens de resumo voltam para seu contexto principal.

### 13.4 Seja Especifico nos Prompts

Prompts vagos causam mais turnos (mais tokens):

```
# VAGO (Claude vai ler muitos arquivos tentando entender):
> "Melhore o codigo"

# ESPECIFICO (Claude vai direto ao ponto):
> "Adicione tratamento de erro na funcao processPayment em src/payments/handler.ts
   para o caso de timeout da API do Stripe. Use try-catch e retorne status 504."
```

### 13.5 Use Plan Mode para Explorar

Quando voce so quer entender o codigo, use Plan Mode. Ele e somente leitura e evita que Claude execute acoes desnecessarias:

```bash
claude --permission-mode plan
```

Ou dentro da sessao:
```
> /chat
```

### 13.6 Use /compact em Vez de Continuar Indefinidamente

Se voce esta em uma sessao longa, comprima o historico antes que fique grande demais:

```
> /compact
```

Depois de compactar, Claude consome menos tokens de input em cada turno.

### 13.7 Evite Arquivos Grandes

Nao peca para Claude ler arquivos enormes desnecessariamente:

```
# CARO: lendo um arquivo de 5000 linhas
> "Leia database-dump.json e me diga quantos registros tem"

# ECONOMICO: use um comando
> "Execute wc -l database-dump.json para contar as linhas"
```

### 13.8 Resumo das Estrategias

| Estrategia | Economia Estimada | Dificuldade |
|-----------|:-----------------:|:-----------:|
| `/clear` entre tarefas | 30-50% | Facil |
| Modelo certo para tarefa | 20-80% | Facil |
| Prompts especificos | 15-30% | Media |
| Subagentes para outputs grandes | 20-40% | Media |
| Plan Mode para exploracao | 10-20% | Facil |
| `/compact` em sessoes longas | 10-20% | Facil |
| Evitar arquivos grandes | 5-15% | Facil |

---

## 14. Lab Pratico

### Objetivo

Ao final deste lab, voce entendera tokens na pratica, sabera monitorar e gerenciar contexto, e tera experimentado diferentes modelos.

### Pre-requisitos

- Claude Code instalado e autenticado (Modulo 01)
- Projeto de teste `~/lab-claude-code` (Modulo 01)

### Parte 1: Configurar Status Line

**Passo 1.1**: Inicie o Claude Code

```bash
cd ~/lab-claude-code
claude
```

**Passo 1.2**: Configure a status line

```
> /statusline
```

Defina o formato:
```
[${model}] Ctx: ${contextPercent} | Cost: ${totalCost} | ${gitBranch} | ${duration}
```

**Passo 1.3**: Verifique

A barra inferior agora deve mostrar algo como:
```
[sonnet] Ctx: 3% | Cost: $0.00 | main | 0m
```

### Parte 2: Observar Consumo de Tokens

**Passo 2.1**: Verifique o contexto inicial

```
> /context
```

Anote o valor inicial: `_____________` tokens (deve ser baixo, ~5.000)

**Passo 2.2**: Faca uma pergunta simples

```
> Quais funcoes existem no index.js?
```

**Passo 2.3**: Verifique o contexto novamente

```
> /context
```

Anote o novo valor: `_____________` tokens

Diferenca: `_____________` tokens (esse e o custo de uma interacao simples)

**Passo 2.4**: Faca algo mais custoso

```
> Leia todos os arquivos .js e .json do projeto e faca um resumo de cada um
```

**Passo 2.5**: Verifique novamente

```
> /context
```

Anote: `_____________` tokens

**Passo 2.6**: Veja o custo

```
> /cost
```

Anote o custo da sessao ate agora: `_____________`

### Parte 3: Testar /compact

**Passo 3.1**: Verifique o contexto antes

```
> /context
```

Anote: `_____________` tokens (antes do compact)

**Passo 3.2**: Compacte

```
> /compact
```

**Passo 3.3**: Verifique o contexto depois

```
> /context
```

Anote: `_____________` tokens (depois do compact)

**Calcule a reducao**: de _______ para _______ tokens = _______% de reducao

**Passo 3.4**: Teste se Claude lembra do contexto

```
> Quais funcoes existem no index.js? (sem ler o arquivo novamente, responda do que voce lembra)
```

Claude deve conseguir responder baseado no resumo da compactacao, mesmo sem reler o arquivo.

### Parte 4: Trocar de Modelo e Comparar

**Passo 4.1**: Limpe o contexto

```
> /clear
```

**Passo 4.2**: Verifique o modelo atual

```
> /model
```

Deve mostrar `sonnet` (padrao).

**Passo 4.3**: Faca uma pergunta com Sonnet

```
> Analise a qualidade do codigo em index.js e sugira melhorias especificas
```

Anote:
- Tempo de resposta: `_____________` segundos (aproximado)
- Qualidade da resposta (1-10): `_____________`

**Passo 4.4**: Troque para Haiku

```
> /model haiku
```

**Passo 4.5**: Faca a mesma pergunta

```
> Analise a qualidade do codigo em index.js e sugira melhorias especificas
```

Anote:
- Tempo de resposta: `_____________` segundos
- Qualidade da resposta (1-10): `_____________`

**Passo 4.6**: Troque para Opus (se disponivel no seu plano)

```
> /model opus
```

**Passo 4.7**: Faca a mesma pergunta

```
> Analise a qualidade do codigo em index.js e sugira melhorias especificas
```

Anote:
- Tempo de resposta: `_____________` segundos
- Qualidade da resposta (1-10): `_____________`

**Passo 4.8**: Compare os resultados

| Modelo | Tempo | Qualidade | Custo (/cost) |
|--------|:-----:|:---------:|:-------------:|
| Sonnet | ___ s | ___/10 | $_____ |
| Haiku | ___ s | ___/10 | $_____ |
| Opus | ___ s | ___/10 | $_____ |

### Parte 5: Monitorar uma Sessao Completa

**Passo 5.1**: Volte para Sonnet e limpe

```
> /model sonnet
> /clear
```

**Passo 5.2**: Execute uma tarefa completa

```
> Adicione uma funcao de potenciacao (power) ao index.js, crie um teste para ela,
  e execute o teste para verificar que funciona
```

**Passo 5.3**: Apos Claude completar, verifique tudo

```
> /cost
> /context
```

Anote:
- Custo total da tarefa: `$_____________`
- Contexto usado: `_____________`%
- Turnos realizados: `_____________`

### Checklist de Validacao

- [ ] Status line configurada com contexto e custo
- [ ] Observou o crescimento de tokens ao longo de interacoes
- [ ] Testou `/compact` e verificou reducao de contexto
- [ ] Trocou entre pelo menos 2 modelos
- [ ] Comparou velocidade e qualidade entre modelos
- [ ] Monitorou custo com `/cost`
- [ ] Completou uma tarefa inteira e verificou o custo total
- [ ] Usou `/clear` entre partes do lab

### Problemas Comuns

| Problema | Solucao |
|----------|---------|
| `/cost` mostra $0.00 | Normal se voce usa plano Pro/Max (custo incluso no plano) |
| Modelo indisponivel | Verifique seu plano -- Opus pode nao estar disponivel no Pro |
| `/compact` nao reduz muito | Normal se o historico e pequeno -- efeito maior em sessoes longas |
| Status line nao aparece | Verifique se digitou as variaveis corretamente (`${contextPercent}` com `${}`) |
| Contexto cresce muito rapido | Normal se Claude esta lendo muitos arquivos -- use `/clear` entre tarefas |

---

## Resumo do Modulo

Neste modulo voce aprendeu:

1. **Tokens**: unidades de processamento, ~3/4 palavra (ingles), ~1/2 palavra (portugues)
2. **O que consome tokens**: arquivos, outputs, historico, tools, CLAUDE.md
3. **Tipos de tokens**: input (barato), output (caro), thinking (caro e invisivel)
4. **Janela de contexto**: 200k tokens, monitorar com `/context` e `/cost`
5. **Status line**: personalizar com `/statusline` e variaveis como `${contextPercent}`
6. **Context Rot**: degradacao por contexto cheio, prevenir com `/clear` e `/compact`
7. **Auto-compaction**: compactacao automatica, configuravel com `CLAUDE_AUTOCOMPACT_PCT_OVERRIDE`
8. **Modelos**: Opus (poderoso), Sonnet (equilibrado), Haiku (rapido)
9. **Trocar modelo**: `/model`, `--model`, `/config`
10. **Fast Mode**: `/fast` para output mais rapido (mesmo modelo)
11. **Extended Thinking**: raciocinio profundo, effort levels, `MAX_THINKING_TOKENS`
12. **Custos**: ~$6/dia media, `/cost` para monitorar
13. **Otimizacao**: `/clear`, modelo certo, subagentes, prompts especificos

---

## Proximo Modulo

No nivel intermediario, voce vai aprender sobre **CLAUDE.md** (o cerebro do projeto), configuracoes avancadas do diretorio `.claude/`, modos de permissao e seguranca, e todos os comandos slash e flags do CLI.

---

> **Referencia**: Documentacao oficial em https://docs.anthropic.com/en/docs/claude-code
