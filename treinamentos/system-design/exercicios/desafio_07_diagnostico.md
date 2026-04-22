# Desafio 07: Diagnostico de Latencia Global

## Contexto

Usuarios em regioes distantes reclamam de lentidao. O time quer multi-regiao, mas ainda nao sabe
se uma CDN bem configurada resolveria boa parte do problema.

Seu trabalho e diagnosticar DNS, edge cache, origem, TTL, invalidacao e risco de cache indevido.

## Como Executar

Caminho A: coleta local.

```bash
make redis-up
make lab7-cdn-go
make redis-down
```

Caminho B: analise com evidencias prontas.

```text
exercicios/evidencias/desafio_07_resultados_exemplo.md
```

Use:

```text
exercicios/resposta_desafio_07_template.md
```

## Entrega

Crie `exercicios/resposta_desafio_07.md` respondendo:

### 1. Diagnostico de CDN

- hit ratio global e por edge
- latencia de HIT vs MISS
- reducao de carga na origem
- impacto de TTL
- impacto de invalidacao

### 2. Classificacao de Conteudo

Classifique:

- assets estaticos
- paginas semi-estaticas
- dados personalizados
- APIs sensiveis

### 3. Proposta

Inclua:

- Cache-Control
- Vary
- TTL
- invalidacao
- stale-while-revalidate ou stale-if-error quando aplicavel
- rate limit no edge

### 4. Quando Multi-Regiao Entra

Explique quando CDN nao basta.

### 5. Reflexao Feynman

Explique em ate 5 frases por que colocar copias dos cardapios perto dos clientes reduz viagem ate
a loja central, mas nao serve para dados privados de cada cliente.

## Restricoes

- Nao proponha multi-regiao antes de medir CDN/origem.
- Nao cacheie resposta com dado privado sem explicar controles.
- Nao ignore invalidacao.
- Nao use hit ratio global sem olhar edge/regiao.

## Veja Tambem

- `exercicios/resposta_desafio_07_template.md`
- `exercicios/evidencias/desafio_07_resultados_exemplo.md`
- `exercicios/desafio_07_rubrica.md`
