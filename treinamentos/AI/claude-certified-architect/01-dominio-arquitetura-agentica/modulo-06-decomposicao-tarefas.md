# Modulo 06 - Decomposicao de Tarefas / Task Decomposition Strategies

> **Task Statement 1.6** — Given a complex task, determine the appropriate decomposition strategy (fixed pipeline vs. dynamic adaptive) and identify when attention dilution requires multi-pass architecture.

---

## Pergunta Gatilho

Voce pede para o Claude revisar 14 arquivos de um pull request. Ele da feedback excelente para os 5 primeiros arquivos, mediocre para os proximos 5 e praticamente ignora bugs obvios nos ultimos 4. Pior: ele marca um pattern como problematico no arquivo 3, mas aprova codigo identico no arquivo 11. **O que esta acontecendo e como voce conserta?**

---

## Analogia Feynman

Imagine um professor corrigindo provas. Se voce entrega 14 provas para ele corrigir de uma vez, ele comeca com atencao maxima, mas la pela prova 8 ja esta cansado e comeca a deixar passar erros. Pior: ele pode marcar como errado algo na prova 3, mas aceitar a mesma resposta na prova 12 porque esqueceu o criterio que estava aplicando.

A solucao? Dividir em lotes. Corrigir 3-4 provas, descansar, corrigir mais 3-4. E no final, fazer uma passada rapida comparando as notas para garantir consistencia entre as provas.

Isso e exatamente o que fazemos com decomposicao de tarefas em sistemas agenticos: dividir trabalho grande em passadas menores e focadas.

---

## Teoria (30%)

### Estrategia 1: Pipeline Sequencial Fixo (Prompt Chaining)

Pipeline sequencial fixo e uma cadeia de etapas predeterminadas onde a saida de cada etapa alimenta a proxima. As etapas sao conhecidas antes da execucao.

**Caracteristicas:**
- Etapas definidas em tempo de design, nao em tempo de execucao
- Cada etapa tem escopo claro e limitado
- Resultado previsivel e reproduzivel
- Nao se adapta a descobertas inesperadas

**Exemplo classico — Code Review em Pipeline:**
```
Etapa 1: Analisar cada arquivo individualmente (seguranca)
Etapa 2: Analisar cada arquivo individualmente (performance)
Etapa 3: Passada cross-file (consistencia de patterns entre arquivos)
Etapa 4: Sintetizar relatorio final
```

**Quando usar:** Tarefas com estrutura previsivel onde voce sabe de antemao quais etapas sao necessarias. Exemplos: validacao de compliance, geracao de documentacao a partir de codigo, transformacao de dados entre formatos.

**Limitacao critica:** Se a etapa 1 descobre algo inesperado (ex: o codigo usa um framework desconhecido), o pipeline nao se ajusta. Ele continua executando as etapas originais mesmo que nao facam mais sentido.

### Estrategia 2: Decomposicao Dinamica Adaptativa

Na decomposicao dinamica, o agente gera subtarefas baseado no que descobre durante a execucao. O plano evolui conforme o trabalho avanca.

**Caracteristicas:**
- Subtarefas definidas em tempo de execucao
- Cada descoberta pode gerar novas subtarefas
- Adaptavel a situacoes imprevistas
- Menos previsivel — resultado pode variar entre execucoes

**Exemplo classico — Adicionar Testes a Codebase Legado:**
```
Passo 1: Mapear estrutura do projeto (descobre 47 arquivos, 0 testes)
Passo 2: Identificar areas de alto impacto (descobre que 3 modulos tem mais bugs)
Passo 3: Criar plano priorizado (decide comecar pelo modulo de pagamento)
Passo 4: Gerar testes para modulo de pagamento
Passo 5: [Adapta] Descobre dependencia circular — precisa refatorar primeiro
Passo 6: [Nova subtarefa] Refatorar dependencia circular
Passo 7: Retomar geracao de testes
```

**Quando usar:** Tarefas exploratórias onde voce nao sabe de antemao o que vai encontrar. Exemplos: investigacao de bugs, adicao de testes a codigo legado, pesquisa multi-fonte.

