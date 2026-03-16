# Modulo 07 - Estado de Sessao e Resumption / Session State and Resumption

> **Task Statement 1.7** — Given a long-running agentic workflow, determine the appropriate session management strategy (resume, fork, or fresh start with summary injection) based on context freshness and divergence needs.

---

## Pergunta Gatilho

Um desenvolvedor usa o Claude Code para refatorar um modulo de pagamento. Ele trabalha 2 horas, faz otimo progresso, e pausa para o almoco. Durante o almoco, um colega faz merge de um PR que muda 3 dos arquivos que o Claude estava analisando. O desenvolvedor volta e faz `--resume`. O Claude continua dando conselhos contraditorios — referenciando codigo que nao existe mais e ignorando funcoes novas. **Qual mecanismo de sessao deveria ter sido usado e por que?**

---

## Analogia Feynman

Imagine que voce e um detetive investigando um caso. Voce tem um caderno com todas as suas anotacoes e pistas.

**Cenario 1 — Resume (continuar o caderno):** Voce volta no dia seguinte e abre o caderno onde parou. Funciona bem se nada mudou na cena do crime. Mas se alguem moveu as evidencias durante a noite, seu caderno tem informacoes erradas e voce vai tirar conclusoes erradas.

**Cenario 2 — Fork (copiar o caderno):** Voce tem duas teorias sobre o criminoso. Faz uma copia do caderno e entrega para outro detetive. Cada um segue uma teoria diferente, partindo do mesmo ponto. Funciona quando voce quer explorar caminhos divergentes sem perder o progresso compartilhado.

**Cenario 3 — Fresh start com resumo (caderno novo com briefing):** A cena do crime mudou tanto que seu caderno antigo mais atrapalha que ajuda. Voce comeca um caderno novo, mas escreve na primeira pagina um resumo das conclusoes ainda validas do caderno anterior. Assim voce nao comeca do zero, mas tambem nao carrega informacoes desatualizadas.

---

## Teoria (30%)

### As 3 Opcoes de Gerenciamento de Sessao

#### 1. Resume (`--resume <session-name>`)

Resume continua uma sessao existente exatamente de onde parou. Todo o historico de conversas, tool results e raciocinio do agente e preservado.

**Como funciona:**
```bash
# Sessao original
claude --session refactor-payments
# ... trabalho por 2 horas ...

# Continuar no dia seguinte
claude --resume refactor-payments
```

**Vantagens:**
- Zero perda de contexto — todo o raciocinio anterior esta disponivel
- Nao precisa re-explicar o que ja foi feito
- Continuidade natural do trabalho

**Riscos:**
- Se arquivos mudaram desde a ultima sessao, os tool results antigos estao stale (desatualizados)
- O agente vai raciocinar com base em conteudo de arquivos que nao existem mais
- Quanto mais longa a sessao, mais o contexto degrada (contexto acumulado compete com informacoes novas)

**Quando usar:** O contexto anterior ainda e majoritariamente valido. Os arquivos NAO mudaram significativamente desde a ultima sessao. A pausa foi curta (minutos a poucas horas, sem merges de outros PRs).

#### 2. Fork Session (`fork_session`)

Fork cria uma ramificacao independente a partir de um ponto compartilhado. Ambas as sessoes (original e fork) partem do mesmo baseline mas evoluem de forma independente.

**Como funciona:**
```
Sessao principal: analise do sistema -> findings A, B, C
  |
  +-- Fork 1: explorar solucao usando pattern X (baseado em A, B, C)
  +-- Fork 2: explorar solucao usando pattern Y (baseado em A, B, C)
```

**Vantagens:**
- Explora caminhos divergentes sem poluir a sessao principal
- Ambos os forks compartilham a analise baseline — nao precisa re-analisar
- Se um fork falha, o outro continua sem impacto

**Riscos:**
- Os forks NAO se comunicam entre si
- Descobertas em um fork nao sao automaticamente propagadas para o outro
- Multiplos forks consomem mais recursos

**Quando usar:** Voce tem uma analise baseline solida e quer explorar abordagens diferentes a partir dela. Exemplo: "Devo resolver com cache ou com refatoracao de query? Vou testar os dois caminhos."

#### 3. Fresh Start com Summary Injection

Inicia uma sessao completamente nova, mas injeta um resumo estruturado das descobertas anteriores que ainda sao validas.

