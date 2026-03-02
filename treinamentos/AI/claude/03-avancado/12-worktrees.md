# Modulo 12 - Git Worktrees e Trabalho Paralelo

> Trabalhe em multiplas features simultaneamente com isolamento completo usando git worktrees

---

## Objetivos de Aprendizado

Ao final deste modulo, voce sera capaz de:

- Entender o que sao git worktrees e por que sao essenciais para trabalho paralelo
- Usar worktrees integradas ao Claude Code via CLI e sessao interativa
- Gerenciar o ciclo de vida completo: criacao, uso, cleanup
- Configurar worktrees em subagentes para isolamento automatico
- Fazer gerenciamento manual de worktrees para cenarios avancados
- Aplicar boas praticas de organizacao e cleanup

---

## 12.1 O que sao Git Worktrees

Git worktrees sao **diretorios de trabalho adicionais** vinculados ao mesmo repositorio. Cada worktree tem:

- **Seu proprio diretorio**: arquivos independentes do diretorio principal
- **Sua propria branch**: pode estar em branch diferente do principal
- **Historico compartilhado**: mesmo `.git`, mesmos commits, mesmos remotes
- **Isolamento de arquivos**: mudancas em uma worktree nao afetam outra

### Analogia

Imagine que voce tem um escritorio (diretorio principal) onde esta trabalhando na feature A. De repente, precisa trabalhar na feature B urgente. Sem worktrees, voce precisaria:

1. Fazer stash das mudancas da feature A
2. Trocar de branch
3. Trabalhar na feature B
4. Commitar
5. Voltar para a branch da feature A
6. Fazer stash pop

Com worktrees:
1. Criar uma nova "sala" (worktree) para a feature B
2. Trabalhar la sem afetar o escritorio principal
3. Quando terminar, voltar para o escritorio

### Por que Worktrees sao Essenciais com Claude Code

Quando voce usa Claude Code, o agente le e modifica arquivos. Se voce tem **duas sessoes Claude** no mesmo diretorio, elas podem:

- Ler arquivos parcialmente editados pela outra
- Sobrescrever mudancas uma da outra
- Criar conflitos de merge impossiveis de resolver

Worktrees resolvem isso dando a cada sessao Claude seu proprio conjunto de arquivos.

---

## 12.2 Usar Worktrees com Claude Code

### Via CLI: --worktree

```bash
# Criar worktree com nome especifico
claude --worktree feature-auth

# O que acontece:
# 1. Cria diretorio: <repo>/.claude/worktrees/feature-auth/
# 2. Cria branch: worktree-feature-auth
# 3. Copia o estado atual (HEAD) para a worktree
# 4. Inicia sessao Claude no diretorio da worktree
```

### Via CLI: -w (Auto-nomeado)

```bash
# Criar worktree com nome auto-gerado
claude -w

# O que acontece:
# 1. Gera nome aleatorio (ex: "brave-tiger")
# 2. Cria diretorio: <repo>/.claude/worktrees/brave-tiger/
# 3. Cria branch: worktree-brave-tiger
# 4. Inicia sessao Claude no diretorio da worktree
```

### Na Sessao Interativa

```
> Trabalhe em uma worktree chamada refactor-api

Claude: Criando worktree "refactor-api"...
Worktree criada em .claude/worktrees/refactor-api/
Branch: worktree-refactor-api
Trabalhando nesta worktree agora.
```

Ou simplesmente:

```
> Crie uma worktree para trabalhar nesta feature
```

---

## 12.3 Localizacao e Estrutura

### Estrutura de Diretorios

```
meu-projeto/                          # Repo principal
├── src/                               # Codigo principal
├── .git/                              # Git database (compartilhado)
├── .claude/
│   ├── worktrees/
│   │   ├── feature-auth/              # Worktree 1
│   │   │   ├── src/                   # Copia independente
│   │   │   ├── package.json
│   │   │   └── ...
│   │   ├── bugfix-login/              # Worktree 2
│   │   │   ├── src/                   # Outra copia independente
│   │   │   ├── package.json
│   │   │   └── ...
│   │   └── refactor-api/              # Worktree 3
│   │       └── ...
│   └── settings.json
├── package.json
└── ...
```

