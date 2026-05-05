# Treinamento Unico de AI, LLMs e Agentes

> Formacao progressiva para entender aplicacoes com LLMs, integracoes, agentes, operacao, seguranca e avaliacao de sistemas.

## Por que este treinamento existe

Estudar AI hoje sem uma ordem clara costuma gerar um problema previsivel: a pessoa aprende nomes, ferramentas e modas antes de formar um modelo mental tecnico.

Isso cria varios atalhos ruins:

- usar ChatGPT sem entender o que e um LLM
- testar prompt sem entender contexto, inferencia e limites do modelo
- montar RAG sem saber diagnosticar retrieval ruim
- chamar de agente um fluxo que e apenas automacao com passos fixos
- confundir demo funcional com sistema confiavel

Este treinamento foi organizado para corrigir isso.

A ideia central e simples:

- primeiro entender como o modelo funciona
- depois entender como ele se conecta ao mundo real
- depois entender como autonomia, operacao, seguranca e avaliacao entram no sistema

O objetivo nao e decorar ferramentas. O objetivo e formar criterio tecnico para pensar, discutir, projetar e revisar sistemas com AI moderna.

## Contrato pedagogico Zenkai

Esta trilha usa quatro lentes complementares:

- ETH: rigor conceitual, definicoes, limites e criterios de validade
- MIT: custo real, latencia, tokens, infraestrutura e restricoes fisicas
- CMU: sistemas, contratos, observabilidade, seguranca, testes e manutencao
- NUS: aplicacao pratica, produto, adocao e decisao rapida com criterio

Cada fase deve responder tres perguntas:

1. qual fundamento tecnico impede uma explicacao superficial?
2. que laboratorio produz evidencia, nao apenas opiniao?
3. que criterio mostra dominio suficiente para seguir adiante?

O aluno nao deve terminar um modulo apenas "entendendo a ideia". Ele deve sair com um artefato: diagrama, tabela de trade-offs, prompt avaliado, teste, rubrica, trace, threat model, benchmark ou decisao tecnica justificada.

## Do ChatGPT para AI Engineering

Muita gente entra no tema por meio de interfaces como ChatGPT, Claude ou Gemini. Isso ajuda a perceber o potencial da tecnologia, mas nao basta para formar entendimento tecnico.

Usar uma interface pronta nao explica, por si so:

- por que o modelo responde de forma diferente em execucoes parecidas
- por que um prompt bom em um caso falha em outro
- por que contexto externo melhora ou piora a resposta
- quando o problema e do modelo, do prompt, do retrieval ou do sistema
- quando faz sentido usar RAG, tools, agentes ou fine-tuning

Em outras palavras:

- usar AI conversacional mostra a superficie do sistema
- estudar AI engineering mostra a estrutura do sistema

Este treinamento faz essa ponte. Ele parte do que a pessoa ja viu no uso pratico de AI e organiza esse conhecimento em uma trilha que vai do comportamento observado ate o raciocinio arquitetural da aplicacao.

## Por que a trilha foi organizada nessa ordem

O aluno percorre esta sequencia:

`fundamentos -> integracoes -> autonomia -> operacao -> seguranca -> avaliacao -> projeto integrador`

Essa ordem existe por motivo tecnico, nao por preferencia estetica.

### 1. Primeiro entender o que e um LLM

Antes de discutir agentes, frameworks ou protocolos, e preciso entender o objeto central do treinamento.

Se a pessoa nao entende pelo menos o basico de:

- token
- embedding
- transformer
- contexto
- inferencia
- alignment

ela tende a tratar o modelo como caixa magica. A partir dai, quase toda decisao vira tentativa e erro.

Por isso a trilha comeca por `01-fundamentos`: para criar o modelo mental minimo e correto do comportamento de um LLM.

### 2. Depois entender como o modelo vira sistema

Um LLM isolado nao resolve problema real sozinho. Ele precisa de contexto, integracoes, APIs, ferramentas, retrieval, eventos e contratos.

Por isso a fase `02-integracoes` vem logo depois: ela mostra como o modelo sai do chat e entra em fluxo de sistema.

