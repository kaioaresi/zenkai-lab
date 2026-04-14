# Modulo 05 - Janela de Contexto

## Contexto

Grande parte dos erros de projeto com LLMs nasce da ilusao de que contexto longo resolve tudo. Este modulo existe para corrigir essa intuicao.

## Conceitos

### O que e janela de contexto

E o limite de tokens que o modelo consegue considerar em uma requisicao ou em uma etapa de inferencia.

Ela inclui, dependendo do caso:

- system prompt
- instrucoes do usuario
- historico
- documentos anexados
- respostas anteriores

### Por que contexto e recurso escasso

Contexto consome:

- memoria
- latencia
- custo
- capacidade efetiva de manter informacao relevante

Mais contexto nao significa automaticamente mais qualidade.

### Gargalos reais de contexto

- custo por token
- degradacao de relevancia
- documentos longos demais
- informacao irrelevante competindo com a relevante
- perda de foco no meio da janela

### Contexto nao e memoria

Contexto e o que entra agora.
Memoria e o que o sistema escolhe reter, resumir ou recuperar ao longo do tempo.

## Mapa mental do fluxo

```mermaid
flowchart TD
    A[instrucoes] --> E[contexto total enviado ao modelo]
    B[historico] --> E
    C[documentos] --> E
    D[tool outputs] --> E
    E --> F[maior custo]
    E --> G[maior latencia]
    E --> H[maior risco de ruido]
```

## Pratica

### Pratica principal

Responda sem consultar:

1. Por que contexto maior nao garante resposta melhor?
2. Qual a diferenca entre contexto, historico e memoria?
3. Como excesso de contexto pode piorar a resposta?

### Pratica com AI

Use a AI para:

- comparar cenarios com contexto curto e contexto inflado
- discutir quando resumir e quando recuperar trechos originais
- analisar um prompt longo e separar sinal de ruido

### Exercicio de consolidacao

Pegue um fluxo conversacional real e marque:

- o que precisa ficar no contexto atual
- o que pode ser resumido
- o que deve ser recuperado apenas sob demanda

## Falhas comuns

- achar que a maior janela sempre vence
- misturar contexto atual com memoria persistente
- encher prompts com historico irrelevante
- ignorar custo de contexto em producao

## Checklist de dominio

- consigo definir janela de contexto com precisao
- consigo explicar por que contexto e recurso finito
- consigo separar contexto, historico e memoria
- consigo identificar desperdicio de contexto em um fluxo real

## Referencia do acervo

- `intermediario/foundation-of-large-language-models.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `fundamentos-basicos/how-to-lower-your-llm-costs.pdf`