**Como funciona:**
```bash
# Nova sessao com contexto injetado
claude

# Primeira mensagem:
# "Contexto de sessao anterior:
# - Objetivo: refatorar modulo de pagamento para reduzir latencia
# - Findings ainda validos: [lista]
# - ATENCAO: arquivos X, Y, Z mudaram desde a ultima sessao
# - Decisoes ja tomadas: [lista]
# Continue a partir daqui."
```

**Vantagens:**
- Zero risco de contexto stale — todos os tool results sao frescos
- O resumo filtra apenas informacoes ainda validas
- Sessao limpa = janela de contexto inteira disponivel

**Riscos:**
- Requer esforco manual para criar o resumo
- Detalhes importantes podem ser perdidos na sumarizacao
- O agente pode re-explorar areas que ja foram investigadas se o resumo nao for detalhado o suficiente

**Quando usar:** Arquivos mudaram significativamente. A sessao anterior foi muito longa e o contexto esta degradado. Tool results antigos estao stale. Voce precisa de uma base limpa mas nao quer comecar completamente do zero.

### O Problema do Contexto Stale

Contexto stale e a armadilha mais perigosa do session management. Acontece quando o agente raciocina com informacoes desatualizadas.

**Como acontece:**
1. Na hora 1, o agente le `payment.ts` e armazena o conteudo como tool result
2. Na hora 2, o desenvolvedor pausa a sessao
3. Um colega faz merge de um PR que muda `payment.ts`
4. Na hora 3, o desenvolvedor faz resume
5. O agente continua raciocinando sobre o `payment.ts` da hora 1 — que nao existe mais

**Sintomas:**
- Agente referencia funcoes que foram removidas
- Agente ignora funcoes que foram adicionadas
- Conselhos contraditorios: "mova a logica de X para Y" quando Y ja foi refatorado

**Mitigacao ao fazer resume:**
Se voce precisa fazer resume apos mudancas, informe o agente sobre as mudancas ESPECIFICAS:

```
Os seguintes arquivos mudaram desde nossa ultima sessao:
- payment.ts: funcao processRefund() foi renomeada para handleRefund()
  e agora recebe um parametro adicional `reason: string`
- checkout.ts: novo middleware de validacao adicionado
- types.ts: interface RefundRequest ganhou campo obrigatorio `auditTrail`

Por favor, re-leia esses arquivos antes de continuar.
Nao assuma nada sobre o conteudo deles baseado na sessao anterior.
```

**Ponto critico para o exame:** Fresh start com summary injection e mais confiavel que resume com contexto stale. O custo de re-explorar e menor que o risco de raciocinar sobre informacoes erradas.

### Arvore de Decisao

```
A sessao anterior ainda e relevante?
|
+-- NAO -> Sessao completamente nova (sem injection)
|
+-- SIM -> Arquivos mudaram significativamente?
     |
     +-- SIM -> Fresh start com summary injection
     |
     +-- NAO -> Precisa explorar caminhos divergentes?
          |
          +-- SIM -> Fork session
          |
          +-- NAO -> Resume (--resume)
```

---

## Armadilhas do Exame

1. **"Sempre fazer resume para nao perder contexto"** — ERRADO. Resume com contexto stale e pior que comecar do zero. Se arquivos mudaram, o agente raciocina sobre fantasmas.

2. **"Fazer resume e pedir para o agente re-ler todos os arquivos"** — ARRISCADO. Mesmo pedindo para re-ler, o raciocinio anterior (baseado em conteudo antigo) ainda esta na janela de contexto e pode contaminar conclusoes novas. Fresh start com summary injection e mais seguro.

3. **"Fork session para economizar contexto"** — ERRADO. Fork nao economiza contexto — cada fork carrega todo o baseline. Fork e para explorar caminhos divergentes, nao para otimizar uso de contexto.

4. **"Fresh start perde todo o progresso"** — ERRADO. Com summary injection bem feita, voce preserva decisoes, findings e direcao, sem carregar tool results stale. O que se perde e o raciocinio detalhado step-by-step, nao as conclusoes.

5. **"Resume apos mudancas e ok se voce avisar quais arquivos mudaram"** — PARCIALMENTE CORRETO MAS ARRISCADO. E melhor que resume cego, mas o raciocinio anterior contaminado ainda esta na janela. O exame tende a preferir fresh start com summary como a abordagem mais segura.

---

## Lab Pratico (70%)

