# Modulo 02 - IDEs e Integracao

> Domine a integracao do Claude Code com VS Code, JetBrains, terminal puro, Desktop App e Chrome Extension

---

## Indice

1. [O que sao IDEs e por que sao importantes](#1-o-que-sao-ides-e-por-que-sao-importantes)
2. [VS Code Extension](#2-vs-code-extension)
3. [JetBrains (IntelliJ, PyCharm, WebStorm)](#3-jetbrains-intellij-pycharm-webstorm)
4. [Terminal Puro](#4-terminal-puro)
5. [Desktop App](#5-desktop-app)
6. [Integracao Terminal + IDE](#6-integracao-terminal--ide)
7. [Chrome Extension](#7-chrome-extension)
8. [Lab Pratico](#8-lab-pratico)

---

## 1. O que sao IDEs e por que sao importantes

### 1.1 IDE Definida

IDE significa **Integrated Development Environment** (Ambiente de Desenvolvimento Integrado). E o programa principal que desenvolvedores usam para escrever codigo. Exemplos populares:

- **VS Code** (Visual Studio Code) - o mais popular do mundo
- **IntelliJ IDEA** - popular para Java/Kotlin
- **PyCharm** - popular para Python
- **WebStorm** - popular para JavaScript/TypeScript

### 1.2 Por que a Integracao IDE Importa

Quando o Claude Code esta integrado a sua IDE, voce ganha:

- **Fluxo continuo**: nao precisa alternar entre terminal e editor
- **Visualizacao de diffs**: veja mudancas que Claude fez diretamente no editor
- **Contexto visual**: selecione codigo e envie para Claude com um clique
- **Atalhos rapidos**: invoque Claude sem tirar as maos do teclado
- **Referencia a arquivos**: use @ mentions para apontar arquivos especificos

Sem integracao, voce precisa:
1. Ir ao terminal
2. Pedir algo para Claude
3. Voltar ao editor
4. Verificar as mudancas
5. Ir ao terminal de novo...

Com integracao, tudo acontece dentro do mesmo ambiente.

### 1.3 Qual Ambiente Escolher

| Seu Perfil | Ambiente Recomendado |
|------------|---------------------|
| Iniciante, prefere interface visual | VS Code Extension |
| Desenvolvedor Java/Kotlin | JetBrains Plugin |
| Power user, quer maximo controle | Terminal Puro |
| Quer sessoes isoladas do editor | Desktop App |
| Quer o melhor dos dois mundos | Terminal + IDE (/ide) |

> **DICA**: Nao existe ambiente "errado". Use o que voce ja conhece e e produtivo. Voce pode usar mais de um simultaneamente.

---

## 2. VS Code Extension

A extensao do Claude Code para VS Code e a integracao mais completa e popular. Vamos cobrir cada aspecto em detalhes.

### 2.1 Instalacao

**Metodo 1: Via Marketplace do VS Code**

1. Abra o VS Code
2. Pressione `Ctrl+Shift+X` (ou `Cmd+Shift+X` no macOS) para abrir Extensions
3. Busque por "Claude Code"
4. Procure pela extensao oficial da Anthropic
5. Clique em "Install"

**Metodo 2: Via linha de comando**

```bash
code --install-extension anthropic.claude-code
```

**Metodo 3: Via terminal dentro do VS Code**

1. Abra o terminal integrado (`Ctrl+` `)
2. Execute:
```bash
claude
```
3. O Claude Code detecta que esta dentro do VS Code e sugere instalar a extensao

**Verificacao**: Apos instalar, voce vera o icone do Claude Code na barra lateral esquerda (Activity Bar) ou na barra inferior.

### 2.2 Interface da Extensao

A extensao do Claude Code no VS Code tem os seguintes elementos:

```
+-----------------------------------------------+
|  VS Code Window                                |
|                                                |
|  +--------+  +------------------+  +---------+ |
|  | Files  |  |                  |  | Claude  | |
|  | Panel  |  |   Editor Area    |  |  Code   | |
|  |        |  |   (seu codigo)   |  |  Panel  | |
|  |        |  |                  |  |         | |
|  |        |  |                  |  | [input] | |
|  +--------+  +------------------+  +---------+ |
|                                                |
|  [Terminal Integrado]                          |
+-----------------------------------------------+
```

O painel do Claude Code pode estar:
- **Na barra lateral direita** (padrao) -- preferido por muitos
- **Na barra lateral esquerda** -- ao lado dos arquivos
- **No painel inferior** -- ao lado do terminal

Voce pode arrastar o painel para onde preferir.

### 2.3 Todos os Atalhos de Teclado

Os atalhos sao fundamentais para produtividade. Memorize-os:

| Atalho (macOS) | Atalho (Windows/Linux) | Acao |
|----------------|----------------------|------|
| `Cmd+Esc` | `Ctrl+Esc` | Foca no painel do Claude Code (abre se estiver fechado) |
| `Cmd+Shift+Esc` | `Ctrl+Shift+Esc` | Abre nova aba/sessao do Claude Code |
| `Cmd+N` | `Ctrl+N` | Abre nova conversa (quando o painel esta focado) |
| `Option+K` | `Alt+K` | Abre input inline -- digita prompt diretamente no editor |
| `Escape` | `Escape` | Interrompe a acao atual do Claude |
| `Shift+Enter` | `Shift+Enter` | Quebra de linha no input (sem enviar) |
| `Enter` | `Enter` | Envia a mensagem |

**Atalhos dentro do painel Claude Code**:

| Atalho | Acao |
|--------|------|
| `Shift+Enter` | Multi-line input (nova linha sem enviar) |
| `Enter` | Enviar mensagem (configuravel) |
| `Ctrl+Enter` | Enviar mensagem (se configurado `useCtrlEnterToSend`) |
| `Escape` | Interromper Claude / Voltar ao editor |

> **DICA**: O atalho mais importante e `Cmd+Esc` / `Ctrl+Esc`. Ele permite alternar rapidamente entre o editor e o Claude sem usar o mouse.

### 2.4 @ Mentions (Referencias)

Uma das funcionalidades mais poderosas da extensao VS Code. Use `@` para referenciar elementos do seu projeto diretamente no prompt:

**Referenciar um arquivo**:
```
@src/auth/login.ts adicione validacao de email nesta funcao
```
Claude recebe o conteudo completo do arquivo como contexto.

**Referenciar linhas especificas**:
```
@src/auth/login.ts#15-30 refatore este trecho para usar async/await
```
Claude recebe apenas as linhas 15 a 30.

**Referenciar um diretorio inteiro**:
```
@src/components/ liste todos os componentes React deste diretorio
```
Claude recebe a lista de arquivos no diretorio.

**Fuzzy matching (busca aproximada)**:
```
@login  (vai encontrar src/auth/login.ts, components/LoginForm.tsx, etc.)
@config (vai encontrar config.json, src/config/index.ts, etc.)
```
Voce nao precisa digitar o caminho completo -- o fuzzy match encontra o arquivo.

**Referenciar selecao atual**:
1. Selecione um trecho de codigo no editor
2. Abra o painel Claude (`Cmd+Esc`)
3. A selecao e automaticamente incluida como contexto

**Referenciar problemas do editor**:
```
@problems  (envia os erros/warnings do painel Problems do VS Code)
```

**Referenciar terminal**:
```
@terminal  (envia a saida recente do terminal integrado)
```

**Multiplas referencias em um prompt**:
```
@src/models/user.ts @src/controllers/userController.ts
Refatore o controller para usar o novo campo "role" que adicionei ao model
```

### 2.5 Inline Diffs

Quando Claude edita um arquivo, a extensao do VS Code mostra as mudancas como **inline diffs** diretamente no editor:

```diff
  function login(email, password) {
+   if (!email || !email.includes('@')) {
+     throw new Error('Email invalido');
+   }
    const user = await findUser(email);
-   if (user.password !== password) {
+   if (!await bcrypt.compare(password, user.passwordHash)) {
      throw new Error('Credenciais invalidas');
    }
    return generateToken(user);
  }
```

Linhas em **verde** (+) sao adicoes. Linhas em **vermelho** (-) sao remocoes.

**Acoes disponiveis em cada diff**:

| Acao | Descricao |
|------|-----------|
| **Accept** (Aceitar) | Aplica a mudanca ao arquivo |
| **Reject** (Rejeitar) | Descarta a mudanca |
| **Accept All** | Aceita todas as mudancas de uma vez |
| **Reject All** | Rejeita todas as mudancas |

Voce pode aceitar algumas mudancas e rejeitar outras -- controle granular sobre cada alteracao.

### 2.6 Extended Thinking Toggle

A extensao permite ativar/desativar o extended thinking (raciocinio estendido) diretamente na interface:

- Procure pelo icone de "cerebro" ou "thinking" no painel Claude
- Clique para alternar entre ativado/desativado
- Quando ativado, Claude gasta mais tokens pensando antes de responder
- Quando desativado, Claude responde mais rapido e mais barato

### 2.7 Plan Mode (Modo Planejamento)

O Plan Mode e um modo somente leitura onde Claude pode explorar seu codebase mas nao pode modificar nada:

- Ative via o seletor de modo no painel Claude
- Use para: explorar projeto, entender arquitetura, planejar mudancas
- Nenhum arquivo sera editado, nenhum comando executado
- Ideal para quando voce quer que Claude analise sem risco

Tres modos disponiveis no seletor:

| Modo | Pode Ler | Pode Editar | Pode Executar |
|------|:--------:|:-----------:|:-------------:|
| **Plan** | Sim | Nao | Nao |
| **Default** | Sim | Com aprovacao | Com aprovacao |
| **Auto (AcceptEdits)** | Sim | Automatico | Com aprovacao |

### 2.8 Indicador de Janela de Contexto

Na parte inferior do painel Claude Code, voce vera um indicador visual:

```
Context: ████████░░░░░░░░ 48% (96k / 200k tokens)
```

Este indicador mostra:
- Quanto da janela de contexto esta em uso
- Estimativa em tokens
- Muda de cor conforme enche: verde -> amarelo -> vermelho

> **AVISO**: Quando o indicador esta acima de 80% (vermelho), a qualidade das respostas comeca a degradar. Use `/compact` ou `/clear`.

### 2.9 Todas as Settings da Extensao

Acesse via `Ctrl+,` (Settings) e busque por "Claude Code". Ou edite diretamente o `settings.json`:

```jsonc
// settings.json do VS Code
{
  // Modelo padrao a ser usado
  "claudeCode.selectedModel": "sonnet",

  // Usar terminal integrado do VS Code para executar comandos
  "claudeCode.useTerminal": true,

  // Modo de permissao inicial ao abrir uma sessao
  // Opcoes: "default", "acceptEdits", "plan", "bypassPermissions"
  "claudeCode.initialPermissionMode": "default",

  // Localizacao preferida do painel Claude
  // Opcoes: "sidebar", "panel", "editor"
  "claudeCode.preferredLocation": "sidebar",

  // Salvar arquivos automaticamente apos Claude editar
  "claudeCode.autosave": true,

  // Usar Ctrl+Enter para enviar (em vez de Enter)
  // Util se voce prefere Enter para nova linha
  "claudeCode.useCtrlEnterToSend": false,

  // Habilitar extended thinking por padrao
  "claudeCode.enableExtendedThinking": false,

  // Tamanho da fonte no painel Claude
  "claudeCode.fontSize": 14,

  // Tema do painel (segue o tema do VS Code por padrao)
  "claudeCode.theme": "auto",

  // Mostrar notificacoes quando Claude precisa de atencao
  "claudeCode.showNotifications": true,

  // Diretorio de trabalho customizado
  "claudeCode.workingDirectory": "",

  // Argumentos adicionais para o CLI
  "claudeCode.additionalArgs": []
}
```

**Configuracoes mais usadas**:

| Setting | Recomendacao | Motivo |
|---------|-------------|--------|
| `selectedModel` | `"sonnet"` | Equilibrio entre qualidade e velocidade |
| `useTerminal` | `true` | Permite ver comandos no terminal |
| `initialPermissionMode` | `"default"` | Seguranca -- Claude pede permissao |
| `autosave` | `true` | Evita perder mudancas aceitas |
| `useCtrlEnterToSend` | `false` | Enter para enviar e mais natural (use `true` se digita muito multi-line) |

### 2.10 Dicas Avancadas para VS Code

**Abrir Claude em split view**:
1. Arraste o painel Claude para a area do editor
2. Agora voce tem codigo e Claude lado a lado

**Enviar selecao com atalho**:
1. Selecione codigo no editor
2. Pressione `Option+K` / `Alt+K`
3. Digite a instrucao
4. Claude recebe o codigo selecionado + sua instrucao

**Usar com Remote SSH / WSL**:
- A extensao funciona com VS Code Remote Development
- Instale o Claude Code no host remoto
- A extensao se conecta automaticamente

**Multiplas sessoes**:
- Use `Cmd+Shift+Esc` / `Ctrl+Shift+Esc` para abrir nova aba
- Cada aba e uma sessao independente
- Util para trabalhar em tarefas paralelas

---

## 3. JetBrains (IntelliJ, PyCharm, WebStorm)

O plugin Claude Code esta disponivel para todas as IDEs JetBrains.

### 3.1 IDEs Suportadas

| IDE | Linguagens Principais |
|-----|----------------------|
| **IntelliJ IDEA** | Java, Kotlin, Scala |
| **PyCharm** | Python |
| **WebStorm** | JavaScript, TypeScript |
| **PhpStorm** | PHP |
| **RubyMine** | Ruby |
| **CLion** | C, C++ |
| **GoLand** | Go |
| **Rider** | C#, .NET |
| **DataGrip** | SQL, Databases |
| **Android Studio** | Android (Kotlin/Java) |

### 3.2 Instalacao

**Metodo 1: Via Marketplace**

1. Abra sua IDE JetBrains
2. Va em `File` -> `Settings` (ou `Preferences` no macOS)
3. Navegue ate `Plugins`
4. Clique na aba `Marketplace`
5. Busque por "Claude Code"
6. Clique em "Install"
7. Reinicie a IDE

**Metodo 2: Via arquivo .zip**

1. Baixe o plugin do JetBrains Marketplace
2. Va em `Settings` -> `Plugins` -> icone de engrenagem -> `Install Plugin from Disk...`
3. Selecione o arquivo .zip

**Pre-requisito**: O Claude Code CLI precisa estar instalado no sistema. O plugin JetBrains e uma interface para o CLI -- ele nao funciona sozinho.

```bash
# Certifique-se de que claude esta instalado
claude --version
```

### 3.3 Acessando o Claude Code

**Via Menu**:
```
Tools -> Claude Code -> Open Claude Code
```

**Via Atalho de Teclado**:

| Atalho (macOS) | Atalho (Windows/Linux) | Acao |
|----------------|----------------------|------|
| `Cmd+Shift+A` -> buscar "Claude" | `Ctrl+Shift+A` -> buscar "Claude" | Abrir via Action Search |
| Configuravel em Keymap | Configuravel em Keymap | Atalhos customizaveis |

Para configurar atalhos personalizados:
1. `Settings` -> `Keymap`
2. Busque por "Claude"
3. Atribua atalhos para as acoes disponiveis

### 3.4 Funcionalidades

**Tool Window (Painel de Ferramenta)**:

O Claude Code aparece como uma Tool Window na IDE. Voce pode:
- Ancora-la na lateral, inferior ou em floating
- Redimensionar conforme necessidade
- Usar como qualquer outro painel JetBrains

**Diff Viewing**:

Quando Claude edita arquivos, a IDE JetBrains mostra diffs na sua visualizacao nativa de diff, que e uma das melhores do mercado:
- Lado a lado (side-by-side)
- Unificado (unified)
- Colorido com syntax highlighting
- Navegacao por mudancas (setas up/down)

**Selection Context**:

1. Selecione um trecho de codigo no editor
2. Clique com botao direito -> `Claude Code` -> `Send Selection to Claude`
3. Ou use o atalho configurado
4. Claude recebe o codigo selecionado como contexto

**Multi-file Support**:

Claude pode editar multiplos arquivos de uma vez. A IDE mostra cada arquivo modificado em uma aba separada de diff.

### 3.5 Configuracao do ESC

Por padrao, `Escape` na IDE JetBrains fecha popups e cancela acoes. Para configurar `Escape` para interagir com Claude Code:

1. `Settings` -> `Keymap`
2. Busque por "Claude Code"
3. Associe `Escape` a acao "Interrupt Claude" (quando o painel Claude esta focado)

> **DICA**: Use o contexto "quando Claude Code Tool Window esta focado" para evitar conflitos com outros usos do Escape.

### 3.6 Remote Development

O plugin JetBrains funciona com:

- **Remote Development (Gateway)**: conecta a maquina remota
- **WSL**: funciona com projetos abertos via WSL
- **Docker**: funciona com dev containers

Para remote development:
1. Certifique-se de que o Claude Code CLI esta instalado no host remoto
2. Abra o projeto via JetBrains Gateway
3. O plugin se conecta ao Claude Code no host remoto

### 3.7 Limitacoes vs VS Code

| Recurso | VS Code | JetBrains |
|---------|:-------:|:---------:|
| @ mentions (arquivos) | Sim | Limitado |
| @ mentions (linhas) | Sim | Via selecao |
| Inline diffs nativos | Sim | Sim (diff nativo JetBrains) |
| Permission mode selector | Sim | Sim |
| Context indicator | Sim | Sim |
| Extended thinking toggle | Sim | Sim |
| Multi-session tabs | Sim | Limitado |
| Keyboard shortcuts | Amplos | Configuravel |

---

## 4. Terminal Puro

### 4.1 Por que o Terminal e o Mais Poderoso

O terminal e onde o Claude Code tem **100% das funcionalidades**. Toda integracao com IDE e, no fundo, uma interface para o CLI que roda no terminal.

Razoes para usar o terminal:

1. **Todas as funcionalidades**: nada e omitido
2. **Pipes e redirecionamento**: `cat arquivo | claude -p "analise"`
3. **Automacao com scripts**: use Claude Code em shell scripts
4. **Multiplas sessoes faceis**: abra varias tabs ou use tmux
5. **Sem overhead de GUI**: mais rapido, menos RAM
6. **Modo nao-interativo**: `claude -p "query"` para automacao
7. **Output formatado**: JSON, stream, texto puro
8. **Controle total de flags**: `--model`, `--permission-mode`, `--worktree`, etc.

### 4.2 Uso Basico no Terminal

```bash
# Iniciar sessao interativa
cd /seu/projeto
claude

# Continuar sessao mais recente
claude -c

# Retomar sessao especifica
claude -r "nome-da-sessao"

# Modo nao-interativo (query unica)
claude -p "Explique o que este projeto faz"

# Com modelo especifico
claude --model opus

# Em modo plan (somente leitura)
claude --permission-mode plan

# Com diretorio adicional
claude --add-dir /caminho/para/outro/diretorio
```

### 4.3 tmux para Multiplas Sessoes

O `tmux` (Terminal Multiplexer) permite ter varias sessoes Claude rodando simultaneamente em um unico terminal:

**Instalacao do tmux**:

```bash
# Ubuntu/Debian
sudo apt install tmux

# macOS
brew install tmux

# Verificar
tmux -V
```

**Uso basico com Claude Code**:

```bash
# Criar nova sessao tmux
tmux new -s claude-feature-auth

# Dentro do tmux, iniciar Claude
cd /projeto
claude

# Criar novo painel (split horizontal)
# Pressione: Ctrl+B, depois "
# No novo painel:
cd /projeto
claude --worktree feature-api

# Criar novo painel (split vertical)
# Pressione: Ctrl+B, depois %
# No novo painel:
cd /projeto
claude --permission-mode plan
```

**Atalhos essenciais do tmux**:

Todos os atalhos comecam com `Ctrl+B` (o prefixo padrao):

| Atalho | Acao |
|--------|------|
| `Ctrl+B` depois `"` | Split horizontal (painel abaixo) |
| `Ctrl+B` depois `%` | Split vertical (painel ao lado) |
| `Ctrl+B` depois `seta` | Navegar entre paineis |
| `Ctrl+B` depois `c` | Criar nova janela (aba) |
| `Ctrl+B` depois `n` | Proxima janela |
| `Ctrl+B` depois `p` | Janela anterior |
| `Ctrl+B` depois `d` | Desanexar (detach) -- volta ao terminal normal |
| `Ctrl+B` depois `z` | Zoom no painel atual (toggle fullscreen) |
| `Ctrl+B` depois `x` | Fechar painel atual |

**Reanexar a sessao existente**:

```bash
# Listar sessoes ativas
tmux ls

# Reanexar
tmux attach -t claude-feature-auth
```

**Layout tipico para desenvolvimento com Claude**:

```
+-----------------------------------+-------------------+
|                                   |                   |
|   Painel 1: Claude Code           |   Painel 2:       |
|   (sessao principal de trabalho)  |   Claude Code     |
|                                   |   (Plan Mode      |
|                                   |    para pesquisa) |
|                                   |                   |
+-----------------------------------+-------------------+
|                                                       |
|   Painel 3: Terminal normal                           |
|   (para git, builds, testes manuais)                  |
|                                                       |
+-------------------------------------------------------+
```

### 4.4 Pipes e Automacao

O poder real do terminal aparece com pipes:

```bash
# Analisar um diff
git diff | claude -p "Revise este diff e liste problemas potenciais"

# Analisar logs de erro
cat error.log | claude -p "Identifique a causa raiz destes erros"

# Processar output de comando
npm test 2>&1 | claude -p "Analise os testes que falharam e sugira correcoes"

# Gerar documentacao
claude -p "Gere documentacao JSDoc para todas as funcoes exportadas em src/utils/" \
  --output-format json | jq '.result'

# Revisao de PR automatizada
gh pr diff 42 | claude -p "Revise este PR focando em seguranca e performance"

# Batch processing
for file in src/**/*.ts; do
  claude -p "Adicione types aos parametros sem tipagem em $file" --max-turns 3
done
```

### 4.5 Variaveis de Ambiente Uteis

```bash
# Modelo padrao
export CLAUDE_MODEL=sonnet

# Nivel de logging
export CLAUDE_CODE_LOG_LEVEL=debug

# Desabilitar telemetria
export CLAUDE_CODE_DISABLE_TELEMETRY=1

# Limitar auto-compaction
export CLAUDE_AUTOCOMPACT_PCT_OVERRIDE=80

# Max thinking tokens
export MAX_THINKING_TOKENS=10000

# Max output de MCP servers
export MAX_MCP_OUTPUT_TOKENS=50000
```

---

## 5. Desktop App

### 5.1 O que e o Desktop App

O Desktop App (Claude Desktop) e uma aplicacao nativa que oferece uma interface dedicada para o Claude Code, separada do seu editor de codigo.

### 5.2 Funcionalidades Principais

**Multi-Session**:

O Desktop App suporta multiplas sessoes em abas, similar a um navegador:

```
+---+---+---+---+
| Feature Auth | API Refactor | Bug #123 | + |
+---+---+---+---+
|                                              |
|  Sessao: Feature Auth                        |
|  Projeto: /home/user/projeto                 |
|                                              |
|  > Implemente autenticacao JWT               |
|                                              |
|  Claude: Vou implementar a autenticacao...   |
|                                              |
+----------------------------------------------+
```

Cada aba e uma sessao independente com seu proprio contexto.

### 5.3 Sessoes Remotas

Uma funcionalidade exclusiva do Desktop App e a capacidade de conectar a sessoes remotas.

**Iniciar sessao remota no servidor**:

```bash
# No servidor remoto via SSH
cd /projeto
claude --remote
```

Isso gera um codigo que voce usa no Desktop App para se conectar.

**Teleport (transferir sessao)**:

```bash
# No terminal, transferir sessao ativa para o Desktop App
claude --teleport
```

Isso move a sessao do terminal para o Desktop App sem perder contexto.

**Mover sessao do terminal para desktop**:

Dentro de uma sessao no terminal:
```
/desktop
```

Isso abre a sessao atual no Desktop App.

### 5.4 Quando Usar o Desktop App

| Cenario | Usar Desktop App? |
|---------|:-----------------:|
| Trabalhar em projeto local | Terminal ou IDE e mais pratico |
| Multiplos projetos simultaneos | Sim -- abas sao convenientes |
| Conectar a servidor remoto | Sim -- `--remote` e poderoso |
| Sessao longa que voce quer mover | Sim -- `--teleport` transfere |
| Automacao com scripts | Nao -- use terminal |

---

## 6. Integracao Terminal + IDE

### 6.1 O Melhor dos Dois Mundos

Voce pode usar Claude Code no terminal e ao mesmo tempo ter integracao com sua IDE. O comando `/ide` conecta os dois.

### 6.2 Como Funciona

1. Tenha a extensao Claude Code instalada no VS Code (ou plugin JetBrains)
2. Inicie o Claude Code no terminal:
   ```bash
   cd /seu/projeto
   claude
   ```
3. Dentro da sessao, conecte ao IDE:
   ```
   /ide
   ```
4. Claude agora pode:
   - Mostrar diffs no editor da IDE
   - Abrir arquivos no editor
   - Usar a visualizacao nativa de diff da IDE

### 6.3 Beneficios

- **Terminal**: maximo poder, pipes, automacao
- **IDE**: visualizacao visual de diffs, navigation, syntax highlighting
- **Combinados**: voce digita no terminal (mais rapido) e ve resultados no IDE (mais visual)

### 6.4 Fluxo Tipico

```
Terminal                          VS Code/JetBrains
--------                          -----------------
> claude                          (Projeto aberto)
> /ide                            (Conectado!)
> "Refatore o modulo de auth"
                                  -> Mostra diffs inline
                                  -> Voce aceita/rejeita no editor
> "Agora rode os testes"
                                  -> Terminal mostra output
> "Corrija os que falharam"
                                  -> Novos diffs no editor
```

---

## 7. Chrome Extension

### 7.1 O que e

A Chrome Extension do Claude Code permite automacao de browser diretamente do Claude Code. E uma ponte entre o agente CLI e o navegador Chrome.

### 7.2 Casos de Uso

| Caso de Uso | Exemplo |
|-------------|---------|
| **Testes de interface** | "Navegue ate a pagina de login e verifique se o formulario renderiza corretamente" |
| **Web scraping** | "Abra a pagina X e extraia os dados da tabela" |
| **Automacao de tarefas** | "Preencha o formulario com dados de teste e submeta" |
| **Screenshots** | "Tire um screenshot da pagina apos o deploy" |
| **Debug visual** | "Abra o DevTools e verifique erros no console" |

### 7.3 Instalacao

1. Abra o Chrome
2. Navegue ate a Chrome Web Store
3. Busque por "Claude Code"
4. Clique em "Add to Chrome"
5. Confirme a instalacao

### 7.4 Uso com Claude Code

Dentro de uma sessao Claude Code:

```
/browser
```

Isso conecta o Claude ao Chrome via a extensao. Agora Claude pode:

- Navegar a URLs
- Clicar em elementos
- Preencher formularios
- Ler conteudo de paginas
- Tirar screenshots
- Executar JavaScript no console

**Exemplo de interacao**:

```
> Abra http://localhost:3000 e verifique se a pagina de login carrega corretamente.
  Depois, faca login com email test@example.com e senha 123456.
  Tire um screenshot apos o login.
```

Claude usa a extensao Chrome para executar cada passo e reportar o resultado.

### 7.5 Consideracoes de Seguranca

> **AVISO**: A Chrome Extension da ao Claude acesso ao seu navegador. Use com cuidado:
> - Nao use em sessoes com dados sensiveis logados
> - Evite acessar sites bancarios ou com credenciais importantes
> - Prefira usar em ambientes de teste (localhost, staging)
> - Revise as acoes que Claude quer executar antes de aprovar

---

## 8. Lab Pratico

### Objetivo

Ao final deste lab, voce tera configurado e testado o Claude Code em pelo menos dois ambientes diferentes.

### Pre-requisitos

- Claude Code instalado e autenticado (Modulo 01)
- VS Code instalado (para a parte de VS Code)
- Um projeto de teste (use o `~/lab-claude-code` do modulo anterior, ou crie um novo)

### Parte 1: Configurar Claude Code no VS Code

**Passo 1.1**: Instale a extensao

```bash
code --install-extension anthropic.claude-code
```

Ou instale via Marketplace dentro do VS Code.

**Passo 1.2**: Abra o projeto de teste

```bash
code ~/lab-claude-code
```

**Passo 1.3**: Abra o painel Claude Code

- Pressione `Cmd+Esc` (macOS) ou `Ctrl+Esc` (Windows/Linux)
- Ou clique no icone do Claude na Activity Bar

**Passo 1.4**: Faca sua primeira pergunta

No painel Claude:
```
Explique o que este projeto faz e quais funcoes estao disponiveis
```

Verifique que Claude leu os arquivos e respondeu corretamente.

### Parte 2: Usar @ Mentions

**Passo 2.1**: Crie mais alguns arquivos no projeto (se necessario)

No terminal do VS Code (`Ctrl+` `):

```bash
cd ~/lab-claude-code

cat > utils.js << 'EOF'
function capitalize(str) {
  return str.charAt(0).toUpperCase() + str.slice(1);
}

function reverse(str) {
  return str.split('').reverse().join('');
}

module.exports = { capitalize, reverse };
EOF

cat > config.json << 'EOF'
{
  "appName": "Lab Claude Code",
  "version": "1.0.0",
  "debug": false
}
EOF
```

**Passo 2.2**: Use @ mentions

No painel Claude, teste cada tipo:

```
@index.js quais funcoes este arquivo exporta?
```

```
@utils.js#1-4 adicione tratamento para input null nesta funcao
```

```
@config.json mude a versao para 2.0.0 e ative o debug
```

Observe como Claude recebe o contexto correto para cada @ mention.

### Parte 3: Testar Inline Diffs

**Passo 3.1**: Peca uma mudanca

No painel Claude:
```
@index.js adicione uma funcao de divisao que trate divisao por zero
```

**Passo 3.2**: Observe os inline diffs

- O editor mostra as mudancas em verde (adicionado) e vermelho (removido)
- Voce ve botoes de "Accept" e "Reject"

**Passo 3.3**: Aceite a mudanca

- Clique em "Accept" para aplicar

**Passo 3.4**: Peca outra mudanca e rejeite

```
@index.js renomeie todas as funcoes para portugues (soma -> adicao, etc)
```

- Observe os diffs
- Clique em "Reject All" para descartar todas as mudancas

### Parte 4: Conectar Terminal ao IDE

**Passo 4.1**: Abra um terminal separado (fora do VS Code)

```bash
cd ~/lab-claude-code
claude
```

**Passo 4.2**: Conecte ao IDE

Dentro da sessao Claude:
```
/ide
```

**Passo 4.3**: Faca uma mudanca pelo terminal

```
Adicione JSDoc comments a todas as funcoes em index.js
```

Observe que os diffs aparecem no VS Code, mesmo voce digitando no terminal.

### Parte 5: Terminal com tmux (Opcional)

Se voce tem tmux instalado:

**Passo 5.1**: Crie uma sessao tmux

```bash
tmux new -s lab
```

**Passo 5.2**: Divida em dois paineis

- Pressione `Ctrl+B` depois `%` (split vertical)

**Passo 5.3**: No painel esquerdo

```bash
cd ~/lab-claude-code
claude
```

**Passo 5.4**: No painel direito (navegue com `Ctrl+B` depois seta direita)

```bash
cd ~/lab-claude-code
claude --permission-mode plan
```

Agora voce tem:
- Painel esquerdo: Claude em modo normal (pode editar)
- Painel direito: Claude em Plan Mode (somente leitura)

**Passo 5.5**: Teste

No painel direito (Plan Mode):
```
Analise a qualidade do codigo deste projeto. Quais melhorias voce sugere?
```

No painel esquerdo (modo normal):
```
Implemente a melhoria mais importante sugerida
```

### Checklist de Validacao

- [ ] Extensao VS Code instalada e painel Claude abre
- [ ] @ mention com arquivo funciona (@index.js)
- [ ] @ mention com linhas funciona (@utils.js#1-4)
- [ ] Inline diffs aparecem no editor
- [ ] Voce aceitou pelo menos uma mudanca via diff
- [ ] Voce rejeitou pelo menos uma mudanca via diff
- [ ] /ide conectou terminal ao VS Code
- [ ] (Opcional) tmux com dois paineis Claude funcionando

### Problemas Comuns

| Problema | Solucao |
|----------|---------|
| Extensao nao aparece no VS Code | Recarregue a janela: `Ctrl+Shift+P` -> "Reload Window" |
| @ mentions nao funcionam | Certifique-se de que o projeto esta aberto como pasta (File -> Open Folder) |
| Diffs nao aparecem | Verifique se a extensao esta ativa e atualizada |
| /ide nao conecta | Abra o VS Code no mesmo projeto antes de usar /ide |
| tmux nao instalado | `sudo apt install tmux` (Linux) ou `brew install tmux` (macOS) |
| Atalhos conflitam | Reconfigure em Settings -> Keyboard Shortcuts |

---

## Resumo do Modulo

Neste modulo voce aprendeu:

1. **VS Code Extension**: instalacao, atalhos (`Cmd+Esc`, `Option+K`, `Cmd+Shift+Esc`), @ mentions, inline diffs, Plan Mode, todas as settings
2. **JetBrains**: instalacao, menu Tools, diff viewing, selection context, remote dev
3. **Terminal Puro**: o ambiente mais poderoso, tmux para multiplas sessoes, pipes e automacao
4. **Desktop App**: multi-session, sessoes remotas (`--remote`, `--teleport`)
5. **Integracao terminal + IDE**: `/ide` para o melhor dos dois mundos
6. **Chrome Extension**: automacao de browser para testes e scraping

---

## Proximo Modulo

No **Modulo 03 - Tokens, Contexto e Modelos**, vamos entender o sistema que sustenta tudo: como tokens funcionam, por que o contexto e o gargalo principal, quais modelos estao disponiveis e como otimizar custos.

---

> **Referencia**: Documentacao oficial em https://docs.anthropic.com/en/docs/claude-code/ide-integrations