**Limitacao critica:** Menos previsivel. O agente pode seguir tangentes improdutivas ou gerar subtarefas demais. O custo total e dificil de estimar antecipadamente.

### O Problema da Diluicao de Atencao (Attention Dilution)

Diluicao de atencao acontece quando um agente processa contexto demais em uma unica passada. O resultado e inconsistencia: profundidade desigual e criterios que mudam ao longo do processamento.

**Sintomas classicos:**
1. **Profundidade desigual:** Feedback detalhado para os primeiros itens, superficial para os ultimos
2. **Criterios inconsistentes:** Marca algo como problema no item 3, aprova o mesmo pattern no item 11
3. **Omissoes seletivas:** Bugs obvios passam despercebidos em itens do meio ou final do lote

**Por que acontece:** O modelo tem uma janela de contexto finita. Quando voce coloca 14 arquivos nessa janela, o modelo precisa dividir sua "atencao" entre todos. Os primeiros recebem mais atencao (primacy bias), e a capacidade de manter criterios consistentes degrada conforme o contexto cresce.

**A solucao: Arquitetura Multi-Pass**

```
PASSO 1 — Analise Local (por arquivo):
  Para cada arquivo individualmente:
    - Analise focada com criterios especificos
    - Output estruturado por arquivo

PASSO 2 — Integracao Cross-File:
  Com os resultados do passo 1:
    - Verificar consistencia de criterios entre arquivos
    - Identificar patterns que cruzam arquivos
    - Detectar duplicacao de patterns/problemas

PASSO 3 — Sintese:
  - Consolidar findings
  - Priorizar por severidade
  - Gerar relatorio final
```

**Regra pratica para o exame:** Se o cenario descreve inconsistencia em processamento de multiplos itens, a causa raiz quase sempre e diluicao de atencao, e a solucao e multi-pass.

### Comparativo Rapido

| Aspecto | Pipeline Fixo | Decomposicao Dinamica |
|---------|---------------|----------------------|
| Etapas | Predeterminadas | Geradas em runtime |
| Previsibilidade | Alta | Baixa |
| Adaptabilidade | Nenhuma | Alta |
| Custo estimavel | Sim | Dificil |
| Melhor para | Tarefas estruturadas | Investigacao exploratoria |
| Risco principal | Rigidez | Tangentes improdutivas |

---

## Armadilhas do Exame

1. **"Single-pass com janela grande resolve"** — ERRADO. Janela de contexto grande nao elimina diluicao de atencao. O problema nao e caber na janela, e a degradacao de consistencia quando o contexto e grande demais. Multi-pass e a solucao correta.

2. **"Pipeline fixo e sempre inferior a decomposicao dinamica"** — ERRADO. Para tarefas previsiveis e estruturadas, pipeline fixo e mais confiavel e reproduzivel. Decomposicao dinamica so e melhor quando o caminho nao e conhecido antecipadamente.

3. **"Resumir os achados antes da passada cross-file"** — CUIDADO. A passada cross-file precisa de detalhes suficientes para detectar inconsistencias. Resumir demais perde os detalhes necessarios para comparacao.

4. **"Adicionar mais instrucoes ao prompt resolve inconsistencia"** — ERRADO. Se o problema e diluicao de atencao, instrucoes melhores nao ajudam — o modelo nao esta ignorando instrucoes, esta perdendo capacidade de aplicar criterios consistentemente sob carga de contexto.

5. **"Decomposicao dinamica = sem estrutura"** — ERRADO. Decomposicao dinamica tem estrutura (mapear, priorizar, executar, adaptar), mas as subtarefas especificas sao geradas em runtime.

---

## Lab Pratico (70%)

### Lab 1: Diagnosticando Diluicao de Atencao

**Cenario:** Voce e o arquiteto de um sistema onde o Claude faz code review. Um desenvolvedor reclama:

> "O Claude deu feedback incrivel para os 3 primeiros arquivos do meu PR, mas nos ultimos 4 arquivos ele aprovou tudo sem comentarios. Pior, ele marcou `await` sem `try/catch` como critical no `auth.ts` mas ignorou o MESMO pattern no `payment.ts`. Esse e exatamente o tipo de bug que causou o incidente da semana passada."

**Tarefa:** Projete a arquitetura multi-pass que resolve esse problema. Use o Claude para ajudar:

```
Voce e um arquiteto de sistemas agenticos. Tenho um code review agent
que processa PRs com muitos arquivos (10-20 arquivos).

Problema atual:
- Feedback detalhado para os primeiros arquivos, superficial para os ultimos
- Criterios inconsistentes: marca pattern X como bug no arquivo 3,
  aprova pattern X identico no arquivo 11
- Bugs obvios ignorados nos arquivos do meio/final do lote

Projete uma arquitetura multi-pass com:
1. Passada local: como cada arquivo e analisado individualmente
2. Passada cross-file: como garantir consistencia de criterios
3. Passada de sintese: como consolidar o relatorio final

Para cada passada, defina:
- Input esperado
- Output estruturado
- Criterios de qualidade

Considere que o PR medio tem 14 arquivos e o budget maximo e 3 minutos
de processamento total.
```

**O que observar:**
- A passada local deve ter criterios fixos aplicados a cada arquivo
- A passada cross-file deve explicitamente comparar findings entre arquivos
- O output de cada passada deve ser estruturado (nao prosa livre)

---

### Lab 2: Pipeline Fixo vs. Dinamico — Escolha Correta

**Cenario:** Dois projetos diferentes precisam de automacao. Para cada um, decida qual estrategia de decomposicao usar e justifique.

**Projeto A — Geracao de Changelog:**
```
Input: Lista de commits desde o ultimo release
Output: Changelog formatado com categorias (feat, fix, chore, breaking)
Regras: Seguir Conventional Commits, agrupar por categoria, ordenar por impacto
```

**Projeto B — Investigacao de Incidente em Producao:**
```
Input: Alerta de "latencia acima de 5s no endpoint /checkout"
Output: Root cause analysis com remediacoes
Contexto: Pode ser banco, rede, codigo, config, dependencia externa, etc.
```

**Tarefa:** Use o Claude para explorar ambos os cenarios:

```
Para cada projeto abaixo, determine:
1. Estrategia de decomposicao (pipeline fixo ou dinamica adaptativa)
2. Justificativa baseada nas caracteristicas da tarefa
3. As etapas/subtarefas que voce definiria
4. O principal risco da estrategia escolhida e como mitiga-lo

Projeto A — Geracao de Changelog:
- Input: commits desde ultimo release
- Output: changelog categorizado
- Estrutura e 100% previsivel

Projeto B — Investigacao de Incidente:
- Input: alerta de latencia alta
- Output: root cause analysis
- Causa pode estar em qualquer camada do sistema
```

**Resultado esperado:**
- Projeto A = Pipeline fixo (etapas conhecidas: parse commits -> categorizar -> ordenar -> formatar)
- Projeto B = Decomposicao dinamica (cada descoberta direciona proxima investigacao)

---

### Lab 3: Construindo um Multi-Pass Review Real

**Tarefa:** Implemente um prompt chain de 3 passadas para code review. Execute cada passada separadamente no Claude.

**Passada 1 — Analise Local (execute para cada "arquivo"):**

```
Voce e um code reviewer focado. Analise APENAS o arquivo abaixo.
Nao considere outros arquivos. Aplique EXATAMENTE estes criterios:

CRITERIOS:
- [SEC] Seguranca: inputs nao validados, SQL injection, secrets hardcoded
- [ERR] Error handling: await sem try/catch, erros silenciados, missing fallback
- [PERF] Performance: queries N+1, loops desnecessarios, missing cache

Para cada finding, retorne EXATAMENTE este formato:
- Criterio: [SEC|ERR|PERF]
- Linha: numero
- Severidade: critical|warning|info
- Descricao: o que esta errado
- Sugestao: como corrigir

Arquivo: auth.ts
---
async function login(email, password) {
  const user = await db.query(`SELECT * FROM users WHERE email = '${email}'`);
  if (user && user.password === password) {
    const token = jwt.sign({ id: user.id }, "my-secret-key-123");
    return { token };
  }
  return null;
}
---
```