### Lab 1: Simulando o Problema de Contexto Stale

**Cenario:** Simule um cenario de resume com contexto desatualizado.

**Passo 1 — Estabeleca contexto inicial:**
```
Voce esta analisando o seguinte modulo de pagamento:

// payment.ts
async function processRefund(userId: string, amount: number) {
  const user = await getUser(userId);
  if (user.balance >= amount) {
    await debitAccount(userId, amount);
    await sendEmail(user.email, "Refund processed: $" + amount);
    return { success: true };
  }
  return { success: false, reason: "Insufficient balance" };
}

// checkout.ts
async function checkout(cart: Cart) {
  const total = cart.items.reduce((sum, item) => sum + item.price, 0);
  await chargeCard(cart.userId, total);
  await createOrder(cart.userId, cart.items);
  return { orderId: generateId() };
}

Analise esses modulos e identifique problemas de error handling.
```

**Passo 2 — Simule a mudanca (nova mensagem na mesma conversa):**
```
ATENCAO: Finja que horas se passaram e os arquivos mudaram.
O novo conteudo de payment.ts e:

// payment.ts (VERSAO ATUALIZADA)
async function handleRefund(request: RefundRequest) {
  validateRefundRequest(request);  // NOVO: validacao adicionada
  const user = await getUser(request.userId);
  if (!user) throw new UserNotFoundError(request.userId);  // NOVO

  const result = await executeRefund(user, request.amount, request.reason);
  await auditLog.record('refund', request);  // NOVO: audit trail
  return result;
}

Agora, baseado na sua analise ANTERIOR (que olhou a versao antiga),
responda: o problema de error handling em processRefund ainda existe?
```

**O que observar:**
- O Claude deve reconhecer que `processRefund` nao existe mais
- Ele deve perceber que a versao nova ja tem error handling melhor
- Este exercicio mostra como contexto stale leva a conselhos errados

---

### Lab 2: Praticando Summary Injection

**Tarefa:** Crie um resumo estruturado que poderia ser injetado em uma nova sessao.

```
Voce trabalhou 2 horas em uma sessao de refatoracao. Abaixo estao
as conclusoes e decisoes da sessao. Crie um RESUMO ESTRUTURADO
que eu possa injetar em uma nova sessao para continuar o trabalho
sem perder progresso.

O resumo deve ter estas secoes:
1. OBJETIVO: o que estamos fazendo
2. DECISOES TOMADAS: escolhas ja feitas e suas justificativas
3. FINDINGS VALIDOS: descobertas que provavelmente ainda sao verdade
4. FINDINGS POTENCIALMENTE STALE: descobertas que dependem de
   conteudo especifico de arquivos (podem ter mudado)
5. PROXIMO PASSO: onde parou e o que fazer a seguir
6. ARQUIVOS RELEVANTES: lista de arquivos para re-ler

Contexto da sessao anterior:
- Objetivo: migrar sistema de pagamento de callbacks para async/await
- Descobertas: 14 arquivos usam callbacks, 8 ja foram migrados,
  6 restantes tem dependencias entre si
- Decisao: migrar na ordem payment -> checkout -> notification
  (para respeitar dependencias)
- Problema encontrado: checkout.ts tem um race condition que
  precisa ser resolvido antes da migracao
- Arquivos ja migrados: auth.ts, user.ts, cart.ts, inventory.ts,
  shipping.ts, tax.ts, discount.ts, coupon.ts
- Arquivos pendentes: payment.ts, checkout.ts, notification.ts,
  webhook.ts, refund.ts, subscription.ts
```

**Resultado esperado:** O resumo deve separar claramente o que e fato estavel (decisoes, ordem de migracao) do que pode estar desatualizado (conteudo especifico de arquivos pendentes).

---

### Lab 3: Arvore de Decisao na Pratica

**Tarefa:** Para cada cenario, determine a estrategia correta de sessao.

