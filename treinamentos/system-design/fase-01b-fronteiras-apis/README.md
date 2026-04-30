# Fase 1B: Fronteiras de API e Composicao

> Expor servicos nao e o mesmo que desenhar uma boa fronteira. Quando a borda do sistema fica confusa,
> o custo aparece em auth duplicada, payload inflado, versionamento caotico e operacao mais fragil.

---

## O que voce vai aprender

- o papel de `API Gateway` na borda
- quando `BFF` faz sentido e quando vira excesso
- diferenca entre gateway, BFF e proxy fino
- composicao de respostas para web, mobile, admin e parceiros
- rate limiting, auth, routing e observabilidade de borda
- anti-patterns comuns em fronteiras de API

## Por que isso importa para SRE/Platform

Fronteiras de API parecem um tema "de aplicacao", mas na pratica viram responsabilidade direta de Platform e SRE muito cedo:

- o gateway concentra `TLS termination`, auth, rate limit, headers e roteamento
- um BFF mal desenhado multiplica latencia, retries e acoplamento entre clientes e backends
- a borda e onde abusos, picos e contratos quebrados aparecem primeiro
- incidentes na borda afetam varios servicos ao mesmo tempo e ampliam blast radius

Se a fronteira e boa, o backend recebe trafego mais previsivel e observavel. Se a fronteira e ruim, o sistema fica mais dificil de operar mesmo quando os servicos individuais estao corretos.

---

## Como ler esta fase

Leia em tres perguntas:

1. O que deve ficar centralizado na borda?
2. Quando clientes diferentes justificam um backend proprio?
3. Como evitar que a fronteira vire mais uma camada sem funcao clara?

Se for a primeira leitura, foque em `API Gateway`, `BFF`, `gateway vs BFF` e `anti-patterns`. Os detalhes de protocolo continuam na [Fase 1 - Comunicacao](../fase-01-comunicacao/README.md), e a decisao economica de usar essas fronteiras reaparece na [Fase 5 - Trade-offs](../fase-05-trade-offs-manutenibilidade/README.md).

---

## API Gateway

O API Gateway e a porta de entrada externa. Ele centraliza preocupacoes transversais antes de a request chegar ao backend.

- **Routing**: `/checkout/*` vai para `checkout-service`, `/catalog/*` vai para `catalog-service`
- **Auth e authz**: valida token, escopo e claims antes de rotear
- **Rate limiting e throttling**: protege backends de abuso e picos
- **TLS termination**: encerra HTTPS na borda
- **Request validation**: rejeita payload invalido cedo
- **Metering e observabilidade**: coleta uso por cliente, rota, tenant e status code

### Quando o gateway ajuda

- voce tem varios servicos expostos externamente
- quer padronizar auth, headers, CORS, quotas e logs
- precisa de um ponto unico para rate limiting e roteamento
- quer esconder topologia interna dos clientes

### Quando o gateway atrapalha

- ele acumula logica de negocio demais
- vira ponto unico de deploy arriscado
- toda mudanca pequena exige coordenação central
- o time usa o gateway para compensar APIs ruins no backend

**Regra pratica**: gateway deve concentrar politica de borda, nao orquestracao de negocio profunda.

---

## BFF (Backend for Frontend)

BFF e um backend especializado por experiencia de usuario: web, mobile, admin, parceiros. Ele agrega chamadas e formata respostas para um cliente especifico.

```text
Mobile App -> Mobile BFF -> catalog-service
                         -> pricing-service
                         -> recommendation-service

Admin UI   -> Admin BFF  -> catalog-service
                         -> audit-service
                         -> reporting-service
```

### Quando usar BFF

- clientes diferentes precisam de `shapes` de resposta diferentes
- mobile precisa reduzir round trips e payload
- web e admin evoluem em ritmos diferentes
- parceiros externos pedem contrato e politicas proprias

### Quando evitar

- ele so repassa request para um backend sem agregar nada
- o time cria um BFF por cliente por moda, nao por necessidade
- a mesma logica de composicao fica duplicada em varios BFFs

