# Fase 8: Seguranca e Fronteiras de Confianca

> Um sistema que escala, responde rapido e nunca cai, mas permite que qualquer chamador acesse qualquer recurso,
> nao e um sistema em producao -- e um incidente esperando acontecer.

---

## Menu da fase

| Bloco | Topicos |
|---|---|
| **Contexto** | [O que voce vai aprender](#o-que-voce-vai-aprender) · [Por que isso importa para SRE/Platform](#por-que-isso-importa-para-sreplatform) · [Zero Trust](#zero-trust-a-ideia-que-amarra-a-fase) · [Como ler esta fase](#como-ler-esta-fase) |
| **Identidade e transporte** | [Autenticacao vs Autorizacao](#autenticacao-vs-autorizacao) · [SSO](#sso-single-sign-on) · [OAuth 2.0 e OIDC](#oauth-20-e-oidc) · [HTTPS e TLS](#https-e-tls-handshake) · [JWT](#jwt-json-web-token) |
| **Protecao de APIs** | [Design de APIs Seguras](#design-de-apis-seguras) · [Rate Limiting](#rate-limiting) · [Multi-Tenancy](#multi-tenancy-e-isolamento) · [Secrets Management](#secrets-management) |
| **Arquitetura segura** | [Microservices Security Patterns](#microservices-security-patterns) · [Service Mesh](#service-mesh) · [Seguranca em Pagamentos](#seguranca-em-pagamentos) · [Trade-offs](#tabela-de-trade-offs) |
| **Pratica e dominio** | [Anti-patterns](#anti-patterns) · [Labs](#labs) · [Desafio da fase](#desafio-da-fase) · [Aprofundamento](#aprofundamento-nos-livros) · [Cases reais](#cases-reais-de-uso) · [Checklist](#checklist-de-competencia) |

## Cases reais por topico importante

Use estes cases como fechamento de cada bloco conceitual.

| Topico | Case real | O que observar |
|---|---|---|
| Zero Trust | [Google BeyondCorp](https://research.google/pubs/beyondcorp-a-new-approach-to-enterprise-security/) | Identidade, contexto e dispositivo substituem confianca implicita na rede |
| OAuth/OIDC | [OpenID Connect Core](https://openid.net/specs/openid-connect-core-1_0.html) | Autenticacao federada exige issuer, audience, scopes e validacao de token |
| TLS/mTLS | [Cloudflare - Keyless SSL](https://blog.cloudflare.com/keyless-ssl-the-nitty-gritty-technical-details/) | Terminar TLS muda fronteira de confianca e exposicao de chaves |
| Rate limiting | [Envoy rate limit service](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/other_features/global_rate_limiting) | Limite precisa escolher chave correta: usuario, tenant, IP, token ou rota |
| Secrets management | [AWS IAM roles for EC2](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/iam-roles-for-amazon-ec2.html) | Credencial temporaria reduz risco de segredo estatico vazado |

---

## O que voce vai aprender

- autenticacao vs autorizacao
- OAuth 2.0 e OIDC
- TLS e mTLS
- JWT
- rate limiting
- secrets management
- multi-tenancy e isolamento
- zero trust
- seguranca em pagamentos
- PCI compliance e tokenizacao

## Por que isso importa para SRE/Platform

Seguranca arquitetural nao e responsabilidade exclusiva de AppSec. SRE/Platform opera as fronteiras de confianca do sistema: API Gateways, TLS termination, secrets rotation, service mesh, isolamento de tenants. Quando uma credencial vaza, quando um token JWT e aceito sem validacao, quando um tenant acessa dados de outro -- e SRE que recebe o alerta e precisa conter o blast radius.

A maioria dos incidentes de seguranca em producao nao envolve hackers sofisticados. Envolve:

- **Secrets hardcoded** em config que vazaram via repositorio ou log
- **Autorizacao ausente** em endpoints internos porque "esta dentro da VPC"
- **JWT com tempo de vida longo** que nao pode ser revogado apos comprometimento
- **Rate limiting inexistente** que permite brute force ou abuso de recursos
- **Isolamento de tenant quebrado** por query sem filtro de `tenant_id`

Entender os mecanismos de seguranca arquitetural e o que te permite operar sistemas multi-tenant com confianca e responder a incidentes de seguranca sem panico.

---

## Zero Trust: a ideia que amarra a fase

Zero trust nao e um produto. E uma postura arquitetural:

- nao confiar automaticamente porque algo esta "dentro da rede"
- autenticar e autorizar em cada fronteira relevante
- reduzir privilegio padrao
- assumir comprometimento parcial como cenario de projeto

Isso costura o resto da fase:

- **mTLS** reduz confianca implicita entre servicos
- **JWT/OIDC/OAuth** definem identidade e escopo
- **rate limiting** limita abuso e exaustao de recurso
- **multi-tenancy e isolamento** impedem que um tenant atravesse a fronteira do outro
- **secrets management** reduz o raio de uma credencial vazada

Se a Fase 3 pergunta "como o sistema falha sem cair inteiro?", esta fase pergunta "como ele e comprometido sem entregar tudo de uma vez?".

---

## Como ler esta fase

Leia esta fase em tres camadas: `identidade` (AuthN/AuthZ, SSO, OAuth/OIDC), `transporte e credenciais` (TLS, JWT, secrets) e `fronteiras de abuso` (rate limiting, isolamento, pagamentos). Assim a seguranca aparece como fluxo completo, nao como colecao de mecanismos isolados.

---

## Autenticacao vs Autorizacao

Dois conceitos distintos que sao confundidos constantemente:

- **Autenticacao (AuthN)**: prova de identidade. "Quem e voce?" Mecanismos: senha + hash, certificado X.509, token OAuth, biometria.
- **Autorizacao (AuthZ)**: verificacao de permissao. "O que voce pode fazer?" Mecanismos: RBAC, ABAC, policies, ACLs.

Autenticacao sem autorizacao significa que qualquer usuario autenticado pode fazer qualquer coisa. Autorizacao sem autenticacao significa que voce nao sabe quem esta fazendo a acao.

**Para SRE**: monitore falhas de autenticacao (401) e autorizacao (403) como metricas de seguranca. Picos de 401 indicam brute force ou credencial expirada. Picos de 403 indicam tentativa de escalacao de privilegio ou misconfiguracao de permissoes apos deploy.

---

## SSO (Single Sign-On)

SSO permite que um usuario autentique uma vez e acesse multiplos sistemas sem re-autenticar. O fluxo central:

1. Usuario acessa Aplicacao A, que nao tem sessao ativa
2. Aplicacao A redireciona para o Identity Provider (IdP)
3. Usuario autentica no IdP (senha, MFA, certificado)
4. IdP emite um token/assertion e redireciona de volta para Aplicacao A
5. Aplicacao A valida o token e cria sessao local
6. Usuario acessa Aplicacao B -- IdP ja tem sessao, emite token sem re-autenticar

### Protocolos

| Protocolo | Contexto | Mecanismo |
|---|---|---|
| SAML 2.0 | Enterprise, legado | XML assertions via browser redirect |
| OAuth 2.0 | Delegacao de acesso | Access tokens, scopes, grants |
| OIDC | Identidade sobre OAuth 2.0 | ID token (JWT) com claims do usuario |

**Para SRE**: SSO centraliza o ponto de falha de autenticacao. Se o IdP cai, nenhum sistema aceita login novo. Monitore saude do IdP como dependencia critica. Sessoes ja ativas continuam funcionando (token ainda valido), mas novos logins falham.

---

## OAuth 2.0 e OIDC

### OAuth 2.0

OAuth 2.0 e um framework de **delegacao de acesso**. Nao e autenticacao -- e autorizacao. O usuario autoriza uma aplicacao terceira a acessar seus recursos sem compartilhar credenciais.

Papeis:
- **Resource Owner**: o usuario dono dos dados
- **Client**: a aplicacao que quer acessar
- **Authorization Server**: emite tokens apos consentimento
- **Resource Server**: API que protege os dados

Flows principais:
- **Authorization Code**: para apps server-side. Mais seguro. Troca code por token no backend.
- **Authorization Code + PKCE**: para SPAs e mobile. Code challenge previne interceptacao (veja abaixo).
- **Client Credentials**: service-to-service. Sem usuario envolvido.

### OIDC (OpenID Connect)

Camada de identidade sobre OAuth 2.0. Adiciona o **ID Token** (JWT) com claims sobre o usuario (sub, email, name). Diferenca pratica: OAuth te da acesso a recursos; OIDC te diz quem e o usuario.

```mermaid
flowchart LR
    User[Usuario] --> Client[Aplicacao cliente]
    Client --> Authz[Authorization Server]
    Authz --> IDToken[OIDC: ID Token\nquem e o usuario]
    Authz --> AccessToken[OAuth: Access Token\no que pode acessar]
    AccessToken --> API[Resource Server / API]
```

**Regra pratica**: se sua pergunta e "quem e este usuario?", use OIDC. Se sua pergunta e "esta aplicacao pode acessar este recurso?", use OAuth. Em produtos reais, login moderno normalmente usa os dois juntos.

#### PKCE: por que SPAs precisam de protecao extra

**Por que existe**: no Authorization Code flow, o servidor de autorizacao emite um `code` temporario que e trocado por um token. Em aplicacoes server-side, essa troca acontece no backend -- segura. Em SPAs e apps mobile, nao existe "backend seguro" para guardar um client secret. Um atacante poderia interceptar o `code` e troca-lo por um token.

**Como funciona**: PKCE (Proof Key for Code Exchange) adiciona um desafio criptografico:
```
1. SPA gera um valor aleatorio: code_verifier = "abc123..."
2. SPA calcula: code_challenge = SHA256(code_verifier) em Base64URL
3. SPA redireciona para o Authorization Server com code_challenge
4. Authorization Server armazena code_challenge
5. Servidor retorna authorization code
6. SPA troca code por token, enviando o code_verifier original
7. Authorization Server verifica: SHA256(code_verifier) == code_challenge stored
8. Se validar, emite token

Atacante intercepta o code no passo 5:
  Atacante nao tem o code_verifier (nunca foi transmitido)
  Nao pode calcular SHA256 sem o verifier
  Troca por token falha
```

**Onde usar**: qualquer SPA (React, Vue, Angular) ou app mobile que usa OAuth 2.0 deve usar PKCE. Trate PKCE como baseline para clientes publicos, porque eles nao conseguem proteger um `client_secret` como um backend consegue.

**Para SRE**: em flows com PKCE, o `code` tem validade muito curta (30-60 segundos tipico). Se voce ver erros `invalid_grant` ou `code expired` em logs, pode ser latencia de rede alta entre o redirect e a troca. Aumente o `code_lifetime` no Authorization Server se necessario.

**Para SRE**: em ambientes com muitos microservicos, Client Credentials e o flow mais comum para comunicacao service-to-service. Monitore expiracoes de client secrets e rotacione antes do vencimento. Token expirado entre servicos causa cascading failures silenciosas.

---

## HTTPS e TLS Handshake

Toda comunicacao em producao deve ser criptografada em transito. HTTPS = HTTP sobre TLS.

### O handshake TLS (simplificado)

1. **Client Hello**: cliente envia versoes TLS suportadas, cipher suites, e um random number
2. **Server Hello**: servidor escolhe versao TLS e cipher suite, envia certificado X.509
3. **Verificacao do certificado**: cliente valida a chain of trust (CA raiz -> intermediaria -> certificado do servidor)
4. **Key exchange**: cliente e servidor negociam uma chave simetrica de sessao (via ECDHE)
5. **Comunicacao criptografada**: todo trafego subsequente usa criptografia simetrica (AES-GCM)

#### ECDHE: por que a troca de chaves funciona assim

**Por que existe**: a criptografia simetrica (AES) e rapida mas exige que ambos os lados tenham a mesma chave. Como trocar essa chave com seguranca se o canal ainda nao e seguro? E se um atacante estiver observando todo o trafego?

**Como funciona**: ECDHE (Elliptic Curve Diffie-Hellman Ephemeral) permite que duas partes gerem uma chave compartilhada **sem transmiti-la** -- mesmo que um atacante observe todos os pacotes, nao consegue derivar a chave.

```
Analogia (sem matematica):
  Alice e Bob querem uma cor secreta compartilhada.
  Todos podem ver o canal.

  1. Combinam uma cor publica: amarelo
  2. Alice escolhe uma cor secreta (vermelho) e mistura: laranja
  3. Bob escolhe uma cor secreta (azul) e mistura: verde
  4. Alice envia "laranja" para Bob (publico, atacante ve)
  5. Bob envia "verde" para Alice (publico, atacante ve)
  6. Alice pega "verde" e mistura com seu segredo vermelho: marrom
  7. Bob pega "laranja" e mistura com seu segredo azul: marrom
  8. Ambos tem marrom (chave compartilhada). Atacante so tem laranja e verde.
```

**O "E" de Ephemeral**: a chave gerada e **efemera** -- descartada apos a sessao. Isso garante **Perfect Forward Secrecy (PFS)**: se a chave privada do servidor vazar no futuro, sessoes passadas nao podem ser decifradas (cada sessao teve uma chave efemera diferente).

**Para SRE**: verifique que seu TLS usa ECDHE (nao RSA key exchange). `openssl s_client -connect seu-servico:443 | grep Cipher` deve mostrar `ECDHE-RSA-*` ou `ECDHE-ECDSA-*`. Cipher suites sem ECDHE nao tem Forward Secrecy -- um vazamento de chave no futuro expoe todo trafego historico que foi capturado.

### Chain of Trust

O certificado do servidor e assinado por uma CA intermediaria, que e assinada por uma CA raiz. O cliente confia na CA raiz (pre-instalada no OS/browser). Se qualquer elo da cadeia for invalido, a conexao e rejeitada.

### TLS Termination e mTLS

Em producao, TLS normalmente termina no load balancer ou API Gateway, nao na aplicacao. Trafego interno pode ser HTTP plain (dentro da VPC) ou mTLS (zero-trust).

#### mTLS (Mutual TLS): autenticacao bilateral

**Por que existe**: TLS normal autentica apenas o **servidor** para o cliente (o cliente verifica o certificado do servidor). Dentro de uma VPC, qualquer servico pode chamar qualquer outro -- sem autenticacao do chamador. Em arquiteturas zero-trust, isso nao e aceitavel. mTLS exige que **ambos** os lados apresentem certificados validos.

**Como funciona**:
```
TLS normal:
  Cliente -> "Quem e voce?" -> Servidor apresenta certificado
  Cliente valida: "OK, voce e o servidor-A"
  Servidor: "Nao sei quem e voce, mas nao importa, pode entrar"

mTLS:
  Cliente -> Servidor apresenta certificado -> Cliente valida: "OK, e o servidor-A"
  Servidor -> "Quem e voce?" -> Cliente apresenta certificado
  Servidor valida: "Certificado assinado pela CA interna, e o servico-checkout"
  Comunicacao estabelecida -- ambos autenticados

CA interna:
  Cada servico tem um certificado assinado por uma CA interna (ex: Vault PKI)
  A CA valida identidade sem precisar de checagem centralizada em cada request
```

**Onde usar**: service mesh (Istio, Linkerd) provisiona mTLS automaticamente entre todos os pods. Sem service mesh, pode ser implementado com sidecar (Envoy) ou diretamente na aplicacao.

**Para SRE**: o desafio operacional do mTLS e rotacao de certificados. Certificados de servico tipicamente tem validade curta (24h a 7 dias) para limitar o impacto de um vazamento. Ferramentas como Vault PKI ou cert-manager automatizam a rotacao. Monitore expiracoes de certificados de servico com alerta em 24h antes do vencimento.

**Para SRE**: monitore expiracao de certificados. Certificado expirado e a causa mais previsivel e mais evitavel de outage. Automatize renovacao com cert-manager, ACM ou Let's Encrypt. Monitore `ssl_certificate_expiry_days` como metrica com alerta em 30, 14 e 7 dias.

---

## JWT (JSON Web Token)

JWT e um token auto-contido que carrega claims assinadas. Formato: `header.payload.signature` (Base64URL).

### Estrutura

- **Header**: algoritmo de assinatura (RS256, ES256) e tipo (JWT)
- **Payload**: claims -- `sub` (subject), `iss` (issuer), `exp` (expiracao), `aud` (audience), claims customizadas
- **Signature**: assinatura sobre header+payload com chave privada do emissor

### Validacao

O receptor valida: (1) assinatura com chave publica do emissor, (2) `exp` nao expirou, (3) `iss` e `aud` estao corretos. Nenhuma chamada ao emissor e necessaria -- por isso JWT escala.

### O problema da revogacao

JWT e stateless. Uma vez emitido, e valido ate expirar. Se o usuario for bloqueado ou a sessao comprometida, o token continua valido. Solucoes:

| Estrategia | Como funciona | Trade-off |
|---|---|---|
| JWT curto (5-15 min) + refresh token | Access token expira rapido, refresh token renova | Mais requests ao auth server, mas revogacao efetiva |
| Blocklist de tokens | Servidor mantem lista de tokens revogados | Perde a vantagem stateless, precisa de storage compartilhado |
| Token versioning | Incrementa versao no user record, rejeita tokens com versao antiga | Exige lookup no user a cada request |

**Para SRE**: JWT com `exp` de 24h ou mais e um risco operacional. Em caso de comprometimento, voce nao tem como revogar sem infraestrutura adicional. Prefira access tokens curtos (5-15 min) com refresh tokens de vida mais longa armazenados de forma segura.

### Erros comuns com JWT

| Erro | Por que e perigoso | O que fazer |
|---|---|---|
| aceitar `alg=none` ou algoritmo inesperado | bypass de assinatura | fixe algoritmos permitidos |
| nao validar `aud` | token emitido para outro servico e aceito aqui | valide audience por API |
| nao validar `iss` | token de emissor errado entra | valide issuer |
| token longo demais | revogacao vira impossivel na pratica | access token curto + refresh token |
| colocar segredo no payload | JWT e assinado, nao criptografado por padrao | nao coloque segredo em claims |

---

## Design de APIs Seguras

### Principios

1. **Autenticacao em toda request**: nenhum endpoint sem validacao de identidade (exceto health check e endpoints publicos explicitamente definidos)
2. **Autorizacao granular**: validar nao apenas quem e o usuario, mas se ele pode executar aquela acao naquele recurso
3. **Input validation**: rejeitar payloads invalidos antes de processar. Nunca confiar em dados do cliente
4. **Rate limiting**: proteger contra abuso, brute force e DDoS na camada de aplicacao
5. **Request signing**: para APIs criticas (pagamentos, webhooks), assinar requests com HMAC para garantir integridade

### API Keys vs OAuth vs JWT

| Mecanismo | Quando usar | Limitacao |
|---|---|---|
| API Key | Integracao simples, identificacao de cliente | Sem escopo granular, dificil de rotacionar em massa |
| OAuth 2.0 | Delegacao de acesso com consentimento do usuario | Mais complexo de implementar |
| JWT | Autenticacao stateless entre servicos | Revogacao complexa |

**Para SRE**: rate limiting nao e opcional. Sem ele, um unico cliente mal-comportado pode derrubar o sistema inteiro. Implemente em camadas: API Gateway (global), aplicacao (por endpoint), e infraestrutura (WAF).

---

## Rate Limiting

### Algoritmos

| Algoritmo | Como funciona | Vantagem | Desvantagem |
|---|---|---|---|
| **Token Bucket** | Bucket com N tokens, cada request consome 1, tokens repostos a taxa fixa | Permite bursts ate o tamanho do bucket | Mais estado para manter |
| **Fixed Window** | Conta requests em janela fixa (ex: 100/min) | Simples de implementar | Burst na fronteira de duas janelas (ate 2x o limite) |
| **Sliding Window Log** | Registra timestamp de cada request, conta dentro da janela | Preciso | Mais memoria (armazena cada timestamp) |
| **Sliding Window Counter** | Combina fixed window com peso proporcional da janela anterior | Bom equilibrio precisao/memoria | Aproximacao, nao exato |

### Onde aplicar

| Ponto | Granularidade | Exemplo |
|---|---|---|
| API Gateway | Global, por rota | 1000 req/min no /api/v1/* |
| Aplicacao | Por usuario/tenant | 10 req/min no POST /login por IP |
| WAF | Por IP/geo | Bloquear IPs com mais de 5000 req/min |

**Para SRE**: rate limiting mal configurado causa mais incidentes do que previne. Limites muito baixos bloqueiam trafego legitimo. Limites muito altos nao protegem. Comece permissivo, monitore distribuicao de requests por cliente, e ajuste baseado em dados reais. Sempre retorne `429 Too Many Requests` com header `Retry-After`.

### Como escolher a chave do rate limit

```mermaid
flowchart TD
    Request[Request] --> Key{Qual identidade limita?}
    Key --> IP[IP\nbom contra abuso anonimo]
    Key --> User[Usuario\nbom para produto logado]
    Key --> Tenant[Tenant\nbom para B2B]
    Key --> Route[Rota\nbom para endpoint caro]
```

Use IP para trafego anonimo e abuso volumetrico. Use usuario quando existe login. Use tenant quando um cliente B2B pode afetar outros. Use rota quando alguns endpoints sao muito mais caros que outros, como login, exportacao, busca profunda ou GraphQL.

---

## Multi-Tenancy e Isolamento

Em sistemas multi-tenant, a pergunta central e: **um tenant pode afetar outro?** Afetar significa: acessar dados, degradar performance, ou escalar privilegios.

### Modelos de isolamento

| Modelo | Isolamento | Custo | Complexidade operacional |
|---|---|---|---|
| Infraestrutura dedicada por tenant | Maximo | Alto | Alta (N clusters para operar) |
| Database por tenant | Alto | Medio-alto | Media (N databases, migrations em todas) |
| Schema por tenant | Medio | Medio | Media (schema management) |
| Tabelas compartilhadas com `tenant_id` | Baixo | Baixo | Baixa (mas risco alto de vazamento) |

### Riscos em tabelas compartilhadas

- Query sem `WHERE tenant_id = ?` retorna dados de todos os tenants
- Index scan sem tenant_id degrada performance para todos
- Bug em uma feature afeta todos os tenants simultaneamente

### Noisy Neighbor

Um tenant com carga alta degrada performance de outros tenants no mesmo recurso compartilhado. Mitigacoes:

- Rate limiting por tenant
- Resource quotas (CPU, memoria, connections) por tenant
- Queue isolation: filas separadas por tenant ou prioridade
- Connection pooling com limites por tenant

**Para SRE**: em sistemas compartilhados, `tenant_id` deve ser uma dimensao obrigatoria em todas as metricas e logs. Sem isso, voce nao consegue diagnosticar noisy neighbor nem isolar impacto durante incidentes.

---

## Secrets Management

Segredos (database passwords, API keys, certificados, encryption keys) sao o ativo mais critico do sistema. Comprometimento de um segredo pode dar acesso total ao sistema.

### Principios

1. **Nunca em codigo ou repositorio**: nem em `.env` commitado, nem em config files, nem em Docker image layers
2. **Secrets manager centralizado**: HashiCorp Vault, AWS Secrets Manager, GCP Secret Manager
3. **Rotacao automatica**: segredos devem ter TTL e ser rotacionados sem downtime
4. **Least privilege**: cada servico acessa apenas os segredos que precisa
5. **Auditoria**: todo acesso a segredos deve ser logado

### Armazenamento seguro de senhas

Senhas de usuario nunca sao armazenadas em texto plano. O fluxo correto:

1. Gerar um **salt** aleatorio unico por usuario
2. Computar hash com algoritmo resistente a brute force: **bcrypt**, **scrypt**, ou **Argon2**
3. Armazenar `salt + hash` no banco
4. Na autenticacao, recomputar o hash com o salt armazenado e comparar

Algoritmos como MD5 e SHA-256 sao rapidos demais para hashing de senhas -- isso facilita brute force. bcrypt/scrypt/Argon2 sao intencionalmente lentos e configuraveis em custo computacional.

**Para SRE**: automatize rotacao de secrets e monitore idade das credenciais. Credenciais que nunca foram rotacionadas sao uma divida de seguranca. Configure alertas para secrets proximo do vencimento. Em caso de vazamento, tenha runbook de rotacao emergencial que cubra todos os servicos afetados.

---

## Microservices Security Patterns

### Gateway Pattern

O API Gateway e o ponto unico de entrada para todos os requests externos. Responsabilidades de seguranca:

- **Autenticacao**: valida token/credencial antes de rotear para o backend
- **Rate limiting**: aplica limites globais e por rota
- **TLS termination**: encerra HTTPS e encaminha HTTP interno (ou mTLS)
- **Request routing**: direciona para o servico correto baseado em path/header
- **Payload validation**: rejeita requests malformados antes de atingir a aplicacao

Vantagem: centraliza preocupacoes de seguranca cross-cutting. O backend nao precisa reimplementar auth em cada servico.

Risco: ponto unico de falha. Se o Gateway cai, tudo cai. Requer alta disponibilidade, health checks, e failover.

### Sidecar Pattern

Um processo auxiliar deployado junto com cada instancia do servico principal. No contexto de seguranca:

- **mTLS automatico**: o sidecar (ex: Envoy no Istio) gerencia certificados e criptografia entre servicos
- **Auth proxy**: valida tokens antes de encaminhar para o servico
- **Logging e auditoria**: captura todo trafego de entrada e saida sem alterar codigo do servico
- **Policy enforcement**: aplica regras de acesso definidas centralmente

Vantagem: seguranca sem modificar o codigo da aplicacao. Funciona como infraestrutura transparente.

Custo: mais um processo por pod/instancia. Mais CPU, memoria, e complexidade de debugging (request passa por mais hops).

### Service Registry Pattern

Em ambientes dinamicos (containers, Kubernetes), servicos sobem e descem constantemente. O Service Registry mantem um catalogo atualizado de quais instancias estao ativas e onde estao.

Relevancia para seguranca:

- **Service identity**: cada servico registrado tem identidade verificavel
- **Health-aware routing**: requests so vao para instancias saudaveis
- **Access control**: o registry pode enforcar quais servicos podem se comunicar com quais

Exemplos: Consul, Eureka, Kubernetes DNS + Service.

**Para SRE**: em service mesh (Istio, Linkerd), Gateway, Sidecar e Service Registry trabalham juntos. O mesh fornece mTLS automatico, observabilidade de trafego, e policies de autorizacao service-to-service. O custo e complexidade operacional significativa -- so justifica em ambientes com dezenas de servicos.

---

## Service Mesh

Service mesh faz sentido aqui porque e uma forma pratica de empurrar zero trust e observabilidade para a comunicacao interna sem reimplementar autenticacao, policy e mTLS em cada servico.

Service mesh e uma camada de infraestrutura para controlar comunicacao service-to-service. Em vez de cada aplicacao implementar retries, timeouts, mTLS, metrics e policy, um proxy sidecar intercepta o trafego e aplica essas regras de forma padronizada.

### Data plane vs control plane

| Plano | Responsabilidade | Exemplos |
|---|---|---|
| **Data plane** | Proxies que processam trafego real entre servicos | Envoy sidecar, Linkerd proxy |
| **Control plane** | Configura certificados, rotas, policies e descoberta | Istiod, Linkerd control plane |

```
service-a -> sidecar-a -> mTLS -> sidecar-b -> service-b
                ^                       ^
                |                       |
          control plane configura certificados, rotas e policies
```

### O que o mesh entrega

- **mTLS automatico** entre servicos
- **Service identity** baseada em workload, nao em IP
- **Traffic shifting** para canary e blue/green
- **Retries, timeouts e circuit breaking** padronizados
- **Observabilidade L7**: latencia, error rate, throughput por rota e por servico
- **Authorization policy** service-to-service

### Quando usar

Use quando voce tem dezenas de servicos, multiplos times, necessidade forte de mTLS/policy e maturidade para operar mais uma camada critica. Evite em sistemas pequenos: o mesh adiciona consumo de CPU/memoria, aumenta hops, dificulta debugging e pode virar o proprio ponto de falha operacional.

**Regra pratica**: antes de adotar mesh, garanta que timeouts, retries, dashboards, logs, tracing e ownership ja estao minimamente maduros. Mesh amplifica disciplina; nao substitui disciplina.

---

## Seguranca em Pagamentos

Pagamentos aparecem no fim da fase porque concentram quase todos os temas anteriores: identidade, transporte seguro, tokenizacao, autorizacao forte, auditoria e isolamento rigoroso. E o caso em que seguranca deixa de ser camada acessoria e vira parte central do proprio dominio.

Sistemas de pagamento operam sob requisitos de seguranca mais rigorosos. Dois exemplos relevantes:

### Rede SWIFT

SWIFT (Society for Worldwide Interbank Financial Telecommunication) conecta bancos globalmente. Seguranca envolve:

- Mensagens assinadas e criptografadas end-to-end
- Autenticacao mutua entre bancos participantes
- Auditoria completa de todas as transacoes
- Isolamento de rede dedicada

### PCI Compliance e Tokenizacao

Em sistemas que processam cartao de credito:

- **Tokenizacao**: substitui o numero real do cartao por um token sem valor fora do contexto. O numero real fica no vault do payment processor.
- **PCI DSS**: conjunto de requisitos para quem armazena, processa ou transmite dados de cartao. Inclui criptografia, segmentacao de rede, logging, e testes de penetracao.
- **Encryption at rest**: dados sensiveis criptografados no banco com chaves gerenciadas por KMS

**Para SRE**: se voce opera infraestrutura que toca dados de pagamento, PCI compliance define como voce configura rede, logging, acesso e rotacao de credenciais. Nao e opcional -- e regulatorio.

---

## Tabela de Trade-offs

| Decisao | Ganho | Perda |
|---|---|---|
| JWT stateless em vez de sessao server-side | Escala sem estado compartilhado | Revogacao complexa, token valido ate expirar |
| mTLS entre servicos em vez de HTTP plain | Criptografia e identidade mutua | Complexidade de gerenciamento de certificados |
| API Gateway centralizado em vez de auth por servico | Consistencia, ponto unico de policy | Single point of failure, latencia adicional |
| Rate limiting agressivo | Protecao contra abuso | Risco de bloquear trafego legitimo |
| Database por tenant em vez de tabelas compartilhadas | Isolamento maximo | Custo e complexidade operacional multiplicados |
| Secrets manager em vez de env vars | Rotacao, auditoria, acesso granular | Dependencia adicional, latencia no boot |
| Sidecar para seguranca em vez de lib no servico | Transparente, sem mudar codigo | Mais recursos por pod, debugging mais complexo |
| JWT curto + refresh token em vez de JWT longo | Revogacao efetiva em minutos | Mais round-trips ao auth server |
| Service mesh em vez de libraries por servico | mTLS, policy e observabilidade padronizados | Control plane critico, overhead e curva operacional |

---

## Anti-Patterns

| Anti-Pattern | Por que e perigoso | O que fazer |
|---|---|---|
| "Esta dentro da VPC, entao e seguro" | Lateral movement apos comprometimento de um servico | Autenticacao e autorizacao service-to-service (mTLS, tokens) |
| JWT com expiracao de 24h+ | Impossivel revogar em tempo util durante incidente | Access token de 5-15 min + refresh token |
| Secrets em variavel de ambiente no Dockerfile | Fica no image layer, visivel com `docker history` | Secrets manager com injecao em runtime |
| Rate limiting apenas no codigo da aplicacao | Bypass se o atacante encontrar rota direta ao servico | Rate limiting em multiplas camadas (Gateway, WAF, app) |
| Autorizacao apenas no frontend | Backend aceita qualquer request com token valido | Validacao de permissoes no backend, sempre |
| `tenant_id` inferido do token sem validacao | Token manipulado pode acessar dados de outro tenant | Validar `tenant_id` contra o token em cada query |
| Senha hasheada com MD5/SHA-256 | Brute force em horas com hardware moderno | bcrypt, scrypt ou Argon2 com cost factor adequado |
| Certificado TLS renovado manualmente | Esquecimento causa outage | Automacao com cert-manager, ACM ou Let's Encrypt |

---

## Labs

| Lab | Diretorio | O que exercita |
|---|---|---|
| Auth middleware | `labs-golang/lab_08_auth_middleware/` | Middleware de autenticacao, validacao de token assinado e autorizacao por role |
| Rate limiter | `labs-golang/lab_08_rate_limiter/` | Token bucket e sliding window counter para proteger endpoints sensiveis |
| Multi-tenant isolation | `labs-golang/lab_08_multi_tenant/` | Queries com `tenant_id` obrigatorio e demonstracao de vazamento quando o filtro falta |

### Como rodar

```bash
cd labs-golang
go run ./lab_08_auth_middleware
go run ./lab_08_rate_limiter
go run ./lab_08_multi_tenant
```

### O que observar

1. **Auth middleware**: cliente autenticado acessa `/perfil`, mas recebe `403` em `/admin/*`; admin consegue acessar.
2. **Rate limiter**: token bucket permite burst curto; sliding window reduz abuso na fronteira entre janelas.
3. **Multi-tenancy**: consulta segura bloqueia acesso cruzado; consulta insegura sem `tenant_id` vaza dado de outro tenant.

### Modelo de Diagnostico: Fronteiras de Confianca

Situacao real:

```text
Uma API valida token, mas ainda permite acesso indevido a rotas administrativas,
vazamento entre tenants ou abuso de endpoints sensiveis por falta de rate limit efetivo.
```

Antes de adicionar service mesh ou trocar o provedor de identidade, diagnostique:

1. Autenticacao e autorizacao estao separadas?
2. O backend valida role/permissao ou confia no frontend?
3. O `tenant_id` vem do token/contexto confiavel ou do payload do cliente?
4. Toda query filtra por tenant?
5. Tokens expirados e assinaturas invalidas sao rejeitados?
6. Rate limiting existe na borda e na aplicacao?
7. Secrets aparecem em codigo, Dockerfile ou logs?

Use esta leitura para classificar:

| Evidencia | Diagnostico provavel |
|---|---|
| token valido acessa rota admin sem role | authn sem authz |
| usuario troca tenant_id no payload | fronteira de tenant quebrada |
| query sem tenant_id retorna dado cruzado | vazamento multi-tenant |
| burst derruba endpoint sensivel | rate limit ausente ou fraco |
| segredo em log/imagem | secret management falho |
| permissao so no frontend | autorizacao bypassavel |

Roteiro da analise:

```text
1. Teste token valido, token expirado, sem token e role insuficiente.
2. Teste consulta segura e consulta insegura multi-tenant.
3. Compare algoritmos de rate limit.
4. Liste fronteiras de confianca: cliente, gateway, app, banco.
5. Proponha validacoes, policies, rate limit e gestao de secrets.
```

Se nao puder rodar os labs, use as evidencias prontas em
[`exercicios/evidencias/desafio_08_resultados_exemplo.md`](../exercicios/evidencias/desafio_08_resultados_exemplo.md).

### Desafio da fase

Depois de rodar os labs ou analisar as evidencias prontas, faca o
[Desafio 08 - Diagnostico de Fronteira de Confianca](../exercicios/desafio_08_diagnostico.md).

Use o template em [`exercicios/resposta_desafio_08_template.md`](../exercicios/resposta_desafio_08_template.md)
e avalie com a rubrica em [`exercicios/desafio_08_rubrica.md`](../exercicios/desafio_08_rubrica.md).

---

## Aprofundamento nos Livros

Os titulos dos livros e caminhos dos PDFs estao centralizados em [REFERENCIAS.md](../REFERENCIAS.md). As tabelas abaixo ainda usam atalhos curtos para economizar espaco.

### Leituras para esta fase

| Topico | Livro | Paginas | O que voce vai aprender |
|---|---|---|---|
| SSO (Single Sign-On) | BBG | p.11-12 | Fluxo completo de SSO com diagramas |
| How to store passwords safely | BBG | p.13-15 | Hashing, salting, bcrypt/scrypt/argon2 |
| How does HTTPS work | BBG | p.16-17 | TLS handshake completo, certificados, chain of trust |
| How to design secure web API access | BBG | p.35-37 | API keys, OAuth, JWT, rate limiting, request signing |
| Gateway Pattern | MSP | Gateway Pattern | API Gateway: auth, routing, rate limiting |
| Service Registry Pattern | MSP | Service Registry | Service discovery dinamico |
| Sidecar Pattern | MSP | Sidecar Pattern | Logging, auth, config como sidecar |
| Service mesh: Gateway, Sidecar e Registry | MSP + SDB | patterns + poster | Como proxies, discovery, routing e policies se combinam em ambientes de microservicos |
| SWIFT payment network | BBG | p.77-79 | Seguranca em rede de pagamentos internacionais |
| Payment security | BBG | p.138 | Tokenizacao, PCI compliance, encryption |
| Fallacy: secure network | SDA | cap 1, p.21 | Por que assumir rede segura e perigoso, security-first mindset e threat modeling |
| Guideline of Isolation: Build It Modularly | SDA | cap 1, p.27 | Modularity como base de seguranca: isolamento de blast radius por design |
| Microservice architecture e isolamento | SDA | cap 7 (livro completo) | Arquitetura modular, service boundaries, isolamento entre servicos |

---

## Livros usados neste modulo

- System Design on AWS
- ByteByteGo - The Big Archive
- Microservices Architecture Design Patterns

---

## Cases reais de uso

### Case 1: Google BeyondCorp e Zero Trust

Fonte oficial:

- [BeyondCorp - A New Approach to Enterprise Security](https://www.beyondcorp.com/)

**Contexto**

BeyondCorp nasceu da necessidade de abandonar a confianca implicita na rede corporativa. Em vez de assumir que estar "dentro da rede" basta, o modelo muda o controle de acesso para usuario, dispositivo, contexto e aplicacao.

**Design**

```mermaid
flowchart LR
    User[Usuario] --> IdP[Identidade]
    Device[Dispositivo] --> Posture[Postura do dispositivo]
    IdP --> Policy[Policy engine]
    Posture --> Policy
    Policy --> Proxy[Access proxy]
    Proxy --> App[Aplicacao interna]
```

**Por que esse design faz sentido**

- reduz dependencia de perimetro/VPN como fronteira principal
- avalia identidade e dispositivo por request
- torna aplicacoes internas acessiveis com controle explicito
- melhora auditoria porque decisoes passam por policy central

**Licao para o dia a dia**

Rede privada nao e permissao. Trate cada chamada como atravessando uma fronteira de confianca: quem e o usuario, qual e o dispositivo, qual recurso, qual contexto e qual evidencia autoriza o acesso?

### Case 2: AWS IAM Roles para EC2 e credenciais temporarias

Fontes oficiais:

- [AWS EC2 User Guide - IAM roles for Amazon EC2](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/iam-roles-for-amazon-ec2.html)
- [AWS IAM User Guide - Use an IAM role for applications running on EC2](https://docs.aws.amazon.com/IAM/latest/UserGuide/roles-usingrole-ec2instance.html)

**Contexto**

Aplicacoes em EC2 precisam chamar APIs AWS sem carregar access keys fixas. IAM Roles para EC2 permitem entregar credenciais temporarias via Instance Metadata Service, com permissao definida por policy e rotacao automatica.

**Design**

```mermaid
flowchart LR
    App[App na EC2] --> IMDS[Instance Metadata Service]
    IMDS --> TempCreds[Credenciais temporarias]
    TempCreds --> AWSAPI[AWS API]
    Policy[IAM Policy] --> TempCreds
    AWSAPI --> Resource[S3 / DynamoDB / etc]
```

**Por que esse design faz sentido**

- evita hardcode de secrets em arquivo, imagem ou repositorio
- reduz impacto de vazamento com credenciais temporarias
- separa identidade da instancia de identidade humana
- permite aplicar least privilege por workload

**Licao para o dia a dia**

Segredo bom e segredo que a aplicacao nao precisa armazenar. Prefira identidade de workload, credenciais temporarias, rotacao automatica e escopo minimo. `.env` com segredo estatico e solucao local, nao design de producao.

## Checklist de Competencia

Antes de avancar para a Fase 9, voce deve saber responder:

- [ ] Qual a diferenca entre autenticacao e autorizacao? Por que validar um sem o outro e insuficiente?
- [ ] Como funciona o fluxo SSO e por que o IdP e uma dependencia critica para SRE?
- [ ] Qual a diferenca entre OAuth 2.0 e OIDC? Quando usar Client Credentials vs Authorization Code?
- [ ] Descreva o TLS handshake e explique por que certificado expirado causa outage
- [ ] Por que JWT com expiracao longa e um risco e quais estrategias de revogacao existem?
- [ ] Cite 3 algoritmos de rate limiting e os trade-offs de cada um
- [ ] Quais os modelos de isolamento multi-tenant e quando cada um e apropriado?
- [ ] Como secrets devem ser gerenciados em producao? Por que `.env` no repositorio e inaceitavel?
- [ ] Como Gateway, Sidecar e Service Registry trabalham juntos para seguranca em microservicos?
- [ ] O que e tokenizacao no contexto de pagamentos e por que PCI compliance importa para SRE?
- [ ] Qual a diferenca entre data plane e control plane em service mesh?
- [ ] Quando service mesh e justificavel e quando ele e complexidade prematura?
- [ ] O que os cases BeyondCorp e IAM Roles ensinam sobre fronteiras de confianca e credenciais temporarias?

Se alguma resposta for vaga, releia a secao correspondente ou consulte os livros referenciados.

---

**Proximo**: [Fase 9 - Observabilidade e Operacao](../fase-09-observabilidade-operacao/README.md) - Observabilidade, monitoramento e diagnostico em producao
