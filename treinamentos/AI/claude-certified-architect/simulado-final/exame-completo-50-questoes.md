# Simulado Final - Claude Certified Architect (Foundations)

> **50 questoes | 90 minutos | 720/1000 para aprovar (36+ corretas)**

---

## Instrucoes

1. **Faca o exame de uma vez**, sem pausas. Simule a pressao real.
2. **NAO consulte** os modulos durante o exame.
3. **Marque suas respostas** antes de ver o gabarito.
4. **Cronometre**: 90 minutos maximo.
5. **Cada questao** vale 20 pontos (50 x 20 = 1000).

### Distribuicao por Dominio

| Dominio | Peso | Questoes |
|---------|------|----------|
| 1. Arquitetura Agentica & Orquestracao | 27% | 14 |
| 2. Tool Design & MCP Integration | 18% | 9 |
| 3. Claude Code Configuration & Workflows | 20% | 10 |
| 4. Prompt Engineering & Structured Output | 20% | 10 |
| 5. Context Management & Reliability | 15% | 7 |

---

## PARTE 1: ARQUITETURA AGENTICA & ORQUESTRACAO (14 questoes)

### Questao 1 (TS 1.1)

Um desenvolvedor implementou um loop agentico que processa requisicoes de clientes. O agente as vezes termina prematuramente no meio de uma investigacao, retornando respostas incompletas. Ao analisar o codigo, voce encontra:

```python
response = client.messages.create(model="claude-sonnet-4-6", messages=messages, tools=tools)
if response.content[0].type == "text":
    return response.content[0].text  # Agent finished
```

Qual e a causa raiz do problema?

A) O modelo esta retornando respostas muito curtas, indicando que precisa de um prompt mais detalhado com instrucoes de profundidade minima

B) O codigo verifica o tipo do primeiro bloco de conteudo ao inves de usar `stop_reason`, e o modelo pode retornar texto junto com tool_use no mesmo response

C) O modelo precisa de um cap de iteracoes mais alto para completar investigacoes longas, como `max_iterations=20`

D) O agente deveria verificar se a resposta contem a frase "investigacao completa" antes de terminar o loop

---

### Questao 2 (TS 1.1)

Qual e o mecanismo correto para determinar se um loop agentico deve continuar iterando ou apresentar a resposta final?

A) Verificar se `response.content` contem apenas blocos de texto sem tool calls

B) Implementar um contador de iteracoes e parar apos 15 ciclos para evitar loops infinitos

C) Inspecionar o campo `stop_reason` da resposta: "tool_use" para continuar, "end_turn" para finalizar

D) Analisar o conteudo da ultima mensagem do assistente para detectar sinais de conclusao como "portanto" ou "em resumo"

---

### Questao 3 (TS 1.2)

Um sistema multi-agente de pesquisa recebe a query "impacto das mudancas climaticas na agricultura global". O relatorio final cobre apenas producao de graos e irrigacao, ignorando pecuaria, pesca, solo, biodiversidade e seguranca alimentar. Os subagentes de busca web e analise de documentos estao funcionando corretamente. Qual e a causa raiz?

A) Os subagentes de busca precisam de mais fontes de dados e APIs adicionais para cobrir todos os topicos

B) O agente de sintese esta filtrando resultados considerados menos relevantes durante a agregacao

C) A decomposicao de tarefas do coordinator esta estreita demais, gerando subtopicos que nao cobrem o escopo completo

D) Os subagentes compartilham um cache que limita a diversidade dos resultados retornados

---

### Questao 4 (TS 1.2)

Em uma arquitetura multi-agente hub-and-spoke, um subagente precisa de informacoes que outro subagente ja descobriu. Qual e a abordagem correta?

A) Configurar um banco de dados compartilhado que todos os subagentes acessam para ler e gravar descobertas

B) Permitir que os subagentes se comuniquem diretamente via mensagens peer-to-peer para eficiencia

C) O coordinator deve incluir explicitamente as descobertas do primeiro subagente no prompt do segundo subagente

D) Usar variaveis de sessao globais que persistem entre invocacoes de subagentes

---

### Questao 5 (TS 1.3)

Um agente de sintese produz relatorios com afirmacoes factuais sem nenhuma atribuicao de fonte. Os subagentes de busca web e analise de documentos estao retornando resultados corretos e detalhados. O que causou a perda de atribuicao?

A) O agente de sintese precisa de um prompt mais especifico instruindo-o a incluir citacoes

B) A passagem de contexto do coordinator para o agente de sintese nao incluiu metadados estruturados (URLs, nomes de documentos, paginas)

C) Os subagentes de busca precisam retornar resultados em formato de citacao academica (APA/MLA)

D) O modelo de sintese precisa ser trocado para um modelo maior com mais capacidade de retencao

---

### Questao 6 (TS 1.3)

Para reduzir a latencia de um sistema multi-agente, qual e a abordagem mais eficaz para invocar subagentes que nao dependem uns dos outros?

A) Executar os subagentes sequencialmente mas com timeouts agressivos para cada um

B) Emitir multiplas chamadas de Task tool em uma unica resposta do coordinator para spawnar subagentes em paralelo

C) Consolidar todos os subagentes em um unico agente com todas as ferramentas para eliminar overhead de comunicacao

D) Implementar um sistema de filas com prioridade para processar as requisicoes mais importantes primeiro

---

### Questao 7 (TS 1.4)

