# Desafio 00: Diagnostico da Pizzaria Monolito

## Contexto

Voce recebeu uma aplicacao simples de pizzaria rodando em um unico servidor. O sistema aceita pedidos via HTTP, grava em um banco local e processa tudo no mesmo processo.

Durante horarios de pico, os clientes reclamam de lentidao, alguns pedidos falham e o dono da pizzaria nao sabe responder:

- quantos pedidos por segundo o sistema aguenta
- qual componente e o gargalo
- o que acontece se o servidor cair
- quanto tempo levaria para diagnosticar um incidente
- qual seria o primeiro passo para escalar sem reescrever tudo

Seu trabalho e fazer um diagnostico tecnico e propor uma evolucao simples.

## Como Executar o Lab

Voce pode seguir por dois caminhos:

| Caminho | Quando usar | Evidencia |
|---|---|---|
| Coleta local | quando sua maquina consegue rodar o lab com estabilidade | seus proprios numeros do load test |
| Analise com evidencias prontas | quando ambiente local distorce os resultados ou voce quer focar no raciocinio | `exercicios/evidencias/desafio_00_resultados_exemplo.md` |

Use o template em `exercicios/resposta_desafio_00_template.md` para organizar a entrega.

### Caminho A: Coleta local

Terminal 1:

```bash
make lab0
```

Terminal 2:

```bash
make lab0-test-light
make lab0-test-medium
make lab0-test-heavy
```

Opcional, usando Go:

```bash
make lab0-go
make lab0-test-go CLIENTS=50 REQUESTS=5
```

Antes de responder, faca tambem o diagnostico local basico:

```bash
ps aux | grep -E "uvicorn|lab_00|go run|pizzaria"
pgrep -af "uvicorn|lab_00|pizzaria"
ss -lntp
curl -s http://localhost:8000/health
curl -s http://localhost:8000/cardapio
```

Durante a carga, observe recursos:

```bash
top
vmstat 1
free -h
df -h
```

Se disponivel:

```bash
iostat 1
```

### Caminho B: Analise com evidencias prontas

Se voce nao puder rodar o lab, use:

```text
exercicios/evidencias/desafio_00_resultados_exemplo.md
```

Neste caso, deixe explicito na resposta que os numeros vieram das evidencias prontas.

## Entrega

Crie um arquivo `exercicios/resposta_desafio_00.md` respondendo aos itens abaixo.

### 1. Gargalo Identificado

Descreva:

- qual gargalo voce observou
- qual evidencia sustenta a conclusao
- se o gargalo parece CPU, I/O, banco, rede, fila interna ou concorrencia
- que metrica faltou para ter mais confianca

Use numeros do load test sempre que possivel.

### 2. Analise de Disponibilidade

Responda:

- o que acontece se o unico servidor cai
- qual e o RTO esperado no modelo atual
- qual e o RPO esperado no modelo atual
- qual o impacto financeiro estimado de 1 hora fora do ar

Use uma estimativa simples:

```text
pedidos/hora * ticket medio = receita/hora em risco
```

Declare suas premissas.

### 3. Proposta de Arquitetura

Desenhe uma evolucao simples em ASCII art.

Requisitos minimos:

- remover single point of failure da aplicacao
- colocar um load balancer na frente
- manter servidores de aplicacao stateless
- separar processamento lento em worker/fila
- externalizar o banco de dados
- adicionar cache apenas se houver justificativa
- incluir health check

### 4. Mapeamento AWS

Preencha a tabela:

| Problema | Servico AWS | Por que? | Trade-off |
|---|---|---|---|
| Servidor unico |  |  |  |
| Banco local |  |  |  |
| Processamento lento no request |  |  |  |
| Falta de logs/metricas |  |  |  |
| Pico de trafego |  |  |  |

### 5. Plano de Observabilidade

Liste no minimo:

- 4 metricas que voce colocaria no dashboard
- 3 logs estruturados importantes
- 3 alertas iniciais
- um health check de liveness
- um health check de readiness

### 6. Reflexao Feynman

Explique em ate 5 frases, para uma crianca de 12 anos, por que a pizzaria precisa dividir o trabalho entre mais pessoas/maquinas.

## Restricoes

- Nao proponha Kubernetes como primeira resposta.
- Nao proponha microservicos para tudo.
- Nao use Kafka se uma fila simples resolver.
- Nao adicione cache sem explicar qual leitura e frequente e qual dado pode ficar stale.
- Prefira uma arquitetura que uma equipe pequena consiga operar.

## Criterio de Pronto

Sua resposta deve permitir que outra pessoa entenda:

- qual problema existe hoje
- como voce sabe que ele existe
- qual mudanca vem primeiro
- o que melhora com essa mudanca
- qual custo ou complexidade nova aparece

Veja tambem:

- `exercicios/desafio_00_resposta_modelo.md`
- `exercicios/desafio_00_rubrica.md`
- `exercicios/resposta_desafio_00_template.md`
- `exercicios/evidencias/desafio_00_resultados_exemplo.md`