Sem isso, a pessoa aprende “sobre modelos”, mas nao aprende a conectalos a problemas reais.

### 3. Autonomia so vem depois de integracao

Agentes sao frequentemente estudados cedo demais. Isso gera muita confusao porque a pessoa tenta discutir autonomia antes de entender:

- tools
- contexto
- retrieval
- contratos de chamada
- limites de sistema

Por isso `03-autonomia` vem depois de `02-integracoes`.

Primeiro se aprende como o modelo acessa capacidades externas. So depois faz sentido discutir quando ele deve decidir, planejar, delegar, memorizar ou parar.

### 4. Operacao nao e so detalhe de producao

Muitos cursos tratam custo, latencia, logs e deploy como assuntos “mais avancados” ou opcionais. Aqui eles entram como extensao natural do entendimento tecnico.

`04-operacao` existe porque qualquer sistema com AI envolve:

- custo por chamada
- latencia
- observabilidade
- fallback
- estrategia de deploy
- criterio para adaptacao ou fine-tuning

Sem isso, a pessoa pode ate montar demo, mas nao consegue raciocinar bem sobre viabilidade tecnica.

### 5. Seguranca entra como parte da arquitetura

`05-seguranca` nao foi colocada no fim por ser secundaria. Ela vem depois de operacao porque seguranca em AI depende de entender:

- superficies de ataque
- contexto nao confiavel
- tools
- telemetria
- limites de acesso

Sem esse pano de fundo, seguranca vira checklist superficial.

### 6. Avaliacao fecha a trilha tecnica

`06-avaliacao` existe para responder a pergunta que separa impressao de engenharia:

`como provar que este sistema esta bom o suficiente para o objetivo dele?`

Sem avaliacao:

- prompt tuning vira opiniao
- RAG vira narrativa
- agente vira demonstracao impressionante
- producao vira aposta

Por isso a trilha nao considera a parte de avaliacao como opcional.

### 7. O projeto integrador existe para provar dominio

O `projeto-integrador` nao existe para “ter um projeto final bonito”. Ele existe para obrigar a convergencia de tudo:

- entendimento do modelo
- integracao com contexto
- criterio de autonomia
- operacao
- seguranca
- avaliacao

O projeto fecha a trilha porque exige argumento, evidencia e justificativa, nao apenas implementacao.

## Estrutura oficial do treinamento

1. [01-fundamentos](./01-fundamentos/README.md)
2. [02-integracoes](./02-integracoes/README.md)
3. [03-autonomia](./03-autonomia/README.md)
4. [04-operacao](./04-operacao/README.md)
5. [05-seguranca](./05-seguranca/README.md)
6. [06-avaliacao](./06-avaliacao/README.md)
7. [projeto-integrador](./projeto-integrador/README.md)

## O que se aprende em cada fase

Cada fase foi organizada para responder a um tipo diferente de pergunta:

- `01-fundamentos`: o que o modelo e e por que ele se comporta assim?
- `02-integracoes`: como esse modelo recebe contexto e entra em um fluxo util?
- `03-autonomia`: quando o sistema precisa decidir e coordenar acoes?
- `04-operacao`: como tornar esse sistema visivel, viavel e ajustavel?
- `05-seguranca`: como evitar abuso, vazamento e uso fora do controle?
- `06-avaliacao`: como medir qualidade sem depender de impressao?
- `projeto-integrador`: como juntar tudo isso em um unico sistema justificavel?

### `01-fundamentos`

O foco desta fase e entender o comportamento basico de um LLM sem depender de slogans.

Conhecimentos centrais:

- o que sao LLMs e foundation models
- tokens e tokenizacao
- embeddings
- arquitetura transformer
- janela de contexto
- memoria
- inferencia e decoding
- pos-treinamento e alignment
- limites de generalizacao

Por que isso vem primeiro:

- sem esse bloco, o aluno nao consegue interpretar o resto com precisao

Ao final da fase, a pessoa deve conseguir:

- explicar o fluxo `texto -> tokens -> embeddings -> transformer -> logits -> token`
- distinguir contexto, historico, memoria persistente e conhecimento parametrico
- explicar por que a geracao muda com `temperature`, `top-k`, `top-p` e greedy
- distinguir problema de modelo, problema de prompt e problema de contexto

### `02-integracoes`

O foco desta fase e transformar o modelo em parte de um sistema conectado ao mundo real.

Conhecimentos centrais:

- APIs de LLM
- controle de prompt e formato de saida
- MCP e exposicao de capacidades externas
- RAG como pipeline
- retrieval, reranking e qualidade de resposta
- retrievers customizados
- eventos, webhooks e fluxos conectados
- frameworks de orquestracao como apoio, nao como centro da formacao

Por que isso vem depois:

- depois de entender o modelo, e preciso entender como ele recebe contexto e interage com o mundo real

Ao final da fase, a pessoa deve conseguir:

- montar uma integracao simples com LLM
- justificar quando usar RAG e quando nao usar
- distinguir erro de retrieval de erro de geracao
- comparar integracao direta, framework e protocolo com criterio

### `03-autonomia`

O foco desta fase e estudar quando um sistema deixa de ser apenas fluxo deterministico e passa a exigir decisao, memoria e coordenacao.

Conhecimentos centrais:

- o que caracteriza um agente
- diferenca entre assistente, workflow, agente e sistema multiagente
- agent engineering
- ciclo `Thought -> Action -> Observation`
- memoria e estado
- orquestracao e topologias de coordenacao

Por que isso vem depois:

- autonomia so faz sentido depois que o aluno entende tools, contexto e integracoes

Ao final da fase, a pessoa deve conseguir:

- definir limites claros de autonomia
- justificar quando multiagente faz sentido e quando e exagero
- desenhar um agente com tools, memoria, validacao e criterio de parada

### `04-operacao`

O foco desta fase e mostrar que um sistema com AI precisa ser pensado tambem como sistema operavel.

Conhecimentos centrais:

- fundamentos de DevOps e SRE aplicados a AI
- observabilidade de LLMs
- metricas de performance, custo e erro
- comparacao entre deploy por API e self-hosted
- rate limit e cache
- fine-tuning e tecnicas de ajuste fino

Por que isso vem aqui:

- depois que o aluno entende construcao e autonomia, precisa aprender a pensar em viabilidade, estabilidade e custo

Ao final da fase, a pessoa deve conseguir:

- definir sinais minimos de telemetria
- comparar estrategias de deploy
- justificar controle de custo e politicas de cache
- argumentar quando fine-tuning vale mais que prompt, RAG ou ajuste de contexto

### `05-seguranca`

O foco desta fase e entender que AI exposta a usuario, documento, ferramenta e dado externo abre novas superficies de risco.

Conhecimentos centrais:

- prompt injection e jailbreaking
- privacidade de dados
- robustez e filtros
- auditoria e transparencia
- controle de acesso
- seguranca em producao

Por que isso vem depois:

- para discutir seguranca com rigor, o aluno precisa primeiro entender contexto, tools, telemetria e arquitetura

Ao final da fase, a pessoa deve conseguir:

- mapear superficies de ataque
- propor mitigacoes coerentes com o risco
- pensar em telemetria segura, auditoria e controle de acesso

### `06-avaliacao`

O foco desta fase e ensinar a medir qualidade de sistemas com LLM de forma reproduzivel.

Conhecimentos centrais:

- fundamentos da avaliacao
- golden sets e rubricas
- offline eval e regressao
- online eval e experimentos
- avaliacao humana e judge models
- groundedness, retrieval quality e task success

Por que isso fecha a parte tecnica:

- depois de aprender a construir e operar, o aluno precisa aprender a provar o que funciona e o que nao funciona

Ao final da fase, a pessoa deve conseguir:

- desenhar uma avaliacao minima confiavel
- distinguir criterio subjetivo de criterio operacional
- usar judge models com cautela e calibracao
- acompanhar regressao de qualidade

### `projeto-integrador`

O foco desta fase e consolidar a trilha inteira em um unico sistema justificavel.

O projeto deve provar:

