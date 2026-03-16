# Simulado - Dominio 1: Arquitetura Agentica & Orquestracao

> **10 questoes** | **Para passar: 8+/10** | **Cobertura: Task Statements 1.1 a 1.7**
>
> Abaixo de 8: revise os task statements onde errou antes de avancar.

---

## Instrucoes

- Cada questao apresenta um cenario realista de producao
- Escolha a UNICA resposta correta entre as 4 opcoes
- Anote suas respostas antes de consultar o gabarito
- O gabarito com explicacoes detalhadas esta no final

---

## Questao 1 — Customer Support Agent (TS 1.1)

Uma fintech implementa um agente de suporte ao cliente usando o Agent SDK. O agente processa pedidos de reembolso: verifica elegibilidade, calcula o valor, e executa o reembolso. A equipe precisa garantir que o agente PARE de processar quando o reembolso for executado com sucesso (ou quando determinar que o cliente nao e elegivel), e nao continue fazendo tool calls desnecessarias.

Qual mecanismo deve ser usado para determinar quando o agente deve parar?

A) Configurar um limite maximo de 5 tool calls por sessao. Se o agente atingir 5 calls, ele para automaticamente.

B) Incluir no system prompt: "Quando voce completar o reembolso, diga CONCLUIDO para encerrar." O orquestrador monitora a resposta por essa palavra-chave.

C) Usar o `stop_reason` retornado pela API. Quando o modelo retorna `end_turn` em vez de `tool_use`, o loop agentico encerra naturalmente.

D) Implementar um timer de 30 segundos. Se o agente nao fizer uma nova tool call em 30 segundos, considerar a tarefa concluida.

---

## Questao 2 — Multi-Agent Research System (TS 1.2)

Uma empresa de consultoria implementa um sistema multi-agente para pesquisa de mercado. O coordinator despacha subagentes para diferentes fontes: um analisa relatorios financeiros, outro analisa redes sociais, e um terceiro analisa patentes. O agente de sintese recebe os resultados e produz o relatorio final. Na revisao, o CTO nota que o relatorio final faz afirmacoes como "segundo analise de sentimento nas redes sociais, o produto tem 78% de aprovacao" mas sem indicar QUAL rede social, QUAL periodo, ou QUANTOS posts foram analisados.

Qual e a causa raiz mais provavel?

A) O agente de sintese nao recebeu instrucoes para incluir fontes. Solucao: adicionar ao prompt do sintetizador "sempre cite suas fontes."

B) O coordinator esta passando os resultados dos subagentes como texto nao estruturado, e o agente de sintese perde metadados de fonte durante a consolidacao. Solucao: subagentes devem retornar resultados em formato estruturado com campos obrigatorios de source, date_range, e sample_size.

C) Os subagentes compartilham memoria com o sintetizador, e os metadados estao sendo sobrescritos. Solucao: isolar a memoria de cada subagente.

D) A janela de contexto do agente de sintese e muito pequena para conter todos os resultados com metadados. Solucao: usar um modelo com janela de contexto maior.

---

## Questao 3 — Agentic Loop com Stale Tool Results (TS 1.1)

Um agente de CI/CD executa em um agentic loop: le o codigo, roda testes, analisa falhas, e sugere fixes. Apos o agente sugerir um fix e o desenvolvedor aceitar, o agente continua no loop e le o codigo novamente. Porem, o agente referencia o codigo ANTIGO (pre-fix) na analise subsequente e sugere o MESMO fix novamente.

Qual e a causa raiz?

A) O agente nao tem acesso a ferramenta de leitura de arquivos. Solucao: garantir que a ferramenta Read esta disponivel.

B) O agentic loop nao esta re-executando a tool call de leitura apos o fix. O agente esta raciocinando sobre o tool result da leitura anterior, que agora esta stale. Solucao: garantir que o loop re-execute tools de leitura apos modificacoes.

C) O modelo tem um bug de cache. Solucao: limpar o cache do modelo entre iteracoes do loop.

D) O system prompt esta instruindo o agente a nao re-ler arquivos para economizar tokens. Solucao: remover essa instrucao.

---

## Questao 4 — Subagent Context Isolation (TS 1.3)

