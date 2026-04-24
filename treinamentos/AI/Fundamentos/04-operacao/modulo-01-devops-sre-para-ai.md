# Modulo 01 - DevOps / SRE para AI

## Contexto

AI em producao nao e apenas "subir um endpoint". O sistema precisa de rotina de operacao, controle de incidentes, rollback, observacao de falhas e criterios claros de estabilidade.

Este modulo existe para adaptar praticas de DevOps e SRE ao contexto de aplicacoes com LLMs.

## Conceitos

### O que muda em AI

Em sistemas com AI, alem dos erros normais de aplicacao, surgem:

- respostas variaveis
- custo por requisicao
- dependencia de provedores externos
- latencia imprevisivel
- falhas de tool use
- degradacao de qualidade dificil de perceber por logs tradicionais

### Responsabilidades operacionais

- versionar prompts, configuracoes e modelos
- definir politicas de fallback
- acompanhar disponibilidade e degradação
- registrar eventos relevantes para auditoria
- controlar impacto de picos de uso

### Sinais de maturidade

Um sistema de AI madura quando:

- tem observabilidade basica
- tem limites de uso
- possui rota de fallback
- mede custo e latencia
- permite reproduzir incidentes

## Mapa mental do fluxo

```mermaid
flowchart TD
    A[requisicao] --> B[validacao]
    B --> C[roteamento]
    C --> D[chamada LLM / tools]
    D --> E[logs e traces]
    E --> F[fallback ou resposta]
    F --> G[medicao operacional]
```

## Pratica

### Pratica principal

Descreva um plano operacional para uma aplicacao com AI respondendo:

1. o que deve ser observado
2. o que deve gerar alerta
3. o que deve cair para fallback
4. o que deve ser versionado

### Pratica com AI

Use a AI para:

- revisar seu plano de operacao
- apontar pontos cegos de rollback e fallback
- comparar estrategia simples de monitoramento vs estrategia mais madura

### Entrega do modulo

Escreva uma politica operacional curta para uma aplicacao de AI com regras de estabilidade e resposta a falhas.

## Falhas comuns

- tratar AI como se fosse API deterministica comum
- ignorar variacao de latencia e custo
- nao prever fallback
- nao versionar prompt, modelo e configuracao

## Checklist de dominio

- consigo explicar o que muda em operacao quando ha AI no fluxo
- consigo propor fallback para falha de modelo ou ferramenta
- consigo listar sinais de degradação operacional
- consigo pensar em versionamento como parte da confiabilidade

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `avancado/ai-engineering-system-design-patterns-for-applied-ai.pdf`
- `avancado/generative-ai-on-aws.pdf`
