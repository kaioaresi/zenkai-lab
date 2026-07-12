# Laboratório 1 — Entrevista com Product Owner e brief arquitetural

**Estimativa:** 30 minutos de prática guiada + 30 minutos independentes  
**Modo:** dupla com instrutor/Product Owner ou caminho solo offline  
**Saída:** `brief.md`, `context.md`, `interview-log.md` e session log quando usar CLI

## Cenário apresentado ao aluno

Alexandria Health opera clínicas e quer “uma plataforma online de agendamento porque o processo atual não escala”. Nenhum outro fato está inicialmente disponível.

## Papéis

- **Aluno arquiteto:** pergunta e registra evidências.
- **Product Owner com instrutor:** usa a ficha privada do guia do instrutor e responde somente ao que foi perguntado.
- **Observador, quando disponível:** marca perguntas indutivas, hipóteses ocultas e linguagem que antecipa a solução.

## Caminho solo oficial

Use o simulador determinístico conforme o [guia solo](../solo/README.md); não abra o guia do instrutor:

```bash
# A partir da raiz do repositório
mkdir -p portfolio/module-01
node treinamentos/system-design/01-level-i-foundations/module-01/solo/product-owner-simulator.mjs categories
node treinamentos/system-design/01-level-i-foundations/module-01/solo/product-owner-simulator.mjs start portfolio/module-01/interview-session.json
node treinamentos/system-design/01-level-i-foundations/module-01/solo/product-owner-simulator.mjs ask portfolio/module-01/interview-session.json pain "Qual é a dor atual com as planilhas?"
```

Repita `ask` com uma categoria e pergunta real. O simulador registra pergunta, classificação e resposta; perguntas sem informação retornam `DESCONHECIDO`. Depois de escrever e versionar a tentativa, feche a sessão:

```bash
node treinamentos/system-design/01-level-i-foundations/module-01/solo/product-owner-simulator.mjs close portfolio/module-01/interview-session.json portfolio/module-01/brief.md
```

Somente `close` revela fatos relevantes não descobertos. O arquivo de entrega precisa existir e não pode estar vazio. O mecanismo é offline e igual em macOS/Linux. Como alternativa sem Node ou mais amigável a screen reader, use [manual-cards.md](../solo/manual-cards.md) e siga as regras de revelação.

## Parte 1 — Entrevista (8 minutos)

Faça pelo menos uma pergunta em cada categoria:

1. current pain;
2. desired measurable outcome;
3. actors and top three flows;
4. regra que nunca pode ser violada;
5. current/expected volume;
6. existing systems and owners;
7. deadline/team/policy constraints;
8. explicit exclusions.

Registre cada resposta como:

```text
FACT | CONSTRAINT | ASSUMPTION | RISK | OPEN QUESTION
```

## Parte 2 — Brief (10 minutos)

Use esta estrutura:

```markdown
# Alexandria Appointments — Initial Architectural Brief

## Problem statement
## Business outcome and proposed measure
## Stakeholders and actors
## Three primary flows
## System responsibilities
## External dependencies and owners
## In scope
## Out of scope
## Constraints
## Assumptions and validation
## Risks and responses
## Open questions
```

Regras:

- maximum two pages;
- no framework, database, cloud vendor or architecture style as a requirement;
- at least four explicit out-of-scope items;
- every important assumption has a validation method;
- at least one risk connects to the primary business outcome.

## Parte 3 — Esboço de contexto (5 minutos)

Desenhe:

- one system of interest;
- patient, receptionist and clinician;
- identity and notification systems as external dependencies;
- directional relationships with action verbs.

Não mostre banco de dados, containers, servidores ou componentes internos.

## Parte 4 — Revisão por pares (2 minutos)

O revisor recebe apenas os arquivos e responde:

1. What business result is expected?
2. Who uses the system?
3. What does the system own?
4. Which dependencies are outside?
5. What is deliberately not being built?

Toda resposta que exigir esclarecimento oral vira item de revisão.

## Definição de pronto

- [ ] Problem statement names actor, pain and consequence.
- [ ] Outcome has a proposed measure.
- [ ] Facts and assumptions are separated.
- [ ] Boundary responsibilities use verbs.
- [ ] External systems have owners.
- [ ] At least four exclusions are specific.
- [ ] Context sketch has one system of interest.
- [ ] No implementation detail is mixed into context.
- [ ] Files are committed and linked from the portfolio index.

## Variação adicional

O Product Owner agora informa: “O pagamento é legalmente obrigatório antes da confirmação”. Atualize escopo, fronteira, riscos e contexto. Não apenas acrescente uma caixa; explique como a regra mudou a responsabilidade.

## Arquivo inicial, comandos e verificação automatizada

Starter: [brief-template.md](../templates/brief-template.md).

```bash
mkdir -p portfolio/module-01
cp treinamentos/system-design/01-level-i-foundations/module-01/templates/brief-template.md portfolio/module-01/brief.md
# Adicione context.md e valide:
node treinamentos/system-design/01-level-i-foundations/module-01/labs/validate-artifacts.mjs portfolio/module-01 lesson-01
```

Saída estrutural esperada: `STRUCTURE PASS lesson-01`, seguida de `CONTENT REVIEW REQUIRED` e `ASSESSMENT PENDING`. Isso não avalia correção, coerência ou domínio.

Solução após a tentativa: [lab-01-solution.md](../solutions/lab-01-solution.md).

## Falhas comuns e recuperação

- Seção ausente: volte ao template; não enfraqueça o validator.
- Diagrama sem descrição textual: adicione o título e explique atores/relações.
- Recuperação: preserve a tentativa com commit e crie `portfolio/module-01-attempt-2`; não apague evidência anterior.

## Testes do caminho solo

```bash
npm --prefix starter run test:module-01
```

Há testes para revelação apropriada, resposta desconhecida, distinção fact/assumption, bloqueio antes da entrega, argumentos e categoria inválidos.
