# Modulo 03 - Offline Eval e Regressao

## Contexto

Offline eval permite testar sistemas antes de soltar em producao. E a forma mais segura de descobrir regressao sem afetar usuario final.

## Conceitos

### Offline eval

- avaliacao fora do ambiente de producao
- usa dataset fixo
- compara versoes do sistema
- permite iteracao rapida

### Regressao

- piora em relacao a uma versao anterior
- pode aparecer em qualidade, custo, latencia ou estabilidade
- exige baseline claro

### O que medir

- task success
- precisao/recall de retrieval
- groundedness
- consistencia
- custo por caso

## Mapa mental do fluxo

```text
golden set
  -> execucao da versao A
  -> execucao da versao B
  -> comparacao de metricas
  -> analise de regressao
  -> decisao de deploy
```

## Explicacao expandida

### Zenkai Level Zero

Offline eval mede comportamento antes de expor usuarios. Regressao garante que uma mudanca nova nao quebrou casos que ja funcionavam.

Ela deve rodar quando mudar:

- modelo
- prompt
- retriever
- ferramenta
- dataset
- policy
- parametros de decoding

### Modelo operacional

```text
baseline -> nova versao -> mesmo conjunto -> comparacao -> decisao
```

O ponto importante e controlar variaveis. Se voce muda modelo, prompt e retriever ao mesmo tempo, fica dificil saber o que causou melhoria ou piora.

### Diagnostico aplicado

| Resultado | Interpretacao |
|---|---|
| melhora media mas falha caso critico | nao promover sem mitigacao |
| melhora casos faceis e piora bordas | avaliar cobertura |
| varia muito entre execucoes | controlar decoding ou repetir amostras |
| judge discorda de humano | calibrar rubrica |

### The Lab

Monte uma regressao com 12 casos. Defina baseline, nova versao, metrica primaria, limiar de aceitacao e tres casos bloqueantes que impedem deploy mesmo se a media melhorar.

## Pratica

### Pratica principal

Compare duas variantes de um sistema e responda:

1. qual ganhou em qualidade
2. qual ganhou em custo
3. qual perdeu em estabilidade
4. em quais casos houve regressao

### Pratica com AI

Use a AI para:

- explicar discrepancias
- sugerir metricas faltantes
- classificar falhas recorrentes

### Entrega do modulo

Produza uma pequena tabela com baseline, variante e resultado por caso.

## Falhas comuns

- usar so exemplos faceis
- nao ter baseline
- misturar mudancas de prompt, modelo e retrieval sem controle
- tirar conclusao com poucas amostras

## Checklist de dominio

- consigo comparar duas versoes sem achismo
- consigo identificar regressao por tipo
- consigo relacionar resultado e causa provavel

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `fundamentos-basicos/how-to-lower-your-llm-costs.pdf`
