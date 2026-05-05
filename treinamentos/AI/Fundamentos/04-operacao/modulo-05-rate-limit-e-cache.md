# Modulo 05 - Rate Limit e Cache

## Contexto

Aplicacoes com AI precisam se proteger de abuso, picos de carga e custo desnecessario. Rate limit e cache sao duas das ferramentas mais diretas para isso.

Este modulo existe para tratar controle de uso como requisito de arquitetura.

## Conceitos

### Rate limit

Rate limit controla:

- volume de requests
- frequencia por usuario ou chave
- protecao contra abuso
- estabilizacao de custo

### Cache

Cache reduz:

- chamadas repetidas
- custo por request
- latencia percebida

### Limites e riscos

- cache pode servir resposta desatualizada
- rate limit pode degradar experiencia se for mal configurado
- ambos precisam de politica de invalidacao e escopo

### Prompt caching: cache no nivel da API

Prompt caching e diferente de cache de resposta.

**Cache de resposta:** armazena a resposta completa para uma entrada identica. Util mas fragil — qualquer variacao quebra o cache.

**Prompt caching (Anthropic, OpenAI):** armazena o processamento de um prefixo fixo do prompt no servidor da API. Quando a mesma requisicao reutiliza esse prefixo, o custo de entrada cai e a latencia diminui.

**Como funciona na Anthropic:**

```python
# O system prompt longo e marcado para cache
messages = [
    {
        "role": "user",
        "content": [
            {
                "type": "text",
                "text": documento_longo,
                "cache_control": {"type": "ephemeral"}
            },
            {"type": "text", "text": pergunta_do_usuario}
        ]
    }
]
```

**Quando usar:**
- system prompts longos e fixos
- documentos de referencia reutilizados em multiplas requisicoes
- exemplos de few-shot identicos entre chamadas
- bases de conhecimento estaticas injetadas no contexto

**Economia tipica:**
- tokens em cache custam ~10% do preco normal de input
- latencia do primeiro hit e igual; segundo hit e mais rapido

Referencias oficiais:
- Anthropic prompt caching: https://docs.anthropic.com/en/docs/build-with-claude/prompt-caching
- OpenAI prompt caching: https://platform.openai.com/docs/guides/prompt-caching

## Mapa mental do fluxo

```text
entrada
  -> checagem de limite
  -> verificacao de cache
  -> chamada ao modelo se necessario
  -> armazenamento do resultado
  -> resposta ao usuario
```

## Explicacao expandida

### Zenkai Level Zero

Rate limit protege disponibilidade e custo. Cache reduz repeticao e latencia. Em LLMs, os dois precisam respeitar usuario, permissao, contexto e freshness.

Cache errado pode vazar dados ou devolver resposta obsoleta. Rate limit mal desenhado pode bloquear usuarios legitimos e deixar abuso passar.

### Modelo operacional

```text
request -> identidade/tenant -> quota -> cache lookup -> chamada LLM -> cache write -> resposta
```

Nao use uma chave de cache apenas com texto da pergunta se a resposta depende de permissao, documento, data, modelo ou prompt.

### Padroes uteis

- rate limit por usuario, tenant e tipo de operacao
- cache de embeddings para documentos estaveis
- cache de resposta apenas para tarefas deterministicas
- TTL menor para dados volateis
- invalidação quando documento, prompt ou modelo muda
- fallback quando quota acaba

### The Lab

Projete rate limit e cache para uma API de resumo de documentos. Defina chave de cache, TTL, escopo de usuario, regra de invalidacao, limites por plano e comportamento quando o limite estoura.

## Pratica

### Pratica principal

Desenhe uma politica simples com:

1. limite por usuario
2. limite por servico
3. chave de cache
4. regra de invalidacao

### Pratica com AI

Use a AI para:

- testar se sua politica privilegia abuso ou frustra uso legitimo
- comparar cache de prompt, cache de resposta e cache de retrieval
- discutir efeitos colaterais de um limite muito agressivo

### Entrega do modulo

Produza uma estrategia minima de rate limit e cache para uma aplicacao de AI com justificativa.

## Falhas comuns

- aplicar cache sem pensar em variacao de contexto
- deixar rate limit sem granularidade
- esquecer invalidacao
- usar cache para mascarar problema de custo sem diagnostico

## Checklist de dominio

- consigo explicar o papel de rate limit e cache
- consigo definir chave e escopo de cache
- consigo prever efeitos de uma politica mal calibrada
- consigo conectar controle de uso com custo e estabilidade

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `fundamentos-basicos/how-to-lower-your-llm-costs.pdf`
- `avancado/ai-engineering-system-design-patterns-for-applied-ai.pdf`
