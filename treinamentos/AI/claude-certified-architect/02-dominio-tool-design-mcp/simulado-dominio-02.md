# Simulado Dominio 2 - Tool Design & MCP

> 7 questoes cobrindo: Tool Descriptions (2.1), Error Handling (2.2), Tool Choice (2.3), MCP (2.4), Built-in Tools (2.5)

**Tempo sugerido**: 10 minutos
**Meta**: Acertar 6/7 (85%+)

---

## Questao 1 - Tool Descriptions (TS 2.1)

Qual das seguintes e a melhor descricao para uma ferramenta `search_products`?

**A)**
```
"Busca produtos"
```

**B)**
```
"Busca produtos no catalogo por nome, categoria ou faixa de preco.
Retorna lista com id, nome, preco e disponibilidade.
Use quando o usuario perguntar sobre produtos disponiveis.
NAO use para buscar pedidos ou historico de compras."
```

**C)**
```
"Esta ferramenta faz uma chamada HTTP GET para o endpoint /api/v2/products
com parametros query string incluindo name, category_id e price_range,
retornando um JSON com array de objetos Product conforme schema definido
no OpenAPI spec versao 3.1.0 do microservico catalog-service."
```

**D)**
```
"Busca produtos. Parametros: name (string), category (string), price_min (number), price_max (number). Todos opcionais."
```

<details>
<summary>Resposta</summary>

**B)** Uma boa tool description deve: (1) explicar O QUE faz, (2) especificar o RETORNO, (3) dizer QUANDO usar, (4) dizer quando NAO usar. A opcao A e vaga demais. C tem detalhes de implementacao irrelevantes para o modelo. D lista parametros (que ja estao no schema) mas nao orienta sobre quando usar/nao usar.

**Topic Sheet**: 2.1 - Tool Descriptions

</details>

---

## Questao 2 - Tool Descriptions (TS 2.1)

Um agente tem acesso a duas ferramentas com descricoes similares:

```
get_user_info: "Retorna informacoes do usuario"
get_user_profile: "Retorna o perfil do usuario"
```

O agente frequentemente escolhe a ferramenta errada. Qual a causa raiz?

- A) O modelo nao e capaz o suficiente
- B) As descricoes nao distinguem claramente o escopo de cada ferramenta
- C) Deveria haver apenas uma ferramenta combinada
- D) O `tool_choice` deveria forcar uma ferramenta especifica

<details>
<summary>Resposta</summary>

**B)** Descricoes ambiguas fazem o modelo "chutar". A solucao e tornar as descricoes distintas. Exemplo: `get_user_info` -> "Retorna dados de autenticacao (email, roles, ultimo login). Use para questoes de acesso." / `get_user_profile` -> "Retorna dados de exibicao (nome, avatar, bio). Use para questoes de perfil publico." Combinar (C) pode funcionar mas nao e a causa raiz. Forcar (D) e um workaround, nao solucao.

**Topic Sheet**: 2.1 - Tool Descriptions

</details>

---

## Questao 3 - Error Handling (TS 2.2)

Uma ferramenta retorna o seguinte erro:

```json
{
  "is_error": true,
  "content": "Error code 23505: duplicate key value violates unique constraint"
}
```

Qual a melhor abordagem?

- A) Retornar a mensagem de erro crua para o usuario
- B) Retornar `is_error: true` com uma mensagem amigavel explicando que o item ja existe e sugerindo acoes alternativas
- C) Silenciar o erro e retornar sucesso vazio
- D) Fazer retry automatico 3 vezes antes de reportar erro

<details>
<summary>Resposta</summary>

**B)** Erros devem ser informativos e acionaveis. `is_error: true` sinaliza ao modelo que algo deu errado (diferente de resultado vazio). A mensagem deve ser util: "O item ja existe. Voce pode atualizar o existente ou usar outro identificador." Mensagem crua (A) expoe detalhes internos. Silenciar (C) e o pior cenario - o modelo acha que deu certo. Retry (D) nao ajuda em violacao de uniqueness.

**Topic Sheet**: 2.2 - Error Handling in Tools

</details>

---

## Questao 4 - Error Handling (TS 2.2)

Um agente chama uma ferramenta de API externa que esta temporariamente indisponivel. A ferramenta retorna:

```json
{
  "content": ""
}
```

Qual o problema com esta resposta?

- A) O campo content nao pode ser vazio
- B) Falta `is_error: true`, fazendo o modelo interpretar como "resultado vazio" em vez de "falha"
- C) Deveria retornar um codigo HTTP
- D) Nao ha problema, resultado vazio e adequado