Dados de producao mostram que em 12% dos casos, um agente de suporte ao cliente processa reembolsos acima de $500 sem obter aprovacao do gerente, violando a politica da empresa. A equipe propoe melhorar as instrucoes no system prompt. Qual e a solucao correta?

A) Melhorar o system prompt com instrucoes mais explicitas e exemplos few-shot mostrando quando obter aprovacao

B) Implementar um hook de interceptacao de tool call que bloqueia reembolsos acima de $500 e redireciona para fluxo de aprovacao humana

C) Treinar um classificador de routing que detecta requisicoes de alto valor e as encaminha para um agente especializado

D) Adicionar um mecanismo de auto-avaliacao onde o agente verifica suas proprias decisoes antes de executar

---

### Questao 8 (TS 1.4)

Ao escalar um caso para um atendente humano, qual informacao e ESSENCIAL no pacote de handoff?

A) O transcript completo da conversa para que o atendente tenha todo o contexto

B) Um resumo auto-contido com: ID do cliente, resumo da conversa, causa raiz, valor de reembolso (se aplicavel) e acao recomendada

C) Apenas o ID do cliente e a ultima mensagem do cliente, para que o atendente possa fazer sua propria investigacao

D) Um link para o log de ferramentas usadas durante a investigacao do agente

---

### Questao 9 (TS 1.5)

Um agente recebe resultados de diferentes MCP tools em formatos inconsistentes: timestamps Unix de uma API, ISO 8601 de outra, e codigos numericos de status misturados com strings legiveiss. Qual e a melhor abordagem para normalizar esses dados?

A) Adicionar instrucoes no system prompt pedindo ao modelo para normalizar os dados antes de processar

B) Implementar um PostToolUse hook que intercepta resultados de ferramentas e normaliza formatos antes do modelo processa-los

C) Criar wrappers para cada ferramenta que convertem os resultados antes de retorna-los

D) Usar few-shot examples no prompt mostrando como interpretar diferentes formatos

---

### Questao 10 (TS 1.5)

Quando voce deve usar hooks ao inves de instrucoes no prompt para controlar o comportamento do agente?

A) Sempre — hooks sao superiores a instrucoes em todos os cenarios

B) Quando a regra e uma preferencia de estilo ou formatacao que pode ter excecoes

C) Quando o descumprimento da regra resultaria em perda financeira, risco legal, ou violacao de compliance

D) Apenas quando o modelo demonstra consistentemente que ignora as instrucoes do prompt

---

### Questao 11 (TS 1.6)

Uma equipe usa Claude para revisao de codigo de PRs. Em um PR com 18 arquivos, o agente produz feedback detalhado para os primeiros 6 arquivos mas ignora bugs obvios nos ultimos 12, e ate aprova um padrao em um arquivo que ele criticou em outro. Qual e o problema?

A) O modelo nao tem conhecimento suficiente sobre o codebase para revisar tantos arquivos

B) O PR e grande demais e deveria ser dividido em PRs menores antes da revisao

C) Diluicao de atencao em revisao single-pass — a solucao e uma arquitetura multi-pass com analise por arquivo + integracao cross-file

D) O modelo precisa de um prompt mais longo com instrucoes especificas para cada tipo de arquivo

---

### Questao 12 (TS 1.6)

Um time precisa adicionar testes a um codebase legado com 200+ arquivos sem testes. Qual estrategia de decomposicao e mais apropriada?

A) Pipeline fixo sequencial: gerar testes para cada arquivo na ordem alfabetica

B) Decomposicao adaptativa dinamica: mapear estrutura, identificar areas de alto impacto, criar plano priorizado que se adapta conforme dependencias emergem

C) Processar todos os arquivos em paralelo com subagentes independentes

D) Gerar testes apenas para arquivos modificados nos ultimos 30 dias

---

### Questao 13 (TS 1.7)

Um desenvolvedor retoma uma sessao Claude Code apos modificar 3 arquivos. O agente fornece conselhos contraditorios sobre esses arquivos, recomendando remover codigo que ele mesmo sugeriu adicionar. Qual e a abordagem correta?

A) Retomar a sessao mas informar o agente sobre as mudancas especificas nos 3 arquivos para re-analise direcionada

B) Continuar na mesma sessao e pedir ao agente para re-ler todos os arquivos do projeto

C) Usar fork_session para criar um branch independente a partir do ponto atual

D) Iniciar uma sessao nova com injecao de resumo estruturado das descobertas anteriores, ja que os tool results estao stale

---

### Questao 14 (TS 1.7)

Quando e mais apropriado usar `fork_session` ao inves de `--resume` ou iniciar uma sessao nova?

A) Quando voce precisa retomar trabalho apos uma pausa longa

B) Quando voce quer explorar abordagens divergentes a partir de uma baseline de analise compartilhada

C) Quando os arquivos do projeto foram significativamente modificados desde a ultima sessao

D) Quando o contexto da sessao anterior excedeu o limite de tokens

---

## PARTE 2: TOOL DESIGN & MCP INTEGRATION (9 questoes)

### Questao 15 (TS 2.1)

Um agente de suporte tem duas ferramentas: `get_customer` e `lookup_order`. Ambas tem descricoes minimas ("Retrieves customer information" e "Retrieves order information"). O agente frequentemente roteia "verifique o status do pedido #12345" para `get_customer`. Qual e a melhor primeira acao?