Um sistema multi-agente para code review tem um coordinator que despacha subagentes para analisar diferentes aspectos: seguranca, performance e style. O subagente de seguranca encontra uma vulnerabilidade critica de SQL injection. O subagente de performance, rodando em paralelo, sugere otimizar a MESMA query com prepared statements (o que coincidentemente corrigiria o SQL injection, mas sem mencionar o aspecto de seguranca).

O coordinator recebe ambos os resultados e precisa evitar duplicacao. Qual afirmacao sobre a arquitetura e correta?

A) Os subagentes deveriam compartilhar memoria para que o de performance soubesse que o de seguranca ja encontrou o SQL injection e pudesse referenciar o finding.

B) O coordinator deve esperar o subagente de seguranca terminar antes de despachar o de performance, para que o de performance ja saiba dos findings de seguranca.

C) Os subagentes operam com contexto isolado por design. O coordinator e responsavel por receber ambos os resultados e fazer a deduplicacao/correlacao na fase de sintese.

D) Cada subagente deveria ter acesso a uma ferramenta compartilhada de "findings registry" onde registra discoveries em tempo real para os outros verem.

---

## Questao 5 — Workflow Enforcement: Prompt vs. Programatic (TS 1.4)

Uma healthtech implementa um agente que processa prescricoes medicas. O fluxo requer: (1) verificar identidade do medico, (2) validar a prescricao contra interacoes medicamentosas, (3) submeter para farmacia. A equipe quer garantir que o passo 2 NUNCA seja pulado, pois pular a verificacao de interacoes pode causar danos ao paciente.

Qual abordagem de enforcement e correta?

A) Incluir no system prompt: "VOCE DEVE SEMPRE verificar interacoes medicamentosas antes de submeter qualquer prescricao. Isto e critico para seguranca do paciente."

B) Implementar enforcement programatico: um gate no codigo do orquestrador que verifica se o resultado da tool de interacoes medicamentosas foi recebido antes de permitir a chamada da tool de submissao a farmacia.

C) Usar few-shot examples no prompt mostrando 3 casos onde o agente corretamente verifica interacoes antes de submeter.

D) Configurar o agente com `tool_choice: "required"` para a ferramenta de verificacao de interacoes, forcando o modelo a usa-la em toda iteracao.

---

## Questao 6 — Agent SDK Hooks (TS 1.5)

Um agente de customer support pode emitir reembolsos. A politica da empresa diz que reembolsos acima de R$500 requerem aprovacao de um supervisor. A equipe quer implementar essa regra de forma que NENHUM reembolso acima de R$500 seja emitido sem aprovacao, mesmo que o modelo "decida" que o caso e urgente.

Qual implementacao e correta?

A) Adicionar ao system prompt: "Para reembolsos acima de R$500, voce DEVE solicitar aprovacao do supervisor antes de processar. Nao faca excecoes, mesmo em casos urgentes."

B) Implementar um hook `PostToolUse` que intercepta chamadas a ferramenta `process_refund`. Se o valor > R$500, o hook bloqueia a execucao e redireciona para fila de aprovacao do supervisor, independente do que o modelo decidiu.

C) Implementar um hook `PostToolUse` que, quando detecta reembolso > R$500, adiciona uma mensagem ao contexto lembrando o modelo de pedir aprovacao na proxima iteracao.

D) Criar duas ferramentas separadas: `process_refund_under_500` e `process_refund_over_500`. A segunda ferramenta internamente requer aprovacao.

---

## Questao 7 — Code Review com Inconsistencia (TS 1.6)

Um agente de code review recebe um PR com 14 arquivos. O relatorio produzido tem os seguintes problemas: (1) os primeiros 5 arquivos recebem feedback com 3-4 findings cada, (2) os arquivos 6-10 recebem 1 finding generico cada, (3) os arquivos 11-14 recebem "LGTM" sem detalhes, e (4) o pattern `async/await sem error handling` e marcado como critical no arquivo 2 mas ignorado nos arquivos 8 e 13 que tem o mesmo pattern.

O arquiteto precisa redesenhar o sistema. Qual abordagem resolve TODOS os problemas listados?

A) Aumentar a janela de contexto do modelo e incluir instrucoes mais detalhadas sobre criterios de review para garantir profundidade uniforme.

