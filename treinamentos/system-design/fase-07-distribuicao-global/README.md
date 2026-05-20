# Fase 7: Distribuicao Global

> Cada milissegundo de latencia entre o usuario e o conteudo custa dinheiro, engajamento e confianca.
> CDN, DNS e edge computing existem para eliminar distancia como variavel de performance.

---

## Menu da fase

| Bloco | Topicos |
|---|---|
| **Contexto** | [O que voce vai aprender](#o-que-voce-vai-aprender) · [Por que isso importa para SRE/Platform](#por-que-isso-importa-para-sreplatform) · [Edge e Request Routing](#edge-e-request-routing-o-verdadeiro-tema-da-fase) · [Como ler esta fase](#como-ler-esta-fase) |
| **Protocolos globais** | [DNS](#dns-resolucao-completa) · [HTTP 1.0 a 3.0](#http-evolucao-de-protocolos-10---30) · [QUIC 0-RTT](#quic-0-rtt-em-detalhe) · [HPACK](#hpack-header-compression-em-http2) |
| **Edge e cache** | [CDN Push vs Pull](#cdn-push-vs-pull) · [Request Coalescing](#request-coalescing-em-detalhe) · [Cache Invalidation at Edge](#cache-invalidation-at-edge) · [Erasure Coding](#erasure-coding) |
| **Design global** | [Fluxo completo](#o-fluxo-completo-url-ate-rendering) · [Tile-based Map Rendering](#case-study-tile-based-map-rendering) · [Trade-offs](#tabela-de-trade-offs) · [Anti-patterns](#anti-patterns) |
| **Pratica e dominio** | [Labs](#labs) · [Desafio da fase](#desafio-da-fase) · [Aprofundamento](#aprofundamento-nos-livros) · [Cases reais](#cases-reais-de-uso) · [Checklist](#checklist-de-competencia) |

## Cases reais por topico importante

Use estes cases como fechamento de cada bloco conceitual.

| Topico | Case real | O que observar |
|---|---|---|
| DNS e roteamento | [AWS Route 53 - DNS failover](https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html) | TTL, health check e resolver cache definem velocidade real de failover |
| HTTP/3 e QUIC | [Cloudflare - HTTP/3: from root to tip](https://blog.cloudflare.com/http-3-from-root-to-tip/) | Reduzir handshake melhora latencia, mas muda operacao de transporte |
| CDN | [Netflix Open Connect](https://openconnect.netflix.com/) | Conteudo perto do usuario muda custo, latencia e controle operacional |
| Cache invalidation at edge | [Cloudflare - Instant Purge](https://blog.cloudflare.com/instant-purge/) | Purge global exige fanout rapido e controle de consistencia no edge |
| Multi-region consistency | [Google Spanner paper](https://research.google/pubs/spanner-googles-globally-distributed-database/) | Escrita global consistente tem custo de quorum e tempo |

---

## O que voce vai aprender

- DNS avancado
- HTTP/1.0, 1.1, 2 e 3
- QUIC e HPACK
- CDN
- edge caching
- request routing
- geo-replication e multi-region
- erasure coding
- fluxo completo da URL ate rendering

## Por que isso importa para SRE/Platform

Voce ja investigou um alerta de latencia alta e descobriu que o problema nao era o backend -- era o usuario no outro lado do planeta fazendo round trip ate a origem para cada asset. Voce ja viu um deploy de invalidacao de cache derrubar a CDN e triplicar a carga no origin server. Voce ja debugou um problema de DNS onde o TTL estava errado e usuarios ficaram apontando para um IP morto por horas.

A camada de distribuicao global e onde decisoes de cache, DNS e protocolo HTTP impactam diretamente a experiencia do usuario e a carga na infraestrutura. Para SRE/Platform, dominar essa camada significa:

- **Reducao de carga na origem**: CDN bem configurada absorve 80-95% do trafego de leitura
- **Resiliencia geografica**: edge nodes continuam servindo mesmo se a origem ficar indisponivel temporariamente
- **Controle de propagacao**: DNS TTL e cache invalidation determinam a velocidade de failover e rollback
- **Economia de bandwidth**: conteudo servido do edge custa menos e chega mais rapido

---

## Edge e Request Routing: o verdadeiro tema da fase

Embora DNS, HTTP, CDN e cache aparecam como assuntos separados, esta fase gira em torno de uma pergunta unica:

**como reduzir a distancia percebida entre o usuario e a resposta certa?**

As pecas que respondem essa pergunta sao:

- **DNS** para decidir para onde o usuario aponta
- **request routing** para escolher a melhor origem ou regiao
- **edge caching** para responder sem voltar ao origin
- **multi-region design** para manter latencia e resiliencia em escala global

O ponto nao e apenas servir conteudo estatico. E decidir, em cada camada, o quanto da resposta pode ser empurrado para perto do usuario e o quanto ainda precisa voltar ao core do sistema.

---

## Como ler esta fase

Siga o caminho da request: `DNS`, depois `HTTP/QUIC`, depois `CDN e edge cache`, e so entao `multi-region` e `rendering`. Essa ordem deixa claro onde a latencia entra e em qual camada voce ainda consegue remove-la antes de chegar ao origin.

---

## DNS: Resolucao Completa

DNS e o primeiro passo de qualquer requisicao. Antes de qualquer conexao TCP, o cliente precisa resolver o nome para um IP. O caminho completo:

```
Cliente -> Recursive Resolver (ISP/8.8.8.8) -> Root NS -> TLD NS (.com) -> Authoritative NS -> IP
```

### Hierarquia de resolucao

| Nivel | Responsabilidade | Exemplo | Cache TTL tipico |
|---|---|---|---|
| **Root nameserver** | Aponta para o TLD correto | `.` (13 clusters anycast) | 48h |
| **TLD nameserver** | Aponta para o authoritative do dominio | `.com`, `.io`, `.br` | 24-48h |
| **Authoritative NS** | Retorna o IP final do dominio | `ns1.exemplo.com` | 60s - 24h |
| **Recursive resolver** | Faz a cadeia toda e cacheia cada nivel | ISP resolver, 8.8.8.8 | Respeita TTL de cada nivel |

### Caching em cada nivel

Cada nivel da cadeia DNS cacheia respostas. O TTL configurado no registro autoritativo determina por quanto tempo resolvers intermediarios podem servir a resposta sem consultar novamente.

**Para SRE**: TTL baixo (30-60s) permite failover rapido mas aumenta a carga nos nameservers autoritativos. TTL alto (3600s+) reduz carga mas atrasa propagacao de mudancas. Em cenarios de disaster recovery, TTL pre-baixado antes de um failover planejado e uma pratica critica -- se voce espera o incidente para baixar o TTL, os resolvers ja cachearam o valor antigo pelo TTL anterior.

### DNS como ponto de falha

DNS e invisivel quando funciona e catastrofico quando falha. O ataque DDoS contra a Dyn em outubro de 2016 derrubou Twitter, GitHub, Netflix e dezenas de servicos simultaneamente -- todos dependiam do mesmo provider DNS.

**Para SRE**: diversifique providers DNS. Use health checks com failover automatico (Route 53 health checks, por exemplo). Monitore tempo de resolucao DNS como metrica de SLI. Um aumento de 5ms para 500ms no DNS resolution afeta toda requisicao do sistema.

---

## HTTP: Evolucao de Protocolos (1.0 -> 3.0)

A evolucao do HTTP reflete a busca por menor latencia e melhor utilizacao da conexao.

### HTTP/1.0

Uma conexao TCP por requisicao. Cada request abre conexao, envia, recebe, fecha. Overhead de handshake TCP em toda requisicao.

### HTTP/1.1

Conexoes persistentes (keep-alive) e pipelining. Multiplas requisicoes na mesma conexao TCP. Problema: **head-of-line blocking** -- a segunda resposta so e enviada apos a primeira completar.

### HTTP/2

Multiplexing binario sobre uma unica conexao TCP. Multiplas streams simultaneas, server push, header compression (HPACK). Resolve o head-of-line blocking da camada HTTP, mas o head-of-line blocking do TCP persiste -- se um pacote TCP e perdido, todas as streams esperam a retransmissao.

### HTTP/3 (QUIC)

Substitui TCP por QUIC (baseado em UDP). Cada stream e independente -- perda de pacote em uma stream nao bloqueia as outras. Handshake 0-RTT para conexoes ja conhecidas. TLS 1.3 integrado no protocolo.

| Versao | Transporte | Multiplexing | HoL Blocking | Handshake |
|---|---|---|---|---|
| HTTP/1.0 | TCP | Nao | N/A (1 req/conn) | 1-RTT TCP + 2-RTT TLS |
| HTTP/1.1 | TCP | Pipelining limitado | Sim (HTTP layer) | 1-RTT TCP + 2-RTT TLS |
| HTTP/2 | TCP | Binario completo | Sim (TCP layer) | 1-RTT TCP + 2-RTT TLS |
| HTTP/3 | QUIC (UDP) | Binario completo | Nao | 0-RTT (reconexao) |

**Para SRE**: HTTP/3 e particularmente relevante para usuarios em redes moveis com alta perda de pacotes. A migacao nao e trivial -- firewalls corporativos bloqueiam UDP, e nem todos os load balancers suportam QUIC. Monitore a porcentagem de clientes que conseguem negociar HTTP/3 vs fallback para HTTP/2. CDNs como CloudFlare e Fastly ja suportam QUIC no edge, o que permite adocao incremental sem mudar a origem.

---

## QUIC 0-RTT em Detalhe

### Por que existe

Em HTTP/2 sobre TCP+TLS 1.3, uma nova conexao requer:
- 1 RTT para TCP handshake (SYN/SYN-ACK/ACK)
- 1 RTT para TLS handshake (ClientHello/ServerHello/Finished)

Total: 2 RTTs antes do primeiro byte de dados. Para um usuario em Sao Paulo acessando uma origem em Virginia (~150ms RTT), isso significa 300ms **antes** de qualquer dado trafegar. O QUIC 0-RTT foi criado para eliminar esse custo em reconexoes.

### Como funciona

Na **primeira conexao** QUIC, o handshake leva 1 RTT (TCP+TLS integrados no mesmo protocolo):

```
Cliente                             Servidor
   |---[Initial: ClientHello]--------->|  (inclui parametros TLS)
   |<--[Initial: ServerHello]---------|  (retorna certificado + session ticket)
   |---[Handshake: Finished + Data]-->|  (1 RTT total, dados ja viajam)
```

O servidor envia um **session ticket** (token criptografado com estado da sessao). O cliente armazena esse ticket.

Na **reconexao (0-RTT)**, o cliente usa o session ticket para enviar dados imediatamente no primeiro pacote, sem esperar resposta do servidor:

```
Cliente                             Servidor
   |---[0-RTT Data + session ticket]-->|  (dados no primeiro pacote!)
   |<--[Resposta]---------------------|
```

O servidor decripta o session ticket, valida as credenciais da sessao anterior, e processa os dados -- tudo sem nenhum round trip adicional.

### O trade-off de seguranca: Replay Attacks

O 0-RTT tem uma vulnerabilidade inerente: **replay attacks**. Como o cliente envia dados sem confirmacao do servidor, um atacante que capturou o pacote 0-RTT pode reenvia-lo para o servidor mais tarde.

```
Atacante captura: [0-RTT: POST /pagamento]
Reenvia horas depois: [0-RTT: POST /pagamento]  <-- executa novamente!
```

**Como mitigar**: 0-RTT e seguro apenas para requisicoes **idempotentes** (GET, HEAD). Nunca use 0-RTT para operacoes que mudam estado (POST /pagamento, DELETE /recurso). Servidores bem configurados rejeitam 0-RTT para metodos nao-idempotentes ou usam single-use tokens para cada sessao.

**Para SRE**: verifique a configuracao real do seu provedor de CDN/edge antes de habilitar 0-RTT para APIs. Se qualquer endpoint mutavel puder receber 0-RTT, adicione idempotency keys, rejeite metodos nao-idempotentes nesse caminho ou desabilite 0-RTT para endpoints sensiveis. O ganho de performance e mais significativo em aplicacoes mobile com muitas reconexoes.

---

## HPACK: Header Compression em HTTP/2

### Por que existe

Em HTTP/1.1, headers sao enviados como texto plano **em toda requisicao**, sem compressao. Um browser moderno faz dezenas de requisicoes por pagina, e muitos headers se repetem identicamente:

```http
GET /api/users HTTP/1.1
Host: api.exemplo.com
Authorization: Bearer eyJhbGc...  (512 bytes)
Accept: application/json
Accept-Encoding: gzip, deflate, br
User-Agent: Mozilla/5.0 (Linux; Android 12)...  (120 bytes)
Cookie: session=abc123; preferences=dark-mode...  (200+ bytes)
```

Esses ~1KB de headers repetidos a cada requisicao representam overhead significativo em paginas com 50-100 recursos. HPACK foi criado para eliminar essa redundancia.

### Como funciona

HPACK usa duas tabelas compartilhadas entre cliente e servidor:

**Tabela Estatica**: 61 entradas pre-definidas com os headers HTTP mais comuns.

| Indice | Header | Valor |
|---|---|---|
| 1 | `:authority` | - |
| 2 | `:method` | `GET` |
| 3 | `:method` | `POST` |
| 7 | `:scheme` | `https` |
| 31 | `content-type` | `application/json` |
| 53 | `user-agent` | - |

**Tabela Dinamica**: entradas adicionadas durante a sessao. Quando o servidor ve um header pela primeira vez, ele o adiciona a tabela dinamica com um indice.

Na pratica, em vez de enviar `Authorization: Bearer eyJhbGc...` (512 bytes), o cliente envia apenas o **indice** da tabela dinamica (1-3 bytes). A primeira vez que um header aparece, ele e transmitido completo; todas as vezes subsequentes, apenas o indice.

```
Requisicao 1:  Authorization: Bearer eyJhbGc...  [512 bytes, adiciona ao indice 62]
Requisicao 2:  [62]                               [1 byte -- referencia o indice]
```

Alem disso, HPACK usa **codificacao Huffman** para comprimir strings de headers novos, reduzindo o tamanho em ~30% comparado ao texto plano.

### Onde e quando usar

HPACK e automatico em HTTP/2 -- nao ha configuracao. O ganho e maior quando:
- Muitas requisicoes com headers grandes repetidos (Authorization, Cookie)
- APIs com rate limiting que verificam headers em cada request
- Conexoes de longa duracao onde a tabela dinamica fica bem populada

**Para SRE**: monitorar o **ratio de compressao de headers** em HTTP/2 e possivel via ferramentas como Wireshark ou `nghttp` (cliente HTTP/2 CLI). Uma API com headers de autenticacao grandes e muitas sub-requisicoes pode ver reducao de 60-70% no overhead de headers. Isso e especialmente relevante em microservicos que fazem dezenas de chamadas internas por request de usuario.

---

## CDN: Push vs Pull

CDN e uma rede de servidores (edge nodes/PoPs) distribuidos geograficamente que armazenam copias de conteudo perto dos usuarios.

### Push CDN

O origin server **envia proativamente** o conteudo para os edge nodes antes de qualquer requisicao. O operador controla exatamente o que esta no edge e quando e atualizado.

- **Vantagem**: primeiro acesso ja e rapido (conteudo pre-posicionado)
- **Desvantagem**: custo de storage alto, necessidade de pipeline de distribuicao
- **Caso de uso**: video streaming (Netflix pre-posiciona catalogo nos Open Connect appliances), assets estaticos de alta demanda previsivel

### Pull CDN

O edge node busca o conteudo na origem **apenas quando um usuario requisita pela primeira vez**. Requisicoes subsequentes sao servidas do cache local ate o TTL expirar.

- **Vantagem**: storage eficiente (so cacheia o que e acessado), operacao simples
- **Desvantagem**: primeiro acesso (cache miss) tem latencia total ate a origem
- **Caso de uso**: e-commerce (milhoes de SKUs, long tail de acesso), APIs com respostas cacheeaveis

| Criterio | Push CDN | Pull CDN |
|---|---|---|
| Primeiro acesso | Rapido (pre-posicionado) | Lento (cache miss, busca na origem) |
| Storage no edge | Alto (tudo replicado) | Baixo (apenas conteudo acessado) |
| Controle de invalidacao | Operador controla diretamente | TTL-based ou purge via API |
| Complexidade operacional | Alta (pipeline de distribuicao) | Baixa (CDN gerencia automaticamente) |
| Custo de bandwidth origin | Baixo (distribuicao batch) | Picos em cache miss storms |

**Para SRE**: cache miss storm acontece quando TTL expira simultaneamente para conteudo popular. Milhares de edge nodes buscam o mesmo conteudo na origem ao mesmo tempo. Mitigacoes: **stale-while-revalidate** (serve conteudo expirado enquanto busca novo em background), **request coalescing** (edge agrupa requests identicos e faz apenas um fetch na origem), **TTL com jitter** (adiciona variacao aleatoria ao TTL para evitar expiracao simultanea).

### Request Coalescing em Detalhe

#### Por que existe

Imagine um edge node que recebe 10.000 requisicoes por segundo para `/api/products/bestsellers`. O TTL expira. Sem coalescing, os proximos 100-1000 requests que chegam antes da resposta da origem **todos** vao para a origem simultaneamente -- um thundering herd localizado no edge node.

#### Como funciona

O edge node mantem um **registro de requisicoes em voo** (in-flight requests). Quando o primeiro request chega para um recurso com cache miss, o edge:

1. Inicia um fetch para a origem
2. Registra internamente: "fetch em andamento para `/api/products/bestsellers`"
3. Para cada request subsequente com a mesma cache key, **suspende a requisicao** em vez de iniciar novo fetch
4. Quando a resposta da origem chega, o edge **replica a resposta para todos os requests suspensos**

```
t=0ms:  Request A -> cache miss -> inicia fetch na origem
t=1ms:  Request B -> cache miss -> suspende (fetch em andamento)
t=2ms:  Request C -> cache miss -> suspende (fetch em andamento)
...
t=50ms: Origem responde -> edge serve resposta para A, B, C simultaneamente
        -> popula cache
t=51ms: Request D -> cache hit (resposta disponivel)
```

**Resultado**: a origem recebe exatamente **1 request** em vez de potencialmente milhares.

#### Onde e quando usar

Coalescing e habilitado por padrao em Nginx (com `proxy_cache_lock on`), Varnish e a maioria das CDNs comerciais. Nao requer configuracao na aplicacao -- e transparente. E particularmente eficaz para:
- Endpoints de alta leitura com TTL curto (feeds, rankings, preco de produto)
- Picos de trafego imprevistos (viral content, evento ao vivo)

**Para SRE**: verifique se seu reverse proxy/CDN tem coalescing habilitado. Em Nginx, `proxy_cache_lock` e desabilitado por padrao. Em Varnish, o comportamento padrao ja inclui coalescing (grace). Monitore o numero de requisicoes que chegam na origem por URL -- se voce ver picos que correlacionam com expiracao de TTL, coalescing pode nao estar funcionando.

---

## Cache Invalidation at Edge

> "There are only two hard things in Computer Science: cache invalidation and naming things." -- Phil Karlton

### Estrategias de invalidacao

| Estrategia | Como funciona | Latencia de propagacao | Complexidade |
|---|---|---|---|
| **TTL-based** | Conteudo expira apos tempo definido | Ate TTL inteiro | Baixa |
| **Purge via API** | Operador envia comando de purge para edge nodes | Segundos a minutos | Media |
| **Versioned URLs** | Muda o path/query string (`style.v2.css`, `?hash=abc123`) | Imediata (novo URL = cache miss) | Baixa |
| **Surrogate keys/tags** | Edge nodes tagueiam conteudo; purge por tag invalida todos simultaneamente | Segundos | Alta |
| **Stale-while-revalidate** | Serve stale enquanto revalida em background | Zero (para o usuario) | Media |

### Surrogate Keys / Cache Tags em Detalhe

#### Por que existe

TTL-based expiration tem um problema: voce invalida pelo **tempo**, nao pelo **conteudo**. Se um produto muda de preco, voce nao quer esperar o TTL expirar -- mas invalidar a URL `/api/products/123` nao invalida automaticamente paginas de categoria que listam esse produto.

Purge via API resolve isso parcialmente, mas requer que a aplicacao saiba **quais URLs exatamente foram afetadas** -- em um e-commerce com milhares de paginas que referenciam um produto, isso e impraticavel.

Surrogate keys resolvem o problema inverso: **marque o conteudo com tags logicas na origem e invalide por tag**.

#### Como funciona

A aplicacao retorna um header especial (nome varia por CDN) com as tags relevantes para aquela resposta:

```http
HTTP/1.1 200 OK
Content-Type: application/json
Surrogate-Key: product-123 category-electronics brand-samsung
Cache-Control: public, max-age=3600
```

O edge node **armazena o mapeamento** `tag -> lista de URLs cacheadas`:

```
produto-123   -> [/api/products/123, /pages/electronics, /pages/homepage, /pages/deals]
category-electronics -> [/pages/electronics, /pages/search?cat=electronics, ...]
brand-samsung -> [/pages/samsung, /pages/search?brand=samsung, ...]
```

Quando o produto 123 muda de preco, a aplicacao envia um unico comando de purge:

```
POST /purge?tag=product-123
```

O edge identifica todas as URLs tagueadas com `product-123` e invalida **todas simultaneamente** -- sem que a aplicacao precise conhecer quais URLs existem no cache.

#### Suporte por CDN

| CDN | Header | Purge API |
|---|---|---|
| Fastly | `Surrogate-Key` | `POST /service/{id}/purge/{tag}` |
| CloudFlare | `Cache-Tag` | `POST /zones/{id}/purge_cache` com `{"tags":["product-123"]}` |
| Varnish | `X-Cache-Tags` (customizavel) | `PURGE` com `X-Cache-Tags` |
| Akamai | `Edge-Cache-Tag` | API de purge por tag |

#### Onde e quando usar

Surrogate keys sao ideais quando:
- **Conteudo composto**: paginas que agregam dados de varios recursos (homepage que mostra produtos, banners, destaques)
- **Dados com dependencias**: quando atualizar X invalida paginas Y e Z
- **Alto volume de URLs**: e-commerce com milhoes de SKUs onde purge URL-by-URL e inviavel

**Para SRE**: o custo operacional de surrogate keys e o mapeamento de tags na aplicacao -- cada endpoint precisa retornar os headers corretos. Em deployments grandes, use um middleware centralizado que adiciona os headers automaticamente baseado no tipo de resposta. Monitore o tamanho dos mappings no edge -- muitas tags por URL podem consumir memoria significativa nos edge nodes.

---

### Cache-Control headers que importam

```
Cache-Control: public, max-age=3600, stale-while-revalidate=60, stale-if-error=300
```

- `public`: CDN pode cachear
- `max-age=3600`: valido por 1 hora
- `stale-while-revalidate=60`: nos 60s apos expirar, serve stale e revalida em background
- `stale-if-error=300`: se a origem falhar, serve stale por ate 5 minutos

**Para SRE**: `stale-if-error` e um mecanismo de resiliencia critico. Se a origem cair, o edge continua servindo conteudo (potencialmente desatualizado) em vez de retornar 502 para o usuario. Configure isso em todo conteudo que tolera eventual consistency. Em cenarios de deploy, versioned URLs sao superiores a purge -- nao dependem de propagacao e nao tem janela de inconsistencia.

---

## Erasure Coding

Erasure coding e uma tecnica de storage distribuido que divide dados em fragmentos com redundancia matematica, permitindo reconstrucao mesmo com perda de fragmentos.

### Como funciona

Um dado e dividido em `k` fragmentos de dados e `m` fragmentos de paridade. Qualquer `k` dos `k+m` fragmentos sao suficientes para reconstruir o dado original.

Exemplo com k=4, m=2 (6 fragmentos totais):
- Dado original dividido em 4 fragmentos
- 2 fragmentos de paridade calculados
- Distribuidos em 6 nodes diferentes
- Qualquer 4 dos 6 nodes sao suficientes para reconstruir

### Erasure coding vs Replicacao

| Criterio | Replicacao (3x) | Erasure Coding (4+2) |
|---|---|---|
| Overhead de storage | 200% (3 copias) | 50% (6 fragmentos para 4 de dados) |
| Tolerancia a falha | 2 nos | 2 nos |
| Latencia de leitura | Baixa (le de qualquer copia) | Media (precisa ler k fragmentos) |
| Custo de reconstrucao | Baixo (copia direta) | Alto (calculo matematico) |
| Uso tipico | Hot data, baixa latencia | Cold/warm data, storage eficiente |

**Para SRE**: erasure coding e o que torna servicos como S3 e GCS economicamente viaveis para armazenar petabytes. O trade-off e claro -- menor custo de storage em troca de maior custo computacional de leitura e reconstrucao. Em CDNs, erasure coding e usado no storage backend (origin storage), nao no edge cache onde latencia de leitura e prioritaria.

---

## O Fluxo Completo: URL ate Rendering

Esta secao e o fechamento da fase porque junta tudo: resolucao DNS, conexao, CDN, cache, origin, assets e rendering. Se voce entender esse fluxo inteiro, voce para de tratar latencia global como "problema de frontend" ou "problema de rede" e passa a trata-la como arquitetura ponta a ponta.

Quando um usuario digita uma URL no browser, a sequencia completa e:

```
1. DNS Resolution
   Browser cache -> OS cache -> Recursive resolver -> Root -> TLD -> Authoritative -> IP

2. TCP Handshake (ou QUIC 0-RTT)
   SYN -> SYN-ACK -> ACK (1 RTT)

3. TLS Handshake
   ClientHello -> ServerHello -> Certificate -> Finished (1-2 RTT)
   (em QUIC, integrado no passo 2 com 0-RTT para reconexoes)

4. HTTP Request/Response
   GET /index.html -> 200 OK + HTML

5. Rendering Pipeline
   Parse HTML -> Build DOM -> Parse CSS -> Build CSSOM -> Render Tree -> Layout -> Paint -> Composite
   (requests adicionais para JS, CSS, imagens disparam novos ciclos de fetch)
```

Cada etapa adiciona latencia. CDN no edge elimina passos 1-4 para conteudo cacheado (resolve para IP proximo, conexao ja estabelecida com keep-alive, conteudo servido localmente).

**Para SRE**: o tempo ate o primeiro byte (TTFB) e diretamente afetado por DNS + TCP + TLS + server processing. Em um cenario sem CDN, um usuario em Tokyo acessando um origin em Virginia adiciona ~200ms so de RTT de rede. Com edge node em Tokyo, o RTT cai para <10ms. Isso e a justificativa economica e tecnica para CDN.

---

## Case Study: Tile-based Map Rendering

Google Maps e um exemplo real de CDN + caching em escala global.

### Como funciona

O mapa do mundo e pre-renderizado em **tiles** (imagens quadradas de 256x256 pixels) em multiplos zoom levels. Cada zoom level quadruplica o numero de tiles:

| Zoom level | Numero de tiles | Uso tipico |
|---|---|---|
| 0 | 1 | Mundo inteiro |
| 5 | 1.024 | Pais |
| 10 | ~1M | Cidade |
| 15 | ~1B | Rua |
| 20 | ~1T | Edificio |

### CDN em acao

- Tiles sao **estaticos** por zoom level e coordenada -- ideais para cache agressivo
- Pull CDN com TTL longo (tiles nao mudam frequentemente)
- URL deterministica: `/tile/{zoom}/{x}/{y}.png` -- cache key natural
- Usuarios na mesma regiao acessam os mesmos tiles -- hit rate altissimo no edge
- Pre-rendering (push) para tiles de alta demanda (cidades grandes, zoom levels populares)

**Para SRE**: este e o padrao de qualquer sistema que serve conteudo enderecavel por coordenadas -- dashboards com heatmaps, visualizacoes geoespaciais, imagens medicas com zoom. A chave e: conteudo enderecavel + imutavel por versao + acesso geograficamente correlacionado = candidato perfeito para CDN agressiva.

---

## Tabela de Trade-offs

| Decisao | Ganho | Perda |
|---|---|---|
| CDN push em vez de pull | Primeiro acesso rapido, controle total | Storage alto, pipeline de distribuicao complexo |
| CDN pull em vez de push | Storage eficiente, operacao simples | Cache miss no primeiro acesso, risco de miss storm |
| TTL baixo no DNS (30-60s) | Failover rapido, propagacao agil | Mais queries nos nameservers autoritativos |
| TTL alto no DNS (3600s+) | Menos carga nos nameservers | Failover lento, propagacao demorada |
| Versioned URLs em vez de purge | Invalidacao instantanea, sem janela inconsistente | Mais storage (versoes antigas no cache ate TTL) |
| HTTP/3 (QUIC) em vez de HTTP/2 | Sem HoL blocking TCP, 0-RTT | Firewalls bloqueiam UDP, suporte limitado |
| Erasure coding em vez de replicacao | 50% menos storage para mesma tolerancia | Maior latencia de leitura, CPU para reconstrucao |
| Stale-while-revalidate | Zero latencia para usuario, resiliencia | Conteudo potencialmente desatualizado |

---

## Anti-patterns

| Anti-pattern | O que acontece | Como evitar |
|---|---|---|
| **TTL infinito sem estrategia de invalidacao** | Conteudo nunca atualiza, usuarios veem dados obsoletos indefinidamente | Use versioned URLs ou TTL finito com stale-while-revalidate |
| **Purge global em deploy** | Todos os edge nodes perdem cache simultaneamente, origin recebe avalanche de requests | Invalide incrementalmente, use surrogate keys por recurso |
| **DNS TTL alto sem pre-planejamento de failover** | Failover demora horas porque resolvers cachearam o IP antigo | Baixe TTL antes de manutencoes planejadas, monitore propagacao |
| **Cache de respostas com dados do usuario** | CDN serve dados de um usuario para outro (vazamento de informacao) | Nunca cache respostas com `Authorization` header sem `Vary` correto; use `Cache-Control: private` |
| **Ignorar `Vary` header** | CDN serve versao errada (ex: gzip para cliente que nao suporta) | Configure `Vary: Accept-Encoding` e valide com testes |
| **Nao monitorar cache hit ratio** | Voce paga por CDN mas a maioria dos requests vai para a origem | Monitore hit ratio; investigue se <90% para conteudo estatico |
| **Single DNS provider** | Um ataque DDoS no provider derruba todos os seus servicos | Use ao menos dois providers DNS com health check |

---

## Labs

| Lab | Arquivo | O que exercita |
|---|---|---|
| Mini CDN | `labs-golang/lab_07_mini_cdn/main.go` | Simula edge cache com origin fetch, TTL e cache miss/hit -- sinta a mecanica de pull CDN |
| Session Store | `labs-golang/lab_07_session_store/main.go` | Store de sessao distribuido -- entenda o que NAO deve ir para CDN |
| Rate Limiter | `labs-golang/lab_07_rate_limiter/main.go` | Rate limiting no edge -- proteja a origem antes que o trafego chegue |
| Pub/Sub | `labs-golang/lab_07_pubsub/main.go` | Invalidacao de cache via pub/sub -- propague purge para multiplos edge nodes |
| Leaderboard | `labs-golang/lab_07_leaderboard/main.go` | Ranking com cache em camadas -- dado que muda frequentemente vs cache agressivo |

### O que observar nos labs

1. **Mini CDN**: compare latencia de cache hit vs cache miss. Observe o que acontece quando TTL expira para conteudo popular (miss storm)
2. **Rate Limiter**: observe como limitar no edge protege a origem de picos de trafego
3. **Pub/Sub**: simule invalidacao de cache e observe a propagacao para multiplos nodes
4. **Leaderboard**: o desafio de cachear dados que mudam frequentemente -- qual TTL e aceitavel?

### Modelo de Diagnostico: Latencia Global e CDN

Situacao real:

```text
Usuarios distantes reclamam de latencia.
O time quer multi-regiao, mas ainda nao sabe se o problema esta em DNS, rede, origem,
cache miss, TTL ruim ou falta de CDN.
```

Antes de propor multi-regiao, diagnostique:

1. O conteudo e estatico, semi-estatico ou personalizado?
2. Qual edge atende cada regiao?
3. O request foi HIT ou MISS?
4. Qual hit ratio por edge?
5. Quanto trafego ainda chega na origem?
6. O TTL e adequado para a frequencia de mudanca?
7. A invalidacao propaga para todos os edges?
8. Existe risco de cachear dado privado?

Use esta leitura para classificar:

| Evidencia | Diagnostico provavel |
|---|---|
| muitos MISSes em asset estatico | TTL/cache-control ruim |
| origem recebe quase todo trafego | CDN mal configurada ou baixa localidade |
| HIT rapido e MISS lento | origem distante ou lenta |
| expiracao simultanea de conteudo popular | miss storm |
| dado de usuario aparece no edge | cache privado configurado errado |
| purge demora por regiao | invalidacao distribuida lenta |

Roteiro da analise:

```text
1. Compare latencia de HIT e MISS.
2. Calcule hit ratio global e por edge.
3. Calcule reducao de carga na origem.
4. Classifique quais rotas podem ir para CDN.
5. Defina TTL, Cache-Control, Vary e estrategia de invalidacao.
6. Declare quando CDN basta e quando multi-regiao seria necessario.
```

Se nao puder rodar os labs, use as evidencias prontas em
[`exercicios/evidencias/desafio_07_resultados_exemplo.md`](../exercicios/evidencias/desafio_07_resultados_exemplo.md).

### Desafio da fase

Depois de rodar os labs ou analisar as evidencias prontas, faca o
[Desafio 07 - Diagnostico de Latencia Global](../exercicios/desafio_07_diagnostico.md).

Use o template em [`exercicios/resposta_desafio_07_template.md`](../exercicios/resposta_desafio_07_template.md)
e avalie com a rubrica em [`exercicios/desafio_07_rubrica.md`](../exercicios/desafio_07_rubrica.md).

---

## Aprofundamento nos Livros

Os titulos dos livros e caminhos dos PDFs estao centralizados em [REFERENCIAS.md](../REFERENCIAS.md). As tabelas abaixo ainda usam atalhos curtos para economizar espaco.

### Leituras para esta fase

| Topico | Livro | Paginas | O que voce vai aprender |
|---|---|---|---|
| CDN: push vs pull, invalidation | BBG | p.84-86 | Mecanica interna de CDN, cache invalidation, TTL strategies |
| Erasure coding | BBG | p.87-88 | Como dados sao distribuidos e reconstruidos em storage distribuido |
| Domain Name System (DNS) lookup | BBG | p.97-98 | Resolucao completa: root -> TLD -> authoritative, caching em cada nivel |
| What happens when you type a URL | BBG | p.99-100 | Fluxo completo: DNS -> TCP -> TLS -> HTTP -> rendering |
| HTTP 1.0 -> 1.1 -> 2.0 -> 3.0 (QUIC) | BBG | p.53-54 | Evolucao de protocolos, multiplexing, server push, UDP-based QUIC |
| How modern browsers work | BBG | p.63 | Rendering pipeline |
| Map rendering | BBG | p.113 | Tile-based rendering, zoom levels -- CDN em acao |
| Design Google Maps | BBG | p.115 | Case study: CDN + tiling + caching para escala global |
| Content Delivery Networks: push vs pull | SDA | cap 4, p.44-46 | Push CDN vs pull CDN, otimizacoes (fragmentation, ESI, multiplexing), content consistency |
| Open Source Caching: Memcached | SDA | cap 4, p.47-48 | Arquitetura multithreaded, slab allocation, cache-aside com LRU |
| Open Source Caching: Redis | SDA | cap 4, p.49-54 | Data structures, persistence, deployments (HA, Sentinel, Cluster), Redis Cluster sharding |
| AWS CloudFront e load balancers | SDA | cap 9 (livro completo) | CDN na AWS, tipos de load balancer, integracao com CloudFront |

---

## Livros usados neste modulo

- Web Performance Engineering in the Age of AI
- System Design on AWS
- ByteByteGo - The Big Archive

---

## Cases reais de uso

### Case 1: Netflix Open Connect e conteudo perto do usuario

Fonte oficial:

- [Netflix Open Connect](https://openconnect.netflix.com/en/)

**Contexto**

Netflix entrega video para milhoes de assinantes. O programa Open Connect aproxima conteudo dos usuarios por meio de parcerias com ISPs, peering e Open Connect Appliances dentro ou perto das redes dos provedores.

**Design**

```mermaid
flowchart LR
    Netflix[Netflix origin/catalog] --> OCA[Open Connect Appliance]
    OCA --> ISP[ISP network]
    ISP --> User[Assinante]
    Netflix --> Peering[Settlement-free interconnection]
    Peering --> ISP
```

**Por que esse design faz sentido**

- reduz latencia e congestionamento em links de transito
- diminui custo de entrega ao localizar trafego pesado
- melhora qualidade percebida de streaming
- usa edge especializado para conteudo altamente cacheavel

**Licao para o dia a dia**

Distribuicao global nao e so multi-region de backend. Para conteudo pesado e cacheavel, a melhor arquitetura pode ser levar bytes para perto do usuario e evitar que cada request volte ao origin.

### Case 2: Google Spanner multi-region e trade-off entre leitura global e escrita com quorum

Fonte oficial:

- [Google Cloud Spanner - Regional, dual-region, and multi-region configurations](https://cloud.google.com/spanner/docs/instance-configurations)

**Contexto**

Spanner oferece configuracoes regionais, dual-region e multi-region. A documentacao explicita que multi-region melhora disponibilidade e permite leituras de baixa latencia em mais locais, mas escrita precisa formar quorum entre replicas e pode pagar latencia adicional.

**Design**

```mermaid
flowchart TD
    Writer[Write client] --> Leader[Leader region]
    Leader --> Quorum[Write quorum]
    Quorum --> RW1[Read-write replica]
    Quorum --> RW2[Read-write replica]
    Quorum --> Witness[Witness region]
    ReaderEU[Reader EU] --> ROEU[Read-only replica]
    ReaderASIA[Reader Asia] --> ROASIA[Read-only replica]
```

**Por que esse design faz sentido**

- posiciona replicas para sobreviver a falhas regionais
- usa read-only replicas para reduzir latencia de leitura distante
- mantem consistencia forte para transacoes
- torna explicito o custo de escrita em sistemas globais

**Licao para o dia a dia**

Multi-region exige escolher onde ficam writes, reads, quorum e failover. Se voce espalha tudo sem entender o caminho do commit, pode melhorar leitura e piorar escrita. Desenhe a rota de leitura e a rota de escrita separadamente.

## Checklist de Competencia

Antes de avancar para a Fase 8, voce deve saber responder:

- [ ] Descreva o caminho completo de resolucao DNS: do browser ate o IP final. Onde caching acontece em cada nivel?
- [ ] Qual a diferenca pratica entre push CDN e pull CDN? Quando cada estrategia e adequada?
- [ ] O que e cache miss storm e quais tecnicas mitigam (stale-while-revalidate, request coalescing, TTL jitter)?
- [ ] Como versioned URLs resolvem o problema de cache invalidation de forma superior a purge?
- [ ] Explique head-of-line blocking em HTTP/2 sobre TCP e como HTTP/3 (QUIC) resolve isso.
- [ ] O que e erasure coding e qual o trade-off comparado com replicacao simples?
- [ ] Por que `stale-if-error` e um mecanismo de resiliencia e nao apenas uma otimizacao de performance?
- [ ] Dado um sistema global com usuarios em 3 continentes, como voce estruturaria DNS + CDN para failover em <60s?
- [ ] Como funciona o QUIC 0-RTT? Por que e inseguro usar 0-RTT com POST/DELETE? O que e um replay attack nesse contexto?
- [ ] Como o HPACK reduz overhead de headers em HTTP/2? Qual a diferenca entre a tabela estatica e a tabela dinamica?
- [ ] Como o request coalescing funciona mecanicamente no edge node? O que acontece com as requisicoes que chegam enquanto o fetch da origem ainda esta em andamento?
- [ ] O que sao surrogate keys e como elas resolvem o problema de invalidar paginas compostas em e-commerce?
- [ ] O que os cases Netflix Open Connect e Spanner multi-region ensinam sobre aproximar dados, conteudo e quorum do usuario?

Se alguma resposta for vaga, releia a secao correspondente ou consulte os livros referenciados.

---

**Proximo**: [Fase 8 - Seguranca e Fronteiras de Confianca](../fase-08-seguranca-fronteiras-confianca/README.md) - Seguranca arquitetural, autenticacao, autorizacao e API design