A) Adicionar exemplos few-shot no prompt mostrando quando usar cada ferramenta

B) Expandir as descricoes das ferramentas com: proposito especifico, inputs esperados, queries que cada uma trata, e limites explicitos entre elas

C) Consolidar as duas ferramentas em uma unica `lookup` que aceita tipo como parametro

D) Implementar um classificador de routing que analisa a query antes de selecionar a ferramenta

---

### Questao 16 (TS 2.1)

Ao projetar ferramentas para um agente, qual e a melhor pratica para evitar sobreposicao funcional?

A) Criar ferramentas genericas que cobrem multiplas funcionalidades para reduzir o numero total

B) Dividir ferramentas genericas em ferramentas especificas com contratos de input/output definidos e descricoes que explicitam quando usar cada uma vs ferramentas similares

C) Implementar logica de deduplicacao que detecta quando duas ferramentas poderiam resolver o mesmo problema

D) Numerar as ferramentas em ordem de prioridade para que o modelo sempre tente a primeira opcao

---

### Questao 17 (TS 2.2)

Uma ferramenta de lookup de cliente retorna um array vazio apos uma consulta. O agente tenta novamente 3 vezes, cada vez com os mesmos parametros, e depois escala para um humano. Qual e o problema?

A) A ferramenta precisa de logic de retry com backoff exponencial

B) O agente esta confundindo um resultado vazio valido (conta nao existe) com uma falha de acesso (ferramenta nao conseguiu acessar dados)

C) A consulta precisa de parametros mais especificos para encontrar o cliente

D) O timeout da ferramenta esta muito curto, causando retornos incompletos

---

### Questao 18 (TS 2.2)

Em um sistema multi-agente, um subagente encontra um timeout ao consultar uma API externa. Qual e o tratamento correto?

A) Propagar o erro imediatamente para o coordinator e encerrar o pipeline

B) Tentar recuperacao local (retry com backoff) e, se falhar, propagar erro estruturado com: tipo de falha, query tentada, resultados parciais, e alternativas

C) Retornar um resultado vazio marcado como sucesso para nao interromper o workflow

D) Registrar o erro em log e continuar sem os dados daquela fonte

---

### Questao 19 (TS 2.3)

Um agente de sintese frequentemente retorna controle ao coordinator para verificacoes simples de fatos, adicionando 2-3 roundtrips por tarefa e 40% de latencia. 85% das verificacoes sao lookups simples. Qual e a solucao?

A) Aumentar o timeout do coordinator para acomodar os roundtrips adicionais

B) Dar ao agente de sintese uma ferramenta `verify_fact` com escopo limitado para lookups simples, enquanto verificacoes complexas continuam via coordinator

C) Consolidar sintese e verificacao em um unico agente com todas as ferramentas

D) Implementar cache de verificacoes anteriores para reduzir roundtrips

---

### Questao 20 (TS 2.3)

Um agente tem 22 ferramentas configuradas e a selecao de ferramenta esta cada vez mais imprecisa. Qual e a melhor abordagem?

A) Melhorar as descricoes de todas as 22 ferramentas para maior clareza

B) Reduzir para 4-5 ferramentas por agente, distribuindo ferramentas entre subagentes especializados por papel

C) Implementar um classificador ML que pre-seleciona as 5 ferramentas mais relevantes por query

D) Usar `tool_choice` forcado para garantir que o modelo sempre use a ferramenta correta

---

### Questao 21 (TS 2.4)

Uma equipe quer integrar Claude Code com o Jira para gerenciar tickets. Um desenvolvedor propoe construir um MCP server customizado. Qual e a melhor primeira acao?

A) Aprovar e iniciar o desenvolvimento do server customizado para total controle sobre a integracao

B) Avaliar se existe um MCP server da comunidade para Jira antes de construir um customizado

C) Usar a API REST do Jira diretamente via tool calls sem MCP

D) Criar um wrapper simples que converte comandos do agente em chamadas API do Jira

---

### Questao 22 (TS 2.4)

Para compartilhar a configuracao de MCP servers entre membros do time, qual e a abordagem correta?

A) Cada desenvolvedor configura seus servers manualmente em `~/.claude.json`

B) Configurar os servers em `.mcp.json` no repositorio do projeto, usando `${VARIABLE}` para credenciais

C) Documentar as instrucoes de instalacao em um wiki e pedir para cada um seguir

D) Criar um script de setup que adiciona os servers ao config global de cada desenvolvedor

---

### Questao 23 (TS 2.5)

Um desenvolvedor precisa encontrar todos os arquivos que chamam uma funcao deprecada `processPayment()` e tambem localizar os arquivos de teste correspondentes. Qual e a sequencia correta de ferramentas?

A) Glob para `**/processPayment*` -> Read nos resultados

B) Grep para `processPayment` (encontra chamadores) -> Glob para arquivos de teste correspondentes (ex: `**/*.test.ts`)

C) Read em todos os arquivos do projeto -> buscar manualmente por `processPayment`

D) Grep para `processPayment` -> Grep para `test` nos mesmos arquivos

---

## PARTE 3: CLAUDE CODE CONFIGURATION & WORKFLOWS (10 questoes)

### Questao 24 (TS 3.1)

O Desenvolvedor A usa Claude Code e sempre recebe naming conventions corretas para a API. O Desenvolvedor B, que entrou no time semana passada e clonou o mesmo repositorio, recebe nomes inconsistentes. Ambos trabalham no mesmo repo. Qual e a causa mais provavel?

