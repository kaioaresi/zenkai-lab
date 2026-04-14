# Modulo 05 - Rate Limit e Cache

## Contexto

Aplicacoes com AI precisam se proteger de abuso, picos de carga e custo desnecessario. Rate limit e cache sao duas das ferramentas mais diretas para isso.

Este modulo existe para tratar controle de uso como requisito de arquitetura.

## Conceitos

### Rate limit

Rate limit controla:

- volume de requests
- frequencia por usuario ou chave
- protecao contra abuso
- estabilizacao de custo

### Cache

Cache reduz:

- chamadas repetidas
- custo por request
- latencia percebida

### Limites e riscos

- cache pode servir resposta desatualizada
- rate limit pode degradar experiencia se for mal configurado
- ambos precisam de politica de invalidacao e escopo

## Mapa mental do fluxo

```text
entrada
  -> checagem de limite
  -> verificacao de cache
  -> chamada ao modelo se necessario
  -> armazenamento do resultado
  -> resposta ao usuario
```

## Pratica

### Pratica principal

Desenhe uma politica simples com:

1. limite por usuario
2. limite por servico
3. chave de cache
4. regra de invalidacao

### Pratica com AI

Use a AI para:

- testar se sua politica privilegia abuso ou frustra uso legitimo
- comparar cache de prompt, cache de resposta e cache de retrieval
- discutir efeitos colaterais de um limite muito agressivo

### Entrega do modulo

Produza uma estrategia minima de rate limit e cache para uma aplicacao de AI com justificativa.

## Falhas comuns

- aplicar cache sem pensar em variacao de contexto
- deixar rate limit sem granularidade
- esquecer invalidacao
- usar cache para mascarar problema de custo sem diagnostico

## Checklist de dominio

- consigo explicar o papel de rate limit e cache
- consigo definir chave e escopo de cache
- consigo prever efeitos de uma politica mal calibrada
- consigo conectar controle de uso com custo e estabilidade

## Referencia do acervo

- `avancado/llm-engineers-handbook.pdf`
- `fundamentos-basicos/how-to-lower-your-llm-costs.pdf`
- `avancado/ai-engineering-system-design-patterns-for-applied-ai.pdf`
