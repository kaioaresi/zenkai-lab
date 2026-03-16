# Modulo 16 - Plan Mode vs Execucao Direta

> **Task Statement 3.4** | Dominio 3: Claude Code Configuration & Workflows (20%)
> Metodo Feynman: 30% Teoria | 70% Pratica

---

## Pergunta Gatilho

> Voce recebe tres tarefas: (1) migrar um monolito para microservicos, (2) corrigir um NullPointerException em uma linha especifica, (3) padronizar logging em 30 arquivos. Para quais delas voce pediria ao Claude para PLANEJAR antes de executar, e para quais voce diria "apenas faca"?

---

## Analogia Feynman

Pense em um cirurgiao:

- **Cirurgia complexa** (transplante de orgao): Precisa de planejamento extenso, equipe multidisciplinar, exames, plano A e plano B. Ninguem entra na sala de cirurgia sem plano. Isso e **Plan Mode**.
- **Tirar um espinho do dedo**: Voce nao marca uma consulta, nao faz exames. Pega a pinca e tira. Isso e **Execucao Direta**.
- **Campanha de vacinacao** (30 postos de saude): Precisa de planejamento da logistica, mas a execucao em cada posto e padronizada. Isso e **Hibrido**: planeja a estrategia, executa diretamente cada passo.

O erro do iniciante e usar Plan Mode para espinhos e Execucao Direta para transplantes.

---

## Teoria (30%)

### Plan Mode

O Plan Mode instrui o Claude a analisar o problema, considerar alternativas e propor um plano ANTES de fazer qualquer modificacao no codigo.

**Quando usar**:
- Mudancas multi-arquivo com dependencias entre si
- Multiplas abordagens validas (precisa escolher)
- Decisoes arquiteturais (impacto de longo prazo)
- Migracoes e refatoracoes grandes
- Voce nao tem certeza do escopo completo da mudanca

**Como ativar**:
- Shift+Tab no Claude Code para alternar entre Plan e Execute
- Pedir explicitamente: "Planeja antes de implementar"

### Execucao Direta

O Claude vai direto para a implementacao sem fase de planejamento explicita.

**Quando usar**:
- Bug fix em escopo claro e localizado (uma linha, um arquivo)
- Tarefa bem definida sem ambiguidade
- Mudanca que voce ja sabe exatamente como deve ser
- Ajustes pequenos (renomear variavel, corrigir typo)

### Explore Subagent

O Claude pode criar um subagente de exploracao que:
- Investiga o codebase sem modificar nada
- Gera saida verbosa (grep, read, analise)
- Retorna um RESUMO para o contexto principal

**Analogia**: E como mandar um batedor reconhecer o terreno antes do exercito avancar. O batedor volta com um mapa resumido, sem trazer toda a floresta junto.

**Quando usar**:
- Precisa entender a arquitetura antes de decidir
- Quer explorar sem poluir o contexto principal
- Investigacao de bugs complexos

### Padrao Hibrido: Plan + Execute

O padrao mais poderoso para tarefas medias-grandes:

```
1. [PLAN] Investigar e planejar a estrategia
2. [EXECUTE] Implementar cada passo do plano
```

Isso combina o melhor dos dois mundos: visao estrategica com execucao eficiente.

### Framework de Decisao

```
A tarefa tem:
├── Escopo claro + 1 arquivo? ──────────> Execucao Direta
├── Multiplas abordagens validas? ──────> Plan Mode
├── Multiplos arquivos relacionados? ───> Plan Mode
├── Impacto arquitetural? ──────────────> Plan Mode
├── Precisa investigar antes? ──────────> Explore Subagent → Plan
└── Muitos arquivos, mesma mudanca? ────> Plan (estrategia) → Execute (cada arquivo)
```

---

## Armadilhas do Exame

### Armadilha #1: Plan Mode para Bug Fix Simples