B) Implementar arquitetura multi-pass: passada 1 analisa cada arquivo individualmente com criterios fixos, passada 2 faz integracao cross-file verificando consistencia, passada 3 sintetiza relatorio final.

C) Dividir os 14 arquivos em 2 batches de 7 e processar cada batch em single-pass separado.

D) Usar decomposicao dinamica adaptativa onde o agente decide quantos arquivos analisar por passada baseado na complexidade de cada um.

---

## Questao 8 — Decomposicao para Investigacao (TS 1.6)

Uma equipe de SRE implementa um agente para investigacao de incidentes. O primeiro incidente e: "API de checkout retornando 500 intermitente desde 14:00. Deploy mais recente foi as 10:00. Metricas de CPU e memoria normais." O agente precisa investigar, e o caminho de investigacao depende do que encontrar em cada etapa.

Qual estrategia de decomposicao e mais adequada?

A) Pipeline fixo com 5 etapas: (1) verificar logs de aplicacao, (2) verificar banco de dados, (3) verificar rede, (4) verificar dependencias externas, (5) gerar relatorio. Ordem fixa garante cobertura completa.

B) Decomposicao dinamica adaptativa: comecar por logs de aplicacao (erro 500 e a pista mais direta), e gerar proximas subtarefas baseado no que encontrar. Se logs mostram timeout de DB, investigar DB. Se mostram erro de dependencia, investigar dependencia.

C) Multi-pass: primeira passada faz scan superficial de todos os componentes, segunda passada investiga com profundidade os que mostraram anomalias.

D) Single-pass com prompt abrangente listando todos os possiveis cenarios de falha (DB, rede, deploy, config, dependencia) para o agente avaliar simultaneamente.

---

## Questao 9 — CI/CD Pipeline Agent (TS 1.4, 1.5)

Uma equipe configura o Claude Code para rodar como reviewer automatico no CI/CD via GitHub Actions. O workflow e: a cada PR, o Claude analisa o codigo e posta comentarios. Na primeira execucao de teste, o job fica pendurado indefinidamente — nunca completa nem falha.

Qual e a causa mais provavel e a correcao?

A) O Claude esta em um agentic loop infinito porque o PR tem muitos arquivos. Solucao: limitar o numero de arquivos por review.

B) O Claude esta esperando input interativo do usuario porque a flag `-p` (pipe mode) nao foi usada. Solucao: executar com `claude -p` para modo nao-interativo.

C) O GitHub Actions tem timeout muito longo configurado. Solucao: reduzir o timeout do job para 5 minutos.

D) O Claude nao tem permissao para acessar o repositorio. Solucao: configurar o token de acesso corretamente.

---

## Questao 10 — Session Management apos Mudancas (TS 1.7)

Um desenvolvedor trabalhou 4 horas com Claude Code refatorando um sistema de autenticacao. Ele pausou no final do dia. Durante a noite, o CI rodou e um hotfix foi mergeado que mudou 3 dos 8 arquivos que o desenvolvedor estava trabalhando (incluindo o arquivo principal `auth-service.ts`). Na manha seguinte, ele quer continuar.

Qual abordagem e mais adequada?

A) `--resume` da sessao anterior. 4 horas de contexto e valioso e o agente pode re-ler os 3 arquivos que mudaram.

B) `--resume` da sessao anterior, com uma mensagem inicial listando exatamente quais arquivos mudaram e o que mudou em cada um.

C) Fresh start com summary injection: nova sessao com resumo estruturado das decisoes e findings da sessao anterior, marcando explicitamente que `auth-service.ts` e outros 2 arquivos devem ser re-lidos pois mudaram.

D) Fork da sessao anterior para criar uma branch que incorpora o hotfix.

---

## Gabarito

<details>
<summary>Clique para ver as respostas e explicacoes detalhadas</summary>

### Questao 1 — Resposta: C

**Task Statement:** 1.1 (Agentic Loops)

**Por que C e correto:** O `stop_reason` da API e o mecanismo nativo e confiavel para determinar quando o modelo considera a tarefa concluida. Quando o modelo retorna `end_turn` (em vez de `tool_use`), significa que ele nao precisa de mais tool calls — o loop agentico encerra naturalmente. Isso e uma decisao do modelo baseada no progresso da tarefa.

