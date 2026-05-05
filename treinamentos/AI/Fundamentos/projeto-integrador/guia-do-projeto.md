# Guia do Projeto Integrador

## Contexto

O projeto integrador deve obrigar o aluno a juntar os conhecimentos das fases anteriores em um unico sistema coerente.

O foco nao e construir o sistema mais complexo. E construir um sistema justificavel.

## Escopo minimo obrigatorio

O sistema deve incluir, no minimo:

1. interface de entrada para usuario ou processo
2. chamada para LLM
3. contexto externo ou retrieval
4. pelo menos uma integracao com ferramenta, evento ou fonte externa
5. observabilidade basica
6. controles de seguranca
7. avaliacao de qualidade

## Possiveis formatos

- assistente especialista com RAG e citacoes
- workflow com LLM e tools para tarefa operacional
- agente com memoria curta e tool use controlado
- sistema de classificacao e triagem com validacao humana

## O que o projeto precisa provar

### 0. Baseline honesto

Antes da arquitetura final, o aluno deve construir ou descrever um baseline simples:

- prompt direto sem RAG
- RAG sem reranking
- workflow deterministico sem agente
- modelo menor ou configuracao mais barata

O baseline serve para impedir arquitetura decorativa. Se a versao sofisticada nao melhora qualidade, custo, seguranca ou operacao, ela nao esta justificada.

### 1. Problema bem delimitado

O aluno deve responder:

- qual problema o sistema resolve
- para quem ele existe
- o que esta explicitamente fora de escopo

### 2. Arquitetura justificavel

O aluno deve explicar:

- por que escolheu aquele modelo
- por que usa ou nao usa RAG
- por que usa ou nao usa agentes
- por que usa ou nao usa MCP
- por que a estrategia de deploy faz sentido

### 3. Qualidade verificavel

O aluno deve demonstrar:

- golden set ou base de teste minima
- criterio de task success
- criterio de groundedness, se houver retrieval
- criterio de qualidade de tool use, se houver tools

### 4. Operacao minimamente madura

O sistema deve mostrar:

- logs ou traces relevantes
- metricas de custo e latencia
- estrategia de fallback
- politica minima de erro e retry

### 5. Seguranca minima obrigatoria

O sistema deve mostrar:

- tratamento de prompt injection no nivel adequado ao caso
- politica de acesso e permissao
- cuidado com dados sensiveis em logs
- trilha auditavel das acoes relevantes

### 6. Decisao tecnica defensavel

O aluno deve registrar uma decisao arquitetural importante usando este formato:

```text
Decisao:
Alternativas consideradas:
Por que escolhi esta:
Risco criado:
Como vou medir se deu certo:
Como volto atras se falhar:
```

Esse registro vale mais do que uma demo polida sem criterio.

## Entregaveis obrigatorios

1. documento curto com problema, contexto e escopo
2. diagrama da arquitetura
3. descricao dos fluxos principais
4. demonstracao dos mecanismos de operacao
5. demonstracao dos mecanismos de seguranca
6. relatorio de avaliacao com conclusoes
7. backlog de proximas melhorias

## Falhas que invalidam a entrega

- sistema sem criterio de qualidade
- uso de agente sem justificativa
- RAG sem avaliacao minima
- logs sensiveis sem tratamento
- ausencia de limites claros de escopo
- argumento de arquitetura baseado apenas em moda
- ausencia de baseline ou comparacao minima
- falta de plano para rollback ou mitigacao de falha grave

## Fechamento

O projeto integrador deve responder a esta pergunta:

`se este sistema fosse para producao controlada, haveria evidencias suficientes para confiar no desenho atual?`
