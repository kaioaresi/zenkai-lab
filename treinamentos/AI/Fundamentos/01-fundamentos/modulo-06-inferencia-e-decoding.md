# Modulo 06 - Inferencia e Decoding

## Contexto

Depois de entender a arquitetura, o aluno precisa entender o momento em que o modelo deixa de produzir logits e passa a escolher tokens reais. E nesse ponto que muitos sistemas mudam de comportamento.

## Definicao curta

Inferencia e o uso do modelo treinado para gerar saidas, e decoding e a politica que transforma distribuicoes de probabilidade em tokens concretos.

![Ciclo autoregressivo de inferencia](imagens/inferencia-ciclo-autoregressivo.svg)

## Conceitos

### Inferencia nao e treino

Inferencia e o uso do modelo ja treinado para gerar saidas.

Treino ajusta parametros.
Inferencia usa os parametros aprendidos para produzir respostas.

### Do logit ao token

O Transformer produz logits para o proximo token.

Esses logits sao transformados em uma decisao de geracao por uma estrategia de decoding.

Em alto nivel, o fluxo e:

1. o modelo pontua todos os proximos tokens possiveis
2. essas pontuacoes viram uma distribuicao utilizavel
3. regras de decoding filtram ou reescalam essa distribuicao
4. um token e escolhido
5. o token escolhido volta para o contexto e altera o passo seguinte

Ou seja: decoding nao e detalhe cosmetico. Ele participa diretamente do comportamento observavel.

![Comparacao entre estrategias de decoding](imagens/decoding-estrategias-comparacao.svg)

### Greedy decoding

Escolhe sempre o token de maior probabilidade.

Vantagem:

- simples
- previsivel

Limite:

- pode ficar repetitivo
- pode perder variedade
- pode travar em uma sequencia ruim

### Sampling

Em vez de sempre escolher o maior valor, o modelo amostra a partir da distribuicao.

Isso aumenta variabilidade e pode melhorar criatividade ou cobertura de respostas.

Mas sampling ruim tambem aumenta deriva. Se a distribuicao ja esta fragil em uma tarefa precisa, mais aleatoriedade pode piorar tudo sem adicionar valor real.

### Temperature

Temperature controla o nivel de aleatoriedade.

- temperatura baixa: saidas mais concentradas e conservadoras
- temperatura alta: saidas mais variadas e arriscadas

### Top-k e top-p

- `top-k`: restringe a amostra aos `k` tokens mais provaveis
- `top-p`: restringe a amostra ao menor conjunto de tokens cuja probabilidade acumulada atinge um limiar

Esses mecanismos reduzem ruido sem exigir determinismo total.

### Como escolher parametros na pratica

Antes de escolher `temperature`, `top-k` ou `top-p`, defina o erro toleravel da tarefa. Extracao estruturada, suporte ao cliente, explicacao didatica e brainstorming nao deveriam usar a mesma politica de geracao.

![Matriz de decisao para parametros de inferencia](imagens/decoding-matriz-decisao.svg)

### Determinismo e variabilidade

Nem toda tarefa quer o mesmo nivel de aleatoriedade.

Exemplos:

- classificacao: tende a pedir mais estabilidade
- assistente criativo: pode tolerar mais variacao
- extracao estruturada: tende a pedir mais controle

Uma boa pergunta de engenharia nao e "qual parametro fica melhor?". E "qual grau de variacao e aceitavel para esta tarefa?".

### Stop sequences e saida estruturada

Inferencia real tambem precisa saber quando parar.

Ferramentas comuns:

- stop sequences
- limites de tamanho
- saida estruturada
- validacao de formato

### Seed e reproducibilidade

Quando o sistema suporta seed, fica mais facil reproduzir respostas em testes e avaliacao.

Isso nao significa que o modelo e "fixo". Significa apenas que o processo de amostragem fica mais controlado.

### Reasoning models e test-time compute

Alguns modelos modernos sao otimizados para gastar mais computacao durante a propria inferencia antes de produzir a resposta final.

