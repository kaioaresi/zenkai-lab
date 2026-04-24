# Modulo 02 - Golden Sets e Rubricas

## Contexto

Golden set e a base fixa de exemplos que permite comparar sistemas de forma consistente. Rubrica e a regra para julgar cada exemplo.

## Conceitos

### Golden set

- conjunto pequeno, mas representativo
- inclui casos comuns, borda e falha
- precisa ser versionado
- deve refletir o problema real, nao apenas exemplos faceis

### Rubrica

- criterio explicito de avaliacao
- pode ser binaria, ordinal ou pontuada
- reduz subjetividade
- deve dizer o que conta como sucesso, falha e ambiguidade

### Boas praticas

- separar treino, validacao e teste quando houver dataset
- revisar exemplos periodicamente
- registrar fonte e motivo de cada caso

## Mapa mental do fluxo

```text
casos reais
  -> selecao de exemplos
  -> rotulagem
  -> rubrica
  -> baseline
  -> versionamento
```

## Pratica

### Pratica principal

Monte um golden set com pelo menos:

1. 5 casos tipicos
2. 3 casos de borda
3. 2 casos de falha conhecida

### Pratica com AI

Use a AI para:

- revisar se os casos cobrem o espaco do problema
- sugerir lacunas no conjunto
- melhorar a clareza da rubrica

### Entrega do modulo

Entregue uma planilha ou tabela com exemplo, resposta esperada e criterio de avaliacao.

## Falhas comuns

- golden set pequeno demais
- exemplos apenas "bonitos"
- rubrica vaga
- dataset contaminado por casos repetidos ou irrelevantes

## Checklist de dominio

- consigo montar um conjunto representativo
- consigo descrever uma rubrica sem ambiguidades
- consigo justificar por que um caso esta no conjunto

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `intermediario/hands-on-rag-for-production.pdf`
