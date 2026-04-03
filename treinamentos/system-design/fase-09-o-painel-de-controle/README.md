# Fase 9: O Painel de Controle

> **Pergunta Gatilho:** Se seu sistema esta "no ar", mas voce nao sabe dizer se ele esta lento, quebrando, degradado ou apenas silenciosamente mentindo para os usuarios, voce realmente tem observabilidade?

---

## A Analogia Feynman: O Aviao

Um piloto nao decola olhando so para a janela. Ele olha para um painel.

- **Velocidade** diz se o aviao esta rapido o suficiente
- **Altitude** diz se ele esta na altura certa
- **Combustivel** diz se ele consegue chegar
- **Temperatura** diz se algo esta aquecendo demais
- **Alarmes** dizem quando algo passou do limite

```
PAINEL BOM

  +--------------------------------------------------+
  | Velocidade: 820 km/h   Altitude: 35.000 ft       |
  | Combustivel: 62%       Motor: OK                 |
  | Pressao cabine: OK     Alarme: NENHUM            |
  +--------------------------------------------------+

PAINEL RUIM

  +--------------------------------------------------+
  | "Voce vai descobrir que algo esta errado quando  |
  | o aviao comecar a cair."                        |
  +--------------------------------------------------+
```

**Feynman diria:** *"Se voce nao consegue ver o que o sistema esta fazendo, ele pode estar quebrado ha horas e voce nem saber."*

---

## Conceito Core: Observabilidade

Observabilidade nao e "ter logs". E a capacidade de entender o estado interno de um sistema a partir das saidas que ele produz.

### Tres Sinais Basicos

1. **Logs**: o que aconteceu
2. **Metrics**: quanto aconteceu e com que frequencia
3. **Traces**: por onde a requisicao passou

Esses tres sinais existem para responder perguntas diferentes.

| Sinal | Responde | Exemplo |
|---|---|---|
| Logs | O que aconteceu exatamente? | "Checkout falhou ao chamar pagamento" |
| Metrics | O problema esta crescendo? | "p95 subiu de 120ms para 900ms" |
| Traces | Onde esta o gargalo? | "A latencia esta no servico de precificacao" |

### Correlation ID

Em sistemas distribuidos, uma requisicao pode atravessar varios servicos. Sem um identificador comum, o diagnostico vira adivinhacao.

```
Cliente -> API -> Auth -> Catalogo -> Preco -> Estoque -> Pagamento
            |        |        |         |         |          |
            +--------+--------+--------+---------+----------+
                     correlation_id: abc-123
```

Use correlation ID para:
- seguir uma request de ponta a ponta
- correlacionar logs entre servicos
- unir metricas com um incidente especifico

### Health, Readiness e Liveness

Esses checks nao sao a mesma coisa.

| Check | Pergunta | Uso |
|---|---|---|
| Liveness | O processo esta vivo? | Reiniciar container travado |
| Readiness | Este servico pode receber trafego? | Tirar do load balancer durante startup/dependencias indisponiveis |
| Health | O sistema como um todo esta saudavel? | Visao operacional e automacao |

**Erro comum:** responder `200 OK` em todo endpoint de health enquanto o banco esta morto.

---

## As Medidas Que Importam

### Golden Signals

O Google popularizou quatro sinais que normalmente revelam o estado real do sistema:

- **Latency**
- **Traffic**
- **Errors**
- **Saturation**

```
LATENCY    -> o usuario esta esperando demais?
TRAFFIC    -> a carga esta crescendo ou caiu?
ERRORS     -> a taxa de falha subiu?
SATURATION -> algum recurso chegou no limite?
```

### RED e USE

Para sistemas de servico, RED e mais direto. Para infraestrutura, USE e mais util.

#### RED

- **Rate**: requisicoes por segundo
- **Errors**: taxa de erro
- **Duration**: latencia por percentis

#### USE

- **Utilization**: quanto do recurso esta sendo usado
- **Saturation**: quanto da fila/buffer esta cheio
- **Errors**: erros do recurso

