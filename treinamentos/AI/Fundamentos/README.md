# Treinamento Unico de AI, LLMs e Agentes

> Formacao unica para estudar AI moderna com foco em LLMs, integracoes, agentes, operacao, seguranca e avaliacao de qualidade.

## Objetivo

Este treinamento substitui a fragmentacao anterior por uma trilha unica, progressiva e orientada a sistemas reais.

O aluno percorre uma sequencia que vai de entendimento do modelo ate operacao segura e avaliacao objetiva:

`fundamentos -> integracoes -> autonomia -> operacao -> seguranca -> avaliacao -> projeto integrador`

## Estrutura oficial do treinamento

1. [01-fundamentos](./01-fundamentos/README.md)
2. [02-integracoes](./02-integracoes/README.md)
3. [03-autonomia](./03-autonomia/README.md)
4. [04-operacao](./04-operacao/README.md)
5. [05-seguranca](./05-seguranca/README.md)
6. [06-avaliacao](./06-avaliacao/README.md)
7. [projeto-integrador](./projeto-integrador/README.md)

## Logica da sequencia

- `01-fundamentos`: cria o modelo mental correto de LLMs
- `02-integracoes`: conecta o modelo ao mundo real
- `03-autonomia`: adiciona agentes, memoria e coordenacao
- `04-operacao`: ensina confiabilidade, custo, deploy e observabilidade
- `05-seguranca`: adiciona guardrails, auditoria, privacidade e controle de acesso
- `06-avaliacao`: ensina a provar qualidade, regressao e confiabilidade do sistema
- `projeto-integrador`: obriga a juntar tudo em um unico sistema com criterio tecnico

## Livro base oficial

O livro-base canonico do treinamento inteiro passa a ser:

- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/ai-engineering.pdf`

Regra de uso:

1. usar `ai-engineering.pdf` como ancora principal de leitura e criterio
2. quando um topico nao estiver bem coberto nele, recorrer ao livro complementar mais adequado da fase
3. explicitar esse fallback no README da fase ou no modulo correspondente

## Regra de apoio por lacuna

Quando o livro-base nao cobrir bem um tema, usar esta hierarquia:

- fundamentos internos de LLMs: `foundation-of-large-language-models.pdf`
- didatica e intuicao visual: `modelos-praticos-de-linguas-grandes.pdf`
- integracoes com framework e fluxos de orquestracao: `generative-ai-with-langchain.pdf`
- autonomia e sistemas agentic: `building-applications-with-ai-agents.pdf`
- operacao, RAG, fine-tuning e producao: `llm-engineers-handbook.pdf`
- seguranca especializada: `llm-security-developers-playbook.pdf` e `international-ai-safety-report.pdf`
- avaliacao aplicada e RAG eval: `llm-engineers-handbook.pdf` e `hands-on-rag-for-production.pdf`

## Mapa do treinamento no livro base

O treinamento inteiro passa a ser lido com esta ancora editorial:

- `01-fundamentos`: `Chapter 1`, `Chapter 2` e partes de `Chapter 5`
- `02-integracoes`: `Chapter 5` e `Chapter 6`
- `03-autonomia`: `Chapter 6` e partes de `Chapter 10`
- `04-operacao`: `Chapter 7`, `Chapter 8`, `Chapter 9` e `Chapter 10`
- `05-seguranca`: partes de `Chapter 5`, `Chapter 6` e `Chapter 10`, com apoio obrigatorio externo
- `06-avaliacao`: `Chapter 3`, `Chapter 4` e partes de `Chapter 10`
- `projeto-integrador`: leitura transversal do livro inteiro, com foco em decisao arquitetural

## Perfil de saida

Ao concluir o programa, a pessoa deve ser capaz de:

- explicar como LLMs funcionam e onde estao seus limites
- integrar APIs, RAG, tools, eventos e protocolos com criterio
- projetar agentes e sistemas multiagente sem cair em hype
- operar sistemas com telemetria, metricas, fallback e controle de custo
- proteger o sistema contra abuso, vazamento e uso indevido
- avaliar qualidade com base reproduzivel, nao por intuicao

## Modelo pedagogico

O treinamento nao usa a mesma proporcao para tudo:

- `50/50` nos blocos mais conceituais
- `30/70` nos blocos mais praticos

A pratica pode assumir formas diferentes:

- implementacao guiada
- experimentacao
- benchmark
- estudo de caso
- comparacao entre abordagens
- artefatos verificaveis

Regra central:

- AI pode apoiar o estudo, mas nao pode ser o unico validador do aprendizado
- sempre que possivel, a fase deve terminar com criterio objetivo de aceitacao

## Ordem recomendada de estudo

1. concluir cada fase na ordem oficial
2. nao pular `06-avaliacao`
3. iniciar o `projeto-integrador` no fim de `02-integracoes`, mas fechar apenas depois de `06-avaliacao`

## Artefatos principais do programa

- plano original: [plano-treinamento-ai-fundamentos.md](./plano-treinamento-ai-fundamentos.md)
- plano de melhoria: [plano-melhoria-treinamento-ai.md](./plano-melhoria-treinamento-ai.md)
- plano de migracao: [plano-migracao-treinamento-ai.md](./plano-migracao-treinamento-ai.md)

## Status atual

- fases principais: concluidas
- trilha de avaliacao: concluida
- projeto integrador: definido
- estrutura antiga: ainda presente, mas fora da arquitetura oficial do treinamento unico

## O que entra e o que nao entra

Entra na arquitetura oficial:

- as fases `01` a `06`
- `projeto-integrador`
- os planos estruturantes do treinamento

Nao entra como arquitetura oficial:

- trilhas antigas mantidas apenas como fonte de reaproveitamento ou consulta
- materiais legados organizados por produto, moda ou estrutura paralela

## Regra de manutencao

Toda evolucao futura do treinamento deve seguir estas regras:

1. nao duplicar conceito em fases diferentes sem justificativa
2. sempre conectar teoria a um problema real
3. toda fase deve ter criterio claro de conclusao
4. toda melhoria estrutural deve refletir no projeto integrador
5. manter `ai-engineering.pdf` como referencia canonica, salvo decisao editorial explicita em contrario

## Fechamento

Este `README` define a arquitetura oficial do treinamento. A partir daqui, as pastas `01` a `06` e `projeto-integrador` passam a ser a fonte principal de navegacao, manutencao e evolucao do programa.