**Por que os distratores estao errados:**
- **(A)** Limite arbitrario de tool calls e fragil. Algumas tarefas precisam de 3 calls, outras de 8. Um cap fixo pode interromper tarefas validas prematuramente ou nao interromper tarefas problematicas.
- **(B)** Parsing de linguagem natural para terminacao e nao confiavel. O modelo pode usar sinonimos ("Pronto", "Finalizado", "Tudo certo") ou incluir "CONCLUIDO" em um contexto que nao significa terminacao.
- **(D)** Timer nao distingue entre "agente pensando" e "tarefa concluida". Alem disso, latencia de API pode causar falsos positivos.

---

### Questao 2 — Resposta: B

**Task Statement:** 1.2 (Multi-Agent Orchestration)

**Por que B e correto:** O problema e perda de metadados durante a passagem de informacao entre subagentes e sintetizador. Quando subagentes retornam resultados como texto livre, o agente de sintese extrai os dados mas perde metadados como fonte, periodo e tamanho da amostra. Resultados estruturados com campos obrigatorios (source, date_range, sample_size) forcam a preservacao desses metadados.

**Por que os distratores estao errados:**
- **(A)** Instrucoes no prompt do sintetizador nao resolvem se a informacao de fonte simplesmente nao esta presente nos resultados que ele recebe. Voce nao pode citar o que nao recebeu.
- **(C)** Subagentes NAO compartilham memoria em arquitetura hub-and-spoke — cada um tem contexto isolado. Isso e by design, nao um bug.
- **(D)** O problema nao e tamanho de janela — e formato de dados. Mesmo com janela infinita, texto nao estruturado perde metadados.

---

### Questao 3 — Resposta: B

**Task Statement:** 1.1 (Agentic Loops)

**Por que B e correto:** O agente esta no loop e faz uma nova iteracao, mas o tool result da leitura do arquivo ainda e da iteracao anterior (pre-fix). O agente raciocina sobre esse resultado stale e chega a mesma conclusao. O loop precisa garantir que tools de leitura sejam re-executadas apos qualquer modificacao.

**Por que os distratores estao errados:**
- **(A)** O agente claramente tem acesso a ferramenta Read (ele leu o arquivo na primeira iteracao). O problema nao e acesso, e re-execucao.
- **(C)** Nao existe "cache do modelo" no sentido descrito. O problema e tool result stale no contexto da conversa, nao cache de inferencia.
- **(D)** Inventa uma instrucao que provavelmente nao existe. O diagnostico correto e mecanico (tool results stale no loop), nao instrucional.

---

### Questao 4 — Resposta: C

**Task Statement:** 1.3 (Subagent Invocation)

**Por que C e correto:** Em arquitetura multi-agente correta (hub-and-spoke), subagentes operam com contexto isolado. Eles nao sabem o que os outros subagentes encontraram. A responsabilidade de receber, correlacionar e deduplicar findings e do coordinator/sintetizador. Isso e design, nao limitacao.

**Por que os distratores estao errados:**
- **(A)** Subagentes com memoria compartilhada violam o principio de isolamento de contexto. Isso cria acoplamento, race conditions e resultados imprevisiveis.
- **(B)** Executar subagentes sequencialmente (esperando um terminar para despachar o proximo) elimina o beneficio de paralelismo e nao escala. Alem disso, adiciona dependencia desnecessaria entre agentes com escopos diferentes.
- **(D)** Um "findings registry" compartilhado em tempo real e equivalente a memoria compartilhada — mesmo problema da opcao A com complexidade adicional de sincronizacao.

---

### Questao 5 — Resposta: B

**Task Statement:** 1.4 (Workflow Enforcement)

**Por que B e correto:** Regras de seguranca com impacto na saude do paciente requerem enforcement programatico — um gate no codigo que verifica deterministicamente se a pre-condicao foi satisfeita. O modelo nao pode pular um gate programatico, independente do que o prompt diga.