A) O Desenvolvedor B precisa rodar `/init` para gerar seu CLAUDE.md pessoal

B) As instrucoes de naming convention estao no CLAUDE.md de nivel usuario (~/.claude/CLAUDE.md) do Dev A, que nao e versionado nem compartilhado

C) O Desenvolvedor B esta usando um modelo diferente (Haiku vs Sonnet)

D) O cache de contexto do Desenvolvedor B ainda nao indexou o projeto completo

---

### Questao 25 (TS 3.1)

Qual nivel de CLAUDE.md e versionado no Git e compartilhado com todo o time?

A) User-level (`~/.claude/CLAUDE.md`)

B) Project-level (`.claude/CLAUDE.md` ou `CLAUDE.md` na raiz)

C) Local (`.claude/CLAUDE.local.md`)

D) Managed (`/etc/claude-code/CLAUDE.md`)

---

### Questao 26 (TS 3.2)

Uma equipe precisa de um comando `/review` disponivel para todos, e um desenvolvedor quer um `/brainstorm` pessoal que gera output verboso. Onde cada um deve ser configurado?

A) Ambos em `.claude/commands/` para consistencia

B) `/review` em `.claude/skills/` com `context: fork` e `/brainstorm` em `~/.claude/skills/`

C) `/review` em `.claude/skills/` (compartilhado) e `/brainstorm` em `~/.claude/skills/` (pessoal) com `context: fork`

D) `/review` em `CLAUDE.md` como procedimento e `/brainstorm` como skill

---

### Questao 27 (TS 3.3)

Um codebase tem arquivos de teste co-locados com arquivos de codigo em 50+ diretorios. A equipe quer que todos os testes sigam as mesmas convencoes. Qual e a melhor abordagem?

A) Criar um CLAUDE.md em cada um dos 50+ diretorios com as regras de teste

B) Criar uma regra path-specific em `.claude/rules/testing.md` com `paths: ["**/*.test.tsx"]`

C) Colocar todas as regras de teste no CLAUDE.md raiz do projeto

D) Criar uma skill `/test-conventions` que o desenvolvedor invoca ao editar testes

---

### Questao 28 (TS 3.4)

Classifique cada tarefa como Plan Mode ou Execucao Direta:
1. Reestruturar um monolito em microservicos
2. Corrigir null pointer exception em uma funcao
3. Migrar de log4j para slog em 30+ arquivos

A) 1: Plan, 2: Direct, 3: Plan

B) 1: Plan, 2: Plan, 3: Direct

C) 1: Direct, 2: Direct, 3: Plan

D) 1: Plan, 2: Direct, 3: Direct

---

### Questao 29 (TS 3.4)

Quando e mais apropriado usar o subagente Explore?

A) Para implementar mudancas rapidas em um unico arquivo

B) Para isolar output verboso de descoberta e retornar resumos ao contexto principal

C) Para executar comandos de terminal em background

D) Para criar branches Git isoladas

---

### Questao 30 (TS 3.5)

Um desenvolvedor descreve uma transformacao de codigo em prosa, mas Claude interpreta de forma diferente a cada vez. Qual tecnica resolver primeiro?

A) Adicionar mais detalhes a descricao em prosa com restricoes adicionais

B) Fornecer 2-3 exemplos concretos de input/output mostrando a transformacao esperada

C) Usar Plan Mode para que Claude pergunte antes de implementar

D) Aumentar o numero de tokens de thinking para raciocinio mais profundo

---

### Questao 31 (TS 3.5)

Quando voce deve enviar feedback em uma unica mensagem vs iteracoes sequenciais?

A) Sempre use mensagem unica para eficiencia

B) Mensagem unica quando as correcoes interagem entre si; sequencial quando sao independentes

C) Sempre use iteracoes sequenciais para melhor tracking

D) Use mensagem unica apenas quando ha menos de 3 correcoes

---

### Questao 32 (TS 3.6)

Um pipeline CI executa `claude "Analyze this PR"` e o job fica pendurado indefinidamente. Os logs mostram Claude esperando por input. Qual e a correcao?

A) Adicionar `--timeout 300` para limitar o tempo de execucao

B) Usar a flag `-p` para rodar em modo nao-interativo: `claude -p "Analyze this PR"`

C) Redirecionar stdin de /dev/null: `claude "Analyze this PR" < /dev/null`

D) Configurar `CLAUDE_CI_MODE=true` como variavel de ambiente

---

### Questao 33 (TS 3.6)

Para maximizar a qualidade de code review em CI, qual abordagem e mais eficaz?

A) Usar a mesma sessao Claude que gerou o codigo para revisar suas mudancas

B) Usar uma instancia independente de review que nao tem contexto da sessao de geracao

C) Rodar a review em batch mode para economizar custos

D) Configurar extended thinking com tokens maximos para revisao mais profunda

---

## PARTE 4: PROMPT ENGINEERING & STRUCTURED OUTPUT (10 questoes)

### Questao 34 (TS 4.1)

Uma ferramenta de analise estatica com Claude produz muitos falsos positivos, especialmente em comentarios de estilo. Os desenvolvedores comecam a ignorar TODOS os alertas, incluindo bugs reais. Qual e a melhor acao imediata?