### Convencoes

| Item | Padrao |
|------|--------|
| **Diretorio** | `<repo>/.claude/worktrees/<nome>/` |
| **Branch** | `worktree-<nome>` |
| **Base** | HEAD do momento da criacao |

### Verificar Worktrees Existentes

```bash
# Listar todas as worktrees (incluindo a principal)
git worktree list

# Saida exemplo:
# /home/aresi/projetos/meu-projeto                    abc1234 [main]
# /home/aresi/projetos/meu-projeto/.claude/worktrees/feature-auth  def5678 [worktree-feature-auth]
# /home/aresi/projetos/meu-projeto/.claude/worktrees/bugfix-login  ghi9012 [worktree-bugfix-login]
```

---

## 12.4 Cleanup de Worktrees

O Claude Code gerencia o cleanup automaticamente ao final da sessao:

### Sem Mudancas (Auto-remove)

Se a worktree nao tem mudancas uncommitted ou novos commits:

```
Claude: Sessao encerrada.
        Worktree "feature-auth" nao tem mudancas.
        Removendo worktree e branch automaticamente...
        Worktree removida.
```

### Com Mudancas (Prompt)

Se a worktree tem mudancas:

```
Claude: Sessao encerrada.
        Worktree "feature-auth" tem mudancas:
        - 3 arquivos modificados
        - 2 commits novos na branch worktree-feature-auth

        [k] Manter worktree (para continuar depois)
        [r] Remover worktree (mudancas serao PERDIDAS)
        [m] Merge na branch atual e remover

        > k
        Worktree mantida em .claude/worktrees/feature-auth/
        Para retomar: claude --worktree feature-auth
```

### Cleanup Manual

```bash
# Remover uma worktree especifica
git worktree remove .claude/worktrees/feature-auth

# Forcar remocao (mesmo com mudancas)
git worktree remove --force .claude/worktrees/feature-auth

# Remover a branch associada
git branch -D worktree-feature-auth

# Limpar worktrees orfas (diretorio removido mas referencia existe)
git worktree prune
```

---

## 12.5 Worktrees em Subagentes

Subagentes podem ser configurados para operar automaticamente em worktrees isoladas:

### Frontmatter de Subagente

```yaml
---
name: feature-implementer
description: Implementa features em branch isolada
isolation: worktree
tools:
  - Read
  - Grep
  - Glob
  - Bash
  - Edit
  - Write
maxTurns: 30
---

Implemente a feature solicitada:
1. Crie os arquivos necessarios
2. Implemente a logica
3. Escreva testes
4. Execute os testes
5. Faca commit com mensagem descritiva
6. Reporte o resultado
```

### Como Funciona

```
Voce: Implemente endpoint GET /api/health

Claude: Delegando ao feature-implementer...

[feature-implementer]
1. Cria worktree automaticamente
2. Trabalha na worktree isolada
3. Faz commit na branch da worktree
4. Retorna resultado

Claude: Feature implementada na branch worktree-feature-implementer-abc123.
        Voce pode:
        - git merge worktree-feature-implementer-abc123
        - Ou criar PR com: git push origin worktree-feature-implementer-abc123
```

### Multiplos Subagentes em Paralelo

```
Voce: Implemente estas 3 features em paralelo:
       1. Endpoint GET /api/health
       2. Endpoint POST /api/users
       3. Endpoint GET /api/metrics

Claude: Delegando a 3 feature-implementers...

[feature-implementer-1] -> worktree-impl-health
[feature-implementer-2] -> worktree-impl-users
[feature-implementer-3] -> worktree-impl-metrics

(cada um trabalha em sua propria worktree, sem conflito)
```

---

## 12.6 Gerenciamento Manual de Git Worktrees

Para cenarios onde voce quer controle total, pode usar git worktree diretamente:

### Criar Worktree

```bash
# Criar worktree com nova branch (baseada no HEAD atual)
git worktree add .claude/worktrees/minha-feature -b feature/minha-feature

# Criar worktree com branch existente
git worktree add .claude/worktrees/hotfix hotfix/correcao-urgente

# Criar worktree baseada em outra branch
git worktree add .claude/worktrees/review origin/feature/nova-api

# Criar worktree em diretorio customizado (fora do .claude/)
git worktree add ../meu-projeto-feature-x -b feature-x
```