**Cenario**: NullPointerException na linha 42 de `UserService.java`.

**Resposta errada**: "Use Plan Mode para analisar todas as possibilidades"
**Por que errada**: Overhead desnecessario. O bug esta localizado, o fix e claro.
**Resposta correta**: Execucao Direta. O escopo e uma linha, o problema e obvio.

### Armadilha #2: Execucao Direta para Migracao

**Cenario**: Migrar sistema de autenticacao de JWT para OAuth2 em 15 arquivos.

**Resposta errada**: "Execute diretamente, o Claude e inteligente o suficiente"
**Por que errada**: Migracao multi-arquivo com dependencias. Sem plano, o Claude pode quebrar o sistema no meio do caminho.
**Resposta correta**: Plan Mode para mapear dependencias, depois executar seguindo o plano.

### Armadilha #3: Ignorar o Explore Subagent

**Cenario**: Bug em sistema legado que voce nao conhece. Nao sabe onde o problema esta.

**Resposta errada**: "Plan Mode" (planejar o que, se voce nao sabe nem onde o bug esta?)
**Resposta correta**: Explore Subagent para investigar, depois Plan Mode com as descobertas.

---

## Lab Pratico (70%)

### Exercicio 1: Classificacao de Tarefas (15 min)

Para cada tarefa abaixo, classifique como **Plan Mode**, **Execucao Direta**, **Explore + Plan**, ou **Plan + Execute Hibrido**. Justifique.

| # | Tarefa | Modo | Justificativa |
|---|--------|------|---------------|
| 1 | Migrar monolito para 3 microservicos | | |
| 2 | Corrigir NullPointerException no `UserService.java:42` | | |
| 3 | Padronizar logging (console.log → winston) em 30 arquivos | | |
| 4 | Adicionar campo `email` ao formulario de cadastro | | |
| 5 | Redesenhar a camada de acesso a dados (Repository pattern) | | |
| 6 | Bug em sistema legado: "pagamento duplicado em producao" | | |
| 7 | Renomear variavel `x` para `userCount` em 3 arquivos | | |

<details>
<summary>Respostas</summary>

| # | Tarefa | Modo | Justificativa |
|---|--------|------|---------------|
| 1 | Migrar monolito para 3 microservicos | **Plan Mode** | Multiplas abordagens, impacto arquitetural, dependencias complexas |
| 2 | Corrigir NullPointerException | **Execucao Direta** | Escopo claro, 1 arquivo, 1 linha, fix obvio |
| 3 | Padronizar logging em 30 arquivos | **Plan + Execute Hibrido** | Plan para definir estrategia (ordem, pattern), execute para cada arquivo |
| 4 | Adicionar campo `email` ao formulario | **Execucao Direta** | Escopo claro, mudanca bem definida |
| 5 | Redesenhar camada de dados | **Plan Mode** | Decisao arquitetural, multiplas abordagens, impacto em todo o projeto |
| 6 | Bug de pagamento duplicado | **Explore + Plan** | Primeiro investigar onde esta o bug, depois planejar o fix |
| 7 | Renomear variavel em 3 arquivos | **Execucao Direta** | Mudanca mecanica, sem ambiguidade |

</details>

### Exercicio 2: Simulacao de Plan Mode (20 min)

**Cenario**: Seu time decidiu migrar o sistema de logging de `console.log` para `winston` em 30 arquivos.

**Passo 1 - Plan**: Escreva o prompt que voce daria ao Claude em Plan Mode:

```
Preciso migrar todos os console.log/console.error/console.warn para winston logger
em 30 arquivos do projeto. Antes de comecar:

1. Identifique todos os arquivos que usam console.log/error/warn
2. Categorize os usos (debug, error handling, audit, informacional)
3. Proponha o mapeamento: qual nivel do winston para cada categoria
4. Defina a ordem de migracao (dependencias primeiro)
5. Identifique riscos (logs em catch blocks, logs condicionais)

NAO implemente ainda. Apenas apresente o plano.
```