A) Adicionar "seja mais conservador" ao prompt e aumentar o threshold de confianca

B) Desabilitar temporariamente as categorias com alto falso positivo enquanto refina os prompts dessas categorias

C) Adicionar um filtro pos-processamento que remove alertas de baixa confianca

D) Mudar para um modelo maior que produz menos falsos positivos

---

### Questao 35 (TS 4.1)

Qual e a melhor forma de calibrar severidade em findings de code review?

A) Instruir o modelo a "usar bom julgamento para classificar severidade"

B) Definir criterios explicitos de severidade com exemplos de CODIGO concretos para cada nivel

C) Usar um modelo separado para classificar a severidade das findings

D) Permitir que o modelo use uma escala numerica de 1-10

---

### Questao 36 (TS 4.2)

Apos adicionar instrucoes detalhadas, um pipeline de extracao de dados ainda produz resultados inconsistentes: as vezes extrai campos corretamente, as vezes retorna null para informacoes que claramente existem no documento. Qual tecnica e mais provavel de resolver?

A) Aumentar a temperatura do modelo para mais criatividade na extracao

B) Adicionar 2-4 exemplos few-shot mostrando extracao correta de documentos com formatos variados, incluindo raciocinio para casos ambiguos

C) Mudar para Opus para maior capacidade de compreensao

D) Implementar retry automatico para cada campo null

---

### Questao 37 (TS 4.3)

Qual abordagem garante que o output de um agente esteja sempre em JSON valido?

A) Instruir o modelo no prompt: "Sempre retorne JSON valido, sem texto adicional"

B) Usar `tool_use` com JSON schema definido, que elimina erros de sintaxe por construcao

C) Validar o output com um parser JSON e rejeitar respostas malformadas

D) Usar regex para extrair JSON de qualquer resposta do modelo

---

### Questao 38 (TS 4.3)

Um schema de extracao tem campos obrigatorios para "total da fatura" e "data de vencimento". Quando o documento fonte nao contem data de vencimento, o modelo inventa uma data plausivel. Qual e a correcao?

A) Adicionar instrucoes: "nunca invente informacoes ausentes no documento"

B) Tornar o campo "data de vencimento" nullable/opcional no schema, e adicionar um enum value "unclear" para campos ambiguos

C) Adicionar um campo de confianca ao lado de cada campo extraido

D) Implementar validacao pos-extracao que verifica cada campo contra o documento original

---

### Questao 39 (TS 4.4)

Um loop de validacao-retry detecta que um campo "total" extraido nao bate com a soma dos itens. A re-tentativa com feedback de erro corrige o problema. Em qual outro cenario essa abordagem NAO seria eficaz?

A) Quando o formato do output esta errado (JSON mal-formatado)

B) Quando valores estao nos campos errados (cidade no campo de estado)

C) Quando a informacao genuinamente nao existe no documento fonte

D) Quando ha erros de arredondamento em calculos

---

### Questao 40 (TS 4.5)

Um gerente propoe migrar TODOS os workflows de Claude para a Message Batches API para economizar 50%. Qual e o problema com essa abordagem?

A) A Batches API nao suporta tool_use, entao nenhum workflow com ferramentas funcionaria

B) Workflows bloqueantes como verificacoes pre-merge ficam com SLA de ate 24h, tornando-os inutilizaveis para devs que esperam resultados

C) A Batches API tem limite de 100 requests por batch

D) A economia de 50% so se aplica a requests acima de 10k tokens

---

### Questao 41 (TS 4.5)

Como voce lida com falhas parciais em um batch de 500 documentos processados pela Batches API?

A) Reprocessar todo o batch de 500 documentos

B) Identificar documentos falhos pelo `custom_id`, analisar o tipo de falha, e reenviar apenas as falhas com modificacoes (ex: chunking de documentos oversized)

C) Ignorar as falhas e trabalhar com os resultados parciais

D) Dividir o batch em lotes menores de 50 e reprocessar cada lote

---

### Questao 42 (TS 4.6)

Por que uma instancia independente de Claude e mais eficaz para code review do que a mesma sessao que gerou o codigo?

A) Uma instancia independente tem mais tokens disponiveis no contexto

B) A instancia que gerou o codigo retém contexto de raciocinio que a torna menos provavel de questionar suas proprias decisoes

C) O modelo tem um vies de confirmacao hard-coded que afeta sessoes longas

D) A instancia independente usa um modelo diferente otimizado para review

---

### Questao 43 (TS 4.6)

Para revisao de um PR com 20 arquivos, qual arquitetura maximiza a qualidade?

A) Single-pass: enviar todos os 20 arquivos em um unico prompt

B) Multi-pass: analise local por arquivo (catches bugs locais) + pass de integracao cross-file separado (catches data flow issues)

C) Priorizar e revisar apenas os 5 arquivos mais criticos

D) Usar 20 agentes paralelos, um por arquivo, com resultados agregados

---

## PARTE 5: CONTEXT MANAGEMENT & RELIABILITY (7 questoes)

### Questao 44 (TS 5.1)

Um agente de suporte ao cliente esta em sua 15a mensagem. Ao consultar os detalhes do caso, o agente refere-se a "um reembolso recente" ao inves de "$247.83 para o pedido #8891 de 3 de marco". O que aconteceu?

A) O modelo tem um limite de retencao de detalhes apos 10 mensagens

B) A sumarizacao progressiva do historico comprimiu dados transacionais (valores, datas, IDs) em resumos vagos

