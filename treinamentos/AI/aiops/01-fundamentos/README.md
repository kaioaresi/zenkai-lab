# Fase 1 — Fundamentos AIOps (6 semanas)

> Sem base solida em observabilidade, qualidade de dados e alertas, qualquer tentativa de aplicar ML ou LLM em operacoes produz lixo sofisticado.

---

## Objetivo da Fase

Construir a fundacao tecnica completa para AIOps: operar stacks de observabilidade, garantir qualidade de dados operacionais, dominar alert design, aplicar ML basico para deteccao de anomalias e entender os limites reais de LLMs em operacoes.

**Ao final desta fase, voce sera capaz de:**

- Operar stack completo Prometheus + Grafana + Loki + OTel e correlacionar trace + log + metrica do mesmo request
- Operar stack completo Prometheus + Grafana + Loki + Tempo + OTel e correlacionar trace + log + metrica do mesmo request
- Normalizar e deduplicar eventos de 3 fontes distintas em menos de 20 minutos
- Reduzir ruido de alertas em 40% ou mais sem perder alertas de incidentes reais
- Implementar deteccao de anomalia com Z-score e Isolation Forest em dados novos em menos de 30 minutos
- Criar prompts estruturados para LLM que geram output verificavelmente util para operadores
- Documentar limites e riscos concretos de LLM em operacoes

---

## Pre-requisitos (inegociaveis)

Antes de iniciar a Fase 1, voce **deve** dominar:

| Area | Nivel Minimo |
|------|-------------|
| Linux | Navegacao, processos, permissoes, redes basicas (TCP/IP, HTTP) |
| Docker | build, run, compose — subir multi-container sem ajuda |
| Prometheus + Grafana | Subir e criar alertas simples |
| Python | pandas, scripting, requests — nao precisa ser avancado |
| ITIL conceitual | Incident, Problem, Change — saber diferenciar |

**Teste de entrada — responda sem pesquisar:**

1. O que e um label no Prometheus e por que alta cardinalidade e um problema?
2. Qual a diferenca entre um Incident e um Problem no ITIL?
3. Como funciona um Docker Compose com dois servicos se comunicando?

Se nao conseguiu responder as 3, revise antes de comecar.

---

## Framework de Aprendizado

Cada dia de cada semana segue o loop obrigatorio:

```
READ -> BUILD -> BREAK -> EXPLAIN -> REFINE
```

| Etapa | Tempo | Descricao |
|-------|-------|-----------|
| READ | 20 min | Leitura tecnica (PDF) antes do lab |
| BUILD | 40 min | Construir do zero com objetivo mensuravel |
| BREAK | 20 min | Quebrar intencionalmente e diagnosticar |
| EXPLAIN | 5 min | Checkpoint Feynman sem abrir docs |
| REFINE | 15 min | Otimizar com nova restricao |

**Proporcao:** 70% pratica / 30% teoria

**Regra de ferro:** Sem leitura, sem lab. Sem excecao.

---

## Indice Semanal

| Semana | Tema | Arquivo |
|--------|------|---------|
| 01 | Observabilidade: A Fundacao | [semana-01-observabilidade.md](./semana-01-observabilidade.md) |
| 02 | Qualidade de Dados Operacionais | [semana-02-qualidade-dados.md](./semana-02-qualidade-dados.md) |
| 03 | Alertas e Reducao de Ruido | [semana-03-alertas.md](./semana-03-alertas.md) |
| 04 | ML Basico para Deteccao de Anomalias | [semana-04-ml-basico.md](./semana-04-ml-basico.md) |
| 05 | LLMs para Operacoes | [semana-05-llms-fundamentos.md](./semana-05-llms-fundamentos.md) |
| -- | Projeto Integrador Fase 1 | [projeto-integrador-fase-1.md](./projeto-integrador-fase-1.md) |

---

## Metricas de Performance — Fase 1

| Metrica | Meta |
|---------|------|
| MTTD (Mean Time to Detect) | < 10 min |
| MTTR (Mean Time to Resolve) | Manual (ainda sem automacao) |
| FPR (False Positive Rate) | < 30% |
| Alert-to-incident ratio | < 10:1 |
| Tempo RCA | < 30 min |

---

## Bibliotecas de Referencia

**IA, LLMs e Agentes:** `~/Documentos/livros/livros/ia-llms-e-agentes/`
**DevOps e SRE:** `~/Documentos/livros/livros/devops-e-sre/`

Consultar [aiops-training-system.md](../../aiops-training-system.md) para mapeamento completo de PDFs por semana.

---

## Regra de Progressao

Nao avance para a Semana N+1 sem completar os checkpoints de validacao da Semana N. Cada semana termina com criterios objetivos de aprovacao. Se nao passou, repita os labs que falharam.

Ao final das 6 semanas, o Projeto Integrador valida tudo junto. Limite de 4 horas. Se nao conseguiu, identifique os gaps e volte para a semana correspondente.

---

## Padrao de Aprovacao da Fase

Uma semana so conta como concluida se houver os 3 elementos abaixo:

- evidencia tecnica: codigo, config, dashboard, query, dataset ou relatorio executavel
- evidencia operacional: metrica, alerta, output, print ou log que comprove o comportamento esperado
- explicacao Feynman: justificativa curta, sem consulta, explicando por que a solucao funciona e onde pode falhar

**Regra:** entregar so texto nao aprova. Entregar so codigo sem validacao tambem nao aprova.