**Passo 2 - Analise do Plano**: O Claude retorna:

```
## Plano de Migracao de Logging

### Arquivos identificados: 32 (2 a mais que o estimado)

### Mapeamento proposto:
- console.log (informacional) → logger.info()
- console.log (debug) → logger.debug()
- console.error → logger.error()
- console.warn → logger.warn()

### Ordem de migracao:
1. src/config/logger.ts (criar o modulo winston)
2. src/middleware/error-handler.ts (depende do logger)
3. src/services/*.ts (logica de negocio)
4. src/routes/*.ts (handlers)
5. src/utils/*.ts (utilitarios)

### Riscos identificados:
- 3 arquivos usam console.log em catch blocks sem context
- 1 arquivo usa console.log condicional (debug mode)
```

**Passo 3 - Execute**: Agora voce aprova o plano e muda para Execucao Direta:

```
Plano aprovado. Implemente na ordem proposta. Comece pelo passo 1.
```

**Pergunta**: Por que essa abordagem hibrida e melhor do que simplesmente dizer "migre todos os console.log para winston"?

<details>
<summary>Resposta</summary>

1. **Descoberta**: O plano revelou 32 arquivos (nao 30) e 4 riscos que nao conheciamos
2. **Ordem**: Sem plano, o Claude poderia comecar pelos utilitarios e quebrar dependencias
3. **Mapeamento**: `console.log` pode ser `logger.info()` OU `logger.debug()` dependendo do contexto. Sem plano, o Claude teria que decidir caso a caso, gerando inconsistencia
4. **Controle**: Voce pode ajustar o plano antes de qualquer codigo ser alterado

</details>

### Exercicio 3: Explore Subagent na Pratica (15 min)

**Cenario**: Producao reportou pagamentos duplicados. Voce nao conhece o sistema de pagamentos em detalhe.

**Passo 1 - Explore**: Prompt para o subagente de exploracao:

```
Explore o sistema de pagamentos deste projeto:
1. Encontre todos os arquivos relacionados a processamento de pagamentos
2. Mapeie o fluxo completo: do request ate a confirmacao
3. Identifique pontos onde retry/duplicacao pode ocorrer
4. Verifique se existe idempotency key ou dedup logic
5. Retorne um RESUMO do fluxo e possiveis causas de duplicacao
```

**Passo 2**: O Explore subagent retorna um resumo (nao a saida verbosa completa):

```
## Resumo da Exploracao

### Fluxo de Pagamento:
request → PaymentController → PaymentService → StripeGateway → confirmation

### Ponto critico encontrado:
PaymentService.processPayment() faz retry em caso de timeout,
MAS nao usa idempotency key no request para Stripe.

### Arquivos relevantes:
- src/services/PaymentService.ts (linha 87: retry sem idempotency)
- src/gateways/StripeGateway.ts (linha 23: chamada sem idempotency_key)
```

**Passo 3 - Plan**: Agora, com o contexto da exploracao, voce pede um plano focado.

**Pergunta**: Por que Explore + Plan e melhor que Plan direto neste caso?

<details>
<summary>Resposta</summary>

1. **Sem Explore**: O Plan Mode teria que investigar E planejar ao mesmo tempo, poluindo o contexto com toda a saida de busca
2. **Com Explore**: O subagente investiga em isolamento, retorna apenas o essencial. O Plan Mode recebe contexto limpo e focado
3. **Eficiencia**: O contexto principal nunca viu os 50+ arquivos que o Explore leu. So viu o resumo relevante

</details>

---

## Questoes de Simulado

### Questao 1

Um desenvolvedor precisa migrar o ORM do projeto de Sequelize para Prisma. Isso afeta 25 models, 15 services e 8 controllers. Qual e a abordagem MAIS adequada?