C) O modelo priorizou a privacidade do cliente e redatou informacoes sensiveiis

D) O contexto da conversa excedeu o limite de tokens e foi truncado

---

### Questao 45 (TS 5.1)

Qual e a solucao para preservar dados transacionais em conversas longas?

A) Aumentar o tamanho da janela de contexto

B) Extrair fatos transacionais em um bloco persistente "case facts" incluido em todo prompt, nunca sumarizado

C) Repetir os dados importantes a cada 5 mensagens

D) Usar extended thinking para o modelo lembrar mais detalhes

---

### Questao 46 (TS 5.2)

Um cliente frustrado liga reclamando de um pedido atrasado. O agente identifica que pode resolver oferecendo rastreamento atualizado e credito de frete. Qual e a acao correta?

A) Escalar imediatamente para um humano porque o cliente esta frustrado

B) Reconhecer a frustracao, oferecer a resolucao (rastreamento + credito), e so escalar se o cliente pedir explicitamente um humano

C) Analisar o nivel de sentimento e escalar se estiver acima do threshold de frustracaoo

D) Transferir para um agente especializado em clientes insatisfeitos

---

### Questao 47 (TS 5.2)

Quais sao os TRES gatilhos validos para escalacao a um humano?

A) Sentimento negativo, confianca baixa do modelo, multiplas tentativas falhas

B) Pedido explicito do cliente, gap de politica/excecao, incapacidade de fazer progresso

C) Valor alto da transacao, cliente VIP, horario fora do expediente

D) Timeout do sistema, erro de ferramenta, resposta longa

---

### Questao 48 (TS 5.3)

Um subagente encontra um timeout ao consultar uma API. Qual anti-pattern deve ser EVITADO?

A) Propagar o erro com contexto estruturado e resultados parciais

B) Retornar resultado vazio marcado como sucesso (supressao silenciosa)

C) Tentar recuperacao local com retry antes de propagar

D) Incluir abordagens alternativas na propagacao do erro

---

### Questao 49 (TS 5.5)

Uma pipeline de extracao de dados mostra 97% de acuracia geral. Porem, um auditor descobre que faturas internacionais tem 40% de erro. O que deu errado na validacao?

A) O conjunto de teste era muito pequeno

B) A metrica agregada escondeu taxas de erro altas em tipos especificos de documento — validacao deveria ser estratificada por tipo de documento E segmento de campo

C) O modelo precisa de fine-tuning para faturas internacionais

D) Os 3% de erro estao concentrados em documentos corrompidos

---

### Questao 50 (TS 5.6)

Duas fontes crediveis reportam estatisticas diferentes sobre o mesmo topico. Qual e o tratamento correto?

A) Selecionar a fonte mais recente como a mais precisa

B) Calcular a media dos dois valores

C) Anotar ambos os valores com atribuicao de fonte e datas, deixando o consumidor decidir

D) Descartar ambas as fontes e buscar uma terceira para desempatar

---

# GABARITO

> **ATENCAO**: Nao leia o gabarito antes de completar todas as 50 questoes!

<details>
<summary>Clique para revelar o gabarito</summary>

## Respostas e Explicacoes

### Parte 1: Arquitetura Agentica & Orquestracao

**Q1: B** - O codigo verifica `response.content[0].type == "text"` mas o modelo pode retornar texto E tool_use no mesmo response. O correto e usar `stop_reason`. A) Prompt mais detalhado nao resolve bug de logica. C) Caps de iteracao sao o anti-pattern #2. D) Parsing NL e o anti-pattern #1.

**Q2: C** - `stop_reason` e o unico mecanismo confiavel. A) Falha porque content pode ter texto + tool_use. B) Cap arbitrario e anti-pattern. D) Parsing NL e anti-pattern.

**Q3: C** - A decomposicao do coordinator esta estreita. Sempre trace falhas de cobertura ate a origem. A) Mais fontes nao ajuda se o coordinator nao pede. B) Sintese nao filtra, apenas agrega. D) Subagentes nao compartilham cache.

**Q4: C** - Toda comunicacao flui pelo coordinator. Ele inclui dados do sub-A no prompt do sub-B. A) DB compartilhado viola isolamento. B) Comunicacao direta viola hub-and-spoke. D) Nao existem variaveis globais.

**Q5: B** - Context passing sem metadados estruturados causa perda de atribuicao. A) O problema nao e o prompt de sintese, e os dados que ele recebe. C) Formato academico nao e necessario. D) Modelo maior nao resolve falta de metadados.

**Q6: B** - Spawning paralelo via multiplas Task calls em um response reduz latencia. A) Sequencial com timeout nao paraleliza. C) Consolidar viola principio de escopo. D) Filas adicionam complexidade sem paralelizar.

**Q7: B** - Stakes financeiros = enforcement programatico (hook). A) Prompt-based para high-stakes e anti-pattern (falha em 12% dos casos). C) Routing classifier e over-engineering. D) Auto-avaliacao e probabilistica.

**Q8: B** - Resumo auto-contido porque o humano NAO tem acesso ao transcript. A) Transcript inteiro e redundante e pesado. C) Informacao insuficiente. D) Logs de ferramentas nao sao uteis para o atendente.

**Q9: B** - PostToolUse hook garante normalizacao deterministica. A) Prompt-based e probabilistico. C) Wrappers precisam de manutencao por ferramenta. D) Few-shot nao garante 100%.

