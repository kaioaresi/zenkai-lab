# Fase 04 — Toil Elimination & Chaos Engineering

## Pergunta Gatilho

**Quantas horas por semana você passa fazendo a mesma coisa manualmente que poderia ser feita por código?**

Seja honesto. Contar quanto containers estão rodando. Reiniciar serviços que caíram. Verificar se os certificados SSL estão próximos do vencimento. Rodar os mesmos queries de diagnóstico toda vez que um alerta dispara. Estas coisas parecem pequenas, mas somadas ao longo do ano elas representam semanas de trabalho que poderiam ser investidas em melhorar o sistema.

Agora a segunda pergunta: **você tem certeza que o seu sistema sobrevive a falhas que você ainda não testou?**

"Funciona em produção" e "sobrevive a qualquer falha" são coisas muito diferentes.

Esta fase trata de ambos os problemas: eliminar trabalho que não deveria existir e provar, com experimentos controlados, que o sistema é tão resiliente quanto você acredita que é.

---

## Analogia Feynman

**Sobre Toil:**

Imagine um médico que toda manhã entra no hospital e verifica manualmente cada paciente internado para saber se alguém piorou durante a noite — sem monitores, sem alarmes, sem sistema. É trabalho necessário? Sim. É trabalho que escala? Não. Com 10 pacientes, funciona. Com 100, é impossível. Com 1.000, é loucura.

Toil é como matar mosquitos um a um em vez de drenar o pântano. Você pode ficar matando mosquitos para sempre — eles continuam chegando, você continua matando, e o pântano nunca diminui. A única solução real é parar e drenar.

**Sobre Chaos Engineering:**

Bombeiros não esperam o incêndio acontecer para descobrir que o hidrante está entupido. Eles fazem simulacros. Testam o equipamento. Praticam a evacuação.

Engenheiros que nunca testam falhas em produção são como bombeiros que nunca treinaram. Quando o incêndio acontece — e vai acontecer — é a primeira vez que eles lidam com a situação real, exaustos, sob pressão.

Chaos Engineering é o simulacro. É a diferença entre descobrir que seu circuit breaker não funciona durante um experimento planejado vs descobrir durante um incidente às 3 da manhã.

---

## Conceitos Fundamentais

### 1. Toil: Definição e Características

**Toil** é o tipo de trabalho operacional ligado a rodar um serviço de produção que tem as seguintes características:

| Característica | Descrição | Exemplo |
|----------------|-----------|---------|
| **Manual** | Requer intervenção humana para ser executado | Verificar manualmente se pods estão healthy |
| **Repetitivo** | É feito repetidamente, da mesma forma | Reiniciar serviço a cada Monday morning |
| **Automatizável** | Poderia ser feito por código sem perda de valor | Script que detecta e reinicia pods unhealthy |
| **Tático** | Resolve problema imediato sem valor duradouro | Limpar logs de disco que lotou novamente |
| **Escala com tráfego** | Fica pior conforme o sistema cresce | Adicionar usuário manualmente em sistema crescente |

**Toil vs Trabalho de Engenharia:**

```
Toil:               "Reiniciei o serviço manualmente pela 5ª vez este mês"
Engenharia:         "Implementei auto-restart + health check para eliminar reinicializações manuais"

Toil:               "Rodei o script de backup manualmente toda semana"
Engenharia:         "Configurei e monitorei o sistema automatizado de backup"

Toil:               "Verifiquei 20 dashboards para confirmar que o deploy estava OK"
Engenharia:         "Criei smoke test automático pós-deploy que valida os 20 checks em 2 minutos"
```

**Exemplos concretos de toil em ambientes SRE:**
- Reiniciar pods/serviços que caem ciclicamente por causa não investigada
- Rotação manual de logs antes do disco encher
- Verificação manual de certificados SSL próximos do vencimento
- Adicionar/remover usuários de grupos de acesso manualmente
- Escalar instâncias manualmente durante picos previsíveis de tráfego
- Executar queries de diagnóstico toda vez que um alerta dispara (vs automatizar no runbook)
- Checar manualmente se jobs batch completaram com sucesso

---

### 2. Toil Budget: Como Medir e Gerenciar

O Google SRE Book estabelece uma regra: **nenhum engineer deve gastar mais de 50% do seu tempo em toil**. Abaixo de 50%, o resto do tempo é investido em engenharia real que elimina toil futuro. Acima de 50%, o engenheiro está em modo survival e não consegue melhorar o sistema.

**Como calcular o toil budget:**