### Trabalhar na Worktree

```bash
# Navegar para a worktree
cd .claude/worktrees/minha-feature

# Iniciar Claude na worktree
claude

# Ou diretamente:
cd .claude/worktrees/minha-feature && claude
```

### Listar Worktrees

```bash
git worktree list
# /home/aresi/projetos/meu-projeto                                       abc1234 [main]
# /home/aresi/projetos/meu-projeto/.claude/worktrees/minha-feature       def5678 [feature/minha-feature]
```

### Remover Worktree

```bash
# Remover (seguro - recusa se houver mudancas)
git worktree remove .claude/worktrees/minha-feature

# Forcar remocao
git worktree remove --force .claude/worktrees/minha-feature

# Limpar referencias orfas
git worktree prune
```

### Mover Worktree

```bash
# Mover para outro diretorio
git worktree move .claude/worktrees/minha-feature /tmp/minha-feature-temp
```

---

## 12.7 Non-Git VCS

Para projetos que nao usam Git (Mercurial, SVN, Perforce, etc.), o Claude Code suporta worktrees via hooks customizados:

### WorktreeCreate Hook

```json
{
  "hooks": {
    "WorktreeCreate": [{
      "matcher": "",
      "hooks": [{
        "type": "command",
        "command": ".claude/hooks/create-worktree.sh"
      }]
    }]
  }
}
```

```bash
#!/bin/bash
# .claude/hooks/create-worktree.sh
INPUT=$(cat)
WORKTREE_NAME=$(echo "$INPUT" | jq -r '.worktree_name')
WORKTREE_PATH=$(echo "$INPUT" | jq -r '.worktree_path')

# Exemplo com Mercurial
hg share . "$WORKTREE_PATH"
cd "$WORKTREE_PATH"
hg update -C tip

echo "{\"hookSpecificOutput\":{\"message\":\"Worktree Mercurial criada em $WORKTREE_PATH\"}}"
exit 0
```

### WorktreeRemove Hook

```json
{
  "hooks": {
    "WorktreeRemove": [{
      "matcher": "",
      "hooks": [{
        "type": "command",
        "command": ".claude/hooks/remove-worktree.sh"
      }]
    }]
  }
}
```

```bash
#!/bin/bash
# .claude/hooks/remove-worktree.sh
INPUT=$(cat)
WORKTREE_PATH=$(echo "$INPUT" | jq -r '.worktree_path')

# Cleanup Mercurial
rm -rf "$WORKTREE_PATH"

echo "{\"hookSpecificOutput\":{\"message\":\"Worktree removida: $WORKTREE_PATH\"}}"
exit 0
```

---

## 12.8 Cenarios de Uso

### Cenario 1: Features Paralelas

Voce esta trabalhando em uma feature quando surge outra urgente:

```bash
# Sessao 1: Feature de autenticacao (diretorio principal)
claude
> Implemente o sistema de autenticacao JWT em src/auth/

# Sessao 2: Feature urgente de relatorio (worktree)
# Em outro terminal:
claude --worktree feature-report
> Implemente o endpoint de relatorio em src/reports/

# As duas sessoes trabalham simultaneamente sem interferir
```

### Cenario 2: Hotfix Isolado

Bug em producao enquanto voce esta no meio de uma feature:

```bash
# Voce esta trabalhando na feature
claude
> (trabalhando na feature...)

# Bug urgente! Crie worktree baseada na main
# Em outro terminal:
git worktree add .claude/worktrees/hotfix-login main
cd .claude/worktrees/hotfix-login
claude
> Investigue e corrija o bug de login. Stack trace: ...
> (corrige, testa, commita)
> Faça push da branch e crie PR

# Volte para sua feature principal sem perder nada
```

### Cenario 3: Agent Teams com Worktrees

