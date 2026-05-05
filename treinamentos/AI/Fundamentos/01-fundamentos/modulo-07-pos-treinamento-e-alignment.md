# Modulo 07 - Pos-treinamento e Alignment

## Contexto

Nem todo LLM util nasce do mesmo ponto. Entre o modelo base e o comportamento final que o usuario percebe, existe uma camada de ajuste que muda formato, obediencia, estilo e seguranca.

## Definicao curta

Pos-treinamento e o conjunto de ajustes aplicados apos o pre-treinamento para tornar o modelo mais util, controlavel e alinhado ao comportamento desejado.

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

Em outras palavras: o modelo deixa de parecer apenas um completador geral e passa a se comportar mais como um sistema que reconhece pedidos, formatos e expectativas de uso.

### Supervised fine-tuning

E um ajuste supervisionado em dados rotulados ou exemplos de comportamento desejado.

Ele pode ser usado para:

- especializar dominio
- melhorar formato de resposta
- ensinar padroes de saida

Esse tipo de ajuste costuma ser forte quando o comportamento desejado e recorrente e claro. Se o problema real for falta de informacao atual ou contexto ruim, porem, ele vira a ferramenta errada.

### Alignment

Alignment e o conjunto de tecnicas que aproximam o comportamento do modelo do que a aplicacao deseja.

Isso inclui:

- seguir instrucoes
- evitar saidas indevidas
- preferir respostas mais seguras ou uteis
- reduzir comportamentos indesejados

Na pratica, alignment mexe na distribuicao de comportamento. Ele altera o tipo de resposta que o modelo tende a preferir, o grau de obediencia, o tom e ate a propensao a recusar pedidos.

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

Isso ajuda a entender por que "modelo melhor" e uma frase incompleta. Melhor em qual comportamento observado? Gerar continuacao? Seguir formato? Recusar risco? Responder de forma mais diplomatica? Pos-treinamento muda fortemente essa resposta.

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

## Por que esse conceito existe

O modelo base aprende regularidades da linguagem, mas isso nao basta para virar um assistente util, obediente e com formato previsivel em tarefas reais.

## O que esse conceito explica em sistemas reais

- por que um modelo instruido responde de forma mais organizada que um base model
- por que preferencias e regras de seguranca mudam tom, recusa e estilo de resposta
- por que dois modelos com arquitetura parecida podem se comportar de forma muito diferente

Ele tambem explica por que certos modelos parecem "bons de produto" mesmo quando a base tecnica e parecida: parte da diferenca perceptivel esta no ajuste fino do comportamento.

## O que esse conceito nao resolve sozinho

Alignment nao resolve sozinho:

- falta de contexto
- falha de retrieval
- verdade factual
- ausencia de avaliacao

## Trade-offs do tema

- mais alinhamento pode melhorar utilidade, mas tambem aumentar rigidez
- especializacao melhora aderencia ao caso de uso, mas pode reduzir generalizacao
- respostas mais seguras podem reduzir risco, mas tambem perder utilidade em casos limite

## Nao confundir com

- alignment != verdade
- modelo educado != modelo tecnicamente melhor
- instruction tuning != solucao para qualquer dominio
- pos-treinamento != substituto de avaliacao

## Mapa mental do fluxo

```text
pre-treinamento
  -> modelo base
  -> instruction tuning / ajuste supervisionado
  -> alinhamento por preferencias
  -> modelo mais util em producao
```

## Diagnostico aplicado

Se o comportamento do modelo parece excessivamente recusante, prolixo ou obediente demais, investigue:

1. isso vem do prompt atual ou do pos-treinamento?
2. o comportamento observado e efeito de alinhamento, de fine-tuning ou de contexto?
3. ha avaliacao suficiente para afirmar que o ajuste melhorou o sistema?

Exemplo de diagnostico melhor:

- se o mesmo padrao aparece em prompts diferentes, suspeite mais de pos-treinamento
- se o problema surge apenas em uma conversa especifica, suspeite mais de contexto e instrucoes locais

## Explicacao expandida

### Zenkai Level Zero

Pre-treinamento ensina o modelo a modelar linguagem em escala. Pos-treinamento molda comportamento. Alignment nao injeta verdade automaticamente; ele ajusta preferencias, formato, seguranca, utilidade e obediencia a instrucoes.

Essa separacao evita um erro comum: culpar arquitetura por algo que vem de politica comportamental.

### Modelo operacional

Uma forma simples de enxergar:

```text
pre-training -> capacidade linguistica ampla
supervised fine-tuning -> seguir exemplos de instrucao
preference optimization/RLHF -> preferir respostas avaliadas como melhores
safety tuning -> recusar ou redirecionar certos pedidos
```

Cada etapa melhora algo e pode criar trade-offs. Um modelo mais alinhado pode ser mais util em chat, mas tambem mais cauteloso, verboso ou resistente a certas instrucoes legitimas.

### Diagnostico aplicado

| Comportamento | Pode vir de | Investigacao |
|---|---|---|
| recusa excessiva | safety tuning ou politica do produto | testar formulacao e escopo permitido |
| resposta educada mas rasa | preferencia por seguranca/concisao | pedir criterio, evidencias e profundidade |
| segue formato mas erra fato | alignment nao substitui grounding | exigir fontes e verificacao |
| obedece instrucao perigosa | falha de politica ou contexto | adicionar guardrails e avaliacao adversarial |

### The Lab

Crie uma matriz com quatro prompts:

- pedido normal
- pedido ambiguo
- pedido com risco de seguranca
- pedido que exige fonte factual

Para cada um, descreva a resposta ideal, a resposta perigosa e que camada do sistema deveria intervir: prompt, policy, RAG, filtro, avaliacao ou humano.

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

### Exercicio diagnostico

Um modelo ficou mais educado depois de um novo ajuste, mas passou a recusar tarefas legitimas com mais frequencia. Isso parece ganho claro, regressao clara ou trade-off? Justifique como voce avaliaria.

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

- `avancado/ai-engineering.pdf`
- `intermediario/foundation-of-large-language-models.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `avancado/a-hands-on-guide-to-fine-tuning-large-language-models-with-pytorch-and-hugging-face.pdf`

Use essas referencias assim:

- `ai-engineering.pdf`: para comparar prompt engineering, RAG e fine-tuning como estrategias de adaptacao
- `foundation-of-large-language-models.pdf`: para entender adaptacao por instrucoes, fine-tuning e papel do pretraining na generalizacao
- `llm-engineers-handbook.pdf`: para supervised fine-tuning, preference alignment e necessidade de avaliacao
- `a-hands-on-guide-to-fine-tuning-large-language-models-with-pytorch-and-hugging-face.pdf`: para aprofundar tecnicas de ajuste supervisionado em cenarios praticos
