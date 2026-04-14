# Semana 15 — Maturidade, Rollout e Adocao

> Tecnologia sem estrategia vira demo eterna. A fase final nao e sobre “mais features”. E sobre provar valor, reduzir risco e escolher uma ordem de rollout que a organizacao consiga absorver.

---

## Objetivo Mensuravel

Ao final desta semana, voce sera capaz de:

- Avaliar a maturidade atual da organizacao para AIOps
- Montar business case entendivel por CTO sem jargao
- Priorizar casos de uso por impacto x complexidade
- Definir rollout em fases: copiloto -> aprovado -> restrito
- Produzir roadmap 90/180/365 dias com metricas de sucesso

---

## 1. Leitura Pre-Lab

| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `ai-engineering-system-design-patterns-for-applied-ai.pdf` | "5 Levels", "30 Terms" | (1) Framework de maturidade (2) Nivel atual vs. desejado |
| `agentic-architectural-patterns-for-building-multi-agent-systems.pdf` | secoes finais | (1) Adocao enterprise (2) Organizational readiness |
| `the-developers-playbook-for-large-language-model-security.pdf` | Cap. 12 — RAISE | (1) Responsabilidade (2) Seguranca desde o inicio |
| `platform-engineering-introdução-2025.pdf` | secoes 1-4 | (1) Capability platform (2) KPIs e metricas de adocao |
| `bae10551-ebk-observability-guide-platform-engineering.pdf` | maturidade DevOps / platform engineering | (1) Limites do “build it, run it” (2) Plataforma como habilitadora |

---

## 2. Dia 1 — Diagnostico de Maturidade

### Objetivo

Mapear onde a organizacao esta hoje.

### BUILD (40 min)

Crie uma avaliacao simples em 5 eixos:

- sinais e observabilidade
- qualidade de dados
- automacao
- IA/LLM em fluxo operacional
- governanca/seguranca

Use niveis 0-5 e descreva o que caracteriza cada nivel.

### BREAK (20 min)

Forçe uma avaliacao otimista demais e depois critique:

- o que foi superestimado?
- o que falta para chamar isso de “pronto”?
- onde existe teatro de maturidade?

### EXPLAIN (5 min)

- O que e maturidade real vs. feature checklist?
- Por que a fase organizacional importa tanto quanto a tecnica?
- Qual eixo costuma ser o gargalo?

### REFINE (15 min)

Escreva `reports/maturidade-atual.md` com:

- nivel atual
- evidencias
- gaps

---

## 3. Dia 2 — Casos de Uso e Business Case

### Objetivo

Traduzir capacidade tecnica em ganho de negocio.

### BUILD (40 min)

Escolha 3 casos de uso, por exemplo:

- sumarizacao de alertas e triagem
- RCA assistido por runbooks/RAG
- remediacao aprovada para incidente repetitivo

Para cada um, estime:

- horas economizadas
- frequencia
- custo evitado
- risco

Monte matriz:

```md
| Caso de uso | Impacto | Complexidade | Risco | Prioridade |
```

### BREAK (20 min)

Tente justificar um caso tecnicamente “bonito” mas com pouco ROI e descarte-o.

### EXPLAIN (5 min)

- O que CTO quer ouvir que engenheiro esquece de dizer?
- Por que ROI sem risco e incompleto?
- Qual a diferenca entre demo interessante e capability valiosa?

### REFINE (15 min)

Escreva `reports/business-case.md` em linguagem sem jargao.

---

## 4. Dia 3 — Roadmap e Strategia de Rollout

### Objetivo

Definir caminho de adocao sem pular etapas.

### BUILD (40 min)

Monte roadmap:

- 90 dias
- 180 dias
- 365 dias

Fases de rollout:

1. copiloto
2. aprovado por humano
3. restrito e automatizado

Para cada fase, definir:

- escopo
- metricas
- criterio de entrada
- criterio de saida

### BREAK (20 min)

Teste rollout irresponsavel:

- automacao cedo demais
- sem treinamento do time
- sem guardrails

Liste o que quebraria primeiro.

### EXPLAIN (5 min)

- Por que rollout gradual e obrigatorio?
- O que muda entre copiloto e automacao aprovada?
- O que provar antes de ganhar mais autonomia?

### REFINE (15 min)

Adicione plano de mitigacao por fase:

- tecnico
- operacional
- seguranca
- adocao humana

---

## 5. Dia 4 — Apresentacao para Stakeholders

### Objetivo

Transformar a trilha em mensagem executiva.

### BUILD (40 min)

Monte pitch de 10 minutos com:

- problema atual
- custo do status quo
- caso de uso priorizado
- risco e mitigacao
- roadmap
- pedido de investimento/apoio

Produto esperado:

- `reports/pitch-executivo.md`
- demo curta opcional

### BREAK (20 min)

Reescreva uma versao ruim cheia de termos tecnicos e depois simplifique.

### EXPLAIN (5 min)

- Como vender valor sem vender hype?
- O que nao deve aparecer em slide executivo?
- Qual numero mais importante para ganhar patrocinio?

### REFINE (15 min)

Crie uma secao “objeções esperadas” com resposta curta para:

- custo
- risco
- seguranca
- “por que nao comprar ferramenta pronta?”

---

## 6. Dia 5 — Post-Mortem da Trilha e Preparacao para Projeto Final

### Objetivo

Consolidar o que foi aprendido e onde ainda ha fragilidade.

### BUILD (40 min)

Escreva post-mortem pessoal:

- o que funcionou bem
- o que foi mais fraco
- quais premissas mudaram
- onde ainda nao confiaria em producao

### BREAK (20 min)

Revise o post-mortem tentando provar que voce esta superestimando a prontidao do sistema.

### EXPLAIN (5 min)

- O que ainda impede rollout amplo?
- Qual risco residual mais serio?
- O que faria diferente se tivesse que recomecar?

### REFINE (15 min)

Crie `reports/readiness-checklist.md` para o Projeto Final Senior.

---

## 7. Checkpoint de Validacao

- [ ] Avaliacao de maturidade documentada
- [ ] 3 casos de uso priorizados com impacto x complexidade
- [ ] Business case sem jargao tecnico
- [ ] Roadmap 90/180/365 dias com metricas
- [ ] Estrategia de rollout: copiloto -> aprovado -> restrito
- [ ] Pitch executivo produzido
- [ ] Post-mortem pessoal da trilha escrito
- [ ] Pode explicar sem docs por que adocao organizacional limita mais que tecnologia

### Evidencias Minimas

Para considerar a semana aprovada, salve pelo menos:

- `reports/maturidade-atual.md` com niveis, evidencias e gaps
- `reports/business-case.md` com risco, impacto e custo evitado
- `reports/roadmap-rollout.md` com criterios de entrada, saida e mitigacao por fase
- `reports/pitch-executivo.md` com narrativa sem jargao tecnico

### Rubrica Minima

| Criterio | Peso | O que comprova aprovacao |
|----------|------|--------------------------|
| Diagnostico de maturidade | 25% | Avaliacao baseada em evidencias e nao em percepcao |
| Priorizacao de valor | 25% | Casos de uso com impacto, risco e complexidade comparados |
| Roadmap e rollout | 25% | Fases, metricas e guardrails organizacionais coerentes |
| Comunicacao executiva | 25% | Mensagem clara para lideranca sem hype tecnico |