**Por que os distratores estao errados:**
- **(A)** Prompt-based enforcement para regras de seguranca critica e insuficiente. O modelo pode "decidir" que um caso urgente justifica pular a verificacao. Prompts sao orientacao, nao garantia.
- **(C)** Few-shot examples melhoram a consistencia mas nao garantem compliance. O modelo ainda pode nao seguir o pattern em um caso edge.
- **(D)** `tool_choice: "required"` forca o uso da tool em TODA iteracao, nao apenas quando necessario. Isso nao implementa a logica de prerequisito (verificar interacoes ANTES de submeter).

---

### Questao 6 — Resposta: B

**Task Statement:** 1.5 (Agent SDK Hooks)

**Por que B e correto:** Um hook `PostToolUse` que intercepta a tool call e bloqueia execucao quando valor > R$500 e enforcement deterministico. O hook opera no nivel programatico — nao importa o que o modelo "decidiu", o codigo impede a acao. Redirecionar para fila de aprovacao e o workflow correto para auditoria.

**Por que os distratores estao errados:**
- **(A)** System prompt para regras financeiras e insuficiente. O modelo pode racionalizar excecoes ("o cliente esta esperando ha 3 horas, vou aprovar excepcionalmente"). Prompts nao sao enforcement.
- **(C)** Um hook que apenas "lembra" o modelo nao e enforcement — e uma sugestao. O modelo pode ignorar a mensagem na proxima iteracao. Hooks para regras financeiras devem BLOQUEAR, nao sugerir.
- **(D)** Duas ferramentas separadas parecem razoavel, mas o modelo pode escolher `process_refund_under_500` com valor de R$600 e o sistema nao teria o gate. A validacao precisa estar na interceptacao da tool call, nao na selecao de ferramentas pelo modelo.

---

### Questao 7 — Resposta: B

**Task Statement:** 1.6 (Task Decomposition)

**Por que B e correto:** Os sintomas descritos sao classicos de diluicao de atencao em single-pass: (1) profundidade decrescente, (2) "LGTM" genericos nos ultimos arquivos, (3) criterios inconsistentes (mesmo pattern avaliado diferente em arquivos diferentes). Multi-pass resolve TODOS: passada local garante profundidade uniforme, passada cross-file garante consistencia de criterios, passada de sintese consolida.

**Por que os distratores estao errados:**
- **(A)** Janela de contexto maior nao resolve diluicao de atencao. O problema nao e espaco, e degradacao de consistencia sob carga de contexto. Instrucoes mais detalhadas tambem nao ajudam — o modelo nao ignora criterios, ele perde capacidade de aplica-los uniformemente.
- **(C)** Dois batches de 7 reduzem o problema mas nao eliminam. 7 arquivos por batch ainda pode causar inconsistencia. Alem disso, nao ha passada cross-file para garantir consistencia ENTRE os dois batches.
- **(D)** Decomposicao dinamica nao e adequada para code review com criterios predefinidos. O problema requer consistencia rigida (criterios fixos aplicados uniformemente), nao adaptabilidade.

---

### Questao 8 — Resposta: B

**Task Statement:** 1.6 (Task Decomposition)

**Por que B e correto:** Investigacao de incidentes e o caso classico de decomposicao dinamica. O caminho nao e previsivel — depende do que cada etapa revela. Se logs mostram timeout de DB, a proxima etapa e investigar DB. Se mostram erro de dependencia, a proxima etapa e investigar a dependencia. Pipeline fixo seguiria verificando componentes que ja foram descartados.

**Por que os distratores estao errados:**
- **(A)** Pipeline fixo com ordem fixa desperdicaria tempo verificando rede e dependencias externas mesmo apos descobrir que o problema e no banco. Alem disso, a "ordem fixa" assume que a sequencia e sempre a mesma, ignorando que a pista inicial direciona a investigacao.
- **(C)** Multi-pass (scan superficial + investigacao profunda) e para processamento de muitos itens com consistencia. Para investigacao, voce nao precisa "scanear todos os componentes" — voce segue as pistas.
- **(D)** Single-pass com todos os cenarios sofre de diluicao de atencao e nao permite que descobertas direcionem a investigacao. Avaliar "todos os possiveis cenarios de uma vez" nao e viavel para problemas complexos.

---

### Questao 9 — Resposta: B