```
Para cada cenario abaixo, determine:
1. Estrategia de sessao (resume, fork, fresh start + summary)
2. Justificativa (por que essa e nao as outras)
3. Se resume: quais precaucoes tomar
4. Se fresh start: o que incluir no summary injection

Cenario A:
Voce trabalhou 30 minutos analisando um bug. Parou para tomar cafe.
Voltou 10 minutos depois. Ninguem mexeu no codigo.

Cenario B:
Voce e outro dev estao ambos analisando o mesmo sistema.
Voce quer que cada um teste uma abordagem diferente de refatoracao,
partindo da mesma analise inicial que voce ja fez.

Cenario C:
Voce trabalhou 4 horas em uma migracao. Durante a noite, o time
fez merge de 3 PRs que mudaram 5 dos 12 arquivos que voce
estava trabalhando. Voce voltou na manha seguinte.

Cenario D:
Sessao de 6 horas de investigacao de bug. Voce encontrou a causa raiz
mas nao implementou a correcao. Nenhum arquivo mudou, mas a sessao
esta tao longa que o Claude comeca a "esquecer" contexto do inicio.

Cenario E:
Voce esta no meio de uma refatoracao e percebe que precisa testar
se uma abordagem funciona antes de se comprometer com ela.
```

**Respostas esperadas:**
- A: Resume (pausa curta, nada mudou)
- B: Fork (explorar caminhos divergentes de mesma base)
- C: Fresh start com summary (muitos arquivos mudaram, risco alto de stale)
- D: Fresh start com summary (contexto degradado por sessao longa)
- E: Fork (testar abordagem sem comprometer sessao principal)

---

### Lab 4: Construindo um Workflow de Sessao Resiliente

**Tarefa:** Projete um protocolo de sessao para um time de 4 devs usando Claude Code.

```
Voce e o tech lead de um time de 4 desenvolvedores. Todos usam Claude Code
diariamente. Projete um PROTOCOLO DE SESSAO que o time deve seguir.

O protocolo deve cobrir:
1. Quando iniciar sessao nova vs. resume vs. fork
2. Como nomear sessoes para facil recuperacao
3. O que fazer antes de resume (checklist)
4. Template de summary injection para fresh start
5. Quando e como usar fork

Contexto do time:
- Repo monorepo com 200+ arquivos
- 5-10 PRs mergeados por dia
- Sessoes tipicas duram 1-4 horas
- Frequentemente pausam e retomam trabalho no dia seguinte

Formate como um documento de referencia rapida que cabe em 1 pagina.
```

**O que observar:**
- O protocolo deve ter regras claras baseadas em tempo de pausa e mudancas no repo
- Deve incluir checklist pre-resume (git pull, verificar mudancas nos arquivos relevantes)
- O template de summary injection deve ser pratico e rapido de preencher

---

## Questoes de Simulado

**Questao 1:**
Um desenvolvedor trabalha 3 horas com Claude Code em uma refatoracao. Ele pausa para uma reuniao de 2 horas. Durante a reuniao, um colega faz merge de um PR que renomeia 2 funcoes nos arquivos que o desenvolvedor estava trabalhando. O desenvolvedor volta e quer continuar. Qual abordagem e mais segura?

A) `--resume` da sessao, pois o contexto de 3 horas e valioso demais para perder.

B) `--resume` da sessao, informando ao agente quais funcoes foram renomeadas e pedindo para re-ler os arquivos afetados.

C) Fresh start com summary injection contendo as decisoes e findings da sessao anterior, pedindo ao agente para re-ler os arquivos relevantes.

D) Fork da sessao para criar uma branch que incorpora as mudancas do colega.

---

**Questao 2:**
Um arquiteto completou uma analise detalhada de performance de um sistema e quer explorar duas abordagens de otimizacao: (1) adicionar cache e (2) refatorar queries. Cada abordagem precisa da analise baseline como ponto de partida. Qual mecanismo de sessao e mais adequado?

A) Duas sessoes novas independentes, cada uma recebendo summary injection da analise baseline.

B) Fork session: criar dois forks a partir do ponto da analise completa, cada um explorando uma abordagem.

C) Resume da sessao para a primeira abordagem, depois fresh start para a segunda.

D) Uma unica sessao onde o agente analisa ambas as abordagens sequencialmente.

---

**Questao 3:**
Apos uma sessao de 5 horas de investigacao de incidente, o agente encontrou a causa raiz mas nao implementou a correcao. Nenhum arquivo mudou, mas o desenvolvedor nota que o Claude esta dando respostas inconsistentes com o que foi discutido no inicio da sessao. Qual e a causa mais provavel e a melhor acao?

A) O agente perdeu o thread da conversa. Resume e re-afirme o objetivo no prompt.

B) A janela de contexto esta saturada apos 5 horas de historico. Fresh start com summary injection contendo a causa raiz e o plano de correcao.