Agora execute para o segundo "arquivo":

```
[Mesmo prompt de criterios acima]

Arquivo: payment.ts
---
async function processRefund(userId, amount) {
  const balance = await getBalance(userId);
  if (balance >= amount) {
    await db.query(`UPDATE accounts SET balance = balance - ${amount} WHERE user_id = '${userId}'`);
    await sendNotification(userId, "Refund processed");
    return { success: true };
  }
  return { success: false, reason: "Insufficient balance" };
}
---
```

**Passada 2 — Integracao Cross-File:**

```
Voce e um reviewer de consistencia. Abaixo estao os findings de analises
individuais de 2 arquivos. Sua tarefa e:

1. Verificar se os MESMOS criterios foram aplicados igualmente
2. Identificar patterns que aparecem em ambos os arquivos
3. Detectar qualquer inconsistencia na avaliacao

[Cole aqui os outputs da Passada 1]

Retorne:
- Patterns compartilhados (mesma issue em multiplos arquivos)
- Inconsistencias de criterio (algo marcado em um arquivo mas ignorado em outro)
- Issues cross-file (dependencias entre arquivos)
```

**Passada 3 — Sintese Final:**

```
Consolide os resultados abaixo em um relatorio final de code review.
Ordene por severidade (critical primeiro).
Agrupe findings relacionados.
Destaque patterns sistêmicos que indicam problemas arquiteturais.

[Cole aqui os outputs da Passada 1 + Passada 2]
```

**O que observar:**
- A passada 1 deve encontrar SQL injection em AMBOS os arquivos
- A passada 1 deve encontrar falta de try/catch em AMBOS os arquivos
- A passada 2 deve confirmar consistencia (ou flaggar inconsistencia)
- A passada 3 deve identificar SQL injection como pattern sistemico, nao bug isolado

---

### Lab 4: Simulando Decomposicao Dinamica

**Cenario:** Use o Claude como agente de investigacao com decomposicao dinamica.

```
Voce e um agente de investigacao de incidentes. Trabalhe de forma iterativa:
a cada passo, analise o que descobriu e decida o proximo passo.

Incidente: "Sistema de e-commerce reportando timeout no endpoint /checkout
desde 14:30. Nenhum deploy foi feito hoje. Metricas mostram CPU normal,
memoria normal, mas conexoes de banco subiram de 50 para 450."

Para cada passo:
1. Diga o que voce vai investigar e POR QUE
2. Eu vou te dar o resultado da investigacao
3. Baseado no resultado, decida o proximo passo

Comece com o Passo 1.
```

Depois que o Claude responder, simule resultados:
- Se ele investigar conexoes de banco: "Pool de conexoes configurado para max 500. Queries lentas aumentaram 10x. A query mais lenta e SELECT * FROM orders WHERE status = 'pending' — full table scan, 2M registros."
- Se ele investigar queries: "Index em orders.status foi removido por uma migration de limpeza executada ontem as 23:00."
- Se ele investigar a migration: "Migration `20240115_cleanup.sql` removeu 12 indices considerados 'nao utilizados' baseado em pg_stat_user_indexes."

**O que observar:**
- O Claude deve adaptar os proximos passos baseado em cada descoberta
- O caminho de investigacao nao poderia ser predeterminado (pipeline fixo nao funcionaria aqui)
- Cada descoberta gera naturalmente a proxima pergunta

---

## Questoes de Simulado

**Questao 1:**
Um agente de code review processa PRs com 10-20 arquivos. Desenvolvedores reportam que o agente da feedback detalhado para os primeiros 5 arquivos mas aprova os ultimos com comentarios genericos. Alem disso, o agente marca `console.log` como warning no arquivo 2 mas ignora o mesmo pattern no arquivo 15. Qual e a causa raiz e a solucao correta?

