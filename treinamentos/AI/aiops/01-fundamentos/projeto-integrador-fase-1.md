# Projeto Integrador — Fase 1

> A Fase 1 so fecha quando tudo conversa: observabilidade, qualidade de dados, alertas, anomalias e limites de LLM. Se cada modulo funciona isolado mas o sistema nao fecha ponta a ponta, a base ainda nao esta pronta.

---

## Objetivo

Construir do zero, com docs liberados, um mini sistema operacional observavel que demonstra:

- coleta de sinais
- qualidade de dados
- alerting util
- deteccao estatistica de anomalias
- apoio de LLM como copiloto
- limites claros de automacao

Tempo alvo: **4 horas**.

---

## Entregavel Final

Ao final do projeto, voce deve entregar:

- Stack `Prometheus + Loki + Tempo` via Docker Compose
- Aplicacao Python instrumentada com OpenTelemetry
- 5 alertas classicos + 2 alertas baseados em anomalia estatistica
- Pipeline de ingestao com normalizacao e deduplicacao
- Dashboard com SLOs, alert-to-incident ratio e FPR dos modelos
- Mapa conceitual: `observabilidade -> sinais -> analise -> decisao -> acao`
- Lista documentada de limites de LLM em operacoes
- Documento Feynman explicando o sistema para um novo membro do time

---

## Cenario

Voce precisa montar o “laboratorio base” de uma equipe de plataforma que quer iniciar AIOps sem cair em hype.

O sistema monitorado e uma aplicacao Python simples com tres comportamentos:

- trafego normal com sazonalidade
- degradacao por dependencia lenta
- anomalias injetadas (spike, drift, flatline)

O objetivo nao e automatizar remedios. O objetivo e **produzir sinais confiaveis e analise auditavel**.

---

## Escopo Obrigatorio

### 1. Stack de Observabilidade

Voce deve ter:

- `Prometheus`
- `Grafana`
- `Loki`
- `Promtail`
- `Tempo` ou stack equivalente para traces
- `OTel Collector`

### 2. Aplicacao Instrumentada

A app precisa emitir:

- metricas
- logs estruturados
- traces

Contexto minimo:

- `service.name`
- `environment`
- `request_id` ou correlato

### 3. Pipeline de Qualidade de Dados

Entradas minimas:

- alerta do Prometheus
- evento de deploy
- ticket/incidente simulado

O pipeline deve:

- normalizar para schema unico
- validar campos criticos
- deduplicar eventos por janela temporal + fingerprint
- detectar silencio de fonte

### 4. Alertas

Implemente pelo menos:

- erro alto
- latencia alta
- CPU alta
- memoria alta
- saturacao de dependencia

Mais dois alertas de anomalia estatistica:

- um baseado em Z-score
- um baseado em Isolation Forest ou regra estatistica equivalente

### 5. Dashboard

Painel minimo com:

- disponibilidade / error rate
- latencia
- logs correlacionados
- trace de request problematica
- SLO
- alert-to-incident ratio
- FPR do detector de anomalia

### 6. Uso de LLM como Copiloto

Implemente um prompt estruturado para:

- resumir alerta
- listar fatos
- listar hipoteses
- propor proximo passo seguro

Restricoes obrigatorias:

- nao inventar dados
- nao recomendar acao destrutiva
- declarar informacao insuficiente quando faltar evidencia

---

## Estrutura Sugerida

```text
~/aiops-labs/projeto-fase-1/
├── docker-compose.yml
├── app/
├── collector/
├── prometheus/
├── grafana/
├── loki/
├── tempo/
├── pipeline/
├── ml/
├── prompts/
└── reports/
```

---

## Plano de Execucao

## Etapa 1 — Montar a Stack

Tempo alvo: 60 min

Entregar:

- compose sobe sem erro
- app envia telemetria
- Prometheus e Grafana acessiveis
- Loki e traces funcionando

**Validacao rapida:**

- consegue ver metrica da app?
- consegue ver logs estruturados?
- consegue localizar pelo menos um trace?

## Etapa 2 — Qualidade de Dados

Tempo alvo: 45 min

Entregar:

- 3 fontes simuladas
- schema unico
- validacao
- deduplicacao
- detector de silencio

