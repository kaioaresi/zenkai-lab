# Modulo 06 - Groundedness, Retrieval e Task Success

## Contexto

Em sistemas com RAG, agentes e ferramentas, a pergunta nao e apenas se a resposta parece boa. A pergunta correta e se ela foi sustentada pelo contexto certo e se a tarefa foi realmente concluida.

## Conceitos

### Groundedness

- resposta sustentada por fonte ou contexto valido
- reduz alucinacao
- nao significa apenas citar fonte, mas usar a fonte corretamente

### Task success

- objetivo da tarefa foi alcançado
- pode ser diferente de "resposta bonita"
- e essencial em fluxos com ferramentas

### Retrieval quality

- precisao
- recall
- cobertura
- relevancia
- reranking

### Tool success rate

- taxa de chamadas de ferramenta que realmente geram resultado util
- pode expor problemas de orquestracao, schema ou contexto

## Mapa mental do fluxo

```text
pergunta do usuario
  -> recuperacao
  -> resposta com contexto
  -> uso de ferramenta
  -> verificacao de fonte
  -> sucesso da tarefa
```

## Explicacao expandida

### Zenkai Level Zero

Groundedness, retrieval e task success medem coisas diferentes.

- retrieval: o sistema encontrou a evidencia certa?
- groundedness: a resposta ficou sustentada pela evidencia?
- task success: o usuario conseguiu resolver a tarefa?

Um sistema pode recuperar bem e responder mal. Pode responder com base nas fontes e ainda nao resolver a tarefa. Pode resolver uma tarefa simples sem citar corretamente. Por isso, separe as metricas.

### Modelo operacional

```text
pergunta -> documentos recuperados -> resposta com evidencias -> acao do usuario -> sucesso
```

Avaliar apenas a resposta final esconde onde o pipeline falhou.

### Diagnostico aplicado

| Caso | Interpretacao |
|---|---|
| nao recupera fonte certa | problema de retrieval |
| recupera fonte mas inventa detalhe | problema de groundedness |
| responde corretamente mas usuario nao age | problema de task success |
| cita fonte irrelevante | problema de citacao/ranking |

### The Lab

Pegue 10 perguntas de uma base documental. Para cada uma, avalie separadamente retrieval, groundedness e task success. O entregavel e uma matriz que mostre em qual camada cada erro nasceu.

## Pratica

### Pratica principal

A partir de um caso de RAG ou agente, avalie:

1. se a resposta esta grounded
2. se a tarefa foi concluida
3. se o retrieval trouxe contexto suficiente
4. se a ferramenta foi usada com sucesso

### Pratica com AI

Use a AI para:

- classificar falhas de groundedness
- sugerir metricas de retrieval
- explicar porque uma tarefa falhou mesmo com resposta plausivel

### Entrega do modulo

Entregue um relatorio com task success, retrieval quality e tool success rate por caso.

## Falhas comuns

- confundir citação com groundedness
- medir so relevancia de chunk
- ignorar sucesso da tarefa
- nao separar erro de retrieval, erro de ferramenta e erro de resposta

## Checklist de dominio

- consigo medir groundedness de forma pratica
- consigo diferenciar retrieval ruim de resposta ruim
- consigo avaliar sucesso da tarefa e da ferramenta

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `intermediario/hands-on-rag-for-production.pdf`
- `avancado/llm-engineers-handbook.pdf`
