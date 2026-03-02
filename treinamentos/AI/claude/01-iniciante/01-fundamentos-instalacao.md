# Modulo 01 - Fundamentos e Instalacao

> Entenda o que e o Claude Code, onde ele roda, como instalar e como fazer sua primeira interacao

---

## Indice

1. [O que e Claude Code](#1-o-que-e-claude-code)
2. [Ambientes Disponiveis](#2-ambientes-disponiveis)
3. [Capacidades Principais (Core Capabilities)](#3-capacidades-principais-core-capabilities)
4. [Restricoes Importantes (Key Constraints)](#4-restricoes-importantes-key-constraints)
5. [Planos e Assinatura](#5-planos-e-assinatura)
6. [Instalacao Completa](#6-instalacao-completa)
7. [Verificacao e Primeiro Login](#7-verificacao-e-primeiro-login)
8. [Primeiro Contato](#8-primeiro-contato)
9. [Atualizacoes](#9-atualizacoes)
10. [Lab Pratico](#10-lab-pratico)

---

## 1. O que e Claude Code

### 1.1 Claude Chat vs Claude Code

Muitas pessoas conhecem o Claude atraves do **claude.ai** -- a interface de chat no navegador onde voce faz perguntas e recebe respostas em texto. Isso e o **Claude Chat**: uma conversa em linguagem natural, otima para perguntas, redacao, analise e brainstorming.

O **Claude Code** e algo fundamentalmente diferente. Ele e um **agente de engenharia de software** que opera diretamente no seu ambiente de desenvolvimento. A diferenca principal:

| Aspecto | Claude Chat (claude.ai) | Claude Code (agente) |
|---------|------------------------|---------------------|
| **Onde roda** | Navegador (cloud) | Seu terminal/IDE (local) |
| **Acesso ao codigo** | Voce cola trechos manualmente | Le e edita arquivos diretamente |
| **Execucao de comandos** | Nao executa nada | Roda comandos no terminal |
| **Interacao com Git** | Nenhuma | Faz commits, PRs, branches |
| **Autonomia** | Responde perguntas | Age sobre seu codebase |
| **Fluxo** | Pergunta -> Resposta | Instrucao -> Raciocinio -> Acoes -> Resultado |
| **Contexto** | So o que voce colou | Todo o repositorio disponivel |

**Analogia**: Se o Claude Chat e um consultor que voce liga para pedir conselhos, o Claude Code e um engenheiro junior sentado ao seu lado, com acesso ao seu computador, que pode ler seu codigo, editar arquivos, rodar testes e fazer commits -- mas sempre pedindo permissao antes de acoes importantes.

### 1.2 O Modelo Mental Correto

O Claude Code nao e um autocompletador de codigo (como o GitHub Copilot inline). Ele e um **agente**: recebe uma tarefa, raciocina sobre ela, planeja uma abordagem, executa acoes (ler arquivos, editar codigo, rodar comandos) e valida o resultado.

O fluxo tipico e:

```
Voce da uma instrucao
    |
    v
Claude RACIOCINA sobre o que precisa fazer
    |
    v
Claude LE arquivos relevantes do seu projeto
    |
    v
Claude PLANEJA as mudancas necessarias
    |
    v
Claude EDITA arquivos e/ou RODA comandos
    |
    v
Claude VERIFICA o resultado (testes, build, etc.)
    |
    v
Voce REVISA e APROVA as mudancas
```

Esse ciclo pode se repetir multiplas vezes em uma unica sessao. Claude pode ler dezenas de arquivos, fazer varias edicoes, rodar testes, corrigir erros e tentar novamente -- tudo em uma unica interacao.

### 1.3 Quando Usar Claude Code vs Outras Ferramentas

| Cenario | Ferramenta Recomendada |
|---------|----------------------|
| Perguntas gerais sobre programacao | Claude Chat |
| Autocompletar uma linha de codigo | GitHub Copilot inline |
| Implementar uma feature completa | **Claude Code** |
| Debugar um bug complexo | **Claude Code** |
| Refatorar um modulo inteiro | **Claude Code** |
| Revisar um PR | **Claude Code** |
| Criar projeto do zero | **Claude Code** |
| Explicar um conceito | Claude Chat |
| Gerar um script de automacao | **Claude Code** |
| Migrar de uma tecnologia para outra | **Claude Code** |

---

## 2. Ambientes Disponiveis

O Claude Code pode ser executado em diversos ambientes. Cada um tem suas vantagens:

### 2.1 Terminal CLI (Linha de Comando)

O ambiente **mais poderoso e completo**. E onde o Claude Code nasceu e onde tem mais funcionalidades.

```bash
# Iniciar Claude Code no terminal
cd /caminho/do/seu/projeto
claude
```

**Vantagens**:
- Acesso a todas as funcionalidades
- Mais rapido (sem overhead de GUI)
- Suporta pipes e automacao
- Funciona em qualquer sistema com terminal
- Multiplas sessoes simultaneas via tabs ou tmux

**Ideal para**: desenvolvedores que ja sao confortaveis com terminal.

### 2.2 VS Code Extension

Extensao oficial para Visual Studio Code. Integra o Claude Code diretamente no editor.

**Vantagens**:
- Interface visual dentro do editor
- Atalhos de teclado dedicados
- @ mentions para referenciar arquivos
- Inline diffs para aceitar/rejeitar mudancas visualmente
- Indicador de janela de contexto

**Ideal para**: desenvolvedores que preferem interface grafica e usam VS Code.

### 2.3 JetBrains (IntelliJ, PyCharm, WebStorm)

Plugin oficial para IDEs da JetBrains.

**Vantagens**:
- Integrado no menu Tools
- Visualizacao de diffs nativa da IDE
- Selection context (enviar codigo selecionado)
- Funciona com todas as IDEs JetBrains

**Ideal para**: desenvolvedores Java, Python, Kotlin que usam JetBrains.

### 2.4 Desktop App (Claude Desktop)

Aplicativo desktop nativo com suporte a multiplas sessoes.

**Vantagens**:
- Interface limpa e dedicada
- Multiplas sessoes simultaneas em abas
- Sessoes remotas via `claude --remote` e `--teleport`
- Mover sessao do terminal para desktop com `/desktop`

**Ideal para**: quem quer interface dedicada sem depender de IDE.

### 2.5 Web (claude.ai/code)

Interface web do Claude Code, acessivel pelo navegador.

**Vantagens**:
- Nenhuma instalacao necessaria
- Acesso de qualquer dispositivo
- Funciona em Chromebooks e tablets

**Limitacoes**: pode ter menos funcionalidades que a versao CLI.

### 2.6 Chrome Extension

Extensao para Google Chrome que permite automacao de browser.

**Vantagens**:
- Automacao de tarefas no navegador
- Interacao com paginas web
- Testes de interface

**Ideal para**: automacao de browser e testes de frontend.

### 2.7 Comparativo de Ambientes

| Recurso | Terminal CLI | VS Code | JetBrains | Desktop App | Web |
|---------|:-----------:|:-------:|:---------:|:-----------:|:---:|
| Todas as funcionalidades | Sim | Sim | Parcial | Sim | Parcial |
| Pipes e automacao | Sim | Nao | Nao | Nao | Nao |
| Inline diffs | N/A | Sim | Sim | N/A | N/A |
| @ mentions | N/A | Sim | Parcial | N/A | N/A |
| Multi-sessao | Via tmux | Abas | Janelas | Abas | Abas |
| Sessoes remotas | Sim | N/A | N/A | Sim | N/A |
| Sem instalacao | Nao | Nao | Nao | Nao | Sim |

---

## 3. Capacidades Principais (Core Capabilities)

O Claude Code possui cinco capacidades centrais que o tornam um agente de engenharia poderoso:

### 3.1 Edicao de Codigo (Code Editing)

Claude pode ler e editar qualquer arquivo no seu projeto. Ele nao substitui o arquivo inteiro -- faz edicoes cirurgicas, modificando apenas as partes necessarias.

```
Voce: "Adicione validacao de email na funcao de registro"

Claude:
  1. Le src/auth/register.ts para entender o codigo atual
  2. Le src/utils/validators.ts para ver se ja existe validacao
  3. Edita register.ts adicionando a validacao
  4. Edita o teste correspondente
  5. Roda os testes para verificar
```

### 3.2 Autonomia (Autonomy)

Claude pode tomar decisoes e executar sequencias de acoes sem que voce precise guia-lo passo a passo. Voce da a tarefa, ele descobre o caminho.

```
Voce: "Corrija o bug #123 que faz o login falhar com emails maiusculos"

Claude (autonomamente):
  1. Le a issue #123 para entender o problema
  2. Busca no codebase onde emails sao processados
  3. Encontra que a comparacao e case-sensitive
  4. Corrige adicionando .toLowerCase()
  5. Adiciona teste para o caso
  6. Roda todos os testes
  7. Faz commit com mensagem descritiva
```

### 3.3 Integracao (Integration)

Claude se integra com seu ambiente de desenvolvimento completo: Git, terminais, IDEs, servidores MCP, APIs externas.

```bash
# Claude pode interagir com Git
"Faca commit das mudancas com mensagem descritiva e crie um PR"

# Claude pode rodar qualquer comando
"Execute os testes e corrija os que falharem"

# Claude pode acessar servicos via MCP
"Verifique os erros recentes no Sentry para este endpoint"
```

### 3.4 Trabalho Paralelo (Parallel Work)

Claude pode trabalhar em multiplas tarefas simultaneamente usando worktrees, subagentes e agent teams.

```bash
# Worktree: branch isolada
claude --worktree feature-auth

# Subagente: tarefa delegada em contexto separado
"Use um subagente para pesquisar as melhores praticas de JWT"

# Agent team: multiplos agentes coordenados
"Crie um team: um para frontend, um para backend, um para testes"
```

### 3.5 Extensibilidade (Extensibility)

O Claude Code pode ser estendido com skills customizadas, hooks, subagentes, plugins e MCP servers.

```
Skills: comandos customizados reutilizaveis
Hooks: automacao deterministica em pontos do ciclo de vida
Subagentes: assistentes especializados
MCP Servers: conexao com ferramentas externas
Plugins: extensoes de terceiros
```

---

## 4. Restricoes Importantes (Key Constraints)

Entender as limitacoes e tao importante quanto conhecer as capacidades. O Claude Code tem tres restricoes fundamentais:

### 4.1 Gargalo da Janela de Contexto (Context Window Bottleneck)

A janela de contexto tem um limite de **200.000 tokens**. Tudo que Claude "sabe" em uma sessao precisa caber nessa janela:

- Arquivos lidos
- Historico da conversa
- Outputs de comandos executados
- Instrucoes do CLAUDE.md
- Definicoes de ferramentas e MCP servers

Quando a janela enche, a qualidade das respostas degrada significativamente. Isso e chamado de **Context Rot** (apodrecimento de contexto).

> **ATENCAO**: Este e o conceito mais importante para produtividade com Claude Code. Gerenciar contexto e o que separa usuarios eficientes de usuarios frustrados. Veremos isso em detalhes no Modulo 03.

### 4.2 Autonomia Limitada (Bounded Autonomy)

Claude tem autonomia, mas ela e limitada e controlavel:

- **Precisa de permissao** para acoes destrutivas (editar arquivos, rodar comandos)
- **Nao navega a internet livremente** (precisa de MCP servers ou ferramentas especificas)
- **Nao persiste memoria entre sessoes** (exceto via arquivos de memoria)
- **Pode cometer erros** -- ele e um modelo de linguagem, nao um programador perfeito
- **Modo Plan** restringe a somente leitura (zero risco)

### 4.3 Human-in-the-Loop (Humano no Controle)

O design fundamental do Claude Code e manter o humano no controle:

- **Voce aprova** edicoes e comandos (a menos que configure diferente)
- **Voce revisa** o resultado das acoes
- **Voce decide** quando usar modo autonomo vs controlado
- **Voce pode interromper** a qualquer momento com `Escape`

Este e um principio de design, nao uma limitacao. Em producao, voce quer que um humano valide mudancas criticas.

---

## 5. Planos e Assinatura

Para usar o Claude Code, voce precisa de uma conta Anthropic com um plano ativo.

### 5.1 Planos Disponiveis

| Plano | Preco (USD/mes) | Claude Code | Limites | Ideal Para |
|-------|:----------------:|:-----------:|---------|------------|
| **Free** | $0 | Nao incluso | N/A | Experimentar Claude Chat |
| **Pro** | $20 | Incluso | Uso limitado | Desenvolvedores individuais, uso leve |
| **Max 5x** | $100 | Incluso | 5x mais que Pro | Desenvolvedores ativos |
| **Max 20x** | $200 | Incluso | 20x mais que Pro | Uso intensivo diario |
| **Team** | $30/usuario | Incluso | Limites por equipe | Equipes pequenas/medias |
| **Enterprise** | Customizado | Incluso | Customizado | Grandes organizacoes |

### 5.2 Detalhes dos Planos

**Pro ($20/mes)**:
- Acesso ao Claude Code com uso limitado
- Todos os modelos disponiveis (Opus, Sonnet, Haiku)
- Modelo padrao: Sonnet
- Rate limits mais restritivos
- Bom para aprendizado e uso ocasional

**Max 5x ($100/mes)**:
- 5 vezes o uso do plano Pro
- Extended thinking com mais tokens
- Prioridade no processamento
- Para desenvolvedores que usam Claude Code diariamente

**Max 20x ($200/mes)**:
- 20 vezes o uso do plano Pro
- Limites generosos de extended thinking
- Prioridade maxima
- Para uso intensivo (hora cheia de coding com Claude)

**Team ($30/usuario/mes)**:
- Faturamento por equipe
- Gerenciamento centralizado
- Compartilhamento de configuracoes
- Admin console

**Enterprise**:
- SSO e SAML
- Managed policies (controle centralizado)
- Limites customizados
- SLA e suporte dedicado
- Controles de seguranca avancados (sandbox, managed hooks, managed permissions)

### 5.3 Como Verificar Seu Plano

```bash
# Apos instalar e fazer login:
claude auth status
```

Isso mostra o email, plano e status da sua conta.

### 5.4 Recomendacao

Para este treinamento, recomendamos no minimo o **plano Pro** ($20/mes). Se voce planeja usar Claude Code como ferramenta principal de desenvolvimento, o **Max 5x** ($100/mes) oferece um equilibrio excelente entre custo e capacidade.

---

## 6. Instalacao Completa

### 6.1 Requisitos do Sistema

Antes de instalar, verifique:

| Requisito | Minimo |
|-----------|--------|
| **Node.js** | Versao 18 ou superior |
| **Sistema Operacional** | macOS 12+, Ubuntu 20.04+, Windows 10+ (via WSL), Debian 10+ |
| **RAM** | 4 GB (8 GB recomendado) |
| **Espaco em disco** | ~500 MB |
| **Internet** | Necessaria (Claude roda na nuvem) |

Para verificar se voce tem Node.js instalado:

```bash
node --version
# Deve retornar v18.x.x ou superior
```

Se nao tiver Node.js, instale antes de prosseguir:

```bash
# Ubuntu/Debian
sudo apt update && sudo apt install -y nodejs npm

# macOS (com Homebrew)
brew install node

# Ou use nvm (Node Version Manager) - recomendado
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.0/install.sh | bash
source ~/.bashrc  # ou ~/.zshrc
nvm install 22
nvm use 22
```

### 6.2 Instalacao no Linux/WSL

O metodo mais simples e o script de instalacao oficial:

```bash
# Metodo 1: Script de instalacao (recomendado)
curl -fsSL https://claude.ai/install.sh | bash
```

Este comando:
1. Detecta seu sistema operacional e arquitetura
2. Baixa o binario correto
3. Instala em `~/.claude/` ou `/usr/local/bin/`
4. Adiciona ao PATH automaticamente

Se preferir instalar via npm:

```bash
# Metodo 2: Via npm (alternativa)
npm install -g @anthropic-ai/claude-code
```

**Para WSL (Windows Subsystem for Linux)**:

O processo e identico ao Linux. Abra seu terminal WSL (Ubuntu, Debian, etc.) e execute:

```bash
# No terminal WSL
curl -fsSL https://claude.ai/install.sh | bash
```

> **DICA**: Se voce usa Windows, o WSL e o metodo recomendado. Claude Code funciona melhor em ambientes Unix.

### 6.3 Instalacao no macOS

**Metodo 1: Homebrew (recomendado para macOS)**

```bash
# Se nao tiver Homebrew, instale primeiro:
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# Depois instale o Claude Code:
brew install claude-code
```

**Metodo 2: Script de instalacao**

```bash
curl -fsSL https://claude.ai/install.sh | bash
```

**Metodo 3: Via npm**

```bash
npm install -g @anthropic-ai/claude-code
```

### 6.4 Instalacao no Windows

O Claude Code nao roda nativamente no Windows. Voce tem duas opcoes:

**Opcao 1: WSL (Fortemente Recomendado)**

```powershell
# No PowerShell como Administrador:
# 1. Instale o WSL
wsl --install

# 2. Reinicie o computador

# 3. Abra o terminal Ubuntu (que foi instalado com WSL)

# 4. No terminal Ubuntu, instale o Claude Code:
curl -fsSL https://claude.ai/install.sh | bash
```

**Opcao 2: Git Bash**

Se voce ja tem Git para Windows instalado, pode usar o Git Bash:

```bash
# No Git Bash:
npm install -g @anthropic-ai/claude-code
```

> **AVISO**: O Git Bash tem limitacoes. Alguns comandos que Claude tenta executar podem nao funcionar corretamente. WSL e a opcao superior.

**Opcao 3: PowerShell com npm**

```powershell
# No PowerShell:
npm install -g @anthropic-ai/claude-code
```

### 6.5 Verificacao da Instalacao

Apos instalar, verifique se tudo funcionou:

```bash
claude --version
```

Voce deve ver algo como:

```
claude-code v1.x.x
```

Se o comando nao for encontrado, o PATH pode nao ter sido atualizado. Tente:

```bash
# Recarregue o shell
source ~/.bashrc   # para bash
source ~/.zshrc    # para zsh

# Tente novamente
claude --version
```

Se ainda nao funcionar:

```bash
# Verifique onde foi instalado
which claude
# ou
whereis claude

# Se foi instalado via npm, verifique o PATH do npm
npm bin -g
```

---

## 7. Verificacao e Primeiro Login

### 7.1 Autenticacao

O Claude Code precisa se autenticar com sua conta Anthropic para funcionar. Ha tres comandos principais:

**Login**:

```bash
claude auth login
```

Este comando abre seu navegador padrao para autenticacao OAuth. Voce vai:

1. Ser redirecionado para o site da Anthropic
2. Fazer login com sua conta (email + senha ou Google/GitHub)
3. Autorizar o Claude Code
4. Ser redirecionado de volta -- o terminal vai confirmar o sucesso

Se o navegador nao abrir automaticamente, o terminal mostra uma URL que voce pode copiar e colar manualmente.

**Verificar Status**:

```bash
claude auth status
```

Saida esperada:

```
Authenticated as: seu.email@exemplo.com
Plan: Pro (ou Max, Team, etc.)
Organization: (se aplicavel)
```

**Logout**:

```bash
claude auth logout
```

Desconecta a conta. Util se voce precisa trocar de conta ou por seguranca.

### 7.2 Autenticacao com API Key (Alternativa)

Se voce prefere usar uma API key diretamente (uso programatico ou CI/CD):

```bash
# Definir variavel de ambiente
export ANTHROPIC_API_KEY="sk-ant-api03-..."

# Claude Code vai usar a API key automaticamente
claude
```

> **AVISO**: Com API key, voce paga por uso (pay-per-token). Com plano Pro/Max, o uso do Claude Code esta incluso no plano. Para uso interativo diario, o plano e mais economico.

### 7.3 Autenticacao via Provedor Terceiro

O Claude Code tambem suporta outros provedores de LLM (Amazon Bedrock, Google Vertex AI, etc.):

```bash
# Amazon Bedrock
export CLAUDE_CODE_USE_BEDROCK=1
export AWS_REGION=us-east-1
export AWS_ACCESS_KEY_ID="..."
export AWS_SECRET_ACCESS_KEY="..."

# Google Vertex AI
export CLAUDE_CODE_USE_VERTEX=1
export CLOUD_ML_REGION=us-east5
export ANTHROPIC_VERTEX_PROJECT_ID="..."
```

> **NOTA**: Para este treinamento, usaremos a autenticacao padrao (conta Anthropic direta).

---

## 8. Primeiro Contato

### 8.1 Iniciar uma Sessao

A forma mais basica de iniciar o Claude Code:

```bash
# Navegue ate o diretorio do seu projeto
cd /caminho/do/seu/projeto

# Inicie o Claude Code
claude
```

Voce vera algo como:

```
 Claude Code v1.x.x

  Welcome! I'm Claude, your AI coding assistant.

  I can help you understand, write, and modify code. I can read files,
  run commands, and make changes to your project.

  What would you like to work on?

>
```

O `>` e o prompt onde voce digita suas instrucoes.

### 8.2 Primeira Interacao

Vamos fazer algo simples para testar. Supondo que voce esta em um projeto existente:

```
> Explique a estrutura deste projeto. Quais sao os principais arquivos e pastas?
```

Claude vai:
1. Listar os arquivos e pastas do diretorio
2. Ler arquivos chave como `package.json`, `README.md`, etc.
3. Analisar a estrutura e explicar a organizacao

Voce vera Claude "pensando" e executando acoes:

```
Claude is reading the project structure...
  > Read: package.json
  > Read: README.md
  > Read: src/index.ts
  > Glob: **/*.ts (found 23 files)

Este projeto e uma API REST em Node.js/TypeScript com a seguinte estrutura:

  src/
  ├── index.ts          # Ponto de entrada da aplicacao
  ├── routes/           # Definicao de rotas da API
  ├── controllers/      # Logica de negocios
  ├── models/           # Modelos de dados
  ├── middleware/        # Middlewares (auth, logging)
  └── utils/            # Funcoes utilitarias

  Principais tecnologias:
  - Express.js para HTTP
  - Prisma para banco de dados
  - Jest para testes
  ...
```

### 8.3 Entendendo o Fluxo

Observe o que aconteceu:

1. **Voce deu uma instrucao** em linguagem natural
2. **Claude raciocinou** sobre o que precisava fazer
3. **Claude executou acoes** (leu arquivos, listou pastas)
4. **Claude sintetizou** a informacao em uma resposta clara
5. **Voce esta no controle** -- nenhum arquivo foi modificado

### 8.4 Testar Algo Mais Interativo

Agora vamos pedir algo que requer acoes:

```
> Crie um arquivo chamado hello.txt com o conteudo "Ola, mundo!"
```

Claude vai pedir sua permissao antes de criar o arquivo:

```
Claude wants to create a file:
  File: hello.txt
  Content: Ola, mundo!

  Allow? (y/n)
```

Digite `y` para permitir. Claude cria o arquivo e confirma:

```
Created hello.txt successfully.
```

### 8.5 Comandos Essenciais na Sessao

Dentro de uma sessao Claude Code, voce tem acesso a comandos especiais que comecam com `/`:

```
/help       - Ver todos os comandos disponiveis
/cost       - Ver quanto de tokens e dinheiro voce consumiu na sessao
/context    - Ver quanto da janela de contexto esta em uso
/clear      - Limpar historico e comecar do zero (mesma sessao)
/exit       - Sair da sessao (ou use Ctrl+C / Ctrl+D)
```

### 8.6 Interromper e Sair

- **Escape**: Interrompe a acao atual de Claude (ele para o que esta fazendo)
- **Ctrl+C**: Interrompe ou sai
- **Ctrl+D**: Sai da sessao
- **/exit**: Sai da sessao
- **q** ou **quit**: Sai da sessao

### 8.7 Multi-line Input

Para digitar instrucoes que ocupam varias linhas, use `Shift+Enter` para quebrar linha sem enviar:

```
> Preciso que voce: (Shift+Enter)
  1. Leia o arquivo config.json (Shift+Enter)
  2. Adicione um campo "debug": true (Shift+Enter)
  3. Rode npm test para verificar (Enter para enviar)
```

Ou use `\` no final da linha:

```
> Preciso que voce: \
  1. Leia o arquivo config.json \
  2. Adicione um campo "debug": true \
  3. Rode npm test para verificar
```

---

## 9. Atualizacoes

O Claude Code recebe atualizacoes frequentes com novos recursos e correcoes.

### 9.1 Atualizar o Claude Code

```bash
# Atualizar para a versao mais recente
claude update
```

Se instalou via npm:

```bash
npm update -g @anthropic-ai/claude-code
```

Se instalou via Homebrew:

```bash
brew upgrade claude-code
```

### 9.2 Verificar a Versao Atual

```bash
claude --version
```

### 9.3 Atualizacoes Automaticas

O Claude Code pode notifica-lo quando uma nova versao esta disponivel. Ao iniciar uma sessao, voce vera uma mensagem como:

```
A new version of Claude Code is available (v1.x.x -> v1.y.y).
Run `claude update` to upgrade.
```

> **DICA**: Mantenha o Claude Code sempre atualizado. Novos recursos e melhorias de performance sao lancados regularmente.

---

## 10. Lab Pratico

### Objetivo

Ao final deste lab, voce tera o Claude Code instalado, autenticado e tera feito sua primeira interacao completa.

### Passo 1: Instalar o Claude Code

Escolha o metodo adequado para seu sistema:

**Linux/WSL**:
```bash
curl -fsSL https://claude.ai/install.sh | bash
```

**macOS**:
```bash
brew install claude-code
# ou
curl -fsSL https://claude.ai/install.sh | bash
```

**Windows (via WSL)**:
```bash
# Primeiro certifique-se que WSL esta instalado
# Depois, no terminal WSL:
curl -fsSL https://claude.ai/install.sh | bash
```

### Passo 2: Verificar a Instalacao

```bash
claude --version
```

Anote a versao instalada: `_____________`

### Passo 3: Fazer Login

```bash
claude auth login
```

Siga o fluxo de autenticacao no navegador. Depois verifique:

```bash
claude auth status
```

Anote seu email e plano: `_____________`

### Passo 4: Criar um Projeto de Teste

```bash
# Crie uma pasta para o exercicio
mkdir -p ~/lab-claude-code
cd ~/lab-claude-code

# Inicialize um projeto simples
npm init -y

# Crie um arquivo JavaScript basico
cat > index.js << 'EOF'
function soma(a, b) {
  return a + b;
}

function subtracao(a, b) {
  return a - b;
}

module.exports = { soma, subtracao };
EOF
```

### Passo 5: Primeira Sessao

```bash
cd ~/lab-claude-code
claude
```

Agora, dentro da sessao, execute os seguintes passos:

**5.1 - Peca para Claude explicar o projeto**:
```
> Explique a estrutura deste projeto e o que cada arquivo faz
```

Observe: Claude vai ler os arquivos e explicar.

**5.2 - Peca para adicionar uma funcao**:
```
> Adicione uma funcao de multiplicacao ao index.js, seguindo o mesmo padrao das funcoes existentes
```

Observe: Claude vai pedir permissao para editar o arquivo. Aprove com `y`.

**5.3 - Peca para criar testes**:
```
> Crie um arquivo de testes para index.js usando o framework de testes nativo do Node.js (assert). Teste todas as funcoes, incluindo a nova que voce adicionou.
```

Observe: Claude vai criar um novo arquivo de testes.

**5.4 - Peca para rodar os testes**:
```
> Execute os testes que voce criou
```

Observe: Claude vai pedir permissao para executar um comando. Aprove com `y`.

**5.5 - Verifique o consumo**:
```
/cost
```

Anote o consumo de tokens: `_____________`

**5.6 - Verifique o contexto**:
```
/context
```

Anote a porcentagem de contexto usada: `_____________`

### Passo 6: Sair da Sessao

```
/exit
```

Ou pressione `Ctrl+D`.

### Passo 7: Explorar os Arquivos Criados

```bash
# Veja os arquivos que Claude criou/modificou
ls -la ~/lab-claude-code/

# Leia o index.js modificado
cat ~/lab-claude-code/index.js

# Leia os testes criados
cat ~/lab-claude-code/test.js  # ou o nome que Claude escolheu
```

### Checklist de Validacao

Marque cada item que voce completou:

- [ ] Claude Code instalado com sucesso (`claude --version` funciona)
- [ ] Login realizado com sucesso (`claude auth status` mostra sua conta)
- [ ] Primeira sessao iniciada e Claude respondeu
- [ ] Claude editou um arquivo (com sua permissao)
- [ ] Claude criou um novo arquivo
- [ ] Claude executou um comando no terminal
- [ ] Voce verificou o consumo com `/cost`
- [ ] Voce verificou o contexto com `/context`
- [ ] Voce saiu da sessao com sucesso

### Problemas Comuns

| Problema | Solucao |
|----------|---------|
| `claude: command not found` | Recarregue o shell: `source ~/.bashrc` ou `source ~/.zshrc` |
| Erro de autenticacao | Execute `claude auth logout` e depois `claude auth login` novamente |
| Node.js nao encontrado | Instale Node.js 18+: `nvm install 22` |
| Permissao negada na instalacao | Use `sudo` ou instale via `nvm` para evitar problemas de permissao |
| Timeout na autenticacao | Verifique sua conexao com internet e tente novamente |
| Claude nao reconhece o projeto | Certifique-se de estar no diretorio correto (`pwd`) |

---

## Resumo do Modulo

Neste modulo voce aprendeu:

1. **O que e Claude Code**: um agente de engenharia de software, diferente do Claude Chat
2. **Ambientes**: Terminal CLI, VS Code, JetBrains, Desktop App, Web, Chrome Extension
3. **Capacidades**: edicao de codigo, autonomia, integracao, trabalho paralelo, extensibilidade
4. **Restricoes**: janela de contexto, autonomia limitada, human-in-the-loop
5. **Planos**: Pro ($20), Max 5x ($100), Max 20x ($200), Team ($30/user), Enterprise
6. **Instalacao**: em Linux, macOS, Windows/WSL
7. **Autenticacao**: login, status, logout
8. **Primeiro contato**: iniciar sessao, interagir, aprovar acoes, verificar custos

---

## Proximo Modulo

No **Modulo 02 - IDEs e Integracao**, vamos explorar em profundidade cada ambiente: VS Code Extension com todos os atalhos, JetBrains plugin, terminal puro com tmux, Desktop App com sessoes remotas e integracao terminal-IDE.

---

> **Referencia**: Documentacao oficial em https://docs.anthropic.com/en/docs/claude-code