C) O modelo esta apresentando alucinacoes. Troque para um modelo com janela de contexto maior.

D) Os tool results estao desatualizados. Peca para o agente re-ler todos os arquivos.

<details>
<summary>Clique para ver o gabarito</summary>

**Questao 1: C**
Com arquivos alterados por outro PR, os tool results na sessao anterior estao stale. Fresh start com summary injection preserva as decisoes valiosas sem carregar informacoes desatualizadas. (A) esta errada: resume com contexto stale leva a conselhos contraditorios. (B) e melhor que A mas ainda arriscada — o raciocinio anterior contaminado permanece na janela. (D) esta errada: fork e para explorar caminhos divergentes, nao para incorporar mudancas externas.

**Questao 2: B**
Fork e exatamente para explorar abordagens divergentes a partir de um baseline compartilhado. Ambos os forks herdam a analise completa sem re-trabalho. (A) esta errada: duas sessoes independentes requerem summary injection dupla e perdem nuances da analise original. (C) esta errada: assimetrica — a segunda abordagem nao tem o mesmo contexto que a primeira. (D) esta errada: processar ambas sequencialmente na mesma sessao polui o contexto — a exploracao da abordagem 1 influencia a avaliacao da abordagem 2.

**Questao 3: B**
Apos 5 horas, a janela de contexto esta saturada com historico acumulado, causando degradacao de consistencia. Fresh start com summary injetando a causa raiz encontrada e o plano de correcao da ao agente uma base limpa para implementar. (A) esta errada: resume nao resolve janela saturada, apenas adiciona mais contexto. (C) esta errada: o problema nao e alucinacao do modelo, e degradacao de contexto. (D) esta errada: arquivos nao mudaram, entao tool results nao estao desatualizados — o problema e a quantidade de historico acumulado.

</details>

---

## Checkpoint Feynman

Antes de avancar para o simulado do dominio, responda SEM consultar o material:

1. **Quais sao as 3 opcoes de session management e quando usar cada uma?** (Dica: pense no caderno do detetive)
2. **O que e contexto stale e por que e perigoso?** (Dica: raciocinar sobre fantasmas)
3. **Por que fresh start com summary e mais seguro que resume apos mudancas nos arquivos?** (Dica: contaminacao do raciocinio anterior)
4. **Quando fork session e a escolha correta?** (Dica: caminhos divergentes, mesma base)
5. **Qual o principal risco de sessoes muito longas, mesmo sem mudancas nos arquivos?** (Dica: saturacao)

Se nao conseguiu responder com confianca, releia o modulo antes de prosseguir.

<details>
<summary>Clique para ver as respostas de referencia</summary>

1. **Resume** (`--resume`): continua de onde parou, todo contexto preservado. Usar quando pausa foi curta e arquivos nao mudaram. **Fork** (`fork_session`): cria ramificacao independente de um ponto compartilhado. Usar quando quer explorar caminhos divergentes. **Fresh start com summary injection**: sessao nova com resumo estruturado. Usar quando arquivos mudaram, sessao ficou muito longa, ou tool results estao stale.

2. **Contexto stale** e quando tool results na sessao referem arquivos que mudaram desde que foram lidos. O agente raciocina sobre conteudo desatualizado como se fosse atual — referencia funcoes removidas, ignora funcoes adicionadas, da conselhos contraditorios. E perigoso porque o agente nao sabe que o contexto esta errado.

3. No resume, o raciocinio anterior (baseado em conteudo antigo) permanece na janela de contexto e **contamina** conclusoes novas, mesmo que voce peca para re-ler arquivos. No fresh start, a janela esta limpa — so o summary (com informacoes filtradas) e os tool results novos (frescos) influenciam o raciocinio.

4. Fork e correto quando voce tem uma **analise baseline compartilhada** e quer explorar **abordagens diferentes** sem que uma polua a outra. Exemplos: testar cache vs. refatoracao de query; dois devs seguindo estrategias diferentes; testar uma abordagem arriscada sem comprometer a sessao principal.

5. **Degradacao de contexto por saturacao.** Mesmo sem mudancas nos arquivos, sessoes muito longas acumulam tanto historico na janela que o modelo perde capacidade de manter consistencia. Informacoes do inicio da sessao sao "empurradas para longe" pelo contexto mais recente. Sintoma: respostas inconsistentes com o que foi discutido horas atras.

</details>