A) O prompt do agente nao e especifico o suficiente sobre criterios de review. Solucao: adicionar instrucoes mais detalhadas ao system prompt.

B) A janela de contexto esta sendo excedida. Solucao: usar um modelo com janela de contexto maior.

C) O agente sofre de diluicao de atencao em single-pass. Solucao: implementar arquitetura multi-pass com analise per-file seguida de passada cross-file de integracao.

D) O agente precisa de few-shot examples para manter consistencia. Solucao: incluir 3-4 exemplos de review correto no prompt.

---

**Questao 2:**
Uma equipe precisa automatizar a geracao de changelogs a partir de commits. O formato e fixo (Conventional Commits), as categorias sao conhecidas (feat, fix, chore, breaking), e o output segue um template predefinido. Qual estrategia de decomposicao e mais adequada?

A) Decomposicao dinamica adaptativa, pois o agente precisa analisar cada commit para decidir a categoria.

B) Pipeline sequencial fixo com etapas predeterminadas: parse commits, categorizar, ordenar, formatar.

C) Combinacao de ambas: pipeline fixo para parse e categorizar, dinamica para formatar baseado no conteudo.

D) Single-pass sem decomposicao, pois a tarefa e simples o suficiente para processar de uma vez.

---

**Questao 3:**
Um agente de investigacao de incidentes recebe o alerta: "Latencia de 10s no /api/search." Ao investigar, descobre que o Elasticsearch esta com load alto. Qual estrategia de decomposicao e mais adequada para a investigacao completa?

A) Pipeline fixo: verificar aplicacao, depois banco, depois rede, depois infra — nessa ordem sempre.

B) Decomposicao dinamica adaptativa: cada descoberta direciona a proxima investigacao. Apos descobrir load no ES, investigar queries recentes, shard distribution, ou cluster health baseado em metricas adicionais.

C) Multi-pass: primeira passada checa todos os componentes superficialmente, segunda passada investiga os com problemas.

D) Single-pass com prompt detalhado listando todos os possiveis cenarios de falha para o agente avaliar de uma vez.

---

**Questao 4:**
Em uma arquitetura multi-pass para code review, qual e a funcao correta da passada cross-file?

A) Re-analisar cada arquivo com mais profundidade do que a passada local.

B) Resumir os findings da passada local em um formato mais conciso.

C) Verificar consistencia de criterios entre arquivos e identificar patterns que cruzam multiplos arquivos.

D) Priorizar os findings por severidade e gerar o relatorio final para o desenvolvedor.

---

**Questao 5:**
Uma equipe tem um agente que adiciona testes a um codebase legado sem testes. Na primeira execucao, o agente gera testes excelentes. Na segunda execucao com outro modulo, ele descobre uma dependencia circular que impede testes unitarios. Qual estrategia lida melhor com esse cenario?

A) Pipeline fixo com uma etapa adicional de "deteccao de dependencias circulares" antes da geracao de testes.

B) Decomposicao dinamica adaptativa, onde o agente pode gerar subtarefas de refatoracao quando encontra bloqueios inesperados.

C) Dois pipelines fixos separados: um para modulos sem dependencias circulares, outro para modulos com dependencias.

D) Single-pass com instrucoes para "lidar com dependencias circulares se encontradas."

<details>
<summary>Clique para ver o gabarito</summary>

**Questao 1: C**
Diluicao de atencao e a causa raiz quando o agente processa muitos itens em single-pass e mostra profundidade desigual + criterios inconsistentes. A solucao e multi-pass. (A) esta errada: o problema nao e falta de instrucoes, e sobrecarga de contexto. (B) esta errada: janela maior nao resolve diluicao de atencao. (D) esta errada: few-shot nao resolve inconsistencia causada por sobrecarga de contexto.

