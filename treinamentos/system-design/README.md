# System Design on AWS: Trilha Reorganizada Sobre os Modulos Atuais

> *"O que eu nao consigo criar, eu nao entendo."* - Richard Feynman

Esta versao reorganiza o treinamento em uma trilha pedagogica mais explicita: primeiro o modelo mental, depois comunicacao e dados, depois arquitetura, resiliencia, consenso, escala, performance, edge, seguranca, operacao e entrega.

```mermaid
flowchart TD
    F0[Fase 0\nFundamentos] --> F1[Fase 1\nComunicacao]
    F1 --> F1B[Fase 1B\nFronteiras de API]
    F1B --> F2[Fase 2\nDados e Consistencia]
    F2 --> F3[Fase 3\nArquitetura de Sistemas]
    F3 --> F4[Fase 4\nResiliencia]
    F4 --> F5[Fase 5\nConsenso Distribuido]
    F5 --> F6[Fase 6\nEscalabilidade]
    F6 --> F7[Fase 7\nPerformance e Cache]
    F7 --> F8[Fase 8\nGlobal e Edge]
    F8 --> F9[Fase 9\nSeguranca]
    F9 --> F10[Fase 10\nObservabilidade]
    F10 --> F11[Fase 11\nDeployment]
    F11 --> F12[Fase 12\nCasos Reais]
    F12 --> Final[Desafio Final]
    Final --> Staff[Guia de Entrevista Staff]
```

## Como este material passa a funcionar

Cada modulo agora segue o mesmo contrato editorial:

- abre com `o que voce vai aprender`
- explica `por que isso importa`
- organiza os topicos em ordem de raciocinio
- descreve como os livros entram na fase, em vez de apenas citar siglas
- termina com `livros usados neste modulo`
- usa diagramas para reduzir a abstracao dos conceitos mais dificeis

O conteudo profundo e os labs existentes continuam nos modulos atuais. A reorganizacao abaixo nao cria uma segunda trilha paralela: ela reinterpreta os arquivos que ja existiam na ordem pedagogica nova.

## Como estudar a trilha

Use esta ordem de leitura:

1. leia cada fase principal do inicio ao fim, sem tentar dominar todos os detalhes operacionais na primeira passada
2. use as secoes `como ler esta fase` para distinguir o caminho essencial do material de referencia
3. volte aos blocos de quotas, protocolos e casos reais na segunda passada, quando o modelo mental ja estiver firme
4. faca os labs depois da leitura base, nao antes

O objetivo da reorganizacao e trocar uma leitura enciclopedica por uma leitura progressiva: vocabulario primeiro, mecanismo depois, decisao por ultimo.

## Como evitar redundancia na leitura

Alguns conceitos aparecem mais de uma vez porque sistemas reais misturam esses temas. A regra da trilha passa a ser:

- a **primeira aparicao** apresenta o vocabulario e o problema
- a **fase dedicada** aprofunda mecanismos, failure modes e trade-offs
- as **reaparicoes seguintes** mudam a lente, em vez de repetir a definicao

Exemplos importantes:

- `PACELC` nasce em Fundamentos e aprofunda em Trade-offs
- `Event Sourcing` aparece em Comunicacao pela lente de eventos e em Consistencia pela lente de persistencia
- `API Gateway e BFF` aparecem em uma fase propria de fronteiras e reaparecem em Trade-offs como decisao de fronteira
- `SLI/SLO/SLA` aparecem em Fundamentos como vocabulario e em Observabilidade como pratica operacional

## Mapa da Nova Trilha

1. [Fase 0 - Fundamentos](./fase-00-fundamentos-7-pilares/README.md)
o que e system design, requisitos, 7 pilares, CAP, numeros de latencia, estimation e rede.

2. [Fase 1 - Comunicacao e Integracao](./fase-01-comunicacao/README.md)
sync vs async, protocolos, filas, streaming, ordering, delivery semantics, retries, backpressure e RPC.

3. [Fase 1B - Fronteiras de API e Composicao](./fase-01b-fronteiras-apis/README.md)
API Gateway, BFF, composicao por cliente, politica de borda, routing, auth e observabilidade na entrada do sistema.

4. [Fase 2 - Modelagem de Dados e Consistencia](./fase-02-consistencia/README.md)
isolation levels, MVCC, replicacao, transacoes, CQRS, event sourcing, SQL/NoSQL e partition key.

5. `Fase 3 - Arquitetura de Sistemas`
principalmente em [fase-01b-fronteiras-apis](./fase-01b-fronteiras-apis/README.md), com apoio de [fase-05-trade-offs-manutenibilidade](./fase-05-trade-offs-manutenibilidade/README.md) e [fase-08-seguranca-fronteiras-confianca](./fase-08-seguranca-fronteiras-confianca/README.md).

