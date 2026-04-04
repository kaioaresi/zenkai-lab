# Fase 7: A Rede Global

> Cada milissegundo de latencia entre o usuario e o conteudo custa dinheiro, engajamento e confianca.
> CDN, DNS e edge computing existem para eliminar distancia como variavel de performance.

---

## Por que isso importa para SRE/Platform

Voce ja investigou um alerta de latencia alta e descobriu que o problema nao era o backend -- era o usuario no outro lado do planeta fazendo round trip ate a origem para cada asset. Voce ja viu um deploy de invalidacao de cache derrubar a CDN e triplicar a carga no origin server. Voce ja debugou um problema de DNS onde o TTL estava errado e usuarios ficaram apontando para um IP morto por horas.

A camada de distribuicao global e onde decisoes de cache, DNS e protocolo HTTP impactam diretamente a experiencia do usuario e a carga na infraestrutura. Para SRE/Platform, dominar essa camada significa:

- **Reducao de carga na origem**: CDN bem configurada absorve 80-95% do trafego de leitura
- **Resiliencia geografica**: edge nodes continuam servindo mesmo se a origem ficar indisponivel temporariamente
- **Controle de propagacao**: DNS TTL e cache invalidation determinam a velocidade de failover e rollback
- **Economia de bandwidth**: conteudo servido do edge custa menos e chega mais rapido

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

---

## Cache Invalidation at Edge

> "There are only two hard things in Computer Science: cache invalidation and naming things." -- Phil Karlton

### Estrategias de invalidacao

| Estrategia | Como funciona | Latencia de propagacao | Complexidade |
|---|---|---|---|
| **TTL-based** | Conteudo expira apos tempo definido | Ate TTL inteiro | Baixa |
| **Purge via API** | Operador envia comando de purge para edge nodes | Segundos a minutos | Media |
| **Versioned URLs** | Muda o path/query string (`style.v2.css`, `?hash=abc123`) | Imediata (novo URL = cache miss) | Baixa |
| **Surrogate keys/tags** | Edge nodes tagueiam conteudo; purge por tag | Segundos | Alta |
| **Stale-while-revalidate** | Serve stale enquanto revalida em background | Zero (para o usuario) | Media |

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

---

## Aprofundamento nos Livros

### Onde encontrar os PDFs

| Sigla | Livro | Caminho |
|---|---|---|
| BBG | ByteByteGo - The Big Archive | `~/Documentos/livros/livros/system-design-e-arquitetura/avancado/bytebytego-the-big-archive.pdf` |
| SDA | System Design on AWS | `~/Documentos/livros/livros/system-design-e-arquitetura/intermediario/system-design-on-aws.pdf` |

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

Se alguma resposta for vaga, releia a secao correspondente ou consulte os livros referenciados.

---

**Proximo**: [Fase 8 - A Fronteira](../fase-08-a-fronteira/README.md) - Seguranca arquitetural, autenticacao, autorizacao e API design
