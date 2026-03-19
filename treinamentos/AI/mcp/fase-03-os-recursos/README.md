# Fase 3: Os Recursos

> **Pergunta Gatilho:** Tools executam ações. Resources expõem dados.
> Por que essa distinção importa? O que acontece se você trata tudo como Tool?

---

## A Analogia Feynman: Biblioteca vs. Serviço de Entrega

- **Resource** = biblioteca: você consulta, não modifica. O acervo existe independente de você.
- **Tool** = serviço de entrega: você solicita uma ação, algo acontece no mundo.

Tratar tudo como Tool é como ligar para o delivery toda vez que quer ler um livro.
É possível — mas ineficiente e cria side effects desnecessários.

---

## Conceito Core: Resources, Prompts e Sampling

### Resources

Resources expõem dados ao cliente MCP (e ao modelo).

```go
// Adiciona um resource estático
s.AddResource(
    mcp.NewResource(
        "file:///config/app.yaml",           // URI único do resource
        "Configuração da aplicação",          // nome legível
        mcp.WithMIMEType("application/yaml"), // tipo do conteúdo
        mcp.WithResourceDescription("Arquivo de configuração principal"),
    ),
    func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
        conteudo, err := os.ReadFile("/config/app.yaml")
        if err != nil {
            return nil, err
        }
        return []mcp.ResourceContents{
            mcp.TextResourceContents{
                URI:      req.Params.URI,
                MIMEType: "application/yaml",
                Text:     string(conteudo),
            },
        }, nil
    },
)

// Resource template (URI parametrizada)
s.AddResourceTemplate(
    mcp.NewResourceTemplate(
        "logs:///{data}",                     // {data} é o parâmetro
        "Logs por data",
        mcp.WithTemplateDescription("Retorna logs de uma data específica (YYYY-MM-DD)"),
    ),
    func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
        data := extractDate(req.Params.URI) // extrai {data} da URI
        // busca logs da data
    },
)
```

### Prompts

Prompts são templates parametrizados que o cliente pode usar.

```go
s.AddPrompt(
    mcp.NewPrompt("revisar_codigo",
        mcp.WithPromptDescription("Revisa código Go e sugere melhorias"),
        mcp.WithArgument("codigo",
            mcp.ArgumentDescription("Código Go a revisar"),
            mcp.RequiredArgument(),
        ),
        mcp.WithArgument("foco",
            mcp.ArgumentDescription("Foco da revisão: performance, segurança, legibilidade"),
        ),
    ),
    func(ctx context.Context, req mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
        codigo := req.Params.Arguments["codigo"]
        foco := req.Params.Arguments["foco"]
        if foco == "" {
            foco = "geral"
        }
        return &mcp.GetPromptResult{
            Description: "Revisão de código Go",
            Messages: []mcp.PromptMessage{
                {
                    Role: mcp.RoleUser,
                    Content: mcp.TextContent{
                        Type: "text",
                        Text: fmt.Sprintf("Revise este código Go com foco em %s:\n\n```go\n%s\n```", foco, codigo),
                    },
                },
            },
        }, nil
    },
)
```

---

## Sampling: O Servidor Pede ao LLM

Sampling é o mecanismo pelo qual o SERVIDOR pode pedir ao CLIENTE que faça
uma chamada ao LLM. É o que diferencia um servidor MCP passivo de um agente.

```
Fluxo:
  Tool call
      └─> servidor processa
              └─> sampling/createMessage  ──> cliente mostra ao usuário
                                                      └─> aprovação humana
                                                              └─> LLM
                                                                    └─> resultado
                                                                            └─> servidor
                                                                                    └─> resposta final
```

⚠️ Spec MCP: Sampling SEMPRE requer aprovação humana. O cliente DEVE mostrar
a request ao usuário antes de enviar ao LLM.

Ver: [lab_03c_sampling.go](./labs-golang/lab_03c_sampling.go)

---

## Labs desta Fase

| Lab | Objetivo | Linguagem |
|-----|---------|-----------|
| [lab_03_resources](./labs-golang/lab_03_resources.go) | Resources + ResourceTemplates | Go |
| [lab_03b_prompts](./labs-golang/lab_03b_prompts.go) | Prompts parametrizados | Go |
| [lab_03c_sampling](./labs-golang/lab_03c_sampling.go) | Sampling — servidor pede ao LLM | Go |

## Exercícios desta Fase

| Exercício | Desafio |
|-----------|---------|
| [ex_03_server_completo](./exercicios-golang/ex_03_server_completo.go) | Server com Tools + Resources + Prompts |

---

## Checkpoint Feynman

1. Quando você usaria Resource em vez de Tool para expor dados de um banco?
2. O que torna um Resource "subscritável" e quando isso é útil?
3. Um Prompt MCP é diferente de um system prompt do Claude — qual a diferença?