<details>
<summary>Resposta</summary>

**B)** Sem `is_error: true`, o modelo interpreta a resposta vazia como "a busca nao retornou resultados" - e pode dizer ao usuario "nao encontrei nada", quando na verdade o servico esta fora. A distincao entre "nao encontrou" e "falhou" e critica. O campo pode ser vazio tecnicamente (A esta errado). Codigo HTTP (C) e detalhe de implementacao. D esta errado pela razao explicada.

**Topic Sheet**: 2.2 - Error Handling in Tools

</details>

---

## Questao 5 - Tool Choice (TS 2.3)

Em qual cenario `tool_choice: { type: "tool", name: "save_draft" }` e apropriado?

- A) Sempre, para garantir que o modelo use ferramentas
- B) Quando o fluxo exige que o proximo passo seja obrigatoriamente salvar o rascunho
- C) Quando o modelo nao esta conseguindo encontrar a ferramenta certa
- D) Para substituir uma boa descricao de ferramenta

<details>
<summary>Resposta</summary>

**B)** `tool_choice` forcado e para fluxos deterministicos onde o proximo passo e obrigatorio, independente do que o modelo "quer" fazer. Exemplo: apos o usuario confirmar edicoes, o sistema DEVE salvar. Nao e para usar sempre (A) - isso remove a inteligencia do modelo. Se o modelo nao encontra a ferramenta (C), melhore a descricao. Nunca substitua descricoes por forcing (D).

**Topic Sheet**: 2.3 - Tool Choice

</details>

---

## Questao 6 - MCP Server Integration (TS 2.4)

Um desenvolvedor configura o `.mcp.json` do projeto assim:

```json
{
  "mcpServers": {
    "database": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-postgres"],
      "env": {
        "DATABASE_URL": "postgresql://admin:s3cret@db.internal:5432/prod"
      }
    }
  }
}
```

E faz commit no repositorio. Qual o principal problema?

- A) O comando `npx` nao e suportado pelo MCP
- B) A credencial do banco de producao esta hardcoded e sera exposta no historico do Git
- C) `.mcp.json` nao pode ser commitado
- D) Falta especificar a porta do MCP server

<details>
<summary>Resposta</summary>

**B)** A credencial `admin:s3cret` esta exposta em texto plano no repositorio. Deveria usar env var expansion: `"DATABASE_URL": "${DATABASE_URL}"`. Cada dev configura o valor localmente. `.mcp.json` PODE e DEVE ser commitado (C esta errado) - o que nao pode e conter segredos. npx e suportado (A esta errado). MCP servers nao exigem especificacao de porta no config (D esta errado).

**Topic Sheet**: 2.4 - MCP Server Integration

</details>

---

## Questao 7 - Built-in Tools (TS 2.5)

Qual sequencia representa a estrategia incremental correta para investigar um bug no codebase?

- A) Glob todos os arquivos -> Read cada um -> encontrar o bug
- B) Read o arquivo principal -> Read dependencias -> Read testes
- C) Grep para encontrar entry points -> Read apenas trechos relevantes -> expandir conforme necessario
- D) Bash "grep -r 'bug'" -> Read resultados -> corrigir

<details>
<summary>Resposta</summary>

**C)** A estrategia incremental e: (1) Grep entry points para localizar ONDE o codigo relevante esta, (2) Read apenas os trechos necessarios, (3) expandir a busca so quando necessario. Glob todos (A) nao busca conteudo. Read sem direcao (B) despertica contexto. Bash grep (D) funciona mas nao e a ferramenta built-in recomendada.

**Topic Sheet**: 2.5 - Built-in Tools

</details>

---

## Gabarito Rapido

| Questao | Resposta | Topic Sheet |
|---|---|---|
| 1 | B | 2.1 - Tool Descriptions |
| 2 | B | 2.1 - Tool Descriptions |
| 3 | B | 2.2 - Error Handling |
| 4 | B | 2.2 - Error Handling |
| 5 | B | 2.3 - Tool Choice |
| 6 | B | 2.4 - MCP Integration |
| 7 | C | 2.5 - Built-in Tools |

---

## Analise do Seu Resultado

- **7/7**: Excelente. Dominio 2 dominado. Siga para o Dominio 3.
- **5-6/7**: Bom. Revise os modulos das questoes erradas.
- **< 5/7**: Releia os modulos 8-12 antes de prosseguir.

**Dica**: Se errou mais de uma no mesmo Topic Sheet, volte ao modulo correspondente e refaca o Lab Pratico.
