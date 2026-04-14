# Modulo 06 - Inferencia e Decoding

## Contexto

Depois de entender a arquitetura, o aluno precisa entender o momento em que o modelo deixa de produzir logits e passa a escolher tokens reais. E nesse ponto que muitos sistemas mudam de comportamento.

## Conceitos

### Inferencia nao e treino

Inferencia e o uso do modelo ja treinado para gerar saidas.

Treino ajusta parametros.
Inferencia usa os parametros aprendidos para produzir respostas.

### Do logit ao token

O Transformer produz logits para o proximo token.

Esses logits sao transformados em uma decisao de geracao por uma estrategia de decoding.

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

### Temperature

Temperature controla o nivel de aleatoriedade.

- temperatura baixa: saidas mais concentradas e conservadoras
- temperatura alta: saidas mais variadas e arriscadas

### Top-k e top-p

- `top-k`: restringe a amostra aos `k` tokens mais provaveis
- `top-p`: restringe a amostra ao menor conjunto de tokens cuja probabilidade acumulada atinge um limiar

Esses mecanismos reduzem ruido sem exigir determinismo total.

### Determinismo e variabilidade

Nem toda tarefa quer o mesmo nivel de aleatoriedade.

Exemplos:

- classificacao: tende a pedir mais estabilidade
- assistente criativo: pode tolerar mais variacao
- extracao estruturada: tende a pedir mais controle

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

## Mapa mental do fluxo

```text
contexto
  -> modelo gera logits
  -> estrategia de decoding escolhe token
  -> token entra no contexto
  -> processo repete ate stop
```

## Pratica

### Pratica principal

Responda sem consultar:

1. Qual a diferenca entre treino e inferencia?
2. Por que greedy pode ser insuficiente?
3. Como temperature, top-k e top-p mudam a geracao?
4. Por que saida estruturada importa em sistemas reais?

### Pratica com AI

Use a AI para:

- comparar a mesma resposta com diferentes temperatures
- debater quando previsibilidade e melhor que criatividade
- analisar um prompt e decidir qual estrategia de decoding faz mais sentido
- discutir por que reproducibilidade e critica em avaliacao

### Exercicio de consolidacao

Escolha um caso de uso e defina:

- estrategia de decoding
- nivel de variacao aceitavel
- criterio de parada
- formato de saida esperado

## Falhas comuns

- tratar logits como resposta final
- achar que sampling e sempre melhor que greedy
- usar alta aleatoriedade em tarefas de extracao
- ignorar stop sequences e formatos de saida
- testar um sistema sem controlar o decoding

## Checklist de dominio

- consigo explicar a diferenca entre treino e inferencia
- consigo explicar como logits viram token
- consigo comparar greedy, sampling, top-k e top-p
- consigo justificar quando controlar variabilidade e importante
- consigo explicar por que reproducibilidade importa em testes

## Referencia do acervo

- `intermediario/foundation-of-large-language-models.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `fundamentos-basicos/how-to-lower-your-llm-costs.pdf`
