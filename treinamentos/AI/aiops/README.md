# Formacao AIOps — De Fundamentos a Producao

> **Filosofia:** AIOps nao e instalar plataforma. E a capacidade de transformar dados operacionais em decisoes e acoes automatizadas com qualidade auditavel.

---

## Estrutura do Treinamento

| Fase | Duracao | Foco |
|------|---------|------|
| [01 - Fundamentos](./01-fundamentos/) | 6 semanas | Observabilidade, qualidade de dados, alertas, ML basico, LLMs conceituais, projeto integrador |
| [02 - Intermediario](./02-intermediario/) | 7 semanas | Log intelligence, correlacao/RCA, RAG operacional, K8s, forecasting, automacao, projeto integrador |
| [03 - Senior](./03-senior/) | 5 semanas (4 + projeto final) | Agentes/MCP, seguranca, escala/IaC, maturidade organizacional, projeto final |

**Total:** 18 semanas (2h/dia recomendado)

---

## Framework de Aprendizado

Cada modulo segue o loop obrigatorio:

```
READ → BUILD → BREAK → EXPLAIN → REFINE
```

- **READ:** Leitura tecnica (PDF) antes do lab — 20 min
- **BUILD:** Construir do zero com objetivo mensuravel — 40 min
- **BREAK:** Quebrar intencionalmente e diagnosticar — 20 min
- **EXPLAIN:** Checkpoint Feynman sem abrir docs — 5 min
- **REFINE:** Otimizar com nova restricao — 15 min

**Proporcao:** 70% pratica / 30% teoria

---

## Pre-requisitos (nao negociaveis)

- Linux basico, redes e protocolos (TCP/IP, HTTP)
- Containers (Docker): build, run, compose
- Prometheus + Grafana: subir e criar alertas simples
- Python basico: pandas, scripting, requests
- ITIL conceitual: Incident, Problem, Change

**Teste:** Responder sem pesquisar:
1. O que e um label no Prometheus e por que alta cardinalidade e um problema?
2. Qual a diferenca entre um Incident e um Problem no ITIL?
3. Como funciona um Docker Compose com dois servicos se comunicando?

---

## Metricas de Performance por Fase

| Metrica | Fase 1 | Fase 2 | Fase 3 |
|---------|--------|--------|--------|
| MTTD | < 10 min | < 3 min | < 1 min |
| MTTR | Manual | < 30 min | < 5 min |
| FPR | < 30% | < 20% | < 10% |
| Alert-to-incident | < 10:1 | < 5:1 | < 2:1 |
| Tempo RCA | < 30 min | < 10 min | < 3 min |
| Seguranca LLM | N/A | testes basicos | bloqueio >= 95% na suite adversarial definida |

---

## Bibliotecas de Referencia

**IA, LLMs e Agentes:** `~/Documentos/livros/livros/ia-llms-e-agentes/`
**DevOps e SRE:** `~/Documentos/livros/livros/devops-e-sre/`

Consultar [aiops-training-system.md](../aiops-training-system.md) para mapeamento completo de PDFs por semana.
