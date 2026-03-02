# Modulo 06 - Modos de Permissao e Seguranca

> Controle exatamente o que o Claude Code pode e nao pode fazer. Seguranca sem sacrificar produtividade.

---

## Indice

1. [Sistema de permissoes em camadas](#61-sistema-de-permissoes-em-camadas)
2. [Os 5 modos de operacao](#62-os-5-modos-de-operacao)
3. [Formato de regras de permissao](#63-formato-de-regras-de-permissao)
4. [Regras de Bash com wildcards](#64-regras-de-bash-com-wildcards)
5. [Regras de Read/Edit com paths](#65-regras-de-readedit-com-paths)
6. [Regras tool-specific](#66-regras-tool-specific)
7. [/permissions - Comando interativo](#67-permissions---comando-interativo)
8. [CLI flags de permissao](#68-cli-flags-de-permissao)
9. [Sandbox](#69-sandbox)
10. [Defense-in-depth](#610-defense-in-depth)
11. [Managed-only settings (Enterprise)](#611-managed-only-settings-enterprise)
12. [Diretorios de trabalho](#612-diretorios-de-trabalho)
13. [Lab pratico](#613-lab-pratico)

---

## 6.1 Sistema de permissoes em camadas

O Claude Code usa um sistema de permissoes em **tres camadas** que determina quando pedir aprovacao do usuario:

### Camada 1: Ferramentas read-only (sem aprovacao)

Ferramentas que apenas leem informacoes nunca pedem aprovacao:

| Ferramenta | O que faz | Aprovacao |
|------------|-----------|-----------|
| `Read` | Ler conteudo de arquivos | Nunca pede |
| `Glob` | Buscar arquivos por pattern | Nunca pede |
| `Grep` | Buscar conteudo em arquivos | Nunca pede |

O Claude pode ler qualquer arquivo do projeto livremente. Isso e necessario para que ele entenda o codebase antes de fazer mudancas.

### Camada 2: Bash (aprovacao permanente)

Comandos Bash pedem aprovacao na **primeira vez** que sao executados. Uma vez aprovados, sao permitidos **permanentemente** (salvo no settings):

```
Claude quer executar: npm test
[A]provar / [N]egar / [S]empre permitir?

> S (Sempre permitir)

# Salva Bash(npm test *) nas permissoes
# Na proxima sessao, npm test roda sem perguntar
```

Isso cria uma regra persistente. A aprovacao e salva no `settings.json` ou `settings.local.json`.

### Camada 3: Edicao de arquivos (aprovacao por sessao)

Edicoes de arquivo pedem aprovacao **por sessao**. Cada nova sessao reseta as aprovacoes de edicao:

```
Claude quer editar: src/auth/login.ts
[A]provar / [N]egar / Aprovar todas edicoes nesta sessao?
```

**Por que edicoes sao por sessao?** Porque o risco de uma edicao incorreta e maior do que o de um comando de leitura. Ao resetar a cada sessao, voce tem a oportunidade de revisar o que o Claude esta fazendo a cada nova sessao de trabalho.

### Diagrama do fluxo de permissoes

```
Claude quer usar uma ferramenta
          │
          ▼
    E read-only?  ──SIM──> Executa imediatamente
          │
         NAO
          │
          ▼
    E comando Bash?
          │
     ┌────┴────┐
    SIM       NAO
     │         │
     ▼         ▼
  Ja foi    E edicao?
  aprovado?    │
     │        SIM
  ┌──┴──┐     │
 SIM   NAO    ▼
  │     │   Ja aprovada
  │     │   nesta sessao?
  │     │      │
  │     │   ┌──┴──┐
  │     │  SIM   NAO
  │     │   │     │
  ▼     ▼   ▼     ▼
Executa Pede   Executa Pede
        perm.          perm.
```

---

## 6.2 Os 5 modos de operacao

O Claude Code tem 5 modos de permissao que controlam o nivel de autonomia:

### 1. default (Padrao)

```bash
claude                           # Inicia em modo default
claude --permission-mode default
```

**Comportamento:**
- Read/Glob/Grep: automatico (sem perguntar)
- Bash: pede aprovacao na primeira vez, depois lembra
- Edit/Write: pede aprovacao por sessao
- Respeita listas allow/deny

**Quando usar:** Uso diario, especialmente quando trabalhando em areas sensiveis ou projetos novos.

### 2. acceptEdits

```bash
claude --permission-mode acceptEdits
```

**Comportamento:**
- Read/Glob/Grep: automatico
- Bash: pede aprovacao na primeira vez
- **Edit/Write: aceita automaticamente** (sem perguntar)

**Quando usar:** Quando voce confia nas edicoes do Claude e quer velocidade. Bom para refatoracoes grandes onde voce vai revisar no final com `git diff`.

**Cuidado:** O Claude pode editar qualquer arquivo sem perguntar. Use com projetos bem versionados (git) para poder reverter.

### 3. plan

```bash
claude --permission-mode plan
```

**Comportamento:**
- Read/Glob/Grep: automatico
- **Bash: BLOQUEADO** (nao executa nenhum comando)
- **Edit/Write: BLOQUEADO** (nao faz nenhuma edicao)
- Claude so pode ler, pensar e planejar

**Quando usar:**
- Explorar um codebase desconhecido sem risco
- Planejar uma feature antes de implementar
- Code review (ler e analisar, nao modificar)
- Diagnosticar um bug sem acidentalmente mudar algo

**Exemplo de workflow:**
```
# 1. Planejar em modo seguro
claude --permission-mode plan
> Analise este codebase e crie um plano para adicionar autenticacao OAuth

# 2. Implementar com aprovacao
claude
> Implemente o plano de autenticacao OAuth que discutimos
```

### 4. dontAsk

```bash
claude --permission-mode dontAsk
```

**Comportamento:**
- Read/Glob/Grep: automatico
- Bash: **depende das listas allow/deny**
  - Se o comando esta em `allow`: executa sem perguntar
  - Se o comando esta em `deny`: bloqueia sem perguntar
  - Se nao esta em nenhuma lista: **bloqueia** (nao pergunta, nao executa)
- Edit/Write: aceita automaticamente

**Quando usar:** Automacao e scripts. Voce define antecipadamente tudo que e permitido e tudo que e negado. O Claude nunca para para perguntar.

**Exemplo para automacao:**
```json
// .claude/settings.json
{
  "permissions": {
    "defaultMode": "dontAsk",
    "allow": [
      "Bash(npm test *)",
      "Bash(npm run lint *)",
      "Bash(git diff *)",
      "Bash(git status)",
      "Bash(ls *)",
      "Bash(cat *)"
    ],
    "deny": [
      "Bash(rm *)",
      "Bash(git push *)",
      "Bash(sudo *)",
      "Bash(npm install *)"
    ]
  }
}
```

### 5. bypassPermissions

```bash
claude --dangerously-skip-permissions
```

**Comportamento:**
- **TUDO e permitido automaticamente**
- Nenhuma aprovacao e pedida
- Nenhuma regra deny e aplicada
- Sandbox e desabilitada

**PERIGO:** Este modo ignora TODAS as protecoes. Pode:
- Deletar arquivos sem perguntar
- Executar comandos destrutivos
- Acessar rede sem restricao
- Modificar qualquer arquivo do sistema

**Quando usar:** Quase nunca. Apenas em ambientes totalmente isolados e descartaveis (containers de CI, VMs efemeras) onde nao ha dados reais em risco.

**Protecao corporativa:** Administradores podem desabilitar este modo:
```json
// Managed settings
{
  "disableBypassPermissionsMode": true
}
```

### Tabela comparativa

| Acao | default | acceptEdits | plan | dontAsk | bypass |
|------|---------|-------------|------|---------|--------|
| Read/Glob/Grep | Auto | Auto | Auto | Auto | Auto |
| Bash (na allow) | Auto | Auto | Bloq | Auto | Auto |
| Bash (na deny) | Bloq | Bloq | Bloq | Bloq | Auto |
| Bash (nem um nem outro) | Pede | Pede | Bloq | Bloq | Auto |
| Edit/Write | Pede* | Auto | Bloq | Auto | Auto |
| Sandbox | Ativo | Ativo | Ativo | Ativo | Desativ |

*Por sessao

---

## 6.3 Formato de regras de permissao

### Formato basico

```
Tool                    # Ferramenta inteira
Tool(specifier)         # Ferramenta com especificador
```

### Exemplos por ferramenta

```
Read                    # Qualquer leitura (ja e auto, raramente precisa)
Edit                    # Qualquer edicao
Write                   # Qualquer escrita
Bash                    # Qualquer comando bash
Glob                    # Qualquer busca de arquivo
Grep                    # Qualquer busca de conteudo
WebFetch                # Qualquer fetch web
Agent                   # Qualquer subagente
Skill                   # Qualquer skill
```

### Com especificadores

```
Bash(npm run *)              # npm run com qualquer argumento
Bash(git commit *)           # git commit com qualquer argumento
Edit(//src/**)               # Editar em src/ (relativo a raiz do projeto)
WebFetch(domain:github.com)  # Fetch apenas de github.com
Agent(Explore)               # Apenas o agente Explore
mcp__github(*)               # Qualquer ferramenta MCP do github
```

---

## 6.4 Regras de Bash com wildcards

### Sintaxe de wildcards

O `*` em regras de Bash funciona como glob - corresponde a qualquer sequencia de caracteres:

```json
{
  "permissions": {
    "allow": [
      "Bash(npm run *)",
      "Bash(npm test *)",
      "Bash(git status)",
      "Bash(git diff *)",
      "Bash(git log *)",
      "Bash(git add *)",
      "Bash(git commit *)",
      "Bash(bun *)",
      "Bash(pnpm *)",
      "Bash(ls *)",
      "Bash(cat *)",
      "Bash(head *)",
      "Bash(tail *)",
      "Bash(wc *)",
      "Bash(sort *)",
      "Bash(* --version)",
      "Bash(* --help)",
      "Bash(echo *)",
      "Bash(which *)",
      "Bash(type *)",
      "Bash(pwd)",
      "Bash(date)",
      "Bash(env)"
    ]
  }
}
```

### Wildcards no inicio

O `*` no inicio corresponde a qualquer comando que termine com o especificado:

```json
{
  "permissions": {
    "allow": [
      "Bash(* --version)",     # python --version, node --version, etc.
      "Bash(* --help)",        # qualquer --help
      "Bash(* | head *)",      # qualquer pipe para head
      "Bash(* | wc -l)"        # qualquer pipe para wc -l
    ]
  }
}
```

### Wildcards no meio

```json
{
  "permissions": {
    "allow": [
      "Bash(docker compose * up)",    # docker compose -f x.yml up
      "Bash(git log * --oneline)"     # git log -n 10 --oneline
    ]
  }
}
```

### Exemplos avancados de deny

```json
{
  "permissions": {
    "deny": [
      "Bash(rm -rf *)",              # Nunca rm -rf
      "Bash(rm -r *)",               # Nunca rm -r
      "Bash(sudo *)",                # Nunca sudo
      "Bash(chmod 777 *)",           # Nunca 777
      "Bash(curl * | bash)",         # Nunca pipe curl para bash
      "Bash(curl * | sh)",           # Nunca pipe curl para sh
      "Bash(wget * | bash)",         # Nunca pipe wget para bash
      "Bash(git push --force *)",    # Nunca force push
      "Bash(git push -f *)",         # Nunca force push (shorthand)
      "Bash(git reset --hard *)",    # Nunca hard reset
      "Bash(git clean -f *)",        # Nunca clean force
      "Bash(DROP TABLE *)",          # Nunca drop table
      "Bash(DROP DATABASE *)",       # Nunca drop database
      "Bash(TRUNCATE *)",            # Nunca truncate
      "Bash(shutdown *)",            # Nunca shutdown
      "Bash(reboot *)",              # Nunca reboot
      "Bash(mkfs *)",               # Nunca formatar disco
      "Bash(dd if=*)"               # Nunca dd
    ]
  }
}
```

### Dica: granularidade vs praticidade

```json
// MUITO amplo - permite qualquer coisa
{
  "allow": ["Bash(*)"]
}

// MUITO restritivo - bloqueia tudo
{
  "deny": ["Bash(*)"]
}

// EQUILIBRADO - permite o necessario
{
  "allow": [
    "Bash(npm *)",
    "Bash(git status)",
    "Bash(git diff *)",
    "Bash(git log *)",
    "Bash(ls *)",
    "Bash(cat *)"
  ],
  "deny": [
    "Bash(rm -rf *)",
    "Bash(sudo *)"
  ]
}
```

---

## 6.5 Regras de Read/Edit com paths

### Formato de paths

As regras de Read e Edit usam paths no estilo **gitignore** para especificar quais arquivos sao afetados:

```
//path    → Relativo a raiz do repositorio (project root)
~/path    → Relativo ao home do usuario
/path     → Relativo ao projeto
./path    → Relativo ao diretorio de trabalho atual (cwd)
```

### Prefixo `//` - Raiz do repositorio

```json
{
  "permissions": {
    "allow": [
      "Edit(//src/**)",           # Editar qualquer coisa em src/
      "Edit(//tests/**)",         # Editar qualquer coisa em tests/
      "Write(//src/**)"           # Criar arquivos em src/
    ],
    "deny": [
      "Edit(//.env*)",            # Nunca editar .env
      "Edit(//.github/**)",       # Nunca editar configs do GitHub
      "Edit(//package-lock.json)",# Nunca editar lockfile
      "Edit(//yarn.lock)",        # Nunca editar lockfile
      "Write(//.env*)"            # Nunca criar .env
    ]
  }
}
```

### Prefixo `~/` - Home do usuario

```json
{
  "permissions": {
    "deny": [
      "Read(~/.ssh/**)",          # Nunca ler chaves SSH
      "Read(~/.aws/**)",          # Nunca ler credenciais AWS
      "Edit(~/.bashrc)",          # Nunca editar bashrc
      "Edit(~/.zshrc)"            # Nunca editar zshrc
    ]
  }
}
```

### Prefixo `/` - Relativo ao projeto

```json
{
  "permissions": {
    "allow": [
      "Edit(/src/**/*.ts)",       # Editar TypeScript em src/
      "Edit(/tests/**/*.test.ts)" # Editar testes
    ]
  }
}
```

### Prefixo `./` - Relativo ao cwd

```json
{
  "permissions": {
    "allow": [
      "Edit(./**/*.ts)"           # Editar TS no diretorio atual
    ]
  }
}
```

### Padroes glob

```
*           Qualquer nome de arquivo
**          Qualquer profundidade de diretorio
*.ts        Qualquer arquivo .ts
**/*.ts     Qualquer .ts em qualquer nivel
src/**      Tudo dentro de src/
*.{ts,tsx}  Arquivos .ts ou .tsx
!pattern    Negacao (excluir do match)
```

### Exemplo pratico: proteger arquivos sensiveis

```json
{
  "permissions": {
    "allow": [
      "Edit(//src/**)",
      "Edit(//tests/**)",
      "Edit(//docs/**)",
      "Write(//src/**)",
      "Write(//tests/**)"
    ],
    "deny": [
      "Edit(//.env*)",
      "Edit(//.github/workflows/**)",
      "Edit(//docker-compose.prod.yml)",
      "Edit(//Dockerfile.prod)",
      "Edit(//*.lock)",
      "Edit(//*.lockb)",
      "Edit(//credentials/**)",
      "Edit(//secrets/**)",
      "Read(//secrets/**)",
      "Write(//.env*)",
      "Write(//credentials/**)"
    ]
  }
}
```

---

## 6.6 Regras tool-specific

### WebFetch com filtro de dominio

```json
{
  "permissions": {
    "allow": [
      "WebFetch(domain:docs.anthropic.com)",
      "WebFetch(domain:github.com)",
      "WebFetch(domain:stackoverflow.com)",
      "WebFetch(domain:developer.mozilla.org)",
      "WebFetch(domain:nodejs.org)"
    ],
    "deny": [
      "WebFetch(domain:evil-site.com)"
    ]
  }
}
```

### MCP tools com prefixo mcp__

Ferramentas MCP usam o prefixo `mcp__` seguido do nome do server:

```json
{
  "permissions": {
    "allow": [
      "mcp__github(*)",           # Todas as ferramentas do GitHub MCP
      "mcp__sentry(*)",           # Todas as ferramentas do Sentry MCP
      "mcp__postgres(query)",     # Apenas a ferramenta query do Postgres
      "mcp__slack(post_message)"  # Apenas post_message do Slack
    ],
    "deny": [
      "mcp__postgres(drop_table)",# Nunca drop_table
      "mcp__slack(*)"             # Bloquear todo o Slack MCP
    ]
  }
}
```

### Agent (subagentes)

```json
{
  "permissions": {
    "allow": [
      "Agent(Explore)",            # Agente de exploracao (read-only)
      "Agent(Plan)",               # Agente de planejamento
      "Agent(code-reviewer)"       # Agente customizado
    ],
    "deny": [
      "Agent(General-purpose)"     # Bloquear agente generico
    ]
  }
}
```

### Skill

```json
{
  "permissions": {
    "allow": [
      "Skill(test-generator)",     # Skill especifica
      "Skill(pr-reviewer)"         # Skill especifica
    ]
  }
}
```

---

## 6.7 /permissions - Comando interativo

O comando `/permissions` abre uma interface interativa para gerenciar permissoes dentro de uma sessao Claude Code:

```
/permissions
```

### Opcoes disponiveis

```
┌─────────────────────────────────────────┐
│  Permissions Manager                     │
├─────────────────────────────────────────┤
│  1. View current permissions             │
│  2. Add allow rule                       │
│  3. Add deny rule                        │
│  4. Remove rule                          │
│  5. Change permission mode               │
│  6. View effective permissions           │
│  7. Save to settings.json               │
│  8. Save to settings.local.json         │
└─────────────────────────────────────────┘
```

### Exemplo de uso

```
/permissions

# Ver permissoes atuais
> Escolha: 1

# Resultado:
# Mode: default
# Allow:
#   - Bash(npm run *)
#   - Bash(git status)
#   - Bash(git diff *)
# Deny:
#   - Bash(rm -rf *)
#   - Bash(sudo *)

# Adicionar nova regra
> Escolha: 2
> Regra: Bash(docker compose *)
> Salvar em: settings.local.json

# Confirmar
# Regra adicionada com sucesso
```

### Dica: usar /permissions para descobrir regras

Quando o Claude pede aprovacao para um comando, ele mostra o nome exato da ferramenta e especificador. Voce pode copiar isso direto para uma regra allow/deny:

```
Claude quer executar: docker compose up -d
                      ^^^^^^^^^^^^^^^^^^^^
                      Bash(docker compose *)  ← Use isso na regra
```

---

## 6.8 CLI flags de permissao

### --permission-mode

Define o modo de permissao para a sessao:

```bash
claude --permission-mode default       # Modo padrao
claude --permission-mode acceptEdits   # Aceitar edicoes
claude --permission-mode plan          # Somente leitura
claude --permission-mode dontAsk       # Sem interacao
```

### --dangerously-skip-permissions

Ativa o modo bypass (ignora todas as permissoes):

```bash
claude --dangerously-skip-permissions
```

**AVISO:** Este flag so deve ser usado em ambientes descartaveis. Ele desabilita:
- Todas as regras allow/deny
- Sandbox
- Aprovacao de edicoes
- Aprovacao de comandos bash

### --allowedTools

Adiciona ferramentas permitidas para esta sessao (alem das configuradas):

```bash
claude --allowedTools "Bash(docker *)" --allowedTools "Bash(kubectl *)"
```

Multiplas ferramentas:
```bash
claude \
  --allowedTools "Bash(npm *)" \
  --allowedTools "Bash(git *)" \
  --allowedTools "WebFetch(domain:*)"
```

### --disallowedTools

Bloqueia ferramentas para esta sessao:

```bash
claude --disallowedTools "WebFetch" --disallowedTools "Bash(curl *)"
```

### Combinando flags

```bash
# Modo plan para explorar, sem web
claude --permission-mode plan --disallowedTools "WebFetch"

# Modo dontAsk para automacao com ferramentas especificas
claude -p "rode os testes e reporte" \
  --permission-mode dontAsk \
  --allowedTools "Bash(npm test *)" \
  --allowedTools "Bash(npm run lint *)"

# acceptEdits com protecao extra
claude --permission-mode acceptEdits \
  --disallowedTools "Bash(git push *)" \
  --disallowedTools "Bash(rm *)"
```

---

## 6.9 Sandbox

### O que e

O sandbox e uma **camada de seguranca no nivel do sistema operacional** que restringe o que comandos Bash podem fazer, independente das permissoes do Claude Code.

Enquanto permissoes controlam **se** o Claude pode executar algo, o sandbox controla **o que o processo pode acessar** quando executa.

### Como funciona

O sandbox usa mecanismos do OS para isolar processos:

- **Linux**: namespaces, seccomp, AppArmor/SELinux
- **macOS**: App Sandbox, sandbox-exec

Quando ativo, um comando Bash executado pelo Claude:
- So pode acessar arquivos no diretorio do projeto (e diretorios adicionais configurados)
- So pode acessar a rede se permitido (e apenas dominios autorizados)
- Nao pode acessar outros processos do sistema
- Nao pode modificar configuracoes do sistema

### Configuracao

```json
{
  "sandbox": {
    "enabled": true,
    "network": {
      "enabled": true,
      "allowedDomains": [
        "registry.npmjs.org",
        "api.github.com",
        "pypi.org",
        "crates.io",
        "dl.google.com"
      ]
    }
  }
}
```

### sandbox.enabled

```json
{"sandbox": {"enabled": true}}     // Ativo (recomendado)
{"sandbox": {"enabled": false}}    // Desativado
```

### sandbox.network.enabled

```json
// Comandos podem acessar a rede (com restricoes de dominio)
{"sandbox": {"network": {"enabled": true}}}

// Comandos NAO podem acessar a rede (totalmente offline)
{"sandbox": {"network": {"enabled": false}}}
```

### sandbox.network.allowedDomains

```json
// Apenas estes dominios sao acessiveis
{"sandbox": {"network": {"allowedDomains": ["registry.npmjs.org", "api.github.com"]}}}

// Lista vazia = todos os dominios permitidos (se network.enabled = true)
{"sandbox": {"network": {"allowedDomains": []}}}
```

### Wildcards em dominios

```json
{
  "sandbox": {
    "network": {
      "allowedDomains": [
        "*.npmjs.org",              # Qualquer subdominio
        "*.github.com",             # github.com e subdominos
        "*.amazonaws.com",          # AWS
        "registry.npmjs.org",       # Especifico
        "pypi.org"
      ]
    }
  }
}
```

### Quando o sandbox e ignorado

O sandbox e **automaticamente desativado** quando:
- `--dangerously-skip-permissions` e usado
- `sandbox.enabled: false` esta configurado

---

## 6.10 Defense-in-depth

### O conceito

Defense-in-depth (defesa em profundidade) e o principio de seguranca onde multiplas camadas de protecao se complementam. No Claude Code, isso significa:

```
┌─────────────────────────────────────────────────────────┐
│  Camada 1: Permission Mode                              │
│  Define o nivel geral de autonomia                      │
│  (default, acceptEdits, plan, dontAsk, bypass)          │
├─────────────────────────────────────────────────────────┤
│  Camada 2: Allow/Deny Rules                             │
│  Regras granulares por ferramenta e especificador       │
│  (Bash(npm *), Edit(//src/**), WebFetch(domain:...))    │
├─────────────────────────────────────────────────────────┤
│  Camada 3: Sandbox (OS-level)                           │
│  Restricoes de filesystem e rede no nivel do OS         │
│  (namespaces, seccomp, allowedDomains)                  │
├─────────────────────────────────────────────────────────┤
│  Camada 4: Hooks (Pre/Post)                             │
│  Validacao customizada antes/depois de ferramentas      │
│  (scripts que podem bloquear acoes)                     │
├─────────────────────────────────────────────────────────┤
│  Camada 5: Managed Policies                             │
│  Politicas corporativas que nao podem ser sobrescritas  │
│  (admin controla limites absolutos)                     │
└─────────────────────────────────────────────────────────┘
```

### Porque cada camada e necessaria

**Apenas permissoes nao bastam:**
- Permissoes controlam se o Claude pode rodar `npm install`, mas nao impedem que `npm install` acesse a rede para dominios maliciosos
- O sandbox restringe quais dominios `npm install` pode acessar

**Apenas sandbox nao basta:**
- Sandbox permite acesso ao filesystem do projeto, mas nao impede que o Claude delete arquivos do projeto
- Permissoes deny podem bloquear `rm -rf`

**Apenas hooks nao bastam:**
- Hooks podem validar edicoes, mas se o sandbox esta desabilitado, um comando pode bypassar o hook
- Permissoes + sandbox garantem a base de seguranca

### Configuracao recomendada para producao

```json
{
  "permissions": {
    "defaultMode": "default",
    "allow": [
      "Bash(npm test *)",
      "Bash(npm run lint *)",
      "Bash(git status)",
      "Bash(git diff *)",
      "Bash(git log *)"
    ],
    "deny": [
      "Bash(rm -rf *)",
      "Bash(sudo *)",
      "Bash(curl * | bash)",
      "Bash(git push --force *)",
      "Edit(//.env*)",
      "Edit(//credentials/**)"
    ]
  },
  "sandbox": {
    "enabled": true,
    "network": {
      "enabled": true,
      "allowedDomains": [
        "registry.npmjs.org",
        "api.github.com"
      ]
    }
  },
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Edit|Write",
        "hooks": [
          {
            "type": "command",
            "command": ".claude/hooks/validate-edit.sh"
          }
        ]
      }
    ]
  }
}
```

---

## 6.11 Managed-only settings (Enterprise)

### disableBypassPermissionsMode

Impede que usuarios usem `--dangerously-skip-permissions`:

```json
// /etc/claude-code/settings.json
{
  "disableBypassPermissionsMode": true
}
```

Com isso ativado:
```bash
claude --dangerously-skip-permissions
# Erro: Bypass permissions mode is disabled by organization policy
```

### allowManagedPermissionRulesOnly

Impede que projetos e usuarios criem suas proprias regras de permissao. Apenas regras definidas no managed settings sao respeitadas:

```json
{
  "allowManagedPermissionRulesOnly": true,
  "permissions": {
    "allow": [
      "Bash(npm *)",
      "Bash(git *)"
    ],
    "deny": [
      "Bash(sudo *)",
      "Bash(rm -rf *)"
    ]
  }
}
```

### allowManagedHooksOnly

Impede que projetos e usuarios criem hooks customizados. Apenas hooks definidos no managed settings sao executados:

```json
{
  "allowManagedHooksOnly": true,
  "hooks": {
    "PostToolUse": [
      {
        "matcher": "Edit",
        "hooks": [
          {
            "type": "command",
            "command": "/opt/claude-code/hooks/audit-edits.sh"
          }
        ]
      }
    ]
  }
}
```

### Cenario enterprise completo

```json
// /etc/claude-code/settings.json (managed)
{
  "disableBypassPermissionsMode": true,
  "allowManagedPermissionRulesOnly": false,
  "allowManagedHooksOnly": false,
  "permissions": {
    "defaultMode": "default",
    "deny": [
      "Bash(sudo *)",
      "Bash(rm -rf /)",
      "Bash(curl * | bash)",
      "Bash(wget * | bash)",
      "Bash(shutdown *)",
      "Bash(reboot *)",
      "Edit(//.env.production)",
      "Edit(//credentials/**)",
      "Read(//credentials/**)"
    ]
  },
  "sandbox": {
    "enabled": true,
    "network": {
      "enabled": true,
      "allowedDomains": [
        "registry.npmjs.org",
        "api.github.com",
        "pypi.org",
        "*.empresa.com"
      ]
    }
  },
  "model": {
    "allowedModels": ["sonnet", "haiku"]
  },
  "hooks": {
    "PostToolUse": [
      {
        "matcher": "Edit|Write",
        "hooks": [
          {
            "type": "command",
            "command": "/opt/claude-code/hooks/audit-log.sh"
          }
        ]
      }
    ]
  }
}
```

---

## 6.12 Diretorios de trabalho

### Diretorio padrao

Por padrao, o Claude Code opera no diretorio onde voce executou o comando `claude`:

```bash
cd ~/projetos/meu-app
claude                    # Trabalha em ~/projetos/meu-app
```

### --add-dir: Adicionar diretorios adicionais

Voce pode dar ao Claude acesso a diretorios fora do projeto:

```bash
# Acesso ao projeto principal + biblioteca compartilhada
claude --add-dir ~/projetos/shared-lib

# Acesso a multiplos diretorios
claude --add-dir ~/projetos/shared-lib --add-dir ~/projetos/docs
```

### /add-dir: Dentro da sessao

```
/add-dir ~/projetos/shared-lib
```

### additionalDirectories no settings.json

```json
{
  "additionalDirectories": [
    "/home/user/projetos/shared-lib",
    "/home/user/projetos/design-tokens"
  ]
}
```

### Implicacoes de seguranca

Diretorios adicionais sao tratados como parte do projeto para fins de permissao:
- Claude pode ler arquivos nesses diretorios
- Regras de Edit/Write se aplicam
- Sandbox permite acesso a esses diretorios

**Cuidado:** Nao adicione diretorios com dados sensiveis a menos que seja necessario.

---

## 6.13 Lab Pratico

### Exercicio 1: Testar cada modo de permissao

```bash
# 1. Modo default
claude --permission-mode default
> Crie um arquivo test.txt com "hello world"
# Observe: Claude pede aprovacao para Write

# 2. Modo acceptEdits
claude --permission-mode acceptEdits
> Crie um arquivo test2.txt com "hello world"
# Observe: Claude cria sem perguntar

# 3. Modo plan
claude --permission-mode plan
> Crie um arquivo test3.txt com "hello world"
# Observe: Claude explica o que faria mas NAO cria

# 4. Modo dontAsk (sem regras = bloqueia tudo que nao e read)
claude --permission-mode dontAsk
> Execute ls
# Observe: Bloqueia porque ls nao esta na lista allow
```

### Exercicio 2: Criar regras allow/deny

```bash
# Criar settings com regras
mkdir -p .claude
cat > .claude/settings.json << 'EOF'
{
  "permissions": {
    "allow": [
      "Bash(ls *)",
      "Bash(cat *)",
      "Bash(echo *)",
      "Bash(npm test *)"
    ],
    "deny": [
      "Bash(rm *)",
      "Bash(sudo *)",
      "Edit(//.env*)"
    ]
  }
}
EOF

# Testar
claude
> Execute ls -la           # Deve funcionar (na allow)
> Execute rm test.txt      # Deve bloquear (na deny)
> Edite o arquivo .env     # Deve bloquear (na deny)
```

### Exercicio 3: Proteger arquivo com deny

```bash
# Criar arquivo sensivel
echo "API_KEY=sk-secret-123" > .env.local

# Configurar protecao
cat > .claude/settings.json << 'EOF'
{
  "permissions": {
    "deny": [
      "Edit(//.env*)",
      "Read(//.env*)",
      "Write(//.env*)"
    ]
  }
}
EOF

# Testar
claude
> Mostre o conteudo do .env.local
# Claude deve ser bloqueado de ler o arquivo
```

### Exercicio 4: Configurar sandbox

```bash
cat > .claude/settings.json << 'EOF'
{
  "sandbox": {
    "enabled": true,
    "network": {
      "enabled": true,
      "allowedDomains": [
        "registry.npmjs.org",
        "api.github.com"
      ]
    }
  },
  "permissions": {
    "allow": [
      "Bash(curl *)",
      "Bash(npm *)"
    ]
  }
}
EOF

# Testar
claude
> Execute curl https://api.github.com    # Deve funcionar
> Execute curl https://evil-site.com     # Deve ser bloqueado pelo sandbox
```

### Exercicio 5: Plan Mode para exploracao segura

```bash
# Explorar projeto desconhecido sem risco
claude --permission-mode plan

> Analise a estrutura deste projeto e descreva:
> 1. Quais frameworks usa
> 2. Como o codigo esta organizado
> 3. Quais sao os pontos de entrada
> 4. Sugestoes de melhoria

# Claude pode ler tudo mas nao modifica nada
```

### Exercicio 6: Automacao com dontAsk

```bash
# Script de automacao
cat > run-review.sh << 'SCRIPT'
#!/bin/bash
claude -p "Analise o diff atual e reporte problemas" \
  --permission-mode dontAsk \
  --allowedTools "Bash(git diff *)" \
  --allowedTools "Bash(git log *)" \
  --allowedTools "Bash(git status)" \
  --output-format text
SCRIPT

chmod +x run-review.sh

# Executar
git add .
./run-review.sh
```

### Exercicio 7: Combinar permissoes com settings.local.json

```bash
# settings.json (time)
cat > .claude/settings.json << 'EOF'
{
  "permissions": {
    "allow": [
      "Bash(npm test *)",
      "Bash(git status)"
    ],
    "deny": [
      "Bash(rm -rf *)"
    ]
  }
}
EOF

# settings.local.json (so voce)
cat > .claude/settings.local.json << 'EOF'
{
  "permissions": {
    "allow": [
      "Bash(docker compose *)",
      "Bash(git push *)"
    ]
  }
}
EOF

# Resultado efetivo:
# allow = npm test * + git status + docker compose * + git push *
# deny = rm -rf *
```

### Checklist de conclusao

- [ ] Testou todos os 5 modos de permissao
- [ ] Criou regras allow/deny customizadas
- [ ] Testou protecao de arquivo com deny em Edit/Read
- [ ] Configurou sandbox com dominios especificos
- [ ] Usou Plan Mode para exploracao segura
- [ ] Criou script de automacao com dontAsk
- [ ] Combinou settings.json com settings.local.json
- [ ] Usou /permissions para ver permissoes efetivas
- [ ] Entende o conceito de defense-in-depth
- [ ] Sabe a diferenca entre permissoes e sandbox

---

> **Proximo modulo**: [07 - Comandos Slash e CLI Avancado](./07-comandos-slash-cli-avancado.md) - Onde voce vai dominar todos os comandos e flags para usar o Claude Code como um power user
