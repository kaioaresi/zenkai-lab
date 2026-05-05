# Modulo 06 - Seguranca em Producao

## Contexto

Seguranca em producao e o ponto em que os riscos deixam de ser teoricos. Rate limit, sandboxing, fallback e resistencia a abuso passam a ser requisitos operacionais.

Este modulo existe para conectar seguranca com estabilidade real do sistema.

## Conceitos

### O que entra em seguranca de producao

- rate limiting
- sandboxing
- timeout e isolamento de falha
- fallback seguro
- revisao humana em casos de alto risco
- bloqueio progressivo de abuso

### Por que isso importa

Um sistema pode estar "correto" e ainda assim ser inseguro em producao se:

- e barato de abusar
- nao resiste a volume
- permite tool calls perigosas sem contenção
- nao degrada com seguranca quando algo falha

### Relacao com operacao

Aqui a seguranca depende de comportamento operacional:

- monitorar padroes de abuso
- conter custos e explosao de uso
- limitar dano de uma requisiçao comprometida
- isolar ferramentas e dados sensiveis
- observar o sistema com telemetria segura, redaction e retencao por classe de dado
- usar metricas operacionais e de qualidade para detectar degradacao ou abuso

### Controles principais

- limites por usuario, chave e contexto
- cache com criterio
- sandbox para execucao arriscada
- fila ou pausa em cenarios anormais
- fallback para resposta segura ou humana

## Mapa mental do fluxo

```text
requisicao
  -> verificacao de limite
  -> autorizacao
  -> execucao isolada
  -> validacao da resposta
  -> fallback ou entrega
```

## Explicacao expandida

### Zenkai Level Zero

Seguranca em producao e composicao de controles. Prompt, filtros, IAM, rede, logs, avaliacao, revisao humana e incident response precisam trabalhar juntos.

O risco em LLMs muda com:

- novo modelo
- novo prompt
- novo documento indexado
- nova ferramenta
- novo tipo de usuario
- nova politica de produto

### Modelo operacional

```text
threat model -> controles -> testes adversariais -> monitoramento -> resposta a incidente -> melhoria
```

O sistema deve assumir que entradas hostis vao chegar. A pergunta e se elas conseguem cruzar camadas ate produzir dano.

### Checklist de producao

- threat model atualizado
- permissoes de ferramenta revisadas
- logs protegidos
- filtros de entrada e saida
- avaliacao adversarial
- runbook de incidente
- rollback de prompt/modelo
- revisao periodica de documentos indexados

### The Lab

Crie um runbook para incidente de prompt injection que tentou executar ferramenta indevida. Inclua deteccao, contencao, investigacao, comunicacao, correcao e teste de regressao.

## Pratica

### Pratica principal

Desenhe um fluxo de producao para uma aplicacao com AI contendo:

1. limite de requisicoes
2. politica de fallback
3. criterio de bloqueio por abuso
4. isolamento para execucao arriscada

### Pratica com AI

Use a AI para:

- testar um cenario de abuso em volume
- discutir o que deve acontecer quando uma ferramenta falha
- revisar se um alerta depende de dado bruto desnecessario
- revisar a estrategia de degradacao segura

### Entrega do modulo

Produza um plano simples de seguranca em producao com rate limit, sandboxing, fallback, escalonamento humano e telemetria segura.

## Falhas comuns

- confiar so em filtro de prompt
- nao limitar uso de API ou ferramentas
- nao prever queda segura quando um componente falha
- tratar sandbox como opcional
- usar logs brutos como unico insumo de monitoramento

## Checklist de dominio

- consigo explicar por que seguranca em producao e diferente de seguranca de prompt
- consigo desenhar limites e fallback
- consigo conter abuso e degradar com seguranca
- consigo ligar controles tecnicos a risco operacional real

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `avancado/ai-engineering-system-design-patterns-2025.pdf`
- `avancado/llm-security-developers-playbook.pdf`
- `avancado/international-ai-safety-report.pdf`