```
# Passo 1: Listar todas as atividades operacionais recorrentes da última sprint
# Passo 2: Para cada atividade, registrar:
#   - Frequência (diário, semanal, por incidente)
#   - Tempo médio por ocorrência (em minutos)
#   - Automatable? (sim/não)

# Fórmula:
toil_por_semana = SUM(frequência_semanal × tempo_por_ocorrência)
toil_percentual = toil_por_semana / horas_totais_trabalho × 100

# Exemplo:
# Reiniciar pod que cai: 3x/semana × 15 min = 45 min/semana
# Checar disco manualmente: 5x/semana × 5 min = 25 min/semana
# Processar on-boarding manual: 2x/semana × 30 min = 60 min/semana
# Verificar certificados: 1x/semana × 20 min = 20 min/semana
# Total: 150 min/semana = 2.5 horas
# Em 40h/semana: 6.25% de toil (saudável)
# Em contexto com mais atividades: pode facilmente chegar a 40-60%
```

**ROI de automação:**

```
roi_automação = (tempo_economizado_por_ano) / (tempo_investido_na_automação)

# Exemplo:
# Atividade: verificação manual de certificados SSL
# Frequência: 2x/semana × 20 min = ~34 horas/ano
# Investimento para automatizar: 4 horas de desenvolvimento
# ROI = 34/4 = 8.5x (retorna o investimento em ~6 semanas)

# Regra geral: qualquer automação com ROI > 3x em 1 ano vale a pena
```

---

### 3. Eliminando Toil: Priorização

Nem todo toil deve ser eliminado imediatamente. Use esta matriz de priorização:

```
                    ALTO IMPACTO
                         |
        ELIMINAR         |      INVESTIGAR ROOT CAUSE
        PRIMEIRO         |      (pode ser sintoma de bug)
                         |
HIGH ←—————————————————————————————————→ LOW
AUTOMATABLE              |              AUTOMATABLE
                         |
        ACEITAR          |      DOCUMENTAR
        (temporário)     |      E MONITORAR
                         |
                    BAIXO IMPACTO
```

**Critérios para priorizar:**
1. Toil que ocorre > 3x/semana → automatize primeiro
2. Toil que escala com tráfego → automatize antes de crescer mais
3. Toil em caminho crítico de on-call → automatize para reduzir MTTR
4. Toil que outros times também fazem → automatize e compartilhe

---

### 4. Chaos Engineering: Princípios Fundamentais

Chaos Engineering é a disciplina de experimentar em um sistema distribuído para construir confiança na capacidade do sistema de suportar condições turbulentas em produção.

