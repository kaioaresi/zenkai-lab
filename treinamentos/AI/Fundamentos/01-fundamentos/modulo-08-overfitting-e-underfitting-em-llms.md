# Modulo 08 - Overfitting e Underfitting em LLMs

## Contexto

Mesmo em um curso focado em sistemas com LLMs, o aluno precisa entender que qualidade nao depende apenas de prompt. Existem limites de ajuste, generalizacao e capacidade do modelo.

## Definicao curta

Overfitting e perda de generalizacao por ajuste excessivamente estreito, e underfitting e incapacidade do modelo ou adaptacao de aprender o padrao necessario.

## Conceitos

### Overfitting

Overfitting acontece quando o modelo ou adaptacao aprende demais os dados de treino e perde capacidade de generalizar.

No contexto de LLMs, isso pode aparecer em:

- fine-tuning estreito demais
- datasets pequenos e enviesados
- respostas excessivamente especializadas em um padrao artificial

Em linguagem de produto, isso costuma aparecer como um sistema que "foi bem demais na demo e mal demais fora dela".

### Underfitting

Underfitting acontece quando o modelo nao aprende o suficiente para capturar o padrao necessario.

Isso pode aparecer em:

- modelo pequeno demais para a tarefa
- ajuste insuficiente
- dataset fraco
- tarefa mal especificada

Aqui o comportamento tipico nao e especializacao estreita demais, mas incapacidade persistente de atender o padrao mesmo quando o caso de uso e recorrente e bem definido.

### Como pensar isso em LLMs

Nem todo erro de resposta e overfitting ou underfitting.

O diagnostico correto precisa separar:

- falha do modelo
- falha de contexto
- falha de prompt
- falha de retrieval
- falha de avaliacao

Essa separacao e o coracao do modulo. Em sistemas com LLMs, diagnostico ruim quase sempre leva a arquitetura errada:

- problema de contexto vira tentativa desnecessaria de fine-tuning
- problema de retrieval vira culpa no modelo
- problema de avaliacao vira opiniao subjetiva sobre "parece pior"

### Sinal pratico importante

Se um problema melhora muito com contexto melhor, talvez nao fosse problema de treino.

Se um problema exige comportamento recorrente e estavel em um dominio fechado, talvez prompting nao baste e algum tipo de ajuste seja necessario.

## Por que esse conceito existe

Nem todo erro observado em LLMs vem da mesma camada do sistema. O conceito existe para separar limites reais de ajuste de problemas que na verdade sao de prompt, contexto, retrieval ou avaliacao.

## O que esse conceito explica em sistemas reais

- por que um modelo pode parecer excelente em exemplos parecidos e falhar fora deles
- por que fine-tuning estreito pode criar respostas artificiais e superespecializadas
- por que alguns erros persistem mesmo depois de melhorar o prompt

Tambem explica por que nem sempre faz sentido "mexer no modelo" primeiro. Muitas vezes a melhora mais barata e correta vem de contexto, retrieval ou forma de avaliacao.

## O que esse conceito nao resolve sozinho

Essa lente nao resolve sozinha:

- escolha de arquitetura
- qualidade de retrieval
- definicao de benchmark
- desenho de produto

## Trade-offs do tema

- mais especializacao pode melhorar desempenho local, mas piorar generalizacao
- ajuste insuficiente preserva generalidade, mas pode nao atender o dominio
- diagnostico apressado pode levar a fine-tuning desnecessario

## Nao confundir com

- overfitting != qualquer especializacao
- underfitting != qualquer resposta ruim
- erro de modelo != erro de contexto
- alucinacao != explicacao unica para toda falha

## Mapa mental do fluxo

```text
saida ruim
  -> o modelo nao sabe?
  -> o prompt esta fraco?
  -> falta contexto?
  -> retrieval falhou?
  -> ajuste ficou estreito demais?
```

## Diagnostico aplicado

Quando a saida estiver ruim, teste primeiro a natureza da falha:

1. melhora com contexto melhor ou continua ruim?
2. falha apenas fora de exemplos parecidos com treino?
3. o problema some com retrieval, prompt melhor ou mudanca de modelo?

Uma heuristica util:

- melhora muito com contexto melhor: suspeite menos de treino
- piora fora do padrao visto no ajuste: suspeite mais de sobreespecializacao
- falha sempre, mesmo em casos centrais: suspeite de capacidade insuficiente ou ajuste fraco

## Explicacao expandida

### Zenkai Level Zero

Overfitting e underfitting em LLMs nao aparecem apenas como metricas abstratas de treino. Eles aparecem como comportamento de produto.

Um sistema pode:

- memorizar exemplos e falhar fora deles
- generalizar demais e perder regras especificas
- ir bem no conjunto de validacao e mal em prompts reais
- parecer bom em demos e fragil em casos de borda

### Modelo operacional

Pense em tres niveis:

```text
modelo base -> ajuste fino -> sistema com prompt/RAG/tools
```

Overfitting pode acontecer no fine-tuning, na selecao de exemplos, na rubrica de avaliacao ou ate no prompt que foi otimizado para um benchmark estreito. Underfitting pode aparecer quando o modelo, os dados ou o contexto nao capturam a complexidade real da tarefa.

### Sinais praticos

| Sinal | Hipotese |
|---|---|
| acerta exemplos vistos e erra variacoes simples | overfitting |
| respostas genericas para casos especificos | underfitting ou falta de contexto |
| melhora benchmark mas piora usuario real | avaliacao estreita |
| falha em dados novos de dominio | distribuicao mudou |

### The Lab

Monte 12 casos para uma tarefa de LLM:

- 4 casos faceis
- 4 variacoes realistas
- 4 casos adversariais ou de borda

Depois defina o que seria overfitting e underfitting nesse conjunto. O entregavel e uma tabela com caso, expectativa, erro aceitavel, erro grave e sinal de generalizacao.

## Pratica

### Pratica principal

Responda sem consultar:

1. Como diferenciar erro de prompt de erro de modelo?
2. Quando um comportamento repetitivamente ruim sugere underfitting?
3. Quando uma adaptacao muito especializada pode indicar overfitting?

### Pratica com AI

Use a AI para:

- discutir cenarios onde fine-tuning seria precipitado
- comparar ajuste fino, prompt engineering e RAG como respostas a problemas diferentes
- revisar exemplos de comportamento superespecializado e baixa generalizacao

### Estudo de caso

Analise 3 situacoes:

1. o modelo responde mal por falta de informacao atual
2. o modelo responde mal mesmo com contexto suficiente
3. o modelo responde bem apenas em exemplos quase identicos aos de treino

Classifique cada uma e justifique.

### Exercicio diagnostico

Para cada frase abaixo, diga se ela e tecnicamente fraca, razoavel ou forte:

1. "Se respondeu mal, precisamos fine-tunar"
2. "Se melhorou com mais contexto, talvez o problema nao fosse o modelo"
3. "Se foi bem so nos exemplos parecidos com treino, preciso testar generalizacao antes de comemorar"

## Falhas comuns

- chamar toda resposta ruim de alucinacao
- assumir que todo problema se resolve com fine-tuning
- ignorar que contexto ruim parece falha de modelo
- confundir especializacao desejada com overfitting automatico

## Checklist de dominio

- consigo definir overfitting e underfitting sem sair da realidade de LLMs
- consigo separar erros de treino, prompt, contexto e retrieval
- consigo argumentar quando fine-tuning faz ou nao sentido
- consigo explicar por que diagnostico errado gera arquitetura errada

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `intermediario/foundation-of-large-language-models.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `avancado/a-hands-on-guide-to-fine-tuning-large-language-models-with-pytorch-and-hugging-face.pdf`

Use essas referencias assim:

- `ai-engineering.pdf`: para pensar trade-offs entre modelo, dados, contexto, avaliacao e adaptacao
- `foundation-of-large-language-models.pdf`: para ligar generalizacao, adaptacao e limites do modelo de forma conceitualmente mais precisa
- `llm-engineers-handbook.pdf`: para leitura de avaliacao, qualidade de dados e impacto de ajuste estreito em sistemas reais
- `a-hands-on-guide-to-fine-tuning-large-language-models-with-pytorch-and-hugging-face.pdf`: para observar riscos de especializacao excessiva em processos de fine-tuning