Esse padrao costuma ser chamado de `test-time compute`: em vez de melhorar apenas por ter mais parametros ou mais dados de treino, o sistema permite mais trabalho no momento de responder.

Para o aluno de DevOps/Platform, o ponto principal nao e saber detalhes internos do raciocinio. O ponto e entender o trade-off operacional:

- tarefas simples nao justificam custo extra de reasoning
- tarefas complexas podem melhorar com mais computacao por resposta
- latencia e custo sobem
- avaliacao precisa provar que a melhoria compensa
- routing deve decidir quando usar esse caminho

Exemplos de uso adequado:

- analise de incidente com multiplas evidencias
- planejamento de migracao com restricoes conflitantes
- diagnostico em que uma decisao errada custa caro

Exemplos de uso fraco:

- classificacao simples
- resposta padronizada de FAQ
- extracao estruturada direta

Nao confunda modelo de reasoning com garantia de verdade. Ele pode raciocinar mais tempo e ainda errar se contexto, ferramenta, criterio ou evidencia estiverem ruins.

## Por que esse conceito existe

O modelo nao entrega texto pronto. Ele entrega logits, e o sistema precisa decidir como converter essas pontuacoes em uma sequencia observavel.

## O que esse conceito explica em sistemas reais

- por que o mesmo prompt pode gerar respostas diferentes
- por que tarefas estruturadas pedem mais controle de geracao
- por que custo final tambem depende do tamanho e da parada da saida
- por que alguns modelos trocam mais latencia e custo por melhor desempenho em tarefas complexas

Tambem explica por que um benchmark mal controlado pode enganar: se voce nao fixa estrategia de geracao, fica dificil saber se a diferenca veio do modelo ou da politica de decoding.

## O que esse conceito nao resolve sozinho

Decoding nao resolve sozinho:

- falta de conhecimento no modelo
- contexto ruim
- alinhamento insuficiente
- falhas de avaliacao do sistema

## Trade-offs do tema

- mais controle melhora consistencia, mas pode reduzir variedade
- mais variabilidade pode ampliar cobertura, mas aumentar risco de deriva
- saida longa pode ser util, mas aumenta custo e tempo de resposta
- mais test-time compute pode melhorar tarefas dificeis, mas aumenta custo e latencia

## Nao confundir com

- logits != resposta final
- sampling != criatividade garantida
- temperatura alta != resposta melhor
- reproducibilidade != verdade
- reasoning model != resposta automaticamente correta

## Mapa mental do fluxo

Use o diagrama inicial como mapa operacional:

1. o contexto entra no modelo
2. o modelo produz logits para o proximo token
3. a politica de decoding transforma logits em escolha
4. o token escolhido volta ao contexto
5. o ciclo repete ate uma condicao de parada

## Decisao de uso de reasoning

```mermaid
flowchart TD
    A["Tarefa recebida"] --> B{"Baixo risco e simples?"}
    B -- "sim" --> C["Modelo rapido/barato"]
    B -- "nao" --> D{"Exige analise multi-etapa?"}
    D -- "nao" --> E["Modelo padrao com validacao"]
    D -- "sim" --> F["Modelo de reasoning"]
    F --> G["Validar resposta com evidencias"]
    C --> H["Entregar ou fallback"]
    E --> H
    G --> H
```

## Diagnostico aplicado

Se o sistema estiver instavel entre execucoes, investigue:

1. a tarefa pede determinismo ou exploracao?
2. temperatura, top-k ou top-p estao adequados ao caso?
3. a variacao observada vem do decoding ou da falta de contexto?

Sinais uteis:

- se a estrutura muda muito entre execucoes, suspeite de variabilidade excessiva
- se a resposta repete ou entra em loop, suspeite de politica de geracao mal ajustada
- se todas as respostas sao consistentemente ruins, o problema pode estar antes do decoding

## Explicacao expandida

### Zenkai Level Zero

Inferencia nao e apenas "rodar o modelo". E o momento em que logits viram escolhas. O modelo produz pontuacoes para tokens; o decoding decide como transformar essas pontuacoes em texto.

Dois sistemas podem usar o mesmo modelo e produzir comportamentos diferentes se mudarem:

- temperatura
- top-p
- top-k
- penalidades
- stop sequences
- formato de resposta
- streaming e retries

### Modelo operacional

Fluxo simplificado:

```text
hidden state final -> logits -> normalizacao -> distribuicao -> estrategia de escolha -> token gerado
```

`greedy` favorece previsibilidade. `sampling` favorece variedade. Temperatura baixa reduz aleatoriedade. Temperatura alta aumenta exploracao e risco.

### Diagnostico aplicado

| Sintoma | Hipotese | Ajuste inicial |
|---|---|---|
| resposta muito repetitiva | decoding conservador ou prompt restrito | revisar penalidades e formato |
| resposta criativa demais | temperatura/top-p altos | reduzir variabilidade |
| formato quebra | falta de restricao ou stop mal definido | usar schema, exemplos e validacao |
| resposta termina cedo | stop sequence agressiva | revisar delimitadores |
| resposta boa mas lenta/cara demais | reasoning usado sem necessidade | aplicar routing por risco e complexidade |

### The Lab

Defina uma mesma tarefa em tres modos:

- suporte ao cliente: precisa ser estavel
- brainstorming: precisa variar
- extracao JSON: precisa ser estrita

Para cada modo, escolha uma politica de decoding e justifique os parametros. Depois escreva que teste mostraria se a politica esta errada.

Zenkai Boost: adicione uma quarta versao usando modelo de reasoning. Defina que evidencia provaria que o custo extra valeu a pena.

## Pratica

### Pratica principal

Responda sem consultar:

1. Qual a diferenca entre treino e inferencia?
2. Por que greedy pode ser insuficiente?
3. Como temperature, top-k e top-p mudam a geracao?
4. Por que saida estruturada importa em sistemas reais?
5. Quando um modelo de reasoning faz sentido e quando e desperdicio?

### Pratica com AI

Use a AI para:

- comparar a mesma resposta com diferentes temperatures
- debater quando previsibilidade e melhor que criatividade
- analisar um prompt e decidir qual estrategia de decoding faz mais sentido
- discutir por que reproducibilidade e critica em avaliacao
- comparar modelo rapido, modelo forte e modelo de reasoning para a mesma tarefa

### Exercicio de consolidacao

Escolha um caso de uso e defina:

- estrategia de decoding
- nivel de variacao aceitavel
- criterio de parada
- formato de saida esperado

### Exercicio diagnostico

Um sistema de extracao JSON esta falhando de forma intermitente. Liste tres causas possiveis em ordem de investigacao entre:

- decoding
- prompt
- contexto
- modelo

## Falhas comuns

- tratar logits como resposta final
- achar que sampling e sempre melhor que greedy
- usar alta aleatoriedade em tarefas de extracao
- ignorar stop sequences e formatos de saida
- testar um sistema sem controlar o decoding
- usar reasoning model para toda tarefa sem medir custo, latencia e ganho de qualidade

## Checklist de dominio

- consigo explicar a diferenca entre treino e inferencia
- consigo explicar como logits viram token
- consigo comparar greedy, sampling, top-k e top-p
- consigo justificar quando controlar variabilidade e importante
- consigo explicar por que reproducibilidade importa em testes
- consigo explicar reasoning models como trade-off de test-time compute, nao como garantia de correcao

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `intermediario/foundation-of-large-language-models.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `fundamentos-basicos/how-to-lower-your-llm-costs.pdf`

Use essas referencias assim:

- `ai-engineering.pdf`: para sampling, structured outputs e criterio de escolha de estrategias de geracao
- `foundation-of-large-language-models.pdf`: para a geracao autoregressiva e a passagem formal de distribuicao para escolha do proximo token
- `llm-engineers-handbook.pdf`: para inferencia como problema tecnico de latencia, throughput e otimização
- `how-to-lower-your-llm-costs.pdf`: para ligar escolhas de geracao a custo e consumo de tokens
- `modelos-praticos-de-linguas-grandes.pdf`: como apoio complementar para parametros de geracao e limite de `max_new_tokens`
