# Fase 4 - Operacao

> Objetivo: transformar prototipos de AI em sistemas operaveis, observaveis e economicamente viaveis, com criterio tecnico para deploy, custo, desempenho e ajuste fino.

## Perfil da fase

- Formato dominante: `30% teoria / 70% pratica`
- Excecao: `fine-tuning` e tecnicas de ajuste fino podem tender a `50% teoria / 50% pratica`
- Tipo de pratica: instrumentacao, medicao, comparacao de estrategias, analise de logs, simulacao de carga e planejamento de ajuste fino
- Pre-requisito: conclusao das fases de fundamentos, integracoes e autonomia
- Saida esperada: o aluno consegue operar uma aplicacao com AI com visibilidade, controle de custo, limites de uso e criterio de deploy

## Matriz Zenkai da fase

- MIT: latencia, tokens, cache, throughput, GPU/API e custo como restricoes fisicas
- CMU: SRE, observabilidade, rollback, versionamento, CI/CD e manutencao de sistemas reais
- NUS: decisao economica entre API, self-hosted, fine-tuning, prompt, RAG e cache
- ETH: metricas, invariantes operacionais e comparacao controlada entre versoes

O eixo da fase e tirar a AI da demo: todo comportamento relevante precisa ser medido, versionado e operavel.

## Ordem dos modulos

1. [modulo-01-devops-sre-para-ai.md](./modulo-01-devops-sre-para-ai.md)
2. [modulo-02-observabilidade-de-llms.md](./modulo-02-observabilidade-de-llms.md)
3. [modulo-03-metricas-de-performance-e-custo.md](./modulo-03-metricas-de-performance-e-custo.md)
4. [modulo-04-deploy-de-modelos.md](./modulo-04-deploy-de-modelos.md)
5. [modulo-05-rate-limit-e-cache.md](./modulo-05-rate-limit-e-cache.md)
6. [modulo-06-fine-tuning-e-tecnicas-de-ajuste-fino.md](./modulo-06-fine-tuning-e-tecnicas-de-ajuste-fino.md)

## Regra de uso

Cada modulo deve ser estudado nesta sequencia:

1. ler o problema operacional que ele resolve
2. mapear o fluxo e os pontos de falha
3. implementar ou simular a estrategia minima
4. medir o efeito com dados reais ou aproximados
5. registrar a decisao tecnica final

## Projeto integrador da fase

Ao final desta fase, o aluno deve entregar:

- uma aplicacao com logs estruturados, redaction de dados sensiveis e rastreabilidade de chamadas a LLMs e tools
- um conjunto minimo de metricas de latencia, custo, erro e qualidade
- uma estrategia de telemetria segura com retencao limitada por classe de dado
- uma comparacao entre deploy via API e self-hosted para um caso de uso definido
- uma estrategia de rate limit, cache de resposta e prompt caching para proteger custo e estabilidade
- uma politica simples de model routing, fallback e cascade com metricas de custo, latencia e qualidade
- uma analise de quando fine-tuning vale mais do que RAG, prompt design ou ajuste de contexto

## Criterio de conclusao da fase

O aluno conclui esta fase quando consegue olhar um sistema com LLM em producao e propor SLOs, traces, limites de custo, routing, fallback, rollback e criterio de deploy para uma mudanca de modelo, prompt ou retrieval.

## Referencias-base do acervo

- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/ai-engineering.pdf` <- livro-base canonico do treinamento
- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/llm-engineers-handbook.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/fundamentos-basicos/how-to-lower-your-llm-costs.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/a-hands-on-guide-to-fine-tuning-large-language-models-with-pytorch-and-hugging-face.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/generative-ai-on-aws.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/ai-engineering-system-design-patterns-for-applied-ai.pdf`

## Regra desta fase

- usar `ai-engineering.pdf` como leitura principal para custo, latencia, adaptacao e servico de modelos
- quando o topico for producao, pipeline e MLOps em profundidade, usar `llm-engineers-handbook.pdf`
- quando o foco for reducao de custo e eficiencia de tokens, usar `how-to-lower-your-llm-costs.pdf`
- quando o topico exigir fine-tuning pratico ou deploy em stack especifica, usar os materiais especializados correspondentes

## Como esta fase se ancora no livro base

- `Chapter 7`: fine-tuning e criterio de adaptacao
- `Chapter 8`: dataset engineering como suporte para adaptacao
- `Chapter 9`: inferencia, latencia, custo e optimization
- `Chapter 10`: arquitetura, feedback e desenho de aplicacoes operaveis

## Onde o livro base nao basta sozinho

- MLOps e LLMOps em nivel de pipeline real
- deploy em provedores e stacks especificas
- observabilidade detalhada, CI/CD/CT e rotinas de producao

## Observacao pedagogica

Esta fase privilegia criterio de operacao. A teoria entra para justificar as decisoes de producao, mas o centro do aprendizado e observar comportamento real, medir, comparar e corrigir.