**Questao 2: B**
A tarefa tem estrutura 100% previsivel, formato conhecido e etapas claras. Pipeline fixo e a escolha correta. (A) esta errada: decomposicao dinamica e overkill para uma tarefa estruturada. (C) esta errada: nao ha razao para parte dinamica quando o formato e fixo. (D) esta errada: mesmo tarefas simples se beneficiam de etapas claras para reproducibilidade.

**Questao 3: B**
Investigacao de incidentes e o caso classico para decomposicao dinamica: voce nao sabe de antemao o que vai encontrar, e cada descoberta direciona a proxima etapa. (A) esta errada: pipeline fixo nao se adapta a descobertas — seguiria verificando rede e infra mesmo apos encontrar o problema no ES. (C) esta errada: multi-pass e para garantir consistencia em processamento de muitos itens, nao para investigacao. (D) esta errada: single-pass com todos os cenarios sofre de diluicao de atencao.

**Questao 4: C**
A passada cross-file existe especificamente para verificar consistencia entre arquivos e detectar patterns inter-arquivo. (A) esta errada: re-analise e funcao da passada local, nao cross-file. (B) esta errada: resumir perde detalhes necessarios para comparacao. (D) esta errada: priorizacao e sintese sao funcao da passada final, nao da cross-file.

**Questao 5: B**
Dependencias circulares sao descobertas imprevistas que requerem subtarefas nao planejadas (refatoracao antes de testes). Decomposicao dinamica lida com isso naturalmente. (A) esta errada: adicionar uma etapa fixa para cada possivel bloqueio nao escala. (C) esta errada: pre-classificar modulos requer a mesma investigacao que a decomposicao dinamica faria. (D) esta errada: single-pass com instrucoes genericas nao da ao agente a estrutura para lidar com bloqueios complexos.

</details>

---

## Checkpoint Feynman

Antes de avancar, responda SEM consultar o material:

1. **Qual a diferenca fundamental entre pipeline fixo e decomposicao dinamica?** (Dica: pense em quando as etapas sao definidas)
2. **O que e diluicao de atencao e quais sao seus 3 sintomas?** (Dica: pense no professor corrigindo provas)
3. **Por que "usar um modelo com janela de contexto maior" NAO resolve diluicao de atencao?** (Dica: o problema nao e espaco)
4. **Quais sao as 3 passadas de uma arquitetura multi-pass para code review?** (Dica: local, cross, sintese)
5. **Em qual cenario voce escolheria pipeline fixo ao inves de decomposicao dinamica?** (Dica: previsibilidade)

Se nao conseguiu responder com confianca, releia o modulo antes de prosseguir.

<details>
<summary>Clique para ver as respostas de referencia</summary>

1. **Pipeline fixo** define etapas em tempo de design (antes da execucao). **Decomposicao dinamica** gera subtarefas em tempo de execucao baseado em descobertas. A diferenca fundamental e QUANDO as etapas sao definidas.

2. **Diluicao de atencao** acontece quando contexto demais e processado em uma unica passada. Sintomas: (1) profundidade desigual entre itens, (2) criterios inconsistentes — mesmo pattern avaliado diferente em itens distintos, (3) omissoes seletivas — bugs obvios ignorados em itens do meio/final.

3. Janela maior resolve o problema de CABER no contexto, mas diluicao de atencao e sobre CONSISTENCIA de processamento. Mesmo com espaco de sobra, o modelo divide atencao entre todos os itens, e a qualidade degrada conforme a quantidade aumenta. A solucao e multi-pass (menos itens por passada), nao mais espaco.

4. **Passada local:** analise individual de cada arquivo com criterios fixos. **Passada cross-file:** verificacao de consistencia de criterios entre arquivos e deteccao de patterns inter-arquivo. **Passada de sintese:** consolidacao, priorizacao por severidade e relatorio final.

5. Quando a tarefa tem **estrutura previsivel** — etapas conhecidas, formato definido, sem descobertas que mudam o caminho. Exemplos: geracao de changelog, validacao de compliance, transformacao de dados. Pipeline fixo e mais reproduzivel e o custo e estimavel.

</details>