**Q10: C** - Hooks para regras onde uma unica falha causa dano financeiro/legal. A) Hooks nao sao sempre superiores (overhead desnecessario para soft rules). B) Preferencias de estilo = prompt. D) Escalacao para hooks nao deve ser reativa.

**Q11: C** - Diluicao de atencao em single-pass. Multi-pass resolve: per-file + cross-file. A) Conhecimento nao e o problema. B) PRs menores nao resolve o problema do agente. D) Prompt mais longo piora a diluicao.

**Q12: B** - Legacy codebase sem testes requer decomposicao adaptativa — mapear, priorizar, adaptar. A) Pipeline fixo em ordem alfabetica ignora prioridade. C) Paralelo total ignora dependencias. D) Ultimos 30 dias nao cobre o legado.

**Q13: D** - Tool results stale tornam resume unreliable. Fresh start com summary injection e mais confiavel. A) Resume com informacao de mudancas pode funcionar mas e menos confiavel que D. B) Re-ler tudo desperica contexto. C) Fork e para abordagens divergentes, nao para contexto stale.

**Q14: B** - fork_session cria branches independentes de uma baseline compartilhada. A) Pausa longa = resume ou fresh start. C) Arquivos modificados = fresh start com summary. D) Contexto excedido = /compact ou fresh start.

### Parte 2: Tool Design & MCP Integration

**Q15: B** - Descricoes melhores sao o fix de menor esforco e maior impacto. A) Few-shot trata sintoma, nao causa. C) Consolidacao e excesso de esforco. D) Routing classifier e over-engineering.

**Q16: B** - Ferramentas especificas com contratos definidos e descricoes que delimitam escopo. A) Ferramentas genericas causam confusao. C) Deduplicacao e patch, nao solucao. D) Priorizacao numerica nao e como LLMs selecionam.

**Q17: B** - Confusao entre empty result (conta nao existe) e access failure. A) Retry com backoff nao ajuda se nao ha falha. C) Parametros nao resolvem conta inexistente. D) Timeout nao causaria array vazio.

**Q18: B** - Recuperacao local primeiro, propagacao estruturada se falhar. A) Terminar pipeline desperica parciais. C) Supressao silenciosa e anti-pattern. D) Continuar sem dados pode causar resultados incorretos.

**Q19: B** - Scoped tool para 85% dos casos simples evita roundtrips. A) Aumentar timeout nao reduz latencia. C) Consolidar viola principio de escopo. D) Cache adiciona complexidade para o caso errado.

**Q20: B** - 4-5 tools por agente, distribuir entre subagentes. A) 22 descricoes melhores ainda sao 22 opcoes. C) ML classifier e over-engineering. D) Forced tool_choice nao escala.

**Q21: B** - Community servers primeiro, custom build so quando necessario. A) Custom build e esforco desnecessario se community resolve. C/D) Sem MCP perde integracao padrao.

**Q22: B** - `.mcp.json` no repo com env vars para credenciais. A) Manual nao escala. C) Wiki nao garante consistencia. D) Script global e fragil.

**Q23: B** - Grep busca conteudo (encontra chamadores), Glob busca paths (encontra test files). A) Glob nao busca conteudo. C) Read em tudo mata o contexto. D) Grep para "test" no mesmo arquivo nao encontra test files separados.

### Parte 3: Claude Code Configuration & Workflows

**Q24: B** - User-level nao e versionado nem compartilhado. Dev B clonou o repo mas nao tem o ~/.claude do Dev A. A) /init nao resolve regras que nao existem no projeto. C) Modelo diferente causa diferenca de qualidade, nao de convencao. D) Nao existe "cache de contexto" que indexa projetos.

**Q25: B** - Project-level e o unico versionado e compartilhado. A) User-level e pessoal. C) Local e gitignored. D) Managed e da organizacao, nao do Git.

**Q26: C** - /review compartilhado em .claude/skills/, /brainstorm pessoal em ~/.claude/skills/ com context: fork. A) Falta separacao pessoal. B) /review nao precisa de fork. D) CLAUDE.md nao e para procedimentos on-demand.

**Q27: B** - Path-specific rules com glob cobrem todos os test files em todos os diretorios. A) 50+ CLAUDE.md e inviavel. C) Root CLAUDE.md carrega sempre, desperdicando tokens. D) Skill e on-demand, nao automatica.

**Q28: A** - Monolito->microservicos=Plan, null pointer=Direct, migracao 30 files=Plan. B) Null pointer nao precisa de Plan. C) Monolito precisa de Plan. D) Migracao 30 files precisa de Plan.

**Q29: B** - Explore isola output verboso e retorna resumos. A) Explore e read-only. C) Explore nao executa comandos. D) Explore nao cria branches.

**Q30: B** - Exemplos concretos de input/output > descricoes em prosa para consistencia. A) Mais prosa nao resolve inconsistencia. C) Plan Mode e para investigacao, nao transformacao. D) Thinking tokens nao resolvem interpretacao inconsistente.

**Q31: B** - Unica quando interagem; sequencial quando independentes. A/C) Nem sempre uma nem outra. D) Numero de correcoes nao e o criterio.

**Q32: B** - Flag `-p` para modo nao-interativo. MEMORIZE ISSO. A) Timeout nao resolve o hang. C) /dev/null nao e a solucao oficial. D) CLAUDE_CI_MODE nao existe.