| Modelo | Melhor para | Exemplo |
|---|---|---|
| RED | APIs e microservicos | request rate, error rate, p95 |
| USE | CPU, memoria, disco, rede | CPU 95%, fila de disco, packet drops |

### p50, p95, p99 e p99.9

Media esconde cauda. Staff engineer olha cauda.

| Percentil | O que indica | Quando usar |
|---|---|---|
| p50 | caso tipico | visao geral |
| p95 | maioria dos usuarios | limites aceitaveis |
| p99 | cauda ruim | SLO realista de experiencia |
| p99.9 | incidentes raros, mas caros | sistemas de alta sensibilidade |

```
Se p50 esta bom e p99 esta pessimo, voce nao tem um sistema bom.
Voce tem um sistema com cauda ruim.
```

---

## SLI, SLO e SLA

Esses tres termos sao parecidos, mas nao sao a mesma coisa.

| Termo | Significado | Exemplo |
|---|---|---|
| SLI | medida observavel | 99.95% das requests com sucesso |
| SLO | alvo interno | "nosso alvo e 99.9%" |
| SLA | compromisso com cliente | contrato com penalidade se cair abaixo |

### Error Budget

Se o SLO e 99.9%, voce tem 0.1% de erro permitido.
Esse espaco e o **error budget**.

```
SLO 99.9%  -> erro permitido de 0.1%
Em 30 dias -> cerca de 43.2 minutos de indisponibilidade
```

Usos do error budget:
- decidir quando acelerar deploys
- decidir quando pausar features e corrigir estabilidade
- discutir trade-off entre velocidade de entrega e confiabilidade

**Staff-level insight:** se o time consome todo o budget de erro toda semana, o problema nao e o alerta. O problema e a arquitetura.

---

## Logs Que Servem

Logs ruins sao ruido. Logs uteis sao evidencia.

### O que um log precisa ter

- timestamp
- nivel
- correlation_id
- servico
- operacao
- contexto minimo
- erro com causa raiz, quando houver

```
RUIM
[ERROR] payment failed

UTIL
ts=2026-04-03T10:22:11Z level=error service=checkout correlation_id=abc-123
message="payment failed" reason="timeout calling gateway" retryable=true
```

### Niveis

| Nivel | Uso |
|---|---|
| DEBUG | investigacao local e detalhada |
| INFO | eventos normais de negocio |
| WARN | degradacao ou comportamento incomum |
| ERROR | falha de operacao |
| FATAL | processo nao consegue continuar |

**Regra pratica:** logue o suficiente para diagnosticar, nao tanto a ponto de afogar o sistema e o custo.

---

## Dashboards e Alertas

### Dashboard

Um dashboard bom mostra:
- tendencia
- cauda
- erro
- saturacao
- dependencia critica

Nao e para enfeite. E para responder:
- o que quebrou?
- onde quebrou?
- ha quanto tempo?
- esta piorando?

### Alerting

Alertas bons sao acionaveis.

| Tipo | Exemplo | Bom ou ruim |
|---|---|---|
| Acionavel | "p99 do checkout > 800ms por 10 min" | Bom |
| Inutil | "CPU passou de 50% uma vez" | Ruim |
| Ruido | "Log de erro isolado sem impacto" | Ruim |

**Regras praticas:**
- alerte em sintomas, nao em metricas que nao representam usuario
- use multi-window e multi-burn rate quando possivel
- evite alertar em cada oscilacao curta
- inclua link para runbook no alerta

---

## Runbooks

Runbook e o manual de operacao do incidente.

Ele deve responder:
- o que verificar primeiro
- como confirmar o impacto
- como mitigar
- como fazer rollback
- como escalar para o dono certo

### Estrutura minima

```markdown
1. Sintoma observado
2. Impacto esperado no usuario
3. Passos de triagem
4. Acoes de mitigacao
5. Quando acionar rollback
6. Quando escalar
7. Como validar recuperacao
```