**Os 5 Princípios ([principlesofchaos.org](https://principlesofchaos.org/)):**

1. **Construir hipótese sobre steady state**: defina como o sistema se comporta normalmente antes de injetar falhas

2. **Variar eventos do mundo real**: simule falhas que realmente acontecem: latência de rede, crash de instância, partição de rede, esgotamento de disco

3. **Executar em produção**: o valor máximo vem de experimentos em produção — staging não tem as mesmas condições. Comece com blast radius pequeno.

4. **Automatizar experimentos continuamente**: experimentos manuais são valiosos, mas automação contínua é o objetivo final (chaos monkey, etc.)

5. **Minimizar blast radius**: comece com impacto mínimo e expanda conforme confiança cresce

**Estrutura de um experimento de Chaos:**

```
1. Steady State Hypothesis:
   - O que é "normal" para este sistema?
   - Métricas que provam que está normal: error_rate < 0.1%, p99 < 300ms

2. Experiment Design:
   - Qual falha será injetada? (ex: latência de 500ms em S3)
   - Qual é o blast radius? (ex: 10% do tráfego, apenas em staging-prod)
   - Como reverter? (remover toxic, feature flag, etc.)
   - Duração do experimento: 15 minutos

3. Execute:
   - Injetar falha
   - Observar métricas
   - Registrar tudo

4. Validate or Refute:
   - O sistema manteve o steady state? (sim = hipótese confirmada)
   - O sistema degradou? (não = hipótese refutada, encontrou weakness)

5. Action Items:
   - Se refutada: corrigir a weakness encontrada
   - Se confirmada: documentar e expandir o experimento
```

---

### 5. Game Days

**Game Day** é uma sessão planejada onde o time deliberadamente causa falhas no sistema e pratica a resposta. É o equivalente a um exercício de incêndio para times de SRE.

**Estrutura de um Game Day:**
```
Antes:
  - Definir cenário de falha
  - Preparar ambiente de observabilidade
  - Comunicar stakeholders (não é incidente real)
  - Definir "stop conditions" (quando parar o exercício se piorar demais)

Durante:
  - Injetar falha no horário planejado
  - Conduzir resposta como se fosse incidente real
  - Observadores documentam o que o time faz (não intervêm)

Depois:
  - Retrospectiva: o que funcionou, o que falhou
  - Postmortem do Game Day
  - Action items para fortalecer o sistema e os processos
```

---

### 6. Load Testing com k6

**k6** é uma ferramenta de load testing open source escrita em Go, com scripts em JavaScript. É moderna, scriptável, e integra nativamente com Prometheus e Grafana.

**Conceitos fundamentais:**

```javascript
// Virtual Users (VUs): usuários simulados executando em paralelo
// Duration: por quanto tempo o teste roda
// Ramp-up: aumento gradual de carga para encontrar breaking point
// Thresholds: critérios de aprovação/reprovação do teste

// Métricas chave que o k6 coleta:
// http_req_duration{p(95), p(99)}: latência percentil
// http_req_failed: taxa de erro
// http_reqs: throughput (requests/s)
// vus: virtual users ativos
```

**Conectar resultados de load test ao SLO:**
- Se o SLO define p99 < 300ms, o load test deve verificar que isso se mantém até X VUs
- O breaking point é onde o SLO é violado
- Capacity planning usa o breaking point para definir quando escalar

---

### 7. Capacity Planning Fundamentals

Capacity planning é antecipar quanto recurso você vai precisar antes de precisar.

**Framework básico:**

```
1. Medir uso atual: CPU, memória, latência, throughput por instância
2. Identificar o fator limitante: qual recurso esgota primeiro?
3. Projetar crescimento: se tráfego dobrar, quanto recurso você precisa?
4. Definir headroom: quanto buffer você mantém (tipicamente 30-50%)
5. Estabelecer thresholds de escala: quando provisionar mais capacidade?

Fórmula simples de capacidade:
capacidade_necessária = tráfego_atual × fator_crescimento × (1 + headroom)

Exemplo:
  tráfego_atual = 1000 RPS
  crescimento_esperado_6m = 2x
  headroom = 40%
  capacidade_necessária = 1000 × 2 × 1.4 = 2800 RPS de capacidade planejada
```

---

## Labs

| # | Título | Objetivo | Tempo Estimado |
|---|--------|----------|----------------|
| [Lab 01](./labs/lab_01_toil_automation.md) | Toil Identification & Automation | Mapear toil, calcular custo, e automatizar com script Python + systemd/cron | 90 min |
| [Lab 02](./labs/lab_02_chaos_engineering.md) | Chaos Engineering & Load Testing | Primeiro experimento de chaos com toxiproxy + load test com k6 | 120 min |

---

## Exercícios

| # | Título | Objetivo | Entregável |
|---|--------|----------|------------|
| [Ex 01](./exercicios/ex_01_automacao_toil.md) | On-call Automation Script | Script Python completo para checks de on-call com Prometheus exporter | Script Python funcional |
| [Ex 02](./exercicios/ex_02_load_test.md) | Load Testing com SLO Validation | Script k6 que verifica SLO até o breaking point | Script k6 + relatório de resultados |
| [Ex 03](./exercicios/ex_03_projeto_final.md) | Projeto Final: SRE Design Completo | Design completo de SRE para serviço fictício, da fundação ao chaos engineering | Documento de design completo |

---

## Critérios de Conclusão

- [ ] Completou Lab 01: script de automação executa sem intervenção, gera log estruturado, e calcula corretamente o ROI do toil eliminado
- [ ] Completou Lab 02: experimento de chaos com hipótese documentada + resultado observado + action item definido; load test identificou breaking point
- [ ] Completou Ex 01: script Python com todos os checks, saída JSON estruturada, exit codes corretos, e bonus do Prometheus exporter
- [ ] Completou Ex 02: script k6 com ramp-up progressivo, thresholds ligados ao SLO, e relatório com breaking point identificado
- [ ] Completou Ex 03: projeto final com todos os 8 componentes preenchidos e rubrica >= 80%
- [ ] Consegue explicar a diferença entre toil e trabalho de engenharia sem consultar material
- [ ] Consegue estruturar um experimento de chaos engineering do zero (hipótese → execução → conclusão)

---

## Referências

- [Google SRE Book — Eliminating Toil](https://sre.google/sre-book/eliminating-toil/)
- [Google SRE Book — Practical Alerting](https://sre.google/sre-book/practical-alerting/)
- [Principles of Chaos Engineering](https://principlesofchaos.org/)
- [Netflix Chaos Monkey](https://github.com/Netflix/chaosmonkey)
- [k6 Documentation](https://k6.io/docs/)
- [Grafana k6 — Getting Started](https://k6.io/docs/get-started/running-k6/)
- [Toxiproxy GitHub](https://github.com/Shopify/toxiproxy)
- [Google SRE Workbook — Chapter 4: Monitoring](https://sre.google/workbook/monitoring/)
