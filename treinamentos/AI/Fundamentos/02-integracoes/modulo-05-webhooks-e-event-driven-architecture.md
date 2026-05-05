# Modulo 05 - Webhooks e Event-Driven Architecture

## Contexto

LLMs ficam mais uteis quando reagem a eventos reais, nao apenas a input manual de chat.

Este modulo conecta AI a fluxos acionados por eventos.

## Conceitos

### Webhook

Webhook e um mecanismo de callback HTTP disparado por um evento externo.

### Event-driven architecture

Arquitetura orientada a eventos desacopla produtor e consumidor:

- um sistema publica evento
- outro sistema reage
- o fluxo fica assincrono e modular

### Por que isso importa para AI

- automatiza respostas
- integra sistemas empresariais
- reduz polling
- permite pipelines reativos

## Mapa mental do fluxo

```mermaid
flowchart LR
    A["Evento externo"] --> B["Webhook"]
    B --> C["Validacao"]
    C --> D["Fila ou handler"]
    D --> E["Prompt ou retrieval"]
    E --> F["LLM"]
    F --> G["Acao de retorno"]
```

## Explicacao expandida

### Zenkai Level Zero

Webhook e uma promessa de entrega, nao uma garantia de entendimento. Arquitetura orientada a eventos exige tratar duplicidade, ordem, falhas, idempotencia e reprocessamento.

Quando LLM entra nesse fluxo, o risco aumenta porque a interpretacao pode ser probabilistica. Por isso, eventos devem carregar dados estruturados e o sistema deve registrar decisoes.

### Modelo operacional

```text
evento externo -> verificacao de assinatura -> normalizacao -> fila -> processamento -> acao -> auditoria
```

Nao chame LLM diretamente de qualquer webhook critico sem controle de retry, timeout e deduplicacao. O evento deve ser recebido rapidamente; o trabalho pesado pode acontecer de forma assincrona.

### Diagnostico aplicado

| Problema | Causa comum | Defesa |
|---|---|---|
| evento processado duas vezes | retry do provedor | chave idempotente |
| ordem errada | entrega concorrente | versionamento e estado |
| acao indevida | payload nao validado | schema e assinatura |
| custo inesperado | tempestade de eventos | rate limit e fila |

### The Lab

Desenhe um fluxo em que um webhook de CRM dispara resumo com LLM. Inclua:

- validacao de assinatura
- idempotency key
- fila
- chamada ao modelo
- persistencia de resultado
- alerta em caso de falha
- criterio para reprocessar sem duplicar acao

## Pratica

Crie um fluxo que:

1. receba um webhook
2. valide a carga
3. dispare uma chamada a um LLM
4. produza uma resposta ou acao derivada

Depois teste:

- payload invalido
- repeticao de evento
- atraso ou indisponibilidade do consumidor

## Falhas comuns

- tratar webhook como chamada confiavel por padrao
- nao validar assinatura ou origem
- acoplar processamento pesado ao request
- ignorar idempotencia

## Checklist de dominio

- consigo explicar webhook sem confundir com polling
- consigo desenhar um fluxo reativo com AI
- consigo pensar em idempotencia e validacao
- consigo separar evento, processamento e resposta

### Streaming de tokens: SSE em APIs de LLM

APIs de LLM como Anthropic e OpenAI entregam respostas via streaming usando **Server-Sent Events (SSE)**.

Por que isso importa em arquitetura event-driven:

- o cliente nao espera a resposta completa — recebe token a token
- reduz percepcao de latencia para o usuario
- permite interrupcao antecipada da geracao
- muda o design do frontend e do backend que consome a API

**Fluxo tipico:**

```text
cliente -> POST /v1/messages (stream: true)
  <- HTTP 200 com Content-Type: text/event-stream
  <- data: {"type": "content_block_delta", "delta": {"text": "Ola"}}
  <- data: {"type": "content_block_delta", "delta": {"text": " mundo"}}
  <- data: {"type": "message_stop"}
```

**Implicacoes de design:**

- backends que consomem streaming precisam de clientes assincronos
- buffers e timeouts precisam ser ajustados para streams longos
- logs de streaming precisam de logica especial para capturar a resposta completa

Referencia oficial:

- Anthropic streaming: https://docs.anthropic.com/en/api/streaming
- OpenAI streaming: https://platform.openai.com/docs/api-reference/streaming
- MDN SSE: https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `intermediario/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`
- `intermediario/hands-on-rag-for-production.pdf`
