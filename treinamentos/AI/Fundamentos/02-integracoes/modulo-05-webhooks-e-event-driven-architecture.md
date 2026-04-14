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

```text
evento externo
  -> webhook
  -> validacao
  -> fila ou handler
  -> prompt ou retrieval
  -> LLM
  -> acao de retorno
```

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

## Referencia do acervo

- `intermediario/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`
- `intermediario/hands-on-rag-for-production.pdf`
