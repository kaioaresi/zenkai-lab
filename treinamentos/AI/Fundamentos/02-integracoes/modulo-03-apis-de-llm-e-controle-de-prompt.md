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

### Structured outputs e constrained decoding

Quando a resposta do LLM sera consumida por outro software, texto livre e uma interface fraca.

`Structured outputs` significa exigir que a resposta siga uma estrutura definida, como JSON Schema, campos obrigatorios, tipos e enums. `Constrained decoding` vai um passo alem: a geracao e restringida para produzir apenas tokens que mantenham a saida dentro do formato permitido.

Isso muda o papel do LLM dentro da arquitetura:

- sem estrutura, o modelo e um gerador de texto que precisa ser interpretado depois
- com schema, o modelo vira um componente que tenta preencher um contrato de dados
- com validacao, o sistema decide se aceita, corrige, tenta novamente ou aciona fallback

Exemplo de contrato:

```json
{
  "type": "object",
  "required": ["categoria", "prioridade", "justificativa"],
  "properties": {
    "categoria": {
      "type": "string",
      "enum": ["billing", "incident", "access", "question"]
    },
    "prioridade": {
      "type": "string",
      "enum": ["low", "medium", "high"]
    },
    "justificativa": {
      "type": "string"
    }
  }
}
```

Para DevOps/Platform, isso importa porque automacao precisa de contrato, nao de interpretacao manual. Um ticket classificado, uma regra de roteamento, uma decisao de deploy ou uma chamada de ferramenta devem ter formato validavel.

Nao confunda:

- pedir "responda em JSON" com garantir JSON valido
- schema com verdade da resposta
- saida estruturada com ausencia de validacao

Saida estruturada reduz erro de formato. Ela nao prova que o conteudo esta correto.

## Mapa mental do fluxo

```mermaid
flowchart TD
    A[aplicacao] --> B[prompt estruturado]
    B --> C[API de LLM]
    C --> D[resposta bruta]
    D --> E[validacao]
    E --> F[parse ou fallback]
```

## Fluxo com contrato de saida

```mermaid
flowchart TD
    A["Entrada normalizada"] --> B["Prompt + schema"]
    B --> C["Chamada LLM"]
    C --> D{"Formato valido?"}
    D -- "sim" --> E["Validacao semantica"]
    E --> F{"Conteudo aceitavel?"}
    F -- "sim" --> G["Entrega ao sistema"]
    F -- "nao" --> H["Fallback, retry ou revisao"]
    D -- "nao" --> I["Retry com erro estruturado"]
    I --> C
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

Uma boa integracao separa tres camadas:

1. contrato de entrada: o que o sistema envia ao modelo
2. contrato de saida: o que o modelo precisa devolver
3. contrato de aceitacao: o que o software considera confiavel o bastante para usar

O terceiro ponto e o mais ignorado. Um JSON valido ainda pode carregar uma classificacao errada, uma prioridade perigosa ou uma justificativa sem evidencia.

### Diagnostico aplicado

| Sintoma | Possivel causa | Mitigacao |
|---|---|---|
| JSON invalido | prompt sem schema ou decoding variavel | schema, retries e parser |
| JSON valido mas decisao errada | contrato sintatico sem criterio semantico | validação por regras, score ou revisao |
| custo alto | contexto excessivo | compressao e cache |
| resposta fora do papel | mensagens mal hierarquizadas | separar system, developer e user |
| erro intermitente | falta de retry/backoff | politica de resiliencia |

### The Lab

Projete uma chamada de API para classificar tickets. Defina:

- mensagens do sistema e do usuario
- schema de resposta
- parametros de decoding
- tratamento para saida invalida
- criterio para aceitar ou rejeitar uma saida estruturalmente valida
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
- achar que JSON valido significa decisao correta
- nao tratar timeout, rate limit e erro transitorio
- assumir que o modelo sempre respeita o contrato

## Checklist de dominio

- consigo montar uma chamada de API com contrato de saida
- consigo diferenciar schema, validacao sintatica e validacao semantica
- consigo separar prompt, contexto e dados do usuario
- consigo pensar em fallback quando a resposta vier invalida
- consigo explicar impacto de parametros na qualidade e custo

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `intermediario/generative-ai-with-langchain.pdf`
- `avancado/llm-engineers-handbook.pdf`
