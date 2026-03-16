# Modulo 11 - MCP Server Integration (TS 2.4)

## Pergunta Gatilho

> Voce precisa que o Claude Code acesse um banco de dados interno da sua empresa. Voce coloca as credenciais no `.mcp.json` do projeto e faz commit. O que acontece quando outro dev clona o repo e roda `claude`?

Pense antes de continuar. A resposta revela a diferenca fundamental entre **Project scope** e **User scope** no MCP.

---

## Analogia Feynman

Imagine que MCP servers sao como **tomadas de parede** na sua casa (projeto):

- **Project scope (`.mcp.json`)**: Sao as tomadas que vem com a planta da casa. Todo mundo que mora ali usa as mesmas tomadas, nos mesmos lugares. Voce versiona isso no Git porque e infraestrutura compartilhada.
- **User scope (`~/.claude.json`)**: E o adaptador pessoal que voce carrega no bolso. So voce usa, funciona em qualquer casa que voce visite.
- **Env var expansion (`${GITHUB_TOKEN}`)**: E como rotular a tomada com "ligue sua TV aqui" sem ja deixar a TV plugada. Cada morador traz a propria TV (token).
- **MCP Resources**: Sao como catalogos de produtos que voce consulta sem precisar ligar para a loja. Voce ve o que tem disponivel sem fazer chamadas exploratorias.

---

## Teoria (30%)

### Project Scope vs User Scope

| Aspecto | Project (`.mcp.json`) | User (`~/.claude.json`) |
|---|---|---|
| Localizacao | Raiz do projeto | Home do usuario |
| Versionado no Git? | **Sim** | **Nao** |
| Compartilhado com time? | **Sim** | **Nao** |
| Caso de uso | DB do projeto, APIs do time | Ferramentas pessoais, tokens individuais |
| Ativacao | Automatica ao abrir projeto | Sempre disponivel |

**Regra de ouro para o exame**: `.mcp.json` = projeto, versionado, time. `~/.claude.json` = pessoal, nao versionado.

### Env Var Expansion

Tokens e credenciais **nunca** vao hardcoded no `.mcp.json`. Use `${VARIAVEL}` e cada dev configura no proprio ambiente:

```json
// .mcp.json (na raiz do projeto - vai pro Git)
{
  "mcpServers": {
    "github": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-github"],
      "env": {
        "GITHUB_TOKEN": "${GITHUB_TOKEN}"
      }
    },
    "postgres": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-postgres"],
      "env": {
        "DATABASE_URL": "${DATABASE_URL}"
      }
    }
  }
}
```

```json
// ~/.claude.json (home do usuario - NAO vai pro Git)
{
  "mcpServers": {
    "filesystem": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-filesystem", "/home/aresi/notas"]
    }
  }
}
```

### MCP Resources vs Tools

- **Resources**: Catalogos de conteudo. Claude consulta o que esta disponivel sem executar nada. Pense em "cardapio do restaurante".
- **Tools**: Acoes que Claude executa. Pense em "fazer o pedido".

Resources permitem que Claude descubra o que um server oferece **sem fazer tool calls exploratorias**, economizando tokens e tempo.

### Build vs Use: Decisao Arquitetural

```
Preciso de um MCP server
        |
        v
  Existe um community server?
    /           \
  SIM            NAO
   |              |
   v              v
 USE IT!     E especifico do meu time?
               /          \
             SIM           NAO
              |             |
              v             v
        Build custom    Contribua pro
         server        community server
```

**Para o exame**: A resposta padrao e "use community servers primeiro". So construa custom quando for **especifico do time** (schemas internos, APIs proprietarias, workflows unicos).

---

## Armadilhas do Exame

1. **Hardcoded tokens no `.mcp.json`**: Se a questao mostra um token literal no JSON e pergunta o problema, a resposta e **seguranca** - tokens expostos no Git.

2. **Confundir scopes**: `.mcp.json` com ferramentas pessoais = errado. `~/.claude.json` com infra do projeto = errado.

3. **"Build a custom MCP server"**: Se a questao oferece a opcao de usar um server comunitario existente, essa e quase sempre a resposta correta. Custom e ultima opcao.

4. **Resources vs Tools**: Se a questao pergunta "como Claude descobre capacidades de um server sem executar acoes", a resposta e **Resources**, nao tool calls.

5. **Env var sem `${}`**: Se o JSON mostra `"token": "GITHUB_TOKEN"` (sem `${}`), isso e uma string literal, nao uma variavel expandida.

---

## Lab Pratico (70%)

### Lab 11.1 - Configurando MCP Project Scope

**Objetivo**: Criar um `.mcp.json` funcional com env var expansion.

**Passo 1**: Crie a estrutura:

```bash
mkdir -p /tmp/lab-mcp-demo
cd /tmp/lab-mcp-demo
git init
```

**Passo 2**: Crie o `.mcp.json`:

```json
{
  "mcpServers": {
    "filesystem": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-filesystem", "./docs"]
    },
    "github": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-github"],
      "env": {
        "GITHUB_TOKEN": "${GITHUB_TOKEN}"
      }
    }
  }
}
```

**Passo 3**: Valide que o arquivo e seguro para commit:

```bash
# Nenhum token hardcoded deve aparecer
grep -r "ghp_\|gho_\|github_pat" .mcp.json
# Se retornar vazio, esta seguro

git add .mcp.json
git commit -m "feat: add MCP server configuration"
```