**Q33: B** - Instancia independente sem contexto da geracao detecta mais issues. A) Auto-review na mesma sessao e menos eficaz. C) Batch tem ate 24h de latencia. D) Thinking tokens nao substituem instancia independente.

### Parte 4: Prompt Engineering & Structured Output

**Q34: B** - Desabilitar categorias com alto FP restaura confianca enquanto refina prompts. A) "Seja conservador" e vago e ineficaz. C) Filtro pos-processamento e patch. D) Modelo maior nao garante menos FP.

**Q35: B** - Exemplos de CODIGO concretos por nivel de severidade. A) "Bom julgamento" e vago. C) Modelo separado e over-engineering. D) Escala numerica sem exemplos e inconsistente.

**Q36: B** - Few-shot para documentos variados resolve inconsistencia de extracao. A) Temperatura nao ajuda extracao. C) Modelo maior nao resolve inconsistencia de formato. D) Retry para null nao funciona se o problema e interpretacao.

**Q37: B** - tool_use com JSON schema elimina erros de sintaxe por construcao. A) Instrucoes no prompt nao garantem. C) Validacao detecta mas nao previne. D) Regex e fragil.

**Q38: B** - Campos nullable previnem fabricacao quando dados estao ausentes. A) Instrucoes nao garantem 100%. C) Confianca nao previne fabricacao. D) Validacao detecta mas nao previne.

**Q39: C** - Retry com feedback NAO funciona quando a informacao genuinamente nao existe no documento. A) Formato errado = eficaz. B) Campos errados = eficaz. D) Arredondamento = eficaz.

**Q40: B** - Batch API tem ate 24h de latencia, inutilizavel para workflows bloqueantes como pre-merge. A) Batches suporta tool_use (single-turn). C) Nao ha limite de 100. D) Economia se aplica a qualquer tamanho.

**Q41: B** - Identificar falhas por custom_id, analisar, reenviar apenas falhas. A) Reprocessar tudo e desperdicio. C) Ignorar falhas causa gaps. D) Lotes menores nao resolve a causa.

**Q42: B** - Contexto de raciocinio retido faz a instancia nao questionar suas decisoes. A) Tokens disponiveis nao sao o fator. C) Nao existe bias hard-coded. D) Nao usa modelo diferente.

**Q43: B** - Multi-pass: per-file local + cross-file integration. A) Single-pass causa diluicao. C) Priorizar perde bugs nos 15 restantes. D) 20 agentes paralelos perde cross-file issues.

### Parte 5: Context Management & Reliability

**Q44: B** - Sumarizacao progressiva comprimiu dados transacionais. A) Nao existe limite de 10 mensagens. C) Redacao de privacidade nao acontece sem instrucao. D) Truncamento mostraria mensagens ausentes.

**Q45: B** - Bloco "case facts" persistente, nunca sumarizado. A) Janela maior adia o problema. C) Repeticao desperica tokens. D) Thinking nao preserva historico.

**Q46: B** - Resolver primeiro, escalar so se cliente pedir humano. A) Frustracao nao e criterio de escalacao. C) Sentiment analysis e trigger invalido. D) Agente especializado nao e necessario para caso resolvivel.

**Q47: B** - Pedido explicito, gap de politica, sem progresso. A) Sentimento e confianca sao invalidos. C) Valor/VIP/horario nao sao triggers. D) Timeout/erro sao erros tecnicos, nao triggers de escalacao.

**Q48: B** - Supressao silenciosa (retornar vazio como sucesso) e o anti-pattern. A/C/D sao praticas corretas.

**Q49: B** - Metrica agregada esconde erros em tipos especificos. Validar por tipo + segmento. A) Tamanho do teste nao e o problema se 97% parece bom. C) Fine-tuning e over-engineering. D) Documentos corrompidos nao explicam 40% em internacionais.

**Q50: C** - Anotar ambos com atribuicao. A) Mais recente nao e necessariamente mais preciso. B) Media nao faz sentido para estatisticas. D) Terceira fonte e desperdicio.

---

## Tabela de Pontuacao

| Faixa | Score | Status |
|-------|-------|--------|
| 45-50 | 900-1000 | Excelente — dominio completo |
| 40-44 | 800-880 | Aprovado com folga |
| 36-39 | 720-780 | Aprovado — revise areas fracas |
| 30-35 | 600-700 | Reprovado — foco nos dominios mais fracos |
| < 30 | < 600 | Refaca os modulos antes de tentar novamente |

### Analise por Dominio

Anote quantas acertou em cada parte:

| Parte | Questoes | Acertos | % | Status |
|-------|----------|---------|---|--------|
| D1: Agentica | Q1-Q14 (14) | __/14 | __% | |
| D2: Tools/MCP | Q15-Q23 (9) | __/9 | __% | |
| D3: Config | Q24-Q33 (10) | __/10 | __% | |
| D4: Prompt Eng | Q34-Q43 (10) | __/10 | __% | |
| D5: Context | Q44-Q50 (7) | __/7 | __% | |
| **TOTAL** | **50** | **__/50** | **__% ** | |

Se acertou menos de 70% em qualquer dominio, volte e refaca os modulos daquele dominio.

</details>

---

> *"O objetivo nao e o certificado. E construir sistemas que funcionam em producao. Agora voce sabe o que precisa saber."*