- que existe um problema real e delimitado
- que a arquitetura foi escolhida com criterio
- que ha sinais minimos de operacao e seguranca
- que a qualidade foi medida com evidencia

Ao final, o projeto deve mostrar dominio transversal, nao apenas execucao pontual.

## Conhecimentos e habilidades desenvolvidos

Ao longo da trilha, o aluno desenvolve tres camadas de maturidade.

### 1. Conhecimentos

- como um LLM funciona em nivel suficiente para orientar decisoes tecnicas
- como contexto, retrieval e tools alteram o comportamento do sistema
- como autonomia, memoria e coordenacao mudam a arquitetura
- como custo, observabilidade e deploy afetam viabilidade
- como seguranca e avaliacao entram no desenho do sistema

### 2. Habilidades

- explicar conceitos sem depender de slogans
- desenhar fluxos e arquiteturas com justificativa
- comparar abordagens concorrentes
- registrar trade-offs de forma clara
- produzir artefatos verificaveis, como rubricas, diagramas, comparacoes e criterios de aceitacao

### 3. Capacidade de diagnostico

O objetivo final nao e apenas saber conceitos, mas ganhar capacidade de diagnostico.

Ao fim do treinamento, a pessoa deve ser capaz de investigar perguntas como:

- a falha veio do modelo ou do prompt?
- o problema esta no contexto ou no retrieval?
- autonomia esta ajudando ou so aumentando complexidade?
- fine-tuning e realmente necessario?
- o sistema esta piorando ou apenas mudando de estilo?
- a melhoria observada e real ou impressao subjetiva?

## Modelo pedagogico

O treinamento nao distribui teoria e pratica da mesma forma em todos os blocos.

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

## O que este treinamento nao tenta ser

Para manter o foco editorial, este programa nao tenta ser:

- curso de framework especifico
- catalogo de prompts
- trilha guiada por hype de agentes
- curso de “truques de ferramenta”
- panorama completo de toda a AI

O foco aqui e:

- foundation models
- sistemas com LLM
- criterios de engenharia
- entendimento aplicado

Ferramentas entram quando ajudam a explicar um problema real. Elas nao sao o centro da formacao, e topicos mais contingentes devem ser lidos como aplicacao de principios, nao como fundamento em si.

## Livro base oficial

O livro-base canonico do treinamento inteiro e:

- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/ai-engineering.pdf`

Ele foi escolhido porque organiza bem os problemas centrais de AI engineering:

- o que foundation models sao
- como avaliar aplicacoes com eles
- como pensar prompt, contexto, RAG e agentes
- quando adaptar modelo
- como raciocinar sobre custo, latencia, arquitetura e feedback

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

## Como estudar esta trilha

Recomendacao principal:

1. concluir cada fase na ordem oficial
2. nao pular `06-avaliacao`
3. iniciar o `projeto-integrador` no fim de `02-integracoes`, mas fechar apenas depois de `06-avaliacao`

Modo sugerido de estudo:

- ler os conceitos da fase
- registrar explicacoes proprias
- usar AI como revisora critica, nao como unica fonte
- produzir os artefatos pedidos
- fechar cada bloco com algum criterio de aceitacao

O treinamento foi desenhado para formar entendimento progressivo. Pular etapas tende a quebrar essa logica.

## Perfil de saida

Ao concluir o programa, a pessoa deve ser capaz de:

- entender como LLMs funcionam e onde estao seus limites
- integrar APIs, RAG, tools, eventos e protocolos com criterio
- projetar agentes e sistemas multiagente sem cair em hype
- raciocinar sobre operacao com telemetria, metricas, fallback e controle de custo
- proteger o sistema contra abuso, vazamento e uso indevido
- avaliar qualidade com base reproduzivel, nao por intuicao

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

Este `README` define a arquitetura oficial do treinamento.

Mais do que listar pastas, ele define a logica pedagogica da trilha:

- entender antes de automatizar
- conectar antes de sofisticar
- observar e operar antes de confiar
- avaliar antes de concluir

A partir daqui, as pastas `01` a `06` e `projeto-integrador` passam a ser a fonte principal de navegacao, manutencao e evolucao do programa.
