# Modulo 05 - Avaliacao Humana e Judge Models

## Contexto

Nem toda qualidade pode ser medida de forma automatica. Em muitos casos, avaliacao humana ainda e o padrao mais confiavel.

## Conceitos

### Avaliacao humana

- usa pessoas com rubrica
- captura nuance, contexto e utilidade
- e mais lenta, mas mais fiel em alguns cenarios

### Judge models

- modelos usados para avaliar outros modelos
- podem acelerar triagem e escala
- nao sao neutros nem infaliveis

### Limites de judge models

- viés de preferencia
- sensibilidade a prompt
- dificuldade em julgar fatos ou dominio especifico
- falsa confianca em notas automaticas

### Benchmarks e frameworks de avaliacao com judge

**G-Eval:**
- framework que usa GPT-4 como juiz com chain-of-thought antes do score
- melhora consistencia do juiz forcando raciocinio antes da nota
- metricas: coherence, consistency, fluency, relevance
- Paper: https://arxiv.org/abs/2303.16634

**MT-Bench:**
- benchmark de conversacao multi-turno para avaliar assistentes
- usa GPT-4 como juiz em 80 perguntas de 8 categorias
- referencia para comparar modelos instruidos
- Paper: https://arxiv.org/abs/2306.05685
- Leaderboard: https://huggingface.co/spaces/lmsys/chatbot-arena-leaderboard

**AlpacaEval:**
- avalia instrucoes simples vs referencia (GPT-4 ou text-davinci-003)
- win rate como metrica principal
- Documentacao: https://github.com/tatsu-lab/alpaca_eval

**Ponto critico sobre judge models:**
Todos esses frameworks dependem de um LLM como juiz. O juiz nao e neutro:
- prefere respostas mais longas (length bias)
- prefere respostas com estrutura visual (markdown, listas)
- pode ter vies em favor de modelos com estilo parecido ao seu

Antes de usar um judge em producao, calibre em uma amostra humana para medir o quanto o juiz concorda com humanos no seu dominio especifico.

### Calibracao do avaliador: por que o numero nao basta

**Length bias:**
O LLM juiz tende a dar nota maior para respostas mais longas, mesmo quando a resposta curta e mais correta e util.

Evidencia: https://arxiv.org/abs/2305.17926

Consequencia pratica: um sistema que gera respostas verbosas pode parecer melhor que um sistema preciso e conciso — se o juiz for o unico avaliador.

**Outros vieses documentados:**

| Vies | Descricao |
|------|-----------|
| Posicao | Prefere a resposta apresentada primeiro quando compara pares |
| Self-enhancement | Prefere respostas do mesmo modelo ou familia |
| Formatacao | Pontua melhor respostas com markdown, listas e cabecalhos |
| Verbosidade | Confunde tamanho com profundidade |

**Como calibrar:**

1. Selecione uma amostra representativa do seu caso de uso (50-100 exemplos)
2. Avalie a amostra com humanos e com o judge
3. Calcule a correlacao entre os dois
4. Identifique onde o judge sistematicamente diverge
5. Ajuste o prompt do judge ou os pesos de cada metrica

Sem calibracao, o score do judge e uma metrica interna — nao uma medida de qualidade real para o usuario.

## Mapa mental do fluxo

```text
resposta do sistema
  -> avaliacao humana ou judge
  -> rubrica
  -> concordancia entre avaliadores
  -> analise de divergencia
  -> consolidacao
```

## Explicacao expandida

### Zenkai Level Zero

Avaliacao humana e cara, mas captura nuances que metricas automaticas perdem. Judge model escala julgamento, mas tambem erra, tem vies e precisa de calibracao.

Use humano e judge como instrumentos diferentes:

- humano para calibrar rubrica, casos criticos e ambiguidade
- judge para volume, triagem e monitoramento
- regras deterministicas para formato, schema e invariantes

### Modelo operacional

```text
rubrica -> avaliadores humanos -> calibracao -> judge prompt -> validacao contra humano -> uso monitorado
```

Um judge model nao deve ser autoridade absoluta sem medir concordancia com avaliadores confiaveis.

### Riscos comuns

- judge favorece respostas longas
- judge aceita plausibilidade sem fonte
- humanos discordam por rubrica vaga
- avaliadores veem dados sensiveis demais
- avaliacao mistura estilo com corretude

### The Lab

Crie uma rubrica de 4 dimensoes e avalie 5 respostas com humano simulado e judge model. Compare discordancias e ajuste a rubrica ate reduzir ambiguidade.

## Pratica

### Pratica principal

Avalie um conjunto pequeno de respostas com:

1. uma rubrica humana
2. um judge model
3. uma comparacao entre os dois resultados

### Pratica com AI

Use a AI para:

- criticar a rubrica
- apontar ambiguidade
- identificar vieses provaveis

### Entrega do modulo

Produza um relato curto com onde a automacao ajudou e onde ela nao deve substituir pessoas.

## Falhas comuns

- tratar judge model como verdade
- nao medir concordancia
- avaliar sem instrucoes claras
- ignorar o custo de avaliacao humana

## Checklist de dominio

- consigo dizer quando usar humano e quando usar judge
- consigo explicar os limites da automacao
- consigo interpretar divergencia entre avaliadores

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `intermediario/hands-on-rag-for-production.pdf`