**Task Statement:** 1.4, 1.5 (Workflow Enforcement, Hooks)

**Por que B e correto:** Quando Claude Code e executado sem a flag `-p` (pipe mode), ele entra em modo interativo e espera input do usuario via stdin. Em um job de CI/CD, nao ha usuario — entao o processo fica pendurado indefinidamente esperando input que nunca vem. A flag `-p` coloca o Claude em modo pipe/nao-interativo, onde ele processa o input e termina.

**Por que os distratores estao errados:**
- **(A)** Um agentic loop infinito eventualmente atingiria o timeout do job ou limites de API. O sintoma "fica pendurado" (nunca completa nem falha) e mais consistente com espera por input, nao loop infinito.
- **(C)** Reduzir timeout trataria o sintoma (job eventualmente morre) mas nao a causa raiz (falta de -p). O job continuaria pendurado e terminaria por timeout em vez de completar com resultado util.
- **(D)** Falta de permissao geraria erro imediato, nao job pendurado. O sintoma seria falha rapida com mensagem de acesso negado, nao espera indefinida.

---

### Questao 10 — Resposta: C

**Task Statement:** 1.7 (Session State and Resumption)

**Por que C e correto:** Com 3 de 8 arquivos alterados (incluindo o arquivo principal), os tool results da sessao anterior estao significativamente stale. Fresh start com summary injection preserva as decisoes e findings valiosos das 4 horas de trabalho, sem carregar tool results desatualizados que contaminariam o raciocinio. O agente re-le os arquivos relevantes com olhos frescos.

**Por que os distratores estao errados:**
- **(A)** Resume simples com re-leitura parece pragmatico, mas o raciocinio anterior (4 horas baseado nos arquivos antigos) ainda esta na janela de contexto e pode contaminar conclusoes novas. O agente pode dizer "como analisamos antes, a funcao X precisa de..." referenciando analise de codigo que nao existe mais.
- **(B)** Melhor que A (pelo menos informa as mudancas), mas o mesmo problema de contaminacao persiste. O raciocinio detalhado de 4 horas baseado nos arquivos antigos ainda influencia o modelo, mesmo sabendo que mudou. O exame tende a preferir fresh start como abordagem mais segura.
- **(D)** Fork e para explorar caminhos divergentes, nao para incorporar mudancas externas. Fazer fork de uma sessao com contexto stale apenas duplica o problema.

</details>

---

## Analise de Resultados

Apos corrigir suas respostas, identifique seus pontos fracos:

| Task Statement | Questoes | Meu Score |
|---------------|----------|-----------|
| 1.1 Agentic Loops | Q1, Q3 | __/2 |
| 1.2 Multi-Agent Orchestration | Q2 | __/1 |
| 1.3 Subagent Context | Q4 | __/1 |
| 1.4 Workflow Enforcement | Q5, Q9 | __/2 |
| 1.5 Agent SDK Hooks | Q6 | __/1 |
| 1.6 Task Decomposition | Q7, Q8 | __/2 |
| 1.7 Session Management | Q10 | __/1 |
| **TOTAL** | | **__/10** |

### Interpretacao:

- **8-10/10:** Voce domina o Dominio 1. Avance para o Dominio 2.
- **6-7/10:** Revise os task statements onde errou. Refaca os labs dos modulos correspondentes.
- **Abaixo de 6:** Releia os modulos do dominio inteiro antes de refazer o simulado.

### Regras de Ouro para Revisar:

Se errou Q1 ou Q3 -> Releia Modulo 01: `stop_reason` e o UNICO mecanismo confiavel para loop termination
Se errou Q2 -> Releia Modulo 02: Subagentes NAO compartilham memoria com o coordinator
Se errou Q4 -> Releia Modulo 03: Contexto isolado e design, nao bug
Se errou Q5 ou Q6 -> Releia Modulos 04-05: Stakes altos = enforcement programatico, nunca so prompts
Se errou Q7 ou Q8 -> Releia Modulo 06: Diluicao de atencao = multi-pass, nao janela maior
Se errou Q9 -> Releia Modulo 04: Flag `-p` e obrigatoria para CI/CD
Se errou Q10 -> Releia Modulo 07: Fresh start com summary > resume com contexto stale