**Passo 4**: Simule o que um colega faria ao clonar:

```bash
# O colega precisa configurar no ambiente dele:
export GITHUB_TOKEN="ghp_seuTokenAqui"
# Agora o Claude Code expandiria ${GITHUB_TOKEN} automaticamente
```

### Lab 11.2 - Auditoria de Configuracao MCP

**Objetivo**: Dado um `.mcp.json` com problemas, identifique e corrija.

Analise este arquivo e liste todos os problemas:

```json
{
  "mcpServers": {
    "database": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-postgres"],
      "env": {
        "DATABASE_URL": "postgresql://admin:senha123@prod-db.empresa.com:5432/main"
      }
    },
    "meu-tool-custom": {
      "command": "node",
      "args": ["./meu-server.js"],
      "env": {
        "API_KEY": "sk-abc123secretkey"
      }
    }
  }
}
```

**Problemas a identificar**:

1. `DATABASE_URL` com credenciais hardcoded - deveria ser `${DATABASE_URL}`
2. `API_KEY` com chave literal - deveria ser `${API_KEY}`
3. `meu-tool-custom` como server custom - existe um community server que atende?
4. Apontando para banco de producao (`prod-db`) em config de desenvolvimento

**Versao corrigida**:

```json
{
  "mcpServers": {
    "database": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-postgres"],
      "env": {
        "DATABASE_URL": "${DATABASE_URL}"
      }
    }
  }
}
```

### Lab 11.3 - Decidindo Build vs Use

**Cenario**: Seu time precisa de integracao com:

| Necessidade | Community Server Existe? | Decisao |
|---|---|---|
| Acesso a repositorios GitHub | Sim (`@modelcontextprotocol/server-github`) | **Use** |
| Consultar banco Postgres | Sim (`@modelcontextprotocol/server-postgres`) | **Use** |
| Acessar API interna de RH da empresa | Nao | **Build custom** |
| Ler arquivos do filesystem | Sim (`@modelcontextprotocol/server-filesystem`) | **Use** |
| Integrar com sistema de tickets interno (Jira-like proprio) | Nao | **Build custom** |

**Exercicio**: Para cada necessidade acima, justifique a decisao em uma frase.

---

## Questoes de Simulado

### Questao 1
Um time quer que todos os desenvolvedores usem o mesmo MCP server para acessar o banco de dados do projeto. Onde a configuracao deve ficar?

- A) `~/.claude.json` de cada desenvolvedor
- B) `.mcp.json` na raiz do projeto, versionado no Git
- C) Variavel de ambiente `MCP_CONFIG`
- D) No `CLAUDE.md` do projeto

<details>
<summary>Resposta</summary>

**B)** `.mcp.json` na raiz do projeto e o scope correto para configuracoes compartilhadas pelo time. `~/.claude.json` (A) e para configuracoes pessoais. Nao existe `MCP_CONFIG` (C). `CLAUDE.md` (D) e para instrucoes em linguagem natural, nao configuracao de servers.

</details>

### Questao 2
Qual e o problema com esta configuracao no `.mcp.json`?

```json
{
  "mcpServers": {
    "github": {
      "env": {
        "GITHUB_TOKEN": "ghp_abc123def456"
      }
    }
  }
}
```

- A) O formato JSON esta incorreto
- B) Falta o campo `command`
- C) O token esta hardcoded em vez de usar env var expansion
- D) B e C estao corretos

<details>
<summary>Resposta</summary>

**D)** Dois problemas: falta o campo `command` especificando como iniciar o server (B), e o token esta hardcoded em vez de usar `${GITHUB_TOKEN}` (C). Se esse arquivo for commitado, o token fica exposto no historico do Git.

</details>

### Questao 3
Quando e apropriado construir um MCP server custom em vez de usar um community server?

- A) Sempre que possivel, para ter mais controle
- B) Quando o time precisa acessar APIs ou schemas internos especificos da empresa
- C) Quando o community server nao tem a versao mais recente
- D) Nunca, sempre use community servers

<details>
<summary>Resposta</summary>

**B)** Custom servers so se justificam para necessidades **especificas do time** (APIs internas, schemas proprietarios). A recomendacao padrao e usar community servers primeiro (A esta errado). Versao desatualizada (C) se resolve com contribuicao ao community server. "Nunca" (D) e absoluto demais.

</details>

### Questao 4
Como MCP Resources diferem de MCP Tools?

- A) Resources executam acoes, Tools fornecem dados
- B) Resources fornecem catalogos de conteudo sem executar acoes, Tools executam acoes
- C) Nao ha diferenca, sao sinonimos
- D) Resources sao para Project scope, Tools para User scope

<details>
<summary>Resposta</summary>

**B)** Resources sao catalogos de conteudo que Claude pode consultar sem fazer chamadas exploratorias. Tools sao acoes executaveis. Essa distincao permite que Claude descubra capacidades sem executar nada.

</details>

---

## Checkpoint Feynman

Explique para alguem que nunca ouviu falar de MCP:

1. **Em uma frase**: Qual a diferenca entre `.mcp.json` e `~/.claude.json`?
2. **Desenhe**: Um fluxo de decisao para "devo construir ou usar um MCP server?"
3. **Corrija**: Alguem colocou `"API_KEY": "sk-live-abc123"` no `.mcp.json`. Explique o problema e a solucao como se fosse para uma crianca de 10 anos.

Se voce consegue fazer os tres sem consultar o material, voce dominou o TS 2.4.