**Regra pratica**: BFF se paga quando a diferenca entre clientes e estrutural. Se a diferenca e pequena, mantenha a composicao mais proxima do backend compartilhado.

---

## Gateway vs BFF

Eles resolvem problemas diferentes:

| Componente | Problema principal | Escopo |
|---|---|---|
| **API Gateway** | politica de borda | todos os clientes externos |
| **BFF** | experiencia e contrato por cliente | um canal especifico |

Topologia comum:

```text
Cliente -> API Gateway -> BFF -> Servicos internos
```

Leitura correta:

- o `gateway` protege e organiza a borda
- o `BFF` compoe e adapta a resposta para um cliente

Voce pode usar os dois juntos. O erro comum e tentar fazer um substituir o outro.

---

## Proxy fino, agregador e excesso de camadas

Nem toda camada intermediaria justifica existir.

| Padrao | Caracteristica | Risco |
|---|---|---|
| **Proxy fino** | quase so repassa chamadas | latencia extra sem valor arquitetural |
| **Gateway de borda** | auth, routing, quotas, TLS, logs | concentrar demais e virar gargalo |
| **BFF agregador** | compoe respostas para um cliente | duplicar logica entre clientes |

Se a camada nao muda contrato, nao centraliza politica e nao reduz complexidade do cliente, ela provavelmente esta sobrando.

---

## Observabilidade de borda

Gateway e BFF precisam expor sinais proprios. No minimo:

- latencia por rota e por cliente
- `4xx` e `5xx` por rota
- rate limit hits
- tamanho de request/response
- tempo gasto em cada upstream
- `request_id` propagado para os backends

Sem isso, a borda vira caixa-preta: o cliente ve lentidao, o backend diz que esta saudavel, e ninguem consegue provar onde o tempo foi gasto.

---

## Anti-patterns comuns

- **Gateway monolitico**: toda regra de negocio vai parar na borda
- **BFF por tela**: cada tela vira um servico proprio sem justificativa
- **Composicao sincrona profunda**: um BFF chama cinco servicos no caminho critico e vira fabrica de timeout
- **Auth espalhada**: metade da policy no gateway, metade em cada servico, sem contrato claro
- **Versionamento caotico**: cada cliente negocia um contrato diferente sem estrategia de compatibilidade

---

## Checklist de decisao

Antes de criar ou manter um gateway/BFF, responda:

- qual problema de borda esta sendo resolvido?
- quem e owner dessa camada?
- quais politicas ficam centralizadas nela?
- quantos hops extras entram no caminho critico?
- essa camada reduz ou aumenta acoplamento real?
- o backend ficaria melhor se a logica fosse movida para ele?

Se as respostas forem vagas, a camada provavelmente ainda nao se paga.

---

## Leituras para esta fase

| Topico | Livro | Paginas | O que voce vai aprender |
|---|---|---|---|
| Gateway Pattern | MSP | Gateway Pattern | API Gateway como ponto unico de entrada: auth, routing, rate limiting |
| API Gateway, request dispatching e BFF | SDB | poster completo | Gateway como ponto de entrada, roteamento, throttling, auth, request dedup e composicao |

---

## Livros usados neste modulo

- System Design on AWS
- Microservices Architecture Design Patterns

## Checklist de Competencia

Antes de avancar, voce deve saber responder:

- [ ] Qual a diferenca entre API Gateway e BFF?
- [ ] Quando voce usaria os dois juntos?
- [ ] Quando um BFF vira apenas um proxy fino?
- [ ] Quais responsabilidades de borda devem ficar fora da aplicacao?
- [ ] Como essa camada afeta latencia, ownership e operabilidade?

Se alguma resposta for vaga, releia a secao correspondente e volte para os exemplos.

---

**Proximo**: [Fase 2 - Consistencia](../fase-02-consistencia/README.md) - Consistencia, isolation levels, e o que acontece quando os dados mentem
