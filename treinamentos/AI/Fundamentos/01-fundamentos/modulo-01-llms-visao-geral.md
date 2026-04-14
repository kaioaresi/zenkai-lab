# Modulo 01 - LLMs: Visao Geral

## Contexto

Antes de estudar integracoes, agentes ou producao, o aluno precisa entender o objeto central do curso: o que um LLM realmente e.

Este modulo existe para substituir definicoes vagas por uma definicao tecnicamente util.

## Conceitos

### O que e um LLM

Um LLM e um modelo probabilistico autoregressivo treinado para prever o proximo token dado um contexto anterior.

Em termos praticos:

- ele recebe uma sequencia de tokens
- estima probabilidades sobre o proximo token
- escolhe um token
- repete o processo em loop

### O que um LLM nao e

- nao e uma base de dados consultada linha a linha
- nao e um sistema que "entende" como um humano entende
- nao e um motor de verdade garantida
- nao gera uma resposta inteira de uma vez

### Por que LLMs funcionam tao bem

Eles funcionam porque:

- foram treinados em larga escala
- usam arquitetura Transformer
- capturam regularidades estatisticas profundas da linguagem
- conseguem reutilizar padroes vistos no treinamento em contextos novos

### Capacidades e limites

Capacidades tipicas:

- geracao de texto
- resumo
- classificacao
- traducao
- assistencia em codigo
- uso de ferramentas quando bem orquestrado

Limites tipicos:

- podem alucinar
- sao sensiveis ao contexto recebido
- nao tem acesso nativo ao mundo externo
- nao distinguem automaticamente verdade, relevancia e permissao

## Mapa mental do fluxo

```mermaid
flowchart TD
    A[entrada em texto] --> B[tokenizacao]
    B --> C[representacao numerica]
    C --> D[processamento por camadas do modelo]
    D --> E[distribuicao de probabilidade do proximo token]
    E --> F[escolha do token]
    F --> G[repeticao]
```

## Pratica

### Pratica principal

Responda sem consultar:

1. Qual a diferenca entre "gerar texto" e "prever proximo token"?
2. Por que um LLM pode soar confiante e ainda assim errar?
3. Em que sentido um LLM e estatistico, e em que sentido isso nao o torna trivial?

### Pratica com AI

Use a AI para:

- pedir contraexemplos de definicoes ruins de LLM
- comparar "LLM como chatbot" vs "LLM como modelo de sequencia"
- debater por que boa interface nao significa bom modelo mental

### Entrega do modulo

Escreva uma definicao propria de LLM em no maximo 5 linhas.

## Falhas comuns

- confundir LLM com assistente conversacional
- achar que o modelo consulta fatos internamente como se fosse busca
- reduzir o funcionamento a "magica de escala"
- ignorar a natureza token-a-token da geracao

## Checklist de dominio

- consigo explicar o que e um LLM sem usar slogans
- consigo descrever o loop de geracao em alto nivel
- consigo listar capacidades e limites sem exagero
- consigo distinguir modelo, interface e aplicacao

## Referencia do acervo

- `fundamentos-basicos/modelos-praticos-de-linguas-grandes.pdf`
- `intermediario/foundation-of-large-language-models.pdf`
- `avancado/llm-engineers-handbook.pdf`