- A) Execucao Direta: "Migre tudo de Sequelize para Prisma"
- B) Plan Mode: analisar dependencias, definir ordem de migracao, mapear equivalencias
- C) Criar uma skill customizada para migracao automatica
- D) Usar path-specific rules para definir convencoes Prisma

<details>
<summary>Resposta</summary>

**B) Plan Mode: analisar dependencias, definir ordem de migracao, mapear equivalencias**

Migracao de ORM e uma tarefa complexa com multiplos arquivos interdependentes. Sem planejamento, o Claude pode quebrar dependencias ou gerar inconsistencias. A opcao A ignora a complexidade. C e D nao resolvem o problema de planejamento.

</details>

### Questao 2

Um bug report diz: "Campo 'email' retorna null na API /users/:id". O desenvolvedor verifica e confirma que o campo existe no banco e no model. O que ele deve fazer no Claude Code?

- A) Plan Mode para investigar todas as possiveis causas
- B) Execucao Direta para corrigir o serializer/mapper que provavelmente omite o campo
- C) Explore subagent para mapear todo o fluxo de dados
- D) Criar um command `/debug-api` para investigar

<details>
<summary>Resposta</summary>

**B) Execucao Direta para corrigir o serializer/mapper que provavelmente omite o campo**

O bug e localizado (um campo, um endpoint), a causa e provavel (serializer/mapper omitindo o campo), e o fix e simples (adicionar o campo no mapeamento). Plan Mode seria overhead. Explore e excessivo para um campo faltando.

</details>

### Questao 3

Qual e a principal vantagem do Explore subagent sobre o Plan Mode para investigacao de bugs em sistemas desconhecidos?

- A) Explore subagent e mais rapido que Plan Mode
- B) Explore subagent pode executar testes automatizados
- C) Explore subagent isola a saida verbosa da investigacao e retorna apenas um resumo para o contexto principal
- D) Explore subagent tem acesso a mais ferramentas que Plan Mode

<details>
<summary>Resposta</summary>

**C) Explore subagent isola a saida verbosa da investigacao e retorna apenas um resumo para o contexto principal**

O Explore subagent opera em um contexto isolado. Ele pode ler dezenas de arquivos, executar buscas extensas, e gerar saida verbosa sem poluir o contexto principal. Apenas o resumo retorna, preservando o espaco de contexto para o trabalho subsequente.

</details>

### Questao 4

Um time precisa padronizar o formato de mensagens de commit em 30 arquivos de configuracao de CI. A mudanca e identica em todos os arquivos. Qual abordagem e MAIS eficiente?

- A) Plan Mode completo para cada arquivo
- B) Execucao Direta em cada arquivo individualmente
- C) Plan Mode para definir a estrategia, depois Execucao Direta para implementar
- D) Explore subagent para investigar cada arquivo

<details>
<summary>Resposta</summary>

**C) Plan Mode para definir a estrategia, depois Execucao Direta para implementar**

O padrao hibrido e ideal aqui. O Plan identifica todos os 30 arquivos, confirma que a mudanca e realmente identica, define a ordem. A execucao direta aplica a mudanca mecanicamente. A opcao A e excessiva (plan para cada arquivo). A opcao B perde a visao estrategica. A opcao D e para investigacao, nao para mudancas conhecidas.

</details>

---

## Checkpoint Feynman

Explique para um colega:

1. **Quando usar Plan Mode vs Execucao Direta?** (Dica: complexidade e escopo)
2. **O que o Explore subagent faz que o Plan Mode nao faz?** (Dica: isolamento de contexto)
3. **Por que o padrao hibrido (Plan + Execute) e o mais poderoso?** (Dica: estrategia + eficiencia)

Se voce consegue explicar esses tres pontos sem consultar as notas, voce domina o Task Statement 3.4.

---

> **Proximo modulo**: [Modulo 17 - Refinamento Iterativo](./modulo-17-refinamento-iterativo.md)
