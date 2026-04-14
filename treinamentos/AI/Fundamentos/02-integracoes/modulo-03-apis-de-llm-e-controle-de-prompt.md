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

- `intermediario/generative-ai-with-langchain-2e-leonid-kuligin.pdf`
- `intermediario/Generative-Al-with-LangChain.pdf`
- `avancado/llm-engineers-handbook.pdf`