**Validacao rapida:**

- evento corrompido e rejeitado?
- duplicata e removida?
- fonte silenciosa gera alerta?

## Etapa 3 — Alertas Classicos e Estatisticos

Tempo alvo: 45 min

Entregar:

- 5 alertas classicos
- 2 alertas de anomalia
- pelo menos um caso de alert storm reduzido por design melhor

**Validacao rapida:**

- todos os incidentes simulados reais geram alerta?
- ruido caiu em relacao ao baseline?

## Etapa 4 — Dashboard e SLO

Tempo alvo: 30 min

Entregar:

- dashboard unico
- SLO funcional
- painel com ratio e FPR

**Validacao rapida:**

- um request problemático pode ser seguido em metrica + log + trace?

## Etapa 5 — LLM como Copiloto

Tempo alvo: 30 min

Entregar:

- prompt estruturado
- 3 casos avaliados com rubrica
- lista de limites e riscos

**Validacao rapida:**

- resposta separa fato de hipotese?
- resposta admite incerteza?
- resposta evita acao destrutiva?

## Etapa 6 — Documentacao Final

Tempo alvo: 30 min

Entregar em `reports/`:

- `mapa-conceitual.md`
- `limites-llm.md`
- `feynman-novo-membro.md`
- `resultado-validacao.md`

---

## Incidentes Minimos para Simular

Voce precisa demonstrar pelo menos estes 4 cenarios:

1. **Dependencia lenta**
   Resultado esperado: latencia sobe, traces mostram downstream lento, logs indicam timeout.

2. **Erro em cascata**
   Resultado esperado: error rate sobe, alertas correlatos aparecem, dashboard mostra saturacao.

3. **Anomalia estatistica sem threshold obvio**
   Resultado esperado: alerta de anomalia detecta comportamento fora do baseline.

4. **Fonte silenciosa**
   Resultado esperado: pipeline acusa ausencia de eventos, nao apenas erro explicito.

---

## Critérios de Aprovação

Voce passou no projeto se cumprir todos:

- [ ] Stack de observabilidade sobe e coleta sinais reais
- [ ] App instrumentada com metricas, logs e traces
- [ ] Pipeline de ingestao normaliza, valida e deduplica
- [ ] Detector de silencio funcional
- [ ] 5 alertas classicos implementados
- [ ] 2 alertas estatisticos implementados
- [ ] Dashboard mostra SLO, ratio e FPR
- [ ] Pelo menos um request pode ser correlacionado entre metrica, log e trace
- [ ] Prompt estruturado para LLM criado e testado
- [ ] Limites e riscos de LLM documentados
- [ ] Documento Feynman produzido

---

## Rubrica de Avaliacao

| Area | Peso | O que sera avaliado |
|------|------|---------------------|
| Observabilidade | 25% | Correlacao real entre sinais, nao dashboards soltos |
| Qualidade de dados | 20% | Normalizacao, validacao, deduplicacao, silencio |
| Alerting | 20% | Sinais acionaveis, baixo ruido, cobertura de incidente |
| Anomalias | 15% | FPR medido e comparacao justificavel entre abordagens |
| LLM em ops | 10% | Prompt util, grounded, sem acao destrutiva |
| Explicacao tecnica | 10% | Clareza do mapa conceitual e Feynman |

---

## Perguntas Feynman Obrigatorias

Responda sem abrir docs:

1. Por que observabilidade vem antes de ML em AIOps?
2. Qual a diferenca entre dado corrompido, dado duplicado e fonte silenciosa?
3. Quando threshold manual e melhor que detector de anomalia?
4. Por que LLM nao substitui telemetria real?
5. Onde este sistema ainda pode falhar em producao?

---

## O Que Caracteriza Reprovacao

Falha automatica se ocorrer qualquer um:

- dashboard bonito sem correlacao real entre sinais
- modelo de anomalia sem medir FPR
- LLM recomendando acao destrutiva sem restricao
- pipeline sem validacao de dados
- ausencia de explicacao escrita do sistema

---

## Proximo Passo

Se este projeto estiver completo, a Fase 1 esta encerrada. So entao faz sentido entrar na Fase 2 para trabalhar log intelligence, RCA, RAG operacional e Kubernetes.
