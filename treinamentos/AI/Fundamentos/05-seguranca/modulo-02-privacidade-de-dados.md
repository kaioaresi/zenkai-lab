# Modulo 02 - Privacidade de Dados

## Contexto

Sistemas com AI frequentemente recebem dados que nao deveriam sair do dominio onde foram coletados. Privacidade nao e detalhe juridico; e requisito de arquitetura.

Este modulo existe para ensinar como evitar exposicao desnecessaria de dados sensiveis e como pensar retenção, minimizacao e conformidade.

## Conceitos

### O que significa privacidade neste contexto

Privacidade aqui envolve:

- minimizar coleta
- evitar exposicao desnecessaria
- controlar retencao
- proteger dados sensiveis em logs, prompts e memoria
- respeitar regras aplicaveis como LGPD e GDPR

### Onde o dado pode vazar

- prompt do usuario
- documentos recuperados por RAG
- logs de aplicacao
- traces de observabilidade
- memoria de agente
- saida do modelo
- integrações com ferramentas externas

### Principios praticos

- coletar somente o necessario
- mascarar o que nao precisa ser exibido
- nao persistir mais do que o indispensavel
- registrar acesso com responsabilidade
- reduzir superficie de compartilhamento com terceiros

### Controles uteis

- redacao de PII
- classificacao de dados
- politicas de retencao
- segregacao de ambientes
- consentimento quando aplicavel
- controles de exportacao e auditoria

### Telemetria segura

Observabilidade e privacidade precisam coexistir. O criterio e registrar o suficiente para diagnosticar sem reter o bruto por padrao.

- capture eventos estruturados, nao texto integral quando isso nao for necessario
- redija campos sensiveis antes de persistir
- aplique retencao por classe de dado
- separe logs operacionais de trilhas auditaveis
- restrinja acesso a registros com potencial de exposicao

### Retencao por classe de dado

- `publico`: retencao ampla, desde que haja utilidade operacional
- `interno`: retencao moderada com acesso controlado
- `sensivel`: retencao curta, mascaramento e justificativa de acesso
- `altamente sensivel`: retencao minima ou inexistente em logs; prefira identificadores, hashes ou resumos

### Ameacas de privacidade especificas de LLMs

Alem de vazamento por prompt, LLMs podem expor dados de treinamento por outros vetores.

**Memorization:**
- LLMs memorizam trechos do dataset de treinamento
- dados pessoais, senhas, codigos proprietarios podem ser extraidos
- quanto maior o modelo e mais vezes um dado apareceu no treino, maior o risco
- Paper de referencia: https://arxiv.org/abs/2202.07646

**Membership inference:**
- ataque que testa se um dado especifico (texto, documento, email) fez parte do dataset de treinamento
- implicacoes legais relevantes em contextos com dados de saude, financeiros ou sigilosos
- Paper de referencia: https://arxiv.org/abs/2112.03570

**Model inversion:**
- dado acesso a saidas do modelo, tenta reconstruir dados de entrada usados no treinamento
- mais relevante em modelos de classificacao, mas pesquisado em LLMs
- Paper de referencia: https://arxiv.org/abs/2104.02778

**Como isso afeta decisoes de design:**

- nao treinar modelos proprios com dados de usuarios sem anonimizacao
- avaliar risco de memorization antes de usar modelos publicos em dominio sensivel
- em fine-tuning com dados proprios: usar differential privacy quando possivel
- ao usar APIs publicas: nao enviar dados que nao possam ser expostos

Referencia do acervo: `avancado/ai-engineering.pdf`

## Mapa mental do fluxo

```text
dado sensivel
  -> classificacao
  -> redacao ou mascaramento
  -> processamento minimo necessario
  -> log controlado
  -> retencao limitada
  -> descarte ou anonimização
```

## Explicacao expandida

### Zenkai Level Zero

Privacidade em LLM comeca antes da chamada ao modelo. O sistema deve decidir que dados podem entrar no prompt, que dados podem ser persistidos, que dados aparecem em logs e que dados podem ser usados para melhoria.

Nao trate prompt como espaco neutro. Prompt e transferencia de dados.

### Modelo operacional

```text
coleta -> minimizacao -> classificacao -> mascaramento -> chamada LLM -> logs -> retencao -> exclusao
```

Cada etapa precisa de regra. Uma arquitetura segura reduz dados sensiveis antes de depender do modelo.

### Controles praticos

- data classification
- mascaramento de PII
- isolamento por tenant
- consentimento e base legal
- retencao limitada
- logs redigidos
- controle de acesso a traces
- revisao de fornecedores

### Diagnostico aplicado

| Sintoma | Risco |
|---|---|
| prompt inclui documento inteiro sem filtro | exposicao excessiva |
| logs guardam entrada bruta | vazamento posterior |
| memoria persiste preferencias sensiveis | uso indevido |
| avaliadores humanos veem dados reais | ampliacao de acesso |

### The Lab

Mapeie um fluxo que usa dados de cliente com LLM. Liste dados coletados, dados enviados ao modelo, dados logados, tempo de retencao e controles de acesso.

## Pratica

### Pratica principal

Pegue um fluxo simples de AI e identifique:

1. quais dados entram
2. quais dados realmente precisam seguir adiante
3. o que deve ser mascarado
4. o que nunca deve ir para log ou memoria

### Pratica com AI

Use a AI para:

- revisar um fluxo e apontar onde ha risco de exposição
- propor uma politica de retencao simples
- revisar um plano de observabilidade com redaction e retenção
- comparar pseudonimizacao, anonimização e redacao

### Entrega do modulo

Produza uma pequena politica de privacidade operacional para uma aplicacao com LLM, com foco em entrada, log, memoria, saida, redaction e retencao.

## Falhas comuns

- logar prompts completos com dados sensiveis
- reter historico sem criterio
- enviar dados pessoais para servicos externos sem avaliacao
- confundir mascaramento com eliminacao real de risco
- tratar telemetria como se nao fosse dado

## Checklist de dominio

- consigo mapear caminhos de exposicao de dados
- consigo explicar minimizacao e retencao
- consigo sugerir controles proporcionais ao risco
- consigo revisar um sistema e identificar dados sensiveis circulando sem necessidade

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `avancado/llm-security-developers-playbook.pdf`
- `avancado/international-ai-safety-report.pdf`
