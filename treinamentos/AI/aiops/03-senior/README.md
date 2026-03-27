# Fase 3 — Senior (4 semanas + Projeto Final)

> **Objetivo:** Arquitetar AIOps com agentes, MCP, seguranca, escala e estrategia organizacional. Desenhar um sistema enterprise-ready em ambiente simulado, com tradeoffs explicitos de multi-time, multi-servico e expansao futura. Apresentar valor de negocio sem jargao.

---

## Pre-requisitos (obrigatorios)

Voce so deve iniciar esta fase se completou as Fases 1 e 2 com sucesso:

- [ ] Pipeline end-to-end: ingestao, normalizacao, deduplicacao, anomaly detection
- [ ] Log intelligence com Drain3 e clustering funcional
- [ ] Correlacao de eventos e RCA com grafo de dependencias
- [ ] RAG operacional com ChromaDB, re-ranking e avaliacao de qualidade
- [ ] AIOps em Kubernetes: deteccao de OOMKill, CrashLoopBackOff, cascading failure
- [ ] Forecasting com Prophet e capacity planning
- [ ] Automacao com Ansible, circuit breaker e aprovacao humana
- [ ] Projeto integrador da Fase 2 entregue e validado

**Teste rapido — responder sem pesquisar:**

1. Qual a diferenca entre Corrective RAG e Adaptive RAG? Quando usar cada um?
2. O que e circuit breaker em automacao e por que e obrigatorio?
3. Como funciona correlacao temporal vs. topologica para RCA?
4. Quais sao os modos de falha de um sistema RAG em producao?

Se travou em alguma: volte para a Fase 2.

---

## O que muda na Fase Senior

Na Fase 1 voce construiu a base. Na Fase 2 voce construiu inteligencia. Na Fase 3 voce vai:

- **Criar agentes autonomos** que tomam decisoes operacionais com supervisao humana
- **Integrar via MCP** para padronizar comunicacao entre agentes e sistemas
- **Proteger o sistema** contra ataques reais (prompt injection, excessive agency, supply chain)
- **Escalar com disciplina** usando backbone de eventos, Terraform, multi-tenancy e observabilidade de IA
- **Vender para o negocio** com ROI, roadmap e apresentacao executiva
- **Provar tudo** no projeto final com cenarios nunca vistos

---

## Metricas de Performance — Fase 3

| Metrica | Meta |
|---------|------|
| MTTD (Mean Time to Detect) | < 1 min |
| MTTR (Mean Time to Resolve) | < 5 min |
| FPR (False Positive Rate) | < 10% |
| Alert-to-incident ratio | < 2:1 |
| Tempo RCA | < 3 min |
| Ataques da suite adversarial bloqueados | >= 95% |
| Prompt para output util | > 90% nos cenarios validados |

---

## Indice Semanal

| Semana | Tema | Arquivo |
|--------|------|---------|
| 12 | Agentes Operacionais e MCP | [semana-12-agentes-mcp.md](./semana-12-agentes-mcp.md) |
| 13 | Seguranca de LLMs e Agentes | [semana-13-seguranca.md](./semana-13-seguranca.md) |
| 14 | Arquitetura em Escala e IaC | [semana-14-escala-iac.md](./semana-14-escala-iac.md) |
| 15 | Maturidade, Rollout e Adocao | [semana-15-maturidade-rollout.md](./semana-15-maturidade-rollout.md) |
| -- | Projeto Final Senior | [projeto-final-senior.md](./projeto-final-senior.md) |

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

## Regra de Progressao

Nao avance para a Semana N+1 sem completar os checkpoints de validacao da Semana N. Cada semana termina com criterios objetivos de aprovacao. Se nao passou, repita os labs que falharam.

Ao final das 4 semanas, o Projeto Final Senior valida tudo junto. Limite de 12 horas (2 a 3 dias). Se nao conseguiu, identifique os gaps e volte para a semana correspondente.

A Fase 3 termina com duas apresentacoes: uma tecnica (20 min) e uma executiva (10 min). Ambas sao obrigatorias.

---

## Padrao de Aprovacao da Fase

Uma semana so conta como concluida se houver os 5 elementos abaixo:

- evidencia tecnica: agente, workflow, IaC, politica ou arquitetura executavel/documentada
- evidencia de seguranca: controles testados, acessos limitados e falhas bloqueadas com registro
- evidencia de governanca: criterio de aprovacao, tradeoff, risco residual e auditoria
- evidencia de operabilidade: metrica, custo, latencia, blast radius ou capacidade estimada
- explicacao Feynman: argumento tecnico claro sobre por que usar agente, workflow ou processo humano

**Regra:** seguranca declarativa sem teste falha. Escala sem tradeoff explicitado tambem falha.
