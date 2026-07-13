# Fase 1B: Fronteiras de API e Composicao

> Expor servicos nao e o mesmo que desenhar uma boa fronteira. Quando a borda do sistema fica confusa,
> o custo aparece em auth duplicada, payload inflado, versionamento caotico e operacao mais fragil.

---

## Menu da fase

| Bloco | Topicos |
|---|---|
| **Contexto** | [O que voce vai aprender](#o-que-voce-vai-aprender) · [Por que isso importa para SRE/Platform](#por-que-isso-importa-para-sreplatform) · [Como ler esta fase](#como-ler-esta-fase) |
| **Fronteiras de API** | [API Gateway](#api-gateway) · [BFF](#bff-backend-for-frontend) · [GraphQL](#graphql-em-uma-fronteira-de-api) · [BFF vs GraphQL](#bff-vs-graphql) |
| **Decisao arquitetural** | [Gateway vs BFF](#gateway-vs-bff) · [Proxy fino, agregador e excesso de camadas](#proxy-fino-agregador-e-excesso-de-camadas) · [Observabilidade de borda](#observabilidade-de-borda) |
| **Pratica e dominio** | [Anti-patterns](#anti-patterns-comuns) · [Checklist de decisao](#checklist-de-decisao) · [Leituras](#leituras-para-esta-fase) · [Cases reais](#cases-reais-de-uso) · [Checklist](#checklist-de-competencia) |

## Cases reais por topico importante

Use estes cases como fechamento de cada bloco conceitual.

| Topico | Case real | O que observar |
|---|---|---|
| API Gateway | [Netflix Zuul](https://github.com/Netflix/zuul) | Gateway concentra borda, roteamento, filtros e politicas transversais |
| BFF | [SoundCloud - Backends for Frontends](https://developers.soundcloud.com/blog/backends-for-frontends/) | BFF reduz acoplamento entre experiencia de cliente e servicos internos |
| GraphQL | [GitHub GraphQL API](https://docs.github.com/en/graphql) | GraphQL melhora composicao, mas exige limite de custo e governanca de schema |
| Observabilidade de borda | [Envoy access logging](https://www.envoyproxy.io/docs/envoy/latest/configuration/observability/access_log/usage) | A borda precisa revelar latencia, status, rota, identidade e upstream |

---

## O que voce vai aprender

- o papel de `API Gateway` na borda
- quando `BFF` faz sentido e quando vira excesso
- diferenca entre gateway, BFF e proxy fino
- o papel de `GraphQL` como contrato de consulta na fronteira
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

Se for a primeira leitura, foque em `API Gateway`, `BFF`, `GraphQL na fronteira`, `gateway vs BFF` e `anti-patterns`. Os detalhes de protocolo continuam na [Fase 1 - Comunicacao](../fase-01-comunicacao/README.md), e a decisao economica de usar essas fronteiras reaparece na [Fase 5 - Trade-offs](../fase-05-trade-offs-manutenibilidade/README.md).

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

BFF e um backend especializado por experiencia de usuario: web, mobile, admin, parceiros. O ponto principal nao e "ter mais uma camada", mas criar um **contrato de produto e operacao por canal** quando clientes diferentes possuem necessidades realmente diferentes.

Um bom BFF costuma resolver quatro problemas ao mesmo tempo:

- **Composicao**: junta dados de varios servicos internos em uma resposta util para uma tela ou fluxo
- **Adaptacao de contrato**: traduz modelos internos para um shape estavel para aquele cliente
- **Otimizacao de experiencia**: reduz round trips, payload, overfetching e underfetching
- **Isolamento de mudanca**: permite que web, mobile, admin e parceiros evoluam sem forcar o mesmo contrato publico

```mermaid
flowchart LR
    Web[Web App] --> WebBFF[Web BFF]
    Mobile[Mobile App] --> MobileBFF[Mobile BFF]
    Admin[Admin UI] --> AdminBFF[Admin BFF]

    WebBFF --> Catalog[catalog-service]
    WebBFF --> Pricing[pricing-service]
    MobileBFF --> Catalog
    MobileBFF --> Pricing
    MobileBFF --> Recommendation[recommendation-service]
    AdminBFF --> Catalog
    AdminBFF --> Audit[audit-service]
    AdminBFF --> Reporting[reporting-service]
```

### O que muda quando existe um BFF

Sem BFF, o cliente tende a conhecer detalhes demais dos servicos internos:

```text
Mobile App -> catalog-service
           -> pricing-service
           -> inventory-service
           -> recommendation-service
```

Isso parece simples no inicio, mas cria alguns acoplamentos ruins:

- o app precisa saber quais servicos chamar e em qual ordem
- cada tela vira uma pequena orquestracao distribuida dentro do cliente
- mudancas em servicos internos vazam para clientes externos
- mobile sofre mais com latencia, rede instavel e payload grande

Com BFF, o cliente passa a chamar um contrato orientado a experiencia:

```text
Mobile App -> Mobile BFF -> catalog-service
                         -> pricing-service
                         -> inventory-service
                         -> recommendation-service

GET /home
{
  "hero": {...},
  "recommended_items": [...],
  "cart_summary": {...},
  "experiments": {...}
}
```

O cliente nao precisa saber que `cart_summary` veio de um servico, `recommended_items` de outro e `experiments` de outro. Essa decisao fica no BFF.

### Quando usar BFF

- clientes diferentes precisam de `shapes` de resposta diferentes
- mobile precisa reduzir round trips e payload
- web e admin evoluem em ritmos diferentes
- parceiros externos pedem contrato e politicas proprias
- uma jornada exige composicao de varios dominios, mas o dominio nao deve conhecer detalhes de tela
- voce precisa esconder instabilidade ou mudancas internas atras de um contrato externo mais estavel
- ha diferenca real de latencia, auth, quota, versionamento ou caching entre canais

### Quando BFF nao e a resposta

BFF nao deve ser usado para corrigir qualquer API ruim. Se todos os clientes precisam exatamente do mesmo dado, talvez o problema esteja no contrato do servico de dominio. Se a diferenca entre clientes e apenas um campo opcional, filtros ou paginacao, talvez uma API bem modelada resolva sem nova camada.

Evite BFF quando:

- ele so repassa request para um backend sem agregar, adaptar ou proteger contrato
- o time cria um BFF por cliente por moda, nao por necessidade
- a mesma logica de composicao fica duplicada em varios BFFs
- regras de negocio centrais comecam a morar no BFF
- o BFF vira o unico lugar que entende o fluxo de dominio
- a camada adiciona deploy, observabilidade e on-call sem reduzir complexidade em outro lugar

### Responsabilidades corretas de um BFF

Um BFF pode conter logica de experiencia, mas deve tomar cuidado para nao virar o dono do dominio.

| Pode ficar no BFF | Deve ficar no dominio |
|---|---|
| montar view model para uma tela ou jornada | regra de preco, elegibilidade e calculo financeiro |
| escolher quais campos retornar para mobile ou web | invariantes de pedido, pagamento, estoque e conta |
| cachear resposta composta de baixo risco | estado canonico e transacoes |
| traduzir erro interno para erro de cliente | decisao de negocio e autorizacao final |
| aplicar feature flags e experimentos de apresentacao | fonte da verdade sobre permissoes e consistencia |

Regra de ownership: se a regra precisa ser verdadeira para todos os canais, ela nao pertence ao BFF. Se a regra existe para melhorar uma experiencia especifica, ela pode pertencer ao BFF.

### Trade-offs operacionais

BFF reduz complexidade do cliente, mas aumenta responsabilidade no backend. Antes de criar um, modele o custo:

- **Latencia**: uma chamada do cliente pode virar varias chamadas upstream
- **Fan-out**: quanto mais servicos no caminho critico, maior a chance de timeout parcial
- **Caching**: cache de resposta composta precisa de TTL, invalidacao e risco de dado obsoleto
- **Resiliencia**: falha de recomendacao nao deveria derrubar a home inteira
- **Versionamento**: mobile antigo pode continuar usando contrato antigo por meses
- **Observabilidade**: trace precisa mostrar tempo por upstream, erro parcial e fallback aplicado

Um BFF maduro trata resposta composta como produto operacional. Ele define timeout por upstream, fallback por bloco, budget de latencia e contrato de erro.

Exemplo:

```text
GET /mobile/home

Budget total: 300 ms
- catalog-service: 120 ms, obrigatorio
- pricing-service: 80 ms, obrigatorio
- recommendation-service: 100 ms, opcional, fallback para lista popular
- experiment-service: 50 ms, opcional, fallback para experiencia padrao
```

Se `recommendation-service` falhar, o BFF pode responder a home com lista popular e registrar degradacao. Se `pricing-service` falhar, talvez precise retornar erro porque preco e parte critica da decisao de compra.

## GraphQL em uma fronteira de API

GraphQL e uma forma de expor uma API em que o cliente descreve a estrutura dos dados que quer receber. Em vez de chamar varios endpoints REST ou aceitar uma resposta fixa, o cliente envia uma query para um endpoint GraphQL, normalmente `POST /graphql`.

O contraste com REST fica assim:

```mermaid
flowchart LR
    subgraph REST["REST tradicional"]
        RESTClient[Client] --> R1["GET /products/123"]
        RESTClient --> R2["GET /products/123/reviews"]
        RESTClient --> R3["GET /products/123/availability"]
    end

    subgraph GQL["GraphQL"]
        GQLClient[Client] --> One["POST /graphql\nquery ProductPage"]
    end
```

Em REST, a fronteira costuma ser organizada por endpoints. Em GraphQL, a fronteira e organizada por um schema consultavel. O cliente nao escolhe servicos internos; ele escolhe campos expostos pelo contrato GraphQL.

Exemplo simples:

```graphql
query {
  product(id: "123") {
    id
    name
    price
  }
}
```

Resposta possivel:

```json
{
  "data": {
    "product": {
      "id": "123",
      "name": "Notebook Pro",
      "price": 8999
    }
  }
}
```

A ideia central e: o servidor publica um **schema** com tipos, campos e operacoes permitidas; o cliente consulta esse schema pedindo apenas os campos de que precisa.

```mermaid
flowchart TD
    Client[Client] --> Query["GraphQL Query"]
    Query --> Schema["Schema\ncontrato publico"]
    Schema --> Resolver["Resolvers\ncodigo backend"]
    Resolver --> Catalog[catalog-service]
    Resolver --> Pricing[pricing-service]
    Resolver --> Inventory[inventory-service]
    Catalog --> Response["Resposta no shape pedido"]
    Pricing --> Response
    Inventory --> Response
    Response --> Client
```

### Componentes mentais de GraphQL

| Conceito | O que significa |
|---|---|
| **Schema** | contrato publico com tipos, campos, queries e mutations |
| **Query** | operacao de leitura declarada pelo cliente |
| **Mutation** | operacao de escrita ou alteracao de estado |
| **Resolver** | funcao backend que resolve um campo ou operacao do schema |
| **Type** | modelo exposto no contrato GraphQL, como `Product`, `User`, `Order` |

Um schema pequeno poderia dizer:

```graphql
type Product {
  id: ID!
  name: String!
  price: Int!
  availability: String!
}

type Query {
  product(id: ID!): Product
}
```

Quando o cliente pede `product(id: "123")`, o resolver de `product` pode chamar `catalog-service`, `pricing-service` e `inventory-service`. O cliente enxerga um contrato unico; o servidor continua fazendo composicao por tras.

```mermaid
flowchart LR
    Client[Client] --> API["GraphQL API"]
    API --> ProductResolver["resolver: product(id)"]
    ProductResolver --> Catalog[catalog-service]
    ProductResolver --> Pricing[pricing-service]
    ProductResolver --> Inventory[inventory-service]
    Catalog --> Product["Product"]
    Pricing --> Product
    Inventory --> Product
    Product --> API
    API --> Client
```

O ponto importante: resolver nao e magia. Resolver e codigo. Ele chama banco, cache, servico interno ou outro backend. Por isso GraphQL tambem precisa de design de sistema: timeout, bulkhead, auth, cache, tracing e limite de custo.

### Por que GraphQL aparece perto de BFF

GraphQL resolve bem problemas de **shape de resposta**:

- mobile quer menos campos para economizar payload
- web quer mais campos para uma tela rica
- admin quer dados relacionados em uma unica consulta
- times diferentes querem evoluir UI sem pedir um endpoint novo para cada variacao pequena

Isso parece parecido com BFF porque os dois lidam com experiencia de cliente. A diferenca e que GraphQL define **como consultar dados**, enquanto BFF define **quem e responsavel por servir uma experiencia**.

### Onde GraphQL ajuda de verdade

Imagine uma tela de produto. Mobile quer so nome, preco e disponibilidade. Web quer nome, preco, disponibilidade, reviews e recomendacoes. Admin quer ainda estoque, margem e historico de alteracoes.

Com endpoints REST separados, voce tende a cair em uma destas opcoes:

- um endpoint grande demais, que retorna campos que nem todo cliente usa
- varios endpoints pequenos, que aumentam round trips
- endpoints por tela, que comecam a parecer BFFs improvisados

Com GraphQL, os tres clientes podem usar o mesmo schema, mas pedir shapes diferentes:

```graphql
query MobileProduct {
  product(id: "123") {
    name
    price
    availability
  }
}
```

```graphql
query AdminProduct {
  product(id: "123") {
    name
    price
    availability
    stockLevel
    margin
    auditTrail(limit: 5) {
      changedBy
      changedAt
    }
  }
}
```

```mermaid
flowchart TD
    Schema["Schema Product"]
    Mobile["Mobile query\nname price availability"] --> Schema
    Web["Web query\nname price reviews recommendations"] --> Schema
    Admin["Admin query\nname price stock margin auditTrail"] --> Schema
    Schema --> Resolvers["Resolvers"]
    Resolvers --> Services["Servicos internos"]
```

Esse e o ganho: variacao controlada por contrato. O cliente ganha flexibilidade, mas so dentro dos campos que o schema permite.

### Custos e riscos de GraphQL

GraphQL tambem cria riscos operacionais:

- **Query cara**: o cliente pode pedir uma arvore profunda de dados
- **N+1**: resolver de lista pode disparar uma chamada por item se nao houver batching
- **Cache mais dificil**: uma query customizada nem sempre encaixa bem em cache HTTP simples
- **Auth granular**: alguns campos podem exigir permissoes diferentes
- **Observabilidade**: status `200` pode esconder erro parcial dentro de `errors`
- **Governanca de schema**: remover ou mudar campo pode quebrar clientes

Um GraphQL de producao precisa de limites de profundidade, custo de query, timeout, tracing por resolver, batching/dataloader, versionamento de schema e politica clara de deprecacao.

O risco mais comum em entrevistas e producao e o N+1. Exemplo: o cliente pede uma lista de pedidos e, para cada pedido, o campo `customer`.

```graphql
query Orders {
  orders(limit: 3) {
    id
    total
    customer {
      name
    }
  }
}
```

Implementacao ruim:

```mermaid
sequenceDiagram
    participant Client
    participant GraphQL
    participant OrderService
    participant CustomerService

    Client->>GraphQL: orders(limit: 3) { customer { name } }
    GraphQL->>OrderService: listOrders(3)
    OrderService-->>GraphQL: order A, order B, order C
    GraphQL->>CustomerService: getCustomer(A.customerId)
    GraphQL->>CustomerService: getCustomer(B.customerId)
    GraphQL->>CustomerService: getCustomer(C.customerId)
    GraphQL-->>Client: resposta
```

Para 3 pedidos, foram 1 chamada de lista + 3 chamadas de customer. Para 100 pedidos, vira 101 chamadas. Isso e N+1.

Implementacao melhor usa batching:

```mermaid
sequenceDiagram
    participant Client
    participant GraphQL
    participant OrderService
    participant CustomerService

    Client->>GraphQL: orders(limit: 3) { customer { name } }
    GraphQL->>OrderService: listOrders(3)
    OrderService-->>GraphQL: order A, order B, order C
    GraphQL->>CustomerService: batchGetCustomers([A,B,C])
    CustomerService-->>GraphQL: customers A, B, C
    GraphQL-->>Client: resposta
```

Em sistemas reais, esse batching costuma aparecer com DataLoader, cache por request ou agregacao no proprio resolver.

### BFF vs GraphQL

Agora a comparacao fica mais precisa: BFF responde **ownership de experiencia**; GraphQL responde **formato de consulta**.

GraphQL pode estar **dentro** de um BFF, mas nao e automaticamente um BFF.

```text
Mobile App -> GraphQL BFF -> catalog-service
                         -> pricing-service
                         -> review-service
```

Nesse desenho, o BFF expoe GraphQL para o mobile, mas continua tendo responsabilidades de BFF: adaptar contrato, compor resposta, proteger o cliente de detalhes internos, impor limites e operar a fronteira.

Compare as opcoes:

| Abordagem | O que e | Quando ajuda | Risco |
|---|---|---|---|
| **REST BFF** | endpoints por jornada ou recurso do cliente | fluxos previsiveis, contratos estaveis, caching HTTP simples | proliferar endpoints por tela |
| **GraphQL BFF** | schema GraphQL especializado por canal | cliente precisa variar campos e compor dados relacionados | query cara, N+1, auth por campo e observabilidade mais dificil |
| **GraphQL compartilhado** | um schema para varios clientes | plataforma com muitos consumidores e governanca forte de schema | acoplar canais diferentes ao mesmo contrato |
| **Shared REST API** | API comum para clientes parecidos | consumidores simples e necessidades parecidas | overfetching, underfetching e acoplamento ao mesmo shape |

Use REST BFF quando o produto precisa de contratos previsiveis por jornada e o servidor deve controlar o shape da resposta. Use GraphQL quando a variabilidade de consulta for parte real do problema e voce consegue operar schema, resolvers, custo de query e observabilidade com disciplina.

**Regra pratica**: se a pergunta principal e "qual backend deve servir este canal?", voce esta decidindo BFF. Se a pergunta principal e "como o cliente declara os dados que quer?", voce esta decidindo GraphQL. Em sistemas reais, as duas decisoes podem aparecer juntas.

**Regra final de BFF**: BFF se paga quando a diferenca entre clientes e estrutural. Se a diferenca e pequena, mantenha a composicao mais proxima do backend compartilhado.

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

---

## Cases reais de uso

Esta secao fecha a fase conectando os padroes com decisoes reais. O objetivo nao e copiar a arquitetura dessas empresas, mas entender **qual problema de fronteira elas estavam resolvendo**, **qual design escolheram** e **por que essa decisao se pagou**.

### Case 1: Netflix Zuul como gateway de borda

Fonte oficial:

- [Netflix/Zuul Wiki - Home](https://github.com/Netflix/zuul/wiki)
- [Netflix/Zuul Wiki - How We Use Zuul At Netflix](https://github.com/Netflix/zuul/wiki/How-We-Use-Zuul-At-Netflix)

**Contexto**

Netflix tem muitos tipos de dispositivos e clientes chegando ao backend da aplicacao de streaming. A borda precisa lidar com trafego volumoso, diversidade de devices, roteamento dinamico, seguranca, observabilidade e resiliencia. A propria wiki do Zuul descreve Zuul como a porta de entrada para requests vindas de devices e websites ate o backend da aplicacao de streaming.

**Design**

```mermaid
flowchart LR
    Device[TV / Mobile / Web] --> Zuul[Zuul Edge Gateway]
    Zuul --> Auth[Auth e Security Filters]
    Zuul --> Routing[Dynamic Routing Filters]
    Zuul --> Metrics[Insights e Monitoring]
    Zuul --> LoadShedding[Load Shedding]
    Routing --> APIA[API Cluster A]
    Routing --> APIB[API Cluster B]
    Routing --> RegionB[Outra regiao AWS]
```

Zuul funciona como uma camada de filtros na borda. Esses filtros podem cuidar de autenticacao, seguranca, insights, roteamento dinamico, stress testing, load shedding, respostas estaticas e resiliencia multi-regiao. O ponto importante e que a fronteira nao e apenas um proxy; ela e um ponto operacional de controle.

**Por que esse design faz sentido**

- centraliza politica de borda sem exigir que cada servico implemente a mesma protecao
- permite mudar roteamento rapidamente em incidentes, testes, migracoes e canary releases
- reduz blast radius com load shedding e roteamento para clusters/regioes alternativas
- cria observabilidade logo na entrada, antes de o request se espalhar pelos backends

**Licao para o dia a dia**

Use um gateway quando a borda precisa tomar decisoes transversais: auth, routing, rate limit, protecao contra excesso, observabilidade e resposta a incidentes. Nao use gateway para esconder falta de modelagem dos servicos internos. A pergunta pratica e: "esta regra pertence a todos os clientes externos ou a uma experiencia especifica?" Se pertence a todos, tende a ser gateway. Se pertence a um canal, tende a ser BFF.

### Case 2: GitHub API v4 com GraphQL

Fonte oficial:

- [GitHub Blog - The GitHub GraphQL API](https://github.blog/developer-skills/github/the-github-graphql-api/)

**Contexto**

GitHub ja tinha uma API REST conhecida, mas encontrou dois problemas: escala e flexibilidade. Segundo o post oficial, a REST API gerava uma parcela grande das requests ao tier de banco, clientes precisavam fazer varias chamadas para montar uma visao completa de um recurso, e as respostas podiam trazer dados demais e ainda assim faltar dados especificos para certos consumidores. Eles tambem queriam tipagem, paginacao melhor, documentacao gerada e mais metadados sobre endpoints.

**Design**

```mermaid
flowchart LR
    Integrator[Integracao externa] --> Query[GraphQL Query]
    GitHubUI[GitHub UI] --> Query
    Query --> Schema[GitHub GraphQL Schema]
    Schema --> Resolvers[Resolvers]
    Resolvers --> Repos[Repositories]
    Resolvers --> Issues[Issues]
    Resolvers --> Projects[Projects]
    Resolvers --> Users[Users]
    Schema --> Docs[Docs e introspection]
```

O design troca uma colecao grande de endpoints por um schema tipado. O consumidor pede o shape que precisa; o backend executa resolvers e devolve uma resposta previsivel no formato da query. O mesmo modelo tambem aproxima API publica e UI interna: funcionalidades podem ser expostas para o produto e para integradores com menos diferenca entre "o que a UI usa" e "o que a API publica permite".

**Por que esse design faz sentido**

- reduz round trips quando o cliente precisa montar uma visao composta
- diminui overfetching e underfetching, porque o consumidor escolhe campos
- melhora governanca do contrato com schema, tipos, introspection e documentacao gerada
- permite evoluir uma API publica grande sem criar endpoint novo para cada combinacao de dados

**Licao para o dia a dia**

GraphQL se paga quando seus consumidores precisam montar visoes diferentes dos mesmos recursos e REST vira excesso de endpoints ou excesso de round trips. Mas o ganho vem com uma troca: voce precisa operar custo de query, paginacao, auth por campo, compatibilidade de schema e observabilidade por resolver. GraphQL nao remove complexidade; ele move complexidade para um contrato consultavel.

### Case 3: Shopify GraphQL para mobile e governanca de custo

Fontes oficiais:

- [Shopify Engineering - Using GraphQL for High-Performing Mobile Applications](https://shopify.engineering/using-graphql-for-high-performing-mobile-applications)
- [Shopify Engineering - Rate Limiting GraphQL APIs by Calculating Query Complexity](https://shopify.engineering/rate-limiting-graphql-apis-calculating-query-complexity)

**Contexto**

Shopify descreve GraphQL como uma forma de melhorar a experiencia de mobile apps, onde rede, latencia, tipagem e modelos de tela importam muito. No mobile, uma mudanca de contrato pode ser cara porque apps ja publicados nao sao atualizados instantaneamente. A mesma empresa tambem mostra o outro lado operacional: APIs GraphQL precisam de rate limiting por custo de query, porque uma request GraphQL pode ser barata ou extremamente cara dependendo dos campos, conexoes e quantidade de objetos pedidos.

**Design**

```mermaid
flowchart TD
    MobileUI[Mobile UI] --> FragmentA[Fragment por tela]
    FragmentA --> Query[GraphQL Query]
    Query --> Codegen[Codegen Swift/Kotlin]
    Codegen --> AppModels[Tipos fortes no app]
    Query --> Schema[Shopify GraphQL Schema]
    Schema --> Cost[Analise de custo da query]
    Cost -->|permitida| Resolvers[Resolvers]
    Cost -->|cara demais| RateLimit[Rate limit / throttle]
    Resolvers --> Commerce[Servicos de comercio]
```

O desenho combina dois lados:

- no cliente mobile, queries/fragments viram modelos tipados gerados, reduzindo erro de mapeamento manual de JSON
- no servidor, a API calcula custo da query para proteger estabilidade e tornar carga mais previsivel

**Por que esse design faz sentido**

- mobile ganha contratos mais explicitos e alinhados com a UI
- fragments permitem reutilizar campos por tela sem criar endpoint por tela
- schema e codegen reduzem erro de tipo e drift entre cliente e servidor
- custo de query evita tratar todas as requests como iguais, o que seria ruim para GraphQL
- rate limiting por complexidade incentiva clientes a pedir so o que precisam

**Licao para o dia a dia**

GraphQL em mobile nao deve ser apenas "um endpoint flexivel". Ele precisa vir acompanhado de schema bem governado, codegen, fragmentos por tela, limites de profundidade, custo de query e monitoramento. Se voce der flexibilidade sem custo, clientes podem criar queries caras demais. Se voce der custo sem boa ergonomia, times vao contornar o contrato.

### Como aplicar esses cases no seu desenho

| Situacao real | Padrao que aparece | Decisao pratica |
|---|---|---|
| muitos clientes externos, politicas comuns e risco operacional na entrada | API Gateway | centralize auth, routing, rate limit, observabilidade e protecao |
| um canal precisa de resposta propria, fallback e composicao orientada a experiencia | BFF | crie contrato por canal e mantenha regra de dominio fora da camada |
| consumidores precisam de shapes variados dos mesmos dados | GraphQL | exponha schema consultavel e controle custo, profundidade e paginacao |
| mobile sofre com payload, tipagem e releases lentos | GraphQL + codegen ou BFF mobile | reduza mapeamento manual e estabilize contrato por tela |
| query pode explodir fan-out nos backends | GraphQL com custo de query | aplique limites antes de executar e trace por resolver |

**Pergunta final de arquitetura**: qual problema voce esta resolvendo: politica comum de borda, experiencia especifica de cliente ou flexibilidade de consulta? A resposta define se voce precisa de gateway, BFF, GraphQL ou uma combinacao dos tres.

## Checklist de Competencia

Antes de avancar, voce deve saber responder:

- [ ] Qual a diferenca entre API Gateway e BFF?
- [ ] Quando voce usaria os dois juntos?
- [ ] Quando um BFF vira apenas um proxy fino?
- [ ] Qual a diferenca entre BFF como padrao arquitetural e GraphQL como tecnologia de contrato?
- [ ] O que os cases Netflix, GitHub e Shopify ensinam sobre fronteiras de API?
- [ ] Que logica pode ficar no BFF e que logica deve permanecer no dominio?
- [ ] Como voce desenharia fallback, timeout e budget de latencia para uma resposta composta?
- [ ] Quais responsabilidades de borda devem ficar fora da aplicacao?
- [ ] Como essa camada afeta latencia, ownership e operabilidade?

Se alguma resposta for vaga, releia a secao correspondente e volte para os exemplos.

---

**Proximo**: [Fase 2 - Consistencia](../fase-02-consistencia/README.md) - Consistencia, isolation levels, e o que acontece quando os dados mentem
