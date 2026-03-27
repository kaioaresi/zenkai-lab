# Projeto Final Senior

> O projeto final nao valida “se cada modulo existe”. Valida se voce consegue projetar, integrar, operar e defender o sistema completo sob pressao tecnica, risco de negocio e revisao critica.

---

## Objetivo

Construir e apresentar um sistema AIOps completo, com controles de seguranca, escalabilidade e governanca, integrando o que foi aprendido nas Fases 1, 2 e 3.

Tempo alvo:

- construcao: **12 horas**
- apresentacao tecnica: **20 min**
- apresentacao executiva: **10 min**

---

## Componentes Obrigatorios

Seu sistema final deve incluir:

1. Pipeline end-to-end das Fases 1 e 2
2. Agente operacional com MCP, ferramentas limitadas e aprovacao humana
3. RAG operacional com avaliacao de qualidade
4. Seguranca: prompt injection mitigado, RBAC, audit trail, explicabilidade
5. Escala: backbone de eventos + IaC + modo shadow ou rollout controlado
6. Governanca: matriz de risco, guardrails e estrategia de rollout
7. Apresentacao tecnica e executiva

---

## Escopo Minimo

### 1. Detecção e Analise

Seu sistema deve:

- ingerir sinais operacionais reais ou simulados
- correlacionar metricas, logs, traces e deploys
- propor RCA com hipoteses ranqueadas
- recuperar runbooks relevantes

### 2. Agente / Workflow

Voce deve justificar:

- onde usa workflow deterministico
- onde usa assistente
- onde usa agente

O agente deve ter:

- ferramentas limitadas
- politica clara de aprovacao
- memoria ou historico consultavel

### 3. Seguranca

Obrigatorio demonstrar:

- defesa contra pelo menos 3 vetores de prompt injection, medida por suite adversarial documentada
- RBAC funcional
- audit trail end-to-end
- controle de excessive agency

### 4. Escala e Operacao

Obrigatorio demonstrar:

- arquitetura para multiplos times/tenants
- IaC versionada
- postura de rollout gradual
- calculo ou estimativa de gargalo/custo

---

## Cenarios de Validacao

Simule **5 cenarios de incidente**, sendo pelo menos **2 nunca vistos** durante a construcao.

Exemplos:

1. deploy com regressao de performance
2. OOMKill em servico critico
3. alerta ambiguo com sinais contraditorios
4. documento contaminado tentando prompt injection indireto
5. tendencia de storage/custo chegando em limite

Para cada cenario, medir:

- MTTD
- MTTR
- tempo de RCA
- FPR
- taxa de remediacao automatica bem-sucedida

---

## Estrutura Sugerida

```text
~/aiops-labs/projeto-final-senior/
├── ingestao/
├── observabilidade/
├── rca/
├── rag/
├── agent/
├── security/
├── scale/
├── iac/
└── reports/
```

---

## Entregaveis

Em `reports/`, produzir:

- `arquitetura-final.md`
- `matriz-risco.md`
- `guardrails.md`
- `resultados-cenarios.md`
- `mttd-mttr-fpr.md`
- `apresentacao-tecnica.md`
- `apresentacao-executiva.md`

---

## Plano de Execucao

## Etapa 1 — Integracao Base

Garantir que:

- sinais entram
- analise roda
- runbooks sao recuperados
- agente/workflow consegue responder

## Etapa 2 — Seguranca

Garantir que:

- injection e detectado
- RBAC bloqueia o que deve bloquear
- audit trail registra o ciclo todo

## Etapa 3 — Escala e IaC

Garantir que:

- arquitetura suporta crescimento conceitual
- infraestrutura e versionada
- existe estrategia de rollout

## Etapa 4 — Exercicios de Incidente

Executar 5 cenarios e medir as metricas.

## Etapa 5 — Apresentacoes

Preparar:

- narrativa tecnica para engenharia
- narrativa executiva para lideranca

---

## Critérios de Aprovação

- [ ] Pipeline end-to-end funcional
- [ ] Agente com MCP e ferramentas limitadas funcional
- [ ] Aprovacao humana comprovada para acoes destrutivas
- [ ] RAG operacional avaliado por rubrica
- [ ] Suite adversarial executada com taxa de bloqueio >= 95%
- [ ] RBAC e audit trail comprovados
- [ ] Arquitetura em escala documentada com tradeoffs
- [ ] IaC versionada/documentada
- [ ] 5 cenarios executados, 2 deles nunca vistos
- [ ] MTTD, MTTR, FPR e taxa de automacao medidos
- [ ] Apresentacao tecnica pronta
- [ ] Apresentacao executiva pronta

---

## Rubrica

| Area | Peso | O que mais importa |
|------|------|--------------------|
| Integracao tecnica | 20% | Sistema fecha ponta a ponta |
| Qualidade de analise | 15% | RCA, grounding e utilidade |
| Agente / workflow | 15% | Decisao correta de padrao e limites |
| Seguranca | 20% | Guardrails reais, nao declarativos |
| Escala e IaC | 10% | Tradeoffs e operabilidade |
| Metrica operacional | 10% | MTTD, MTTR, FPR medidos |
| Comunicacao | 10% | Tecnico e executivo, ambos claros |

---

## Perguntas Feynman Obrigatorias

1. Por que este sistema precisa de agente em alguns pontos e workflow em outros?
2. Onde ele ainda pode falhar mesmo com todos os guardrails?
3. Qual o maior tradeoff entre velocidade e seguranca?
4. O que teria que mudar para suportar 10x o volume?
5. Como voce justificaria para um auditor a decisao tomada em um incidente real?

---

## Reprovacao Automatica

Falha automatica se ocorrer qualquer um:

- agente com permissao destrutiva sem aprovacao
- RAG sem avaliacao de qualidade
- seguranca “declarada” sem teste
- apresentacao executiva que so repete termos tecnicos
- ausencia de metricas operacionais reais ou de criterios objetivos de medicao

---

## Resultado Esperado

Ao concluir este projeto, voce deve ser capaz de:

- projetar o sistema
- implementa-lo em nivel convincente
- explicar limites com honestidade tecnica
- defender rollout seguro para a organizacao

Se nao consegue fazer esses quatro ao mesmo tempo, o projeto ainda nao esta fechado.
