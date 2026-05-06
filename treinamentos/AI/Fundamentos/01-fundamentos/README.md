# Fase 1 - Fundamentos

> Objetivo: construir o modelo mental minimo e correto para estudar LLMs sem depender de slogans, analogias soltas ou receitas superficiais.

## Perfil da fase

- Formato dominante: `50% teoria / 50% pratica`
- Tipo de pratica: perguntas guiadas, explicacao estruturada, diagramas, discussao com AI e pequenas inspecoes tecnicas
- Pre-requisito: nenhum
- Saida esperada: o aluno consegue explicar como um LLM funciona, onde estao seus limites e por que isso importa para as fases seguintes

## Matriz Zenkai da fase

- ETH: rigor conceitual para distinguir token, embedding, Transformer, logits e decoding sem confundir camadas
- MIT: custo fisico de tokens, contexto e inferencia como restricao real de sistemas
- CMU: diagnostico de falhas por camada, separando modelo, prompt, contexto, retrieval e avaliacao
- NUS: leitura aplicada para transformar fundamento em decisao de produto e arquitetura

O dominio desta fase nao e decorar definicoes. E conseguir explicar causalmente por que uma mudanca na entrada, no contexto ou no decoding muda a saida.

## Ordem dos modulos

1. [modulo-01-llms-visao-geral.md](./modulo-01-llms-visao-geral.md)
2. [modulo-02-tokens-e-tokenizacao.md](./modulo-02-tokens-e-tokenizacao.md)
3. [modulo-03-embeddings.md](./modulo-03-embeddings.md)
4. [modulo-04-arquitetura-transformer.md](./modulo-04-arquitetura-transformer.md)
5. [modulo-05-janela-de-contexto.md](./modulo-05-janela-de-contexto.md)
6. [modulo-09-memoria-em-llms.md](./modulo-09-memoria-em-llms.md)
7. [modulo-06-inferencia-e-decoding.md](./modulo-06-inferencia-e-decoding.md)
8. [modulo-07-pos-treinamento-e-alignment.md](./modulo-07-pos-treinamento-e-alignment.md)
9. [modulo-08-overfitting-e-underfitting-em-llms.md](./modulo-08-overfitting-e-underfitting-em-llms.md)

## Regra de uso

Cada modulo deve ser estudado nesta sequencia:

1. ler os conceitos
2. desenhar o fluxo ou mapa do tema
3. responder as perguntas sem consultar material
4. discutir os trade-offs com AI
5. registrar a propria explicacao final

## Projeto integrador da fase

Ao final desta fase, o aluno deve entregar:

- uma explicacao escrita do pipeline `texto -> tokens -> embeddings -> informacao posicional -> transformer -> logits -> token`
- uma explicacao escrita de como a geracao muda entre `greedy`, `sampling`, `temperature` e `top-p`
- uma explicacao curta de como `Mixture of Experts` separa parametros totais de parametros ativados por token
- uma comparacao entre modelo base, modelo instruido e modelo alinhado
- um mapa dos limites de contexto de um LLM
- uma explicacao da diferenca entre contexto, historico, memoria persistente e conhecimento parametrico
- uma comparacao entre problema de modelo, problema de prompt e problema de contexto

## Criterio de conclusao da fase

O aluno conclui esta fase quando consegue receber uma resposta ruim de um LLM e formular pelo menos tres hipoteses tecnicas distintas para a falha, indicando que evidencia confirmaria ou rejeitaria cada hipotese.

## Referencias-base do acervo

- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/ai-engineering.pdf` <- livro-base canonico do treinamento
- `~/Documentos/livros/livros/ia-llms-e-agentes/fundamentos-basicos/modelos-praticos-de-linguas-grandes.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/intermediario/foundation-of-large-language-models.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/llm-engineers-handbook.pdf`

## Regra desta fase

- usar `ai-engineering.pdf` como leitura principal
- quando faltar rigor em fundamentos internos de LLMs, usar `foundation-of-large-language-models.pdf`
- quando faltar intuicao visual ou progressao pedagogica, usar `modelos-praticos-de-linguas-grandes.pdf`
- quando o tema tocar inferencia aplicada e impacto operacional, usar `llm-engineers-handbook.pdf`

## Como esta fase se ancora no livro base

- `Chapter 1`: visao geral de foundation models, uso de aplicacoes e arquitetura geral
- `Chapter 2`: fundamentos do modelo, token, arquitetura, post-training, sampling e natureza probabilistica
- `Chapter 5`: apoio para prompt engineering, contexto e eficiencia de contexto

## Onde o livro base nao basta sozinho

- teoria interna de Transformer e pretraining em nivel mais rigoroso
- tokenizacao e embeddings com profundidade mais pedagogica
- formulacao mais precisa de alignment e generalizacao

## Mapa de referencias por modulo

### Modulo 02 - Tokens e Tokenizacao

- `ai-engineering.pdf`: visao geral de token, tokenizacao e papel disso na modelagem
- `modelos-praticos-de-linguas-grandes.pdf`: tokenizacao, vocabulario e passagem de texto para representacao operacional
- `foundation-of-large-language-models.pdf`: formulacao mais precisa de token, token sequence e papel da tokenizacao no pretraining

### Modulo 03 - Embeddings

- `ai-engineering.pdf`: embeddings e uso de similaridade em sistemas com foundation models
- `modelos-praticos-de-linguas-grandes.pdf`: intuicao de embeddings densos e diferenca entre representacoes estaticas e contextuais
- `llm-engineers-handbook.pdf`: embeddings em sistemas reais, similaridade vetorial e uso em retrieval
- `foundation-of-large-language-models.pdf`: embeddings e representacao sequencial no pipeline de modelos de linguagem

### Modulo 04 - Arquitetura Transformer

- `ai-engineering.pdf`: panorama de arquitetura, model size e implicacoes de design
- `modelos-praticos-de-linguas-grandes.pdf`: transicao de RNNs para attention e motivacao da arquitetura Transformer
- `foundation-of-large-language-models.pdf`: self-attention, masking, variantes de pretraining e comportamento autoregressivo
- `llm-engineers-handbook.pdf`: leitura aplicada do impacto arquitetural em inferencia, custo, KV cache e MoE

### Modulo 05 - Janela de Contexto

- `ai-engineering.pdf`: contexto como componente central da construcao de aplicacoes com foundation models
- `modelos-praticos-de-linguas-grandes.pdf`: definicao de context length e implicacao em modelos generativos
- `llm-engineers-handbook.pdf`: custo, latencia e limites praticos do uso de contexto
- `how-to-lower-your-llm-costs.pdf`: uso eficiente de tokens e reducao de desperdicio

### Modulo 09 - Memoria em LLMs

- `ai-engineering.pdf`: contexto, arquitetura de aplicacoes e uso de informacao externa
- `llm-engineers-handbook.pdf`: memoria, logging, producao e observabilidade em sistemas reais
- `hands-on-rag-for-production.pdf`: apoio para diferenciar memoria de usuario, retrieval e contexto recuperado
- `building-applications-with-ai-agents.pdf`: aprofundamento posterior de memoria e estado em agentes

### Modulo 06 - Inferencia e Decoding

- `ai-engineering.pdf`: sampling, structured outputs e impacto de decisoes de geracao
- `foundation-of-large-language-models.pdf`: formulacao de geracao sequencial e previsao autoregressiva
- `modelos-praticos-de-linguas-grandes.pdf`: passagem de logits para decisao de token e parametros de geracao
- `llm-engineers-handbook.pdf`: inferencia como problema de latencia, throughput e otimização

### Modulo 07 - Pos-treinamento e Alignment

- `ai-engineering.pdf`: comparacao entre prompt engineering, RAG e fine-tuning
- `foundation-of-large-language-models.pdf`: adaptacao via fine-tuning e papel das instrucoes
- `llm-engineers-handbook.pdf`: supervised fine-tuning, preference alignment e avaliacao
- `a-hands-on-guide-to-fine-tuning-large-language-models-with-pytorch-and-hugging-face.pdf`: base de aprofundamento para ajuste supervisionado

### Modulo 08 - Overfitting e Underfitting em LLMs

- `ai-engineering.pdf`: como avaliar quando ajustar modelo, contexto ou dados
- `foundation-of-large-language-models.pdf`: relacao entre pretraining, adaptacao e capacidade de generalizacao
- `llm-engineers-handbook.pdf`: avaliacao, qualidade de dados e riscos de ajuste estreito
- `a-hands-on-guide-to-fine-tuning-large-language-models-with-pytorch-and-hugging-face.pdf`: sinais de especializacao excessiva em cenarios de fine-tuning

## Padrao editorial dos modulos 02 a 09

Os modulos 02 a 09 passam a seguir este padrao minimo:

1. `Contexto`
2. `Definicao curta`
3. `Conceitos`
4. `Por que esse conceito existe`
5. `O que esse conceito explica em sistemas reais`
6. `O que esse conceito nao resolve sozinho`
7. `Trade-offs do tema`
8. `Nao confundir com`
9. `Mapa mental do fluxo`
10. `Diagnostico aplicado`
11. `Pratica`
12. `Checklist de dominio`
13. `Referencia do acervo`

## Progressao entre modulos

- Modulo 02 prepara a leitura de custo, contexto e entrada real do modelo
- Modulo 03 mostra como tokens viram representacoes numericas uteis
- Modulo 04 explica como essas representacoes interagem dentro do Transformer, incluindo atencao, FFN, KV cache e MoE
- Modulo 05 mostra por que contexto e um recurso limitado, mesmo com boa arquitetura
- Modulo 09 separa contexto, historico, memoria persistente e conhecimento parametrico
- Modulo 06 mostra como a saida final depende da politica de geracao
- Modulo 07 explica por que o comportamento observado tambem depende de pos-treinamento
- Modulo 08 fecha a fase com criterio de diagnostico entre ajuste, contexto, prompt e sistema

## Observacao pedagogica

Esta fase deliberadamente evita excesso de implementacao. O foco aqui e formar criterio tecnico. Quando houver pratica, ela deve servir para testar compreensao, nao para fingir profundidade com demos vazias.