6. [Fase 4 - Resiliencia e Tolerancia a Falhas](./fase-03-disponibilidade-confiabilidade-tolerancia-falhas/README.md)
failure modes, circuit breaker, bulkhead, health checks, failover, redundancia, blast radius e cell-based architecture.

7. `Fase 5 - Consenso e Sistemas Distribuidos`
principalmente em [fase-03-disponibilidade-confiabilidade-tolerancia-falhas](./fase-03-disponibilidade-confiabilidade-tolerancia-falhas/README.md), com base adicional em [fase-02-consistencia](./fase-02-consistencia/README.md) e [fase-01-comunicacao](./fase-01-comunicacao/README.md).

8. [Fase 6 - Escalabilidade e Capacidade](./fase-04-escalabilidade/README.md)
vertical vs horizontal, scale cube, sharding, hashing, read replicas, lag, capacity planning e teoria das filas.

9. [Fase 7 - Performance e Cache](./fase-06-performance-cache/README.md)
latencia vs throughput, cache strategies, invalidacao, eviccao, Redis, Memcached e falhas de cache.

10. [Fase 8 - Distribuicao Global e Edge](./fase-07-distribuicao-global/README.md)
DNS avancado, CDN, edge caching, request routing, multi-region e erasure coding.

11. [Fase 9 - Seguranca](./fase-08-seguranca-fronteiras-confianca/README.md)
auth, OAuth/OIDC, TLS, JWT, rate limiting, secrets, isolamento e pagamentos.

12. [Fase 10 - Observabilidade e Operacao](./fase-09-observabilidade-operacao/README.md)
logs, metrics, traces, pipeline, alerting, SLI/SLO/SLA e error budget.

13. `Fase 11 - Deployment e Delivery`
coberta hoje principalmente em [fase-04-escalabilidade](./fase-04-escalabilidade/README.md) e reforcada por [fase-09-observabilidade-operacao](./fase-09-observabilidade-operacao/README.md).

14. `Fase 12 - Casos Reais`
coberta principalmente em [fase-05-trade-offs-manutenibilidade](./fase-05-trade-offs-manutenibilidade/README.md) e consolidada no [desafio-final](./desafio-final/README.md).

15. [Desafio Final - O Arquiteto](./desafio-final/README.md)
arquitetura, MVP, validacao, defesa e deploy real.

16. [Guia de Entrevista Staff](./guia-entrevista-staff/README.md)
roteiros, estimativas, data model, bottlenecks, ambiguity handling e trade-off defense.

## Ordem Sugerida de Progresso

- `primeira passada`: Fases 0, 1, 1B e 2
- `segunda passada`: Fases 3, 4, 5, 6 e 7
- `terceira passada`: Fases 8, 9, desafio final e guia de entrevista

Essa ordem funciona porque a trilha acumula camadas: primeiro entender como o sistema pensa, depois como ele troca dados e falha, e so entao como ele cresce, se distribui globalmente, se protege e e operado em producao.

## Modulos Atuais

Os modulos atuais do repositorio continuam sendo a fonte principal de conteudo:

- [fase-00-fundamentos-7-pilares](./fase-00-fundamentos-7-pilares/README.md)
- [fase-01-comunicacao](./fase-01-comunicacao/README.md)
- [fase-01b-fronteiras-apis](./fase-01b-fronteiras-apis/README.md)
- [fase-02-consistencia](./fase-02-consistencia/README.md)
- [fase-03-disponibilidade-confiabilidade-tolerancia-falhas](./fase-03-disponibilidade-confiabilidade-tolerancia-falhas/README.md)
- [fase-04-escalabilidade](./fase-04-escalabilidade/README.md)
- [fase-05-trade-offs-manutenibilidade](./fase-05-trade-offs-manutenibilidade/README.md)
- [fase-06-performance-cache](./fase-06-performance-cache/README.md)
- [fase-07-distribuicao-global](./fase-07-distribuicao-global/README.md)
- [fase-08-seguranca-fronteiras-confianca](./fase-08-seguranca-fronteiras-confianca/README.md)
- [fase-09-observabilidade-operacao](./fase-09-observabilidade-operacao/README.md)

## Referencias do Curso

As referencias consolidadas continuam em [REFERENCIAS.md](./REFERENCIAS.md). O ajuste desta iteracao passa a explicitar, dentro dos modulos atuais, por que cada livro aparece em cada fase.