```bash
# Habilitar agent teams
CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1 claude

> Crie um team de 3 agentes:
  - Um para implementar o frontend em React
  - Um para implementar a API em Node.js
  - Um para escrever testes E2E
  Cada um deve trabalhar em sua propria worktree.

# Cada teammate cria worktree automatica:
# Teammate 1: .claude/worktrees/team-frontend/
# Teammate 2: .claude/worktrees/team-api/
# Teammate 3: .claude/worktrees/team-tests/
```

### Cenario 4: Code Review Seguro

```bash
# Criar worktree para review (read-only por seguranca)
git worktree add .claude/worktrees/review origin/feature/nova-api
cd .claude/worktrees/review
claude --permission-mode plan
> Revise este codigo focando em seguranca e performance
# Plan mode garante que nada sera modificado
```

### Cenario 5: Experimentacao sem Risco

```bash
# Criar worktree para experimentar
claude --worktree experiment-redis
> Substitua o cache em memoria por Redis.
> Se funcionar, otimo. Se nao, descarte tudo.

# Se nao funcionou:
git worktree remove --force .claude/worktrees/experiment-redis
git branch -D worktree-experiment-redis
# Nada foi afetado no diretorio principal
```

---

## 12.9 Boas Praticas

### 1. Adicionar .claude/worktrees/ ao .gitignore

```bash
# .gitignore
.claude/worktrees/
```

Isso evita que worktrees sejam acidentalmente commitadas ou trackadas pelo git.

### 2. Setup por Worktree

Cada worktree e uma copia dos arquivos, mas **nao** dos artefatos de build. Use hooks WorktreeCreate para setup automatico:

```bash
#!/bin/bash
# .claude/hooks/worktree-setup.sh
INPUT=$(cat)
CWD=$(echo "$INPUT" | jq -r '.cwd')
cd "$CWD"

# Instalar dependencias
if [[ -f "package.json" ]]; then
    npm install 2>/dev/null &
fi

# Copiar .env de exemplo
if [[ -f ".env.example" && ! -f ".env" ]]; then
    cp .env.example .env
fi

# Qualquer outro setup especifico do projeto
exit 0
```

### 3. Uma Worktree por Tarefa

Nao reutilize worktrees para tarefas diferentes. Crie uma nova para cada tarefa:

```bash
# Bom
claude --worktree auth-jwt         # Feature de auth
claude --worktree fix-login-bug    # Bugfix de login
claude --worktree perf-queries     # Otimizacao de queries

# Ruim
claude --worktree workspace        # Tudo na mesma worktree
```

### 4. Cleanup Regular

```bash
# Verificar worktrees existentes
git worktree list

# Remover as que nao estao mais em uso
git worktree remove .claude/worktrees/feature-antiga

# Limpar referencias orfas
git worktree prune

# Limpar branches de worktrees removidas
git branch | grep "worktree-" | xargs git branch -D
```

### 5. Convencoes de Nomenclatura

```bash
# Padrao recomendado
claude --worktree <tipo>-<descricao-curta>

# Exemplos
claude --worktree feat-user-auth
claude --worktree fix-memory-leak
claude --worktree refactor-api-v2
claude --worktree exp-graphql       # Experimentacao
claude --worktree review-pr-42      # Code review
```

### 6. Merge e Integracao

Apos terminar o trabalho em uma worktree:

```bash
# Opcao 1: Merge local
cd /home/aresi/projetos/meu-projeto  # Voltar ao principal
git merge worktree-feat-user-auth

# Opcao 2: Push e PR
cd .claude/worktrees/feat-user-auth
git push origin worktree-feat-user-auth
gh pr create --title "feat: user authentication" --body "..."

# Opcao 3: Cherry-pick commits especificos
cd /home/aresi/projetos/meu-projeto
git cherry-pick abc1234 def5678
```

---

## 12.10 Limitacoes

| Limitacao | Detalhes |
|-----------|----------|
| **Espaco em disco** | Cada worktree duplica os arquivos (nao o .git) |
| **Node modules** | Cada worktree precisa de seu proprio node_modules |
| **Banco de dados** | Se o projeto usa SQLite local, cuidado com conflitos |
| **Portas** | Duas worktrees nao podem rodar servidor na mesma porta |
| **Performance** | Muitas worktrees em SSD pequeno podem encher o disco |