Sem runbook, a resposta ao incidente depende da memoria de uma pessoa. Isso nao escala.

---

## Como Debugar p95/p99

Quando a latencia sobe, nao investigue no escuro.

### Ordem pratica de investigacao

1. Confirmar o sintoma no grafico
2. Separar por rota, endpoint ou servico
3. Ver se o erro veio com saturacao
4. Olhar dependencia externa e banco
5. Correlacionar com deploy recente
6. Buscar traces dos requests lentos
7. Comparar logs das requests boas e ruins

### Causas comuns de cauda ruim

- pool de conexoes esgotado
- lock contention
- query sem indice
- chamada externa lenta
- GC pausando
- cache miss em massa
- fila crescendo
- thread pool saturado

```
O problema quase nunca e "o sistema inteiro ficou lento".
Normalmente e um caminho especifico que ficou ruim.
```

---

## O Que Observar Num Incidente

Quando um incidente acontece, a ordem importa.

### Primeira leitura

- o que o usuario ve?
- quantos usuarios estao afetados?
- o problema e total ou parcial?
- e degradacao, erro ou lentidao?
- ha relacao com deploy, trafego ou dependencia?

### Sinais de severidade

| Sinal | O que indica |
|---|---|
| Erro em rotas criticas | impacto direto no negocio |
| p99 subindo de forma sustentada | cauda do sistema piorando |
| saturacao em fila ou DB | limite de capacidade se aproximando |
| health check vermelho em cascata | risco de outage maior |
| mais retries do que sucesso | sistema se auto-amplificando |

### Perguntas de Staff

- isso e sintoma ou causa?
- qual e o blast radius?
- o que esta mascarando o erro?
- o sistema esta falhando aberto ou fechado?
- existe auto-recovery ou so retry cego?

---

## Mapeamento AWS

| Problema | Servico AWS | Observacao |
|---|---|---|
| Logs centralizados | CloudWatch Logs | consultar por request, erro e periodo |
| Metricas | CloudWatch Metrics | base para alarmes e dashboard |
| Tracing | X-Ray | seguir request distribuida |
| Dashboards | CloudWatch Dashboard | visao executiva e operacional |
| Alarmes | CloudWatch Alarms | acionar via threshold ou composite |
| Auditoria | CloudTrail | quem alterou o que |
| Entrega de logs | Firehose / OpenSearch | analise e busca em escala |

---

## Exercicio de Entrevista

Imagine um e-commerce com:
- checkout lento
- aumento de erro em pagamento
- cache hit ratio em queda
- CPU normal, mas p99 absurdo

Explique, em ordem:

1. Qual e o sintoma principal?
2. Quais metricas voce olha primeiro?
3. Como separa problema de app, banco, cache ou dependencia externa?
4. Que logs voce precisa?
5. Que trace confirma a causa?
6. Que alerta deveria ter disparado antes?
7. Qual runbook seguiria?

Se a resposta nao inclui esses passos, a entrevista ainda esta superficial.

---

## Checklist de Entrevista

Antes de terminar um design, responda:

1. Quais sao os SLI mais importantes para o usuario?
2. Qual SLO realmente reflete o negocio?
3. Qual e o error budget?
4. O dashboard mostra causa ou apenas sintoma?
5. O alerta e acionavel?
6. Existe runbook?
7. Como vou achar a raiz do problema em 5 minutos?

---

## Referencias para esta fase

Base usada para este conteudo:

- `system-design-on-aws.pdf`
- `bytebytego-the-big-archive.pdf`
- `microservices-architecture-design-patterns.pdf`

Temas que mais influenciam esta fase:
- observability and operations
- handling a large-scale outage
- deployment strategies
- CloudWatch, logs, dashboards, traces
- large-scale debugging

---

## Reflexao Final

Se voce nao consegue observar o sistema, voce nao consegue operá-lo.
E se voce nao consegue operar, voce nao pode dizer que arquitetou.
