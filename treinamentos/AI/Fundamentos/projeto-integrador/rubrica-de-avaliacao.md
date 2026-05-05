# Rubrica de Avaliacao do Projeto Integrador

## Escala

Use a escala:

- `0`: ausente
- `1`: muito fraco
- `2`: parcial
- `3`: adequado
- `4`: forte

## Criterios

### 1. Clareza do problema

Avalia se o projeto define:

- problema real
- usuario alvo
- limite de escopo
- criterio de sucesso

### 2. Coerencia da arquitetura

Avalia se as escolhas de:

- modelo
- retrieval
- integracao
- agentes
- deploy

foram justificadas tecnicamente.

Evidencias esperadas:

- alternativas consideradas
- baseline comparado
- razao para aceitar custo e complexidade
- criterios de rollback ou substituicao

### 3. Qualidade do sistema

Avalia se existe:

- golden set
- benchmark minimo
- criterio de task success
- groundedness, quando aplicavel
- criterio de regressao

Evidencias esperadas:

- resultados por caso
- analise de erro
- separacao entre falha de retrieval, geracao, ferramenta e UX
- decisao clara sobre aprovar, reprovar ou iterar

### 4. Maturidade operacional

Avalia se existe:

- observabilidade relevante
- metricas de latencia e custo
- **estimativa de custo total por requisicao** (tokens de entrada + saida + embedding + ferramentas)
- **estrategia de controle de custo** (cache, prompt otimizado, modelo menor para subtarefas)
- fallback
- tratamento de falha
- nocao de rollout ou evolucao controlada

### 5. Maturidade de seguranca

Avalia se existe:

- protecao contra abuso coerente com o caso
- cuidado com dados sensiveis
- controle de acesso
- trilha auditavel
- telemetria segura

### 6. Qualidade argumentativa

Avalia se o aluno:

- sabe explicar o sistema
- sabe justificar trade-offs
- sabe reconhecer limites
- nao usa jargao para esconder fragilidade

Evidencias esperadas:

- trade-offs escritos em linguagem direta
- riscos assumidos explicitamente
- diferenca entre opiniao, evidencia e hipotese
- proxima melhoria priorizada por impacto

## Regra de aprovacao

Sugestao minima:

- nenhum criterio com nota `0`
- media geral minima `3`
- `maturidade operacional` nao pode ficar abaixo de `3` se o sistema for voltado a producao
- ausencia de qualquer estimativa de custo implica nota maxima `2` em `maturidade operacional`
- `qualidade do sistema` e `coerencia da arquitetura` nao podem ficar abaixo de `3`

## Observacao

Projeto impressionante e projeto forte nao sao a mesma coisa. A rubrica privilegia consistencia tecnica, evidencias e maturidade de criterio.
