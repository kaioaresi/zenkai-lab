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

## Mapa mental do fluxo

```text
resposta do sistema
  -> avaliacao humana ou judge
  -> rubrica
  -> concordancia entre avaliadores
  -> analise de divergencia
  -> consolidacao
```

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

- `avancado/llm-engineers-handbook.pdf`
- `intermediario/hands-on-rag-for-production.pdf`
