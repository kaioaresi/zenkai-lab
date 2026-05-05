# Modulo 02 - Observabilidade de LLMs

## Contexto

Se um sistema com LLM erra, muitas vezes o problema nao e obvio. Pode ser prompt, contexto, retrieval, tool use, modelo, latencia ou custo.

Este modulo existe para tornar o comportamento do sistema visivel.

## Conceitos

### O que observar

- prompts e respostas
- tokens de entrada e saida
- latencia por etapa
- eventos de tool call
- erros e retries
- fontes recuperadas em RAG

### Formas de observabilidade

- logs estruturados
- tracing distribuido
- metricas agregadas
- snapshots redigidos de prompts e saidas
- correlacao por request id

### Telemetria segura

Observabilidade em AI precisa evitar o erro oposto ao de “voar cego”: registrar tudo sem criterio. O padrao correto e:

- registrar o necessario para diagnostico
- redigir dados sensiveis antes de persistir
- controlar retencao por classe de dado
- separar telemetria operacional de trilha de auditoria
- limitar acesso a conteudo bruto quando ele existir por excecao

### Classes de dado

- `publico`: pode entrar em logs operacionais com baixo risco
- `interno`: pode ser registrado com redaction e retencao limitada
- `sensivel`: exige mascaramento, acesso restrito e justificativa de guarda
- `altamente sensivel`: nao deve ir para log bruto; use somente identificadores ou resumos

### O que observar nao resolve sozinho

Observabilidade nao corrige o problema. Ela reduz o tempo para:

- localizar a causa
- reproduzir o erro
- medir impacto
- decidir uma acao

## Mapa mental do fluxo

```mermaid
flowchart LR
    A["Entrada"] --> B["Execucao do sistema"]
    B --> C["Eventos observados"]
    C --> D["Logs, traces e metricas"]
    D --> E["Analise de causa"]
    E --> F["Ajuste tecnico"]
```

## Explicacao expandida

### Zenkai Level Zero

Observabilidade de LLM precisa capturar mais do que status HTTP. Uma chamada pode retornar `200 OK` e ainda ser inutil, insegura, cara ou sem grounding.

Observe quatro camadas:

- entrada: usuario, tarefa, tokens, contexto
- processamento: modelo, parametros, ferramentas, retrieval
- saida: texto, schema, citacoes, validacao
- resultado: feedback, task success, custo e latencia

### Modelo operacional

```text
trace_id -> prompt/version -> retrieval -> tool calls -> model response -> validators -> user outcome
```

Sem `trace_id`, investigar incidente vira adivinhacao. Sem versao de prompt e modelo, comparar qualidade vira ruído.

### Eventos que devem aparecer no trace

- prompt template e versao
- modelo e parametros
- contagem de tokens
- documentos recuperados
- chamadas de ferramenta
- erros e retries
- validadores aplicados
- feedback ou avaliacao automatica

### The Lab

Desenhe um trace para uma pergunta respondida com RAG. Inclua campos obrigatorios, dados que devem ser mascarados, metricas derivadas e um exemplo de alerta de qualidade.

## Pratica

### Pratica principal

Desenhe os pontos de observacao de uma aplicacao com:

1. chamada a LLM
2. retrieval
3. ferramenta externa
4. resposta final

### Pratica com AI

Use a AI para:

- propor quais campos devem entrar no log
- diferenciar um log util de um log poluido
- revisar um plano de redaction para prompts, respostas e tool calls
- simular um incidente e pedir diagnostico pelo trace

### Entrega do modulo

Crie uma lista minima de eventos e campos que deveriam ser registrados em uma aplicacao com LLM, indicando o que deve ser redigido e quanto tempo cada classe de dado pode ser retida.

## Falhas comuns

- logar texto demais sem estrutura
- nao correlacionar requisicao, retrieval e tool use
- medir somente erro final e ignorar passos intermediarios
- registrar conteudo bruto sem necessidade operacional
- confundir observabilidade com monitoramento superficial

## Checklist de dominio

- consigo definir o que registrar em uma chamada de AI
- consigo relacionar log, trace e metrica
- consigo localizar onde uma resposta foi degradada
- consigo pensar em reproduzibilidade de incidente

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `avancado/ai-engineering-system-design-patterns-for-applied-ai.pdf`
