# Fase 2 — Intermediario (7 semanas)

> **Objetivo:** Dominar log intelligence, correlacao, RCA, RAG operacional, AIOps em Kubernetes, forecasting e automacao com guardrails. Ao final, diagnosticar incidente desconhecido em < 10 min.

---

## Pre-requisitos (obrigatorios)

Voce so deve iniciar esta fase se completou a Fase 1 com sucesso:

- [ ] Stack de observabilidade operacional (Prometheus + Loki + Tempo + OTel)
- [ ] Pipeline de ingestao com normalizacao e deduplicacao funcional
- [ ] Anomaly detection com Z-score e Isolation Forest (FPR < 20%)
- [ ] Alert design com reducao de ruido >= 40%
- [ ] Prompt estruturado para LLM com limites documentados
- [ ] Projeto integrador da Fase 1 entregue e validado

**Teste rapido — responder sem pesquisar:**
1. Qual a diferenca entre Z-score e Isolation Forest para deteccao de anomalias?
2. O que e FPR e por que importa mais que accuracy em AIOps?
3. Como voce correlaciona trace + log + metrica do mesmo request?

Se travou em alguma: volte para a Fase 1.

---

## Metricas de Performance — Fase 2

| Metrica | Meta |
|---------|------|
| MTTD (Mean Time to Detect) | < 3 min |
| MTTR (Mean Time to Resolve) | < 30 min com remediacao aprovada ou manual |
| FPR (False Positive Rate) | < 20% |
| Alert-to-incident ratio | < 5:1 |
| Tempo RCA | < 10 min |

---

## Indice Semanal

| Semana | Tema | Arquivo |
|--------|------|---------|
| 6 | Log Intelligence | [semana-06-log-intelligence.md](./semana-06-log-intelligence.md) |
| 7 | Correlacao de Eventos e RCA | [semana-07-correlacao-rca.md](./semana-07-correlacao-rca.md) |
| 8 | RAG Operacional | [semana-08-rag-operacional.md](./semana-08-rag-operacional.md) |
| 9 | AIOps em Kubernetes | [semana-09-kubernetes.md](./semana-09-kubernetes.md) |
| 10 | Forecasting e Capacity Planning | [semana-10-forecasting.md](./semana-10-forecasting.md) |
| 11 | Automacao com Guardrails | [semana-11-automacao.md](./semana-11-automacao.md) |
| -- | Projeto Integrador Fase 2 | [projeto-integrador-fase-2.md](./projeto-integrador-fase-2.md) |

---

## Framework de Aprendizado

Cada modulo segue o loop obrigatorio:

```
READ -> BUILD -> BREAK -> EXPLAIN -> REFINE
```

- **READ:** Leitura tecnica (PDF) antes do lab — 20 min
- **BUILD:** Construir do zero com objetivo mensuravel — 40 min
- **BREAK:** Quebrar intencionalmente e diagnosticar — 20 min
- **EXPLAIN:** Checkpoint Feynman sem abrir docs — 5 min
- **REFINE:** Otimizar com nova restricao — 15 min

**Proporcao:** 70% pratica / 30% teoria

---

## Bibliotecas de Referencia

**IA, LLMs e Agentes:** `~/Documentos/livros/livros/ia-llms-e-agentes/`
**DevOps e SRE:** `~/Documentos/livros/livros/devops-e-sre/`

---

## Rotina Diaria Recomendada (2h/dia)

| Atividade | Tempo | Tipo |
|-----------|-------|------|
| Leitura obrigatoria (PDF) | 20 min | Teoria |
| Docs oficiais (durante lab) | 16 min | Teoria |
| Lab guiado (BUILD) | 40 min | Pratica |
| Break e Debug | 20 min | Pratica |
| Arquitetura/Redesign | 15 min | Pratica |
| Feynman checkpoint | 5 min | Pratica |
| Buffer/revisao | 4 min | -- |

---

## Padrao de Aprovacao da Fase

Uma semana so conta como concluida se houver os 4 elementos abaixo:

- evidencia tecnica: pipeline, notebook, grafo, consulta, automacao ou configuracao funcionando
- evidencia de correlacao: sinais e contexto suficientes para sustentar RCA, RAG ou forecast
- evidencia de risco controlado: rubrica, guardrail, erro medido ou limite documentado
- explicacao Feynman: decisao tecnica justificada sem apoio de docs

**Regra:** resposta plausivel sem evidencias nao aprova. Automacao sem guardrail tambem nao aprova.
