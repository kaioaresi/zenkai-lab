# Modulo 07 - Avaliacao de RAG e Qualidade

## Contexto

Um pipeline de RAG nao esta pronto quando recupera documentos. Ele so fica util quando a equipe consegue provar que o retrieval e a resposta estao corretos o bastante para a tarefa.

## Conceitos

### O que avaliar

- relevancia dos documentos recuperados
- cobertura de citacoes
- fidelidade da resposta ao contexto
- taxa de erro de retrieval
- taxa de erro de geracao
- estabilidade entre consultas parecidas

### Tipos de avaliacao

- offline eval com golden set
- comparacao entre baseline e versao melhorada
- avaliacao humana com rubrica
- avaliacao automatizada com criterios objetivos

### O que nao confundir

- recuperacao boa nao garante resposta boa
- resposta fluida nao garante resposta certa
- judge model nao substitui rubrica bem definida
- metricas operacionais nao medem qualidade de conteudo por si so

### Frameworks de avaliacao de RAG

Avaliar RAG manualmente nao escala. Os frameworks abaixo automatizam as metricas principais:

**RAGAS:**
- avalia: faithfulness, answer relevancy, context precision, context recall
- usa LLM como juiz interno para as metricas
- produce um score por dimensao, nao apenas um numero agregado
- documentacao: https://docs.ragas.io/en/stable/

**TruLens:**
- framework mais amplo para avaliacao de aplicacoes LLM
- suporta RAG triad: groundedness, answer relevance, context relevance
- integra com LangChain, LlamaIndex e outros frameworks
- documentacao: https://www.trulens.org/

**Metricas principais que esses frameworks cobrem:**

| Metrica | O que mede |
|---------|-----------|
| Faithfulness | A resposta esta apoiada pelos documentos recuperados? |
| Answer relevancy | A resposta responde a pergunta feita? |
| Context precision | Os documentos recuperados sao relevantes para a query? |
| Context recall | Todos os documentos necessarios foram recuperados? |

Ponto critico: essas metricas sao automatizadas mas dependem de um LLM juiz. Os limites do juiz afetam os numeros. Sempre calibre com uma amostra humana antes de confiar no numero agregado.

## Mapa mental do fluxo

```text
consulta
  -> conjunto de teste
  -> retrieval baseline
  -> retrieval melhorado
  -> comparacao de resultados
  -> score de qualidade
  -> decisao tecnica
```

## Explicacao expandida

### Zenkai Level Zero

Avaliar RAG exige separar recuperacao de geracao. Uma resposta ruim pode acontecer porque o contexto certo nao foi recuperado, porque foi recuperado mas ignorado, ou porque o modelo extrapolou.

Portanto, avalie em camadas:

```text
retrieval -> reranking -> prompt -> resposta -> citacao -> utilidade
```

### Metricas essenciais

- `recall@k`: o contexto correto apareceu nos k primeiros?
- `precision@k`: os resultados trazidos eram relevantes?
- groundedness: a resposta esta sustentada pelas fontes?
- answer correctness: a resposta resolve a pergunta?
- task success: o usuario consegue concluir a tarefa?

Nenhuma metrica sozinha basta. Um sistema pode ter bom recall e resposta ruim, ou resposta util mas mal citada.

### Diagnostico aplicado

| Falha | Camada provavel |
|---|---|
| fonte correta nao aparece | retrieval/indexacao |
| fonte aparece em posicao baixa | reranking |
| fonte aparece mas resposta ignora | prompt/LLM |
| resposta cita fonte errada | groundedness/citacao |
| resposta correta mas nao acionavel | criterio de task success |

### The Lab

Monte um golden set de 10 perguntas para RAG. Para cada pergunta, registre:

- documentos esperados
- trechos aceitaveis
- resposta ideal
- criterios de citacao
- erros graves
- metrica principal

Zenkai Boost: inclua perguntas impossiveis de responder com a base e espere uma recusa correta.

## Pratica

Monte uma avaliacao minima com:

1. um conjunto pequeno de consultas de teste
2. a resposta esperada ou os documentos esperados para cada consulta
3. uma execucao do baseline
4. uma execucao da versao com reranking, filtro ou outro ajuste
5. uma tabela simples com score, observacao e decisao

Use pelo menos tres criterios:

- relevancia do top-k
- citacao correta
- resposta ancorada na fonte

## Falhas comuns

- avaliar so pela impressao de qualidade
- medir custo e latencia e esquecer fidelidade
- nao separar consulta boa de contexto ruim
- nao manter um conjunto de teste fixo

## Checklist de dominio

- consigo montar um golden set simples
- consigo comparar baseline e versao melhorada com criterio objetivo
- consigo avaliar retrieval sem confundir com estilo de resposta
- consigo decidir se um ajuste melhorou ou piorou o sistema

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `intermediario/hands-on-rag-for-production.pdf`
- `intermediario/generative-ai-with-langchain.pdf`
- `intermediario/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`
