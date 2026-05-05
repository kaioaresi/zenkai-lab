# Modulo 04 - Auditoria e Transparencia

## Contexto

Se um sistema de AI toma decisoes, chama ferramentas ou altera fluxo de negocio, ele precisa deixar rastros compreensiveis.

Este modulo existe para ensinar como construir auditabilidade sem transformar observabilidade em espionagem.

## Conceitos

### O que precisa ser auditavel

- entrada relevante
- saida do modelo
- tool calls
- decisoes de bloqueio
- escalonamentos humanos
- mudancas de politica
- falhas de validacao

### Transparencia praticavel

Transparencia aqui significa conseguir responder:

- o que o sistema fez
- por que fez
- qual dado usou
- qual ferramenta acionou
- quem aprovou quando houve intervencao humana

### Nivel de detalhe

Nem tudo deve ser logado com o mesmo peso. O sistema precisa equilibrar:

- rastreabilidade
- privacidade
- custo de armazenamento
- facilidade de investigação

### Boas praticas

- identificador de requisicao
- trilha de tool calls
- evento de decisao
- versao de prompt ou politica
- motivos de bloqueio ou fallback
- redaction de conteudo bruto quando o dado puder identificar a pessoa
- referencia para a classe de dado, nao apenas o payload integral

### Auditoria sem bruto

A trilha auditavel nao precisa conter o texto completo de tudo. Em muitos cenarios, o correto e:

- preservar o evento
- preservar o motivo
- preservar o identificador de correlacao
- preservar hashes, metadados ou trechos redigidos
- evitar armazenamento desnecessario de prompts, respostas e documentos integrais

## Mapa mental do fluxo

```text
entrada
  -> decisao do sistema
  -> tool call ou resposta
  -> log estruturado
  -> trilha de auditoria
  -> revisao posterior
```

## Explicacao expandida

### Zenkai Level Zero

Auditoria nao e guardar tudo. E guardar evidencias suficientes, proporcionais e protegidas para reconstruir decisoes importantes.

Transparencia tambem nao significa expor cadeia interna completa. Significa explicar ao usuario e ao operador:

- que sistema tomou a decisao
- com quais fontes
- sob quais limites
- como contestar ou revisar

### Modelo operacional

```text
decisao -> trace -> evidencia -> politica aplicada -> resultado -> revisao
```

Em sistemas com LLM, auditoria deve incluir modelo, prompt versionado, documentos recuperados, ferramentas chamadas, validadores e usuario/tenant.

### Boas evidencias

- `trace_id`
- versao do prompt
- versao do modelo
- parametros principais
- fontes recuperadas
- chamadas de ferramenta
- validacoes aplicadas
- decisao final e responsavel

### The Lab

Desenhe o log auditavel de uma resposta RAG que influencia uma decisao operacional. Defina campos obrigatorios, campos proibidos, mascaramento e processo de revisao humana.

## Pratica

### Pratica principal

Desenhe um fluxo de auditoria para uma aplicacao com AI e inclua:

1. quais eventos entram no log
2. quais eventos nao entram
3. como correlacionar uma resposta a uma decisao anterior

### Pratica com AI

Use a AI para:

- revisar um modelo de log e apontar lacunas
- sugerir campos minimos de auditoria
- separar campos de auditoria de campos que devem ser redigidos
- discutir como reduzir risco de exposicao nos logs

### Entrega do modulo

Produza um modelo simples de log estruturado para um sistema com LLM, tools e fallback, indicando o que e auditado, o que e redigido e o que nao deve ser persistido.

## Falhas comuns

- registrar pouco a ponto de perder rastreabilidade
- registrar demais a ponto de expor dados sensiveis
- nao versionar prompts e politicas
- nao registrar motivo de bloqueio ou fallback
- confundir auditabilidade com armazenamento de conteudo bruto

## Checklist de dominio

- consigo explicar a diferenca entre log operacional e trilha de auditoria
- consigo definir quais eventos precisam ser rastreados
- consigo equilibrar auditabilidade e privacidade
- consigo revisar um fluxo e dizer se ele e investigavel

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `avancado/international-ai-safety-report.pdf`
- `avancado/ai-engineering-system-design-patterns-2025.pdf`
- `avancado/llm-security-developers-playbook.pdf`
