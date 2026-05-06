# Fase 2 - Integracoes

> Objetivo: transformar LLMs em sistemas conectados ao mundo real, com contexto externo, APIs, eventos e recuperacao de informacao controlada.

## Perfil da fase

- Formato dominante: `30% teoria / 70% pratica`
- Tipo de pratica: implementacao guiada, experimentacao, avaliacao de relevancia, integracao de tools, depuracao de workflow e validacao com rubrica
- Pre-requisito: Fase 1 concluida
- Saida esperada: o aluno consegue montar integracoes reais com LLMs sem depender de receita cega, entendendo fluxo, limites e trade-offs

## Matriz Zenkai da fase

- CMU: contratos, fronteiras, schemas, observabilidade e manutencao de integracoes
- MIT: custo de tokens, latencia, throughput e impacto de retrieval no tempo de resposta
- NUS: aplicacao rapida de RAG, APIs, eventos e MCP em problemas reais
- ETH: criterio para separar recuperacao, geracao, ranking e avaliacao sem misturar responsabilidades

O eixo da fase e transformar "o modelo responde" em "o sistema recebe contexto correto, executa contratos verificaveis e mede qualidade".

## Ordem dos modulos

1. [modulo-01-mcp-contexto-e-ferramentas.md](./modulo-01-mcp-contexto-e-ferramentas.md)
2. [modulo-02-rag-pipeline-e-recuperacao.md](./modulo-02-rag-pipeline-e-recuperacao.md)
3. [modulo-03-apis-de-llm-e-controle-de-prompt.md](./modulo-03-apis-de-llm-e-controle-de-prompt.md)
4. [modulo-04-frameworks-de-orquestracao.md](./modulo-04-frameworks-de-orquestracao.md)
5. [modulo-05-webhooks-e-event-driven-architecture.md](./modulo-05-webhooks-e-event-driven-architecture.md)
6. [modulo-06-retrievers-customizados.md](./modulo-06-retrievers-customizados.md)
7. [modulo-07-avaliacao-de-rag-e-qualidade.md](./modulo-07-avaliacao-de-rag-e-qualidade.md)

## Regra de uso

Cada modulo deve ser estudado nesta sequencia:

1. ler o fluxo e os contratos do sistema
2. implementar a versao minima funcional
3. medir o comportamento com casos reais
4. provocar falhas e observar o que quebra
5. registrar a decisao tecnica final
6. fechar a pratica com um artefato verificavel, como teste, comparacao, score ou checklist

## Regra de qualidade

- discussao com AI pode apoiar o raciocinio, mas nao substitui criterio tecnico
- toda pratica deve terminar com evidencia objetiva
- praticas abertas so valem se produzirem uma decisao, um score ou uma comparacao reproduzivel

## Projeto integrador da fase

Ao final desta fase, o aluno deve entregar:

- uma aplicacao pequena com consumo direto de API de LLM
- um contrato de saida estruturada com schema, validacao e fallback para resposta invalida
- um pipeline de RAG com ingestao, chunking, retrieval, reranking opcional, citacoes e avaliacao
- uma integracao por webhook ou evento que dispare um fluxo com AI
- um retriever customizado com criterio de dominio
- uma integracao contextualizada com MCP ou equivalente, com justificativa clara de escolha
- uma avaliacao minima de qualidade para retrieval e resposta, com base de teste e criterio de aceitacao
- uma comparacao entre baseline e versao melhorada do retrieval

## Criterio de conclusao da fase

O aluno conclui esta fase quando consegue explicar, para uma resposta ruim em um sistema RAG ou com tools, se a falha nasceu em ingestao, retrieval, reranking, prompt, ferramenta, modelo ou avaliacao.

## Referencias-base do acervo

- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/ai-engineering.pdf` <- livro-base canonico do treinamento
- `~/Documentos/livros/livros/ia-llms-e-agentes/intermediario/hands-on-rag-for-production.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/intermediario/mcp-guide-book.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/intermediario/generative-ai-with-langchain.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/intermediario/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`

## Regra desta fase

- usar `ai-engineering.pdf` como leitura principal para escolher entre prompt, contexto, RAG e agentic patterns
- quando o topico for pipeline de RAG em profundidade, usar `hands-on-rag-for-production.pdf`
- quando o topico for framework, implementacao e workflows com LangChain, usar `generative-ai-with-langchain.pdf`
- quando o topico for MCP, A2A e workflows conectados, usar `intelligent-workflows-with-llms-mcp-a2a-and-more.pdf` e `mcp-guide-book.pdf`

## Como esta fase se ancora no livro base

- `Chapter 5`: prompt engineering e contexto como componentes de aplicacao
- `Chapter 6`: RAG, arquitetura de retrieval e introducao a agentic patterns

## Onde o livro base nao basta sozinho

- implementacao detalhada com LangChain e LangGraph
- MCP como protocolo e operacao de tools externas
- pipelines de RAG em nivel mais operacional e avaliacao detalhada de retrieval

## Observacao pedagogica

Esta fase privilegia construcao real. A teoria entra para evitar uso mecanico de bibliotecas e para deixar claro o contrato entre modelo, ferramenta, dado, evento e criterio de qualidade.
