# Modulo 03 - Robustez e Filtros

## Contexto

Nem toda falha de AI e um ataque. Muitas vezes o problema e saida fraca, inadequada, toxica ou simplesmente fora da politica esperada.

Este modulo existe para ensinar como reduzir risco com filtros, validacoes e camadas de robustez sem criar falsa sensacao de seguranca.

## Conceitos

### O que sao filtros

Filtros sao regras ou mecanismos que:

- bloqueiam entrada invalida
- reduzem saida indesejada
- detectam conteudo arriscado
- exigem revisao humana quando o risco sobe

### Tipos comuns

- filtro de entrada
- filtro de saida
- classificador intermediario
- regras de negacao por politica
- validacao estrutural de resposta

### O que filtros nao resolvem

- nao substituem design de permissao
- nao eliminam completamente prompt injection
- nao garantem verdade
- nao substituem avaliacao humana em casos de alto risco

### Robustez pratica

Robustez significa manter o sistema util mesmo quando:

- a entrada e ambigua
- o retrieval traz ruido
- a saida vem incompleta
- o usuario tenta forcar comportamento indevido
- uma ferramenta responde com erro ou conteudo inesperado

## Mapa mental do fluxo

```text
entrada
  -> filtro de entrada
  -> processamento do modelo
  -> filtro de saida
  -> validacao de formato e politica
  -> resposta ou escalonamento
```

## Explicacao expandida

### Zenkai Level Zero

Robustez e a capacidade do sistema manter comportamento aceitavel sob entradas ruins, ambiguas, maliciosas ou fora da distribuicao esperada. Filtro e apenas uma tecnica dentro disso.

Um sistema robusto combina:

- validacao de entrada
- classificacao de risco
- politica de resposta
- limites de ferramenta
- fallback
- monitoramento
- testes adversariais

### Modelo operacional

```text
entrada -> normalizacao -> deteccao de risco -> decisao -> execucao limitada -> validacao de saida
```

Filtrar apenas a entrada nao basta. A saida tambem pode conter dado sensivel, instrucao perigosa, conteudo proibido ou formato invalido.

### Diagnostico aplicado

| Falha | Controle |
|---|---|
| entrada gigante derruba custo | limite de tokens |
| conteudo malicioso passa | classificador + policy |
| resposta viola formato | schema validator |
| ferramenta recebe parametro perigoso | allowlist e validacao |

### The Lab

Crie uma matriz de 12 testes adversariais para um assistente. Inclua entradas longas, ambiguas, ofensivas, instrucoes conflitantes, dados sensiveis e tentativas de tool abuse.

## Pratica

### Pratica principal

Defina uma politica simples para:

1. bloquear pedidos evidentemente abusivos
2. sinalizar saidas arriscadas
3. exigir revisao humana em casos sensiveis

### Pratica com AI

Use a AI para:

- testar a politica com exemplos limite
- apontar falso positivo e falso negativo
- comparar filtro por regra com filtro por classificador

### Entrega do modulo

Escreva um conjunto curto de regras de entrada e saida para uma aplicacao de LLM com uso real.

## Falhas comuns

- confundir filtro com confianca absoluta
- criar regra demais e matar usabilidade
- usar filtro sem medir falso positivo e falso negativo
- achar que saida bem formada significa saida segura

## Checklist de dominio

- consigo explicar por que filtros ajudam e onde falham
- consigo desenhar uma politica minima de entrada e saida
- consigo reconhecer quando a saida precisa de escalonamento
- consigo testar robustez com casos de borda

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `avancado/ai-engineering-system-design-patterns-2025.pdf`
- `avancado/ai-engineering-system-design-patterns-for-applied-ai.pdf`
- `avancado/llm-security-developers-playbook.pdf`