### Mitigacoes

```bash
# Verificar espaco usado por worktrees
du -sh .claude/worktrees/*/

# Compartilhar node_modules via symlink (arriscado mas economiza espaco)
# NAO recomendado - pode causar problemas

# Melhor: usar cleanup agressivo
# Remova worktrees assim que nao precisar mais
```

---

## Lab 12 - Pratica com Worktrees

### Exercicio 1: Criar e Usar Worktree

```bash
# 1. Navegue ate um repositorio git
cd /home/aresi/projetos/zenkai-lab

# 2. Crie uma worktree nomeada
claude --worktree meu-primeiro-worktree

# 3. Verifique a estrutura
> Em qual diretorio estamos?
> Liste os arquivos aqui

# 4. Faca alguma mudanca
> Crie um arquivo test-worktree.txt com "Hello from worktree!"

# 5. Verifique que o arquivo NAO existe no diretorio principal
# (Em outro terminal)
ls -la /home/aresi/projetos/zenkai-lab/test-worktree.txt
# Nao deve existir!
```

### Exercicio 2: Trabalho Paralelo

```bash
# Terminal 1: Feature A
claude --worktree feature-a
> Crie um arquivo feature-a.txt com detalhes da feature A

# Terminal 2: Feature B (simultaneamente!)
claude --worktree feature-b
> Crie um arquivo feature-b.txt com detalhes da feature B

# Verifique que sao independentes
git worktree list
```

### Exercicio 3: Cleanup Automatico

```bash
# 1. Crie worktree sem fazer mudancas
claude -w
> Apenas explore o projeto
> /exit

# A worktree deve ser removida automaticamente (sem mudancas)

# 2. Crie worktree e faca mudancas
claude --worktree com-mudancas
> Crie um arquivo importante.txt
> /exit

# Deve perguntar se quer manter ou remover
```

### Exercicio 4: Subagente com Worktree

```bash
# 1. Crie o agente .claude/agents/feature-builder.md:
mkdir -p .claude/agents
```

Crie o arquivo com este conteudo:

```markdown
---
name: feature-builder
description: Implementa features em branch isolada
isolation: worktree
tools:
  - Read
  - Grep
  - Glob
  - Bash
  - Edit
  - Write
maxTurns: 15
---

Implemente a feature solicitada em uma branch isolada.
1. Crie os arquivos necessarios
2. Implemente a logica
3. Faca commit com mensagem descritiva
4. Reporte o resultado
```

```bash
# 2. Teste
claude
> Use o feature-builder para criar um endpoint GET /api/status
# O agente deve criar worktree automaticamente
```

### Exercicio 5: Gerenciamento Manual

```bash
# 1. Crie worktree manualmente
git worktree add .claude/worktrees/manual-test -b manual-test-branch

# 2. Liste worktrees
git worktree list

# 3. Trabalhe na worktree
cd .claude/worktrees/manual-test
echo "Teste manual" > manual.txt
git add . && git commit -m "test: manual worktree"

# 4. Volte ao principal e merge
cd /home/aresi/projetos/zenkai-lab
git merge manual-test-branch

# 5. Cleanup
git worktree remove .claude/worktrees/manual-test
git branch -d manual-test-branch
```

### Checklist de Conclusao

- [ ] Criar worktree com `claude --worktree <nome>`
- [ ] Criar worktree com `claude -w` (auto-nomeada)
- [ ] Verificar que mudancas na worktree NAO afetam o principal
- [ ] Trabalhar em 2 worktrees simultaneamente
- [ ] Testar cleanup automatico (sem mudancas)
- [ ] Testar cleanup com mudancas (prompt keep/remove)
- [ ] Criar subagente com `isolation: worktree`
- [ ] Fazer gerenciamento manual com `git worktree add/list/remove`
- [ ] Verificar `.gitignore` inclui `.claude/worktrees/`
- [ ] Fazer merge de worktree na branch principal

---

> **Proximo modulo**: [Modulo 13 - Agent Teams](./13-agent-teams.md) -- Coordene multiplas instancias Claude para tarefas de larga escala.
