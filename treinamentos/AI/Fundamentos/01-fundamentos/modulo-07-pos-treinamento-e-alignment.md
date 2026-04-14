# Modulo 07 - Pos-treinamento e Alignment

## Contexto

Nem todo LLM util nasce do mesmo ponto. Entre o modelo base e o comportamento final que o usuario percebe, existe uma camada de ajuste que muda formato, obediencia, estilo e seguranca.

## Conceitos

### Modelo base

O modelo base e o resultado do pre-treinamento em grande escala.

Ele aprende regularidades gerais da linguagem, mas ainda nao esta necessariamente pronto para seguir instrucoes de forma consistente.

### Instruction tuning

Instruction tuning e um ajuste para tornar o modelo mais util em tarefas descritas em linguagem natural.

Em geral, ele melhora:

- seguimento de instrucoes
- organizacao da resposta
- comportamento mais util em dialogo

### Supervised fine-tuning

E um ajuste supervisionado em dados rotulados ou exemplos de comportamento desejado.

Ele pode ser usado para:

- especializar dominio
- melhorar formato de resposta
- ensinar padroes de saida

### Alignment

Alignment e o conjunto de tecnicas que aproximam o comportamento do modelo do que a aplicacao deseja.

Isso inclui:

- seguir instrucoes
- evitar saidas indevidas
- preferir respostas mais seguras ou uteis
- reduzir comportamentos indesejados

### RLHF e DPO em alto nivel

Essas tecnicas usam preferencias humanas ou comparacoes entre respostas para empurrar o modelo em direcao a comportamentos mais desejados.

Nao e necessario dominar a matematica aqui, mas e importante entender o papel:

- refinam comportamento
- nao garantem verdade
- nao substituem avaliacao de qualidade

#### RLAIF e Constitutional AI

RLAIF (Reinforcement Learning from AI Feedback) substitui ou complementa o feedback humano usando outro modelo de linguagem como avaliador.

Vantagens em relacao ao RLHF puro:

- escala com menos custo de anotacao humana
- pode ser mais consistente em dominios bem definidos

Limite: o avaliador automatico pode reforcar seus proprios vieses.

**Constitutional AI** e uma variante da Anthropic que usa um conjunto de principios (uma "constituicao") para guiar o ajuste do modelo. O modelo aprende a criticar suas proprias saidas com base nesses principios antes de receber feedback externo.

- Paper original (Anthropic): https://arxiv.org/abs/2212.08073
- Documentacao Anthropic: https://www.anthropic.com/research/constitutional-ai-harmlessness-from-ai-feedback

Por que isso importa:

- Claude e modelos similares passam por Constitutional AI
- entender essa camada ajuda a prever comportamento e limites do modelo em producao
- RLAIF e a direcao dominante para alignment em escala

### Base model vs instructed model

Um modelo base pode completar texto muito bem, mas nao necessariamente obedecer instrucoes como um assistente.

Um modelo instruido tende a ser mais util em interacao, mas ainda pode errar, alucinar ou responder com excesso de seguranca.

### O que alignment nao faz

Alignment nao resolve:

- falta de contexto
- falha de retrieval
- problema de prompt
- ausencia de avaliacao
- dados ruins

### Relação com fine-tuning

Pos-treinamento e onde muitas decisoes de produto ganham forma.

Se o dado de ajuste for estreito ou enviesado, o modelo pode parecer bom demais em exemplos parecidos e ruim fora deles.

## Mapa mental do fluxo

```text
pre-treinamento
  -> modelo base
  -> instruction tuning / ajuste supervisionado
  -> alinhamento por preferencias
  -> modelo mais util em producao
```

## Pratica

### Pratica principal

Responda sem consultar:

1. Qual a diferenca entre modelo base e modelo instruido?
2. Por que alignment melhora uso, mas nao garante verdade?
3. Quando ajuste supervisionado faz mais sentido que apenas prompting?

### Pratica com AI

Use a AI para:

- comparar exemplos de saida de um modelo base e de um modelo instruido
- discutir onde fine-tuning ajuda e onde ele vira excesso
- analisar um comportamento desejado e perguntar se ele depende de prompt, contexto ou ajuste

### Exercicio de consolidacao

Escolha um caso de uso e descreva:

- o que voce esperaria de um modelo base
- o que voce esperaria de um modelo instruido
- o que deveria ser cobrado por avaliacao, nao por intuicao

## Falhas comuns

- achar que alignment e sinomimo de verdade
- supor que instruction tuning resolve qualquer dominio
- ignorar que dataset ruim produz comportamento ruim
- confundir comportamento mais educado com maior qualidade tecnica

## Checklist de dominio

- consigo separar modelo base, instruction tuning e alignment
- consigo explicar o papel de preferencias e ajuste supervisionado
- consigo dizer o que alignment nao resolve
- consigo relacionar pos-treinamento com comportamento observado em producao

## Referencia do acervo

- `intermediario/foundation-of-large-language-models.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `avancado/a-hands-on-guide-to-fine-tuning-large-language-models-with-pytorch-and-hugging-face.pdf`
