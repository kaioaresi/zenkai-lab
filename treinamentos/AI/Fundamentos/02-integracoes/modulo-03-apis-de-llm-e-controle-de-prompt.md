# Modulo 03 - APIs de LLM e Controle de Prompt

## Contexto

Integrar LLM por API parece simples ate o momento em que custo, latencia, formato de saida e erros de contrato comecam a importar.

Este modulo organiza o uso direto de APIs para que o aluno saiba controlar entrada, saida e comportamento.

## Conceitos

### O que observar em uma API de LLM

- modelo usado
- parametros de geracao
- formato de resposta
- limite de tokens
- politica de erro
- custo por chamada

### Controle de prompt

Controle de prompt nao e apenas escrever melhor texto. Envolve:

- delimitacao clara de contexto
- separacao entre instrucoes e dados
- formato esperado de saida
- regras de fallback

### O problema que a API nao resolve sozinha

- qualidade do prompt
- validacao de saida
- tratamento de erro
- rastreabilidade
- custo por uso

## Mapa mental do fluxo

```mermaid
flowchart TD
    A[aplicacao] --> B[prompt estruturado]
    B --> C[API de LLM]
    C --> D[resposta bruta]
    D --> E[validacao]
    E --> F[parse ou fallback]
```

## Explicacao expandida

### Zenkai Level Zero

API de LLM nao e apenas endpoint de texto. Ela e uma fronteira de contrato entre produto e modelo. Um bom uso de API explicita:

- papel das mensagens
- formato esperado de saida
- limites de tokens
- parametros de decoding
- tratamento de erro
- observabilidade
- politica de seguranca

Prompt e parte do contrato, mas nao substitui validacao.

### Modelo operacional

Fluxo robusto:

```text
entrada do usuario -> normalizacao -> prompt/messages -> chamada LLM -> validacao -> pos-processamento -> resposta
```

Quando a saida precisa ser consumida por software, use schema, campos obrigatorios e validacao. Quando a saida e texto para humano, defina tom, escopo, evidencias e criterios de recusa.

### Diagnostico aplicado

| Sintoma | Possivel causa | Mitigacao |
|---|---|---|
| JSON invalido | prompt sem schema ou decoding variavel | schema, retries e parser |
| custo alto | contexto excessivo | compressao e cache |
| resposta fora do papel | mensagens mal hierarquizadas | separar system, developer e user |
| erro intermitente | falta de retry/backoff | politica de resiliencia |

### The Lab

Projete uma chamada de API para classificar tickets. Defina:

- mensagens do sistema e do usuario
- schema de resposta
- parametros de decoding
- tratamento para saida invalida
- logs minimos
- teste de regressao com 5 tickets

## Pratica

Crie um cliente minimo para uma API de LLM com:

1. prompt estruturado
2. saida em formato previsivel
3. tratamento de erro e timeout
4. validacao do retorno

Depois compare duas versoes do mesmo prompt:

- uma solta
- uma com delimitadores e contrato de saida

## Falhas comuns

- mandar contexto e instrucoes misturados
- confiar em texto livre onde havia formato esperado
- nao tratar timeout, rate limit e erro transitorio
- assumir que o modelo sempre respeita o contrato

## Checklist de dominio

- consigo montar uma chamada de API com contrato de saida
- consigo separar prompt, contexto e dados do usuario
- consigo pensar em fallback quando a resposta vier invalida
- consigo explicar impacto de parametros na qualidade e custo

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `intermediario/generative-ai-with-langchain.pdf`
- `avancado/llm-engineers-handbook.pdf`
