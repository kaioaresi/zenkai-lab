# Fase 8: A Fronteira

> **Pergunta Gatilho:** Se sua API esta no ar, escalando bem, e respondendo em 80ms, mas qualquer cliente pode chamar endpoints administrativos, roubar sessao ou derrubar o sistema com abuso de requests, voce realmente projetou um sistema pronto para producao?

---

## A Analogia Feynman: O Condominio

Imagine um condominio com portaria, chaves, crachas e apartamentos.

- **Autenticacao** e a portaria perguntando: "Quem e voce?"
- **Autorizacao** e a portaria decidindo: "Voce pode entrar onde?"
- **Rate limiting** e impedir que 1 morador monopolize o elevador
- **Multi-tenancy** e garantir que um apartamento nunca consiga abrir a porta do outro
- **Segredos e chaves** sao exatamente isso: as chaves do predio

```
PREDIO SEGURO

Visitante ---> [Portaria] ---> [Hall] ---> [Apartamento correto]
                  |               |
                  |               +--> Nao entra em andares proibidos
                  |
                  +--> Verifica identidade
                  +--> Verifica permissao
                  +--> Limita abuso

PREDIO INSEGURO

Visitante ---> [Porta aberta] ---> [Qualquer andar] ---> [Caos]
```

**Feynman diria:** *"Se voce nao consegue explicar quem entra, por onde entra e por que pode entrar, voce nao tem arquitetura; voce tem sorte."*

---

## Conceito Core: Seguranca Arquitetural

Seguranca em system design nao e "adicionar JWT no final". E desenhar o sistema com
**fronteiras de confianca**, **identidade**, **isolamento** e **controle de abuso** desde o inicio.

### 1. Autenticacao vs Autorizacao

```
AUTENTICACAO = "Quem e voce?"
AUTORIZACAO  = "O que voce pode fazer?"
```

| Conceito | Pergunta | Exemplo |
|---|---|---|
| Autenticacao | Quem esta chamando? | Usuario logado via senha/OAuth |
| Autorizacao | O que ele pode acessar? | Admin pode alterar preco, cliente nao |

**Erros comuns:**
- Validar login e esquecer permissao
- Confiar em `user_id` vindo do cliente
- Misturar papel (role) com identidade

### 2. Sessao, JWT e Tokens

#### Cookie de sessao

- Estado mantido no servidor
- Facil de revogar
- Bom para apps web tradicionais

#### JWT

- Estado carregado no token
- Escala bem para APIs
- Mais dificil de revogar se o tempo de vida for alto

**Regra pratica:**
- Sessao server-side para fluxos mais controlados
- JWT curto + refresh token quando precisar de APIs distribuidas

### 3. OAuth, OIDC e SSO

Quando o sistema cresce, identidade raramente fica isolada.

- **OAuth 2.0**: delegacao de acesso
- **OIDC**: identidade sobre OAuth
- **SSO**: um login para multiplos sistemas

Use isso quando:
- voce integra com Google/Microsoft/empresa
- ha multiplos frontends e backends
- o time nao quer reinventar login

### 4. Service-to-Service Auth

Nao basta proteger a borda. Um servico tambem precisa provar quem e para outro.

Padroes comuns:
- mTLS entre servicos
- token assinado por um identity provider interno
- IAM roles / service accounts

**Anti-pattern:** confiar que "esta dentro da VPC, entao pode".

### 5. Rate Limiting e Protecao contra Abuso

Alta disponibilidade sem controle de abuso vira negação de servico self-service.

Estrategias:
- token bucket
- fixed window
- sliding window
- limites por IP, usuario, tenant ou API key

Quando aplicar:
- login
- reset de senha
- checkout
- endpoints publicos
- APIs multi-tenant

### 6. Multi-Tenancy e Isolamento

Em Staff level, a pergunta nao e so "suporta varios clientes?".
E: **um tenant pode vazar dado, impactar performance ou elevar privilegio de outro?**

Modelos:

| Modelo | Como funciona | Vantagem | Risco |
|---|---|---|---|
| DB por tenant | Cada cliente tem seu proprio banco | Isolamento maximo | Custo e operacao altos |
| Schema por tenant | Mesmo banco, schemas separados | Bom equilibrio | Complexidade operacional |
| Tabelas compartilhadas | Mesmo schema com `tenant_id` | Mais barato e simples | Maior risco de vazamento/logica errada |

**Regra:** quanto menor o isolamento, maior precisa ser sua disciplina de autorizacao, filtros e observabilidade.

### 7. Segredos e Criptografia

Segredo em `.env` compartilhado por todos os servicos nao e arquitetura.

Minimos obrigatorios:
- TLS em transito
- senhas com hash forte
- secrets manager / parameter store
- rotacao de credenciais
- criptografia em repouso para dados sensiveis

### 8. Trust Boundaries

Todo sistema tem fronteiras:

```
Internet
   |
[WAF / CDN / API Gateway]
   |
[App]
   |
[Servicos internos]
   |
[Dados e segredos]
```

Cada seta e um ponto de ataque, abuso ou vazamento.
Cada transicao precisa responder:

1. Quem pode entrar?
2. Como a identidade e validada?
3. O que essa identidade pode fazer?
4. Como o abuso e limitado?
5. O que acontece se esse componente for comprometido?

---

## Perguntas que um Staff Engineer precisa responder

- Quem autentica usuario, e onde essa decisao vive?
- Como um servico prova sua identidade para outro?
- Como revogar acesso?
- Como impedir escalacao horizontal de abuso?
- Como garantir que tenant A nunca leia dados do tenant B?
- O que muda se o painel admin for comprometido?
- Qual e o blast radius de uma credencial vazada?

Se a arquitetura nao responde isso, ela ainda nao esta pronta.

---

## Mapeamento AWS

| Problema | Servico AWS | Papel |
|---|---|---|
| Autenticacao de usuario | Cognito | Login, federacao, tokens |
| Autorizacao na borda | API Gateway Authorizer / ALB auth | Valida identidade antes da app |
| Protecao web | AWS WAF | Bloqueia abuso e trafego malicioso |
| Secrets | Secrets Manager / SSM Parameter Store | Guarda e rotaciona credenciais |
| Criptografia | KMS | Gerencia chaves |
| Service identity | IAM Roles | Permissao entre servicos AWS |
| Isolamento de rede | VPC / Security Groups | Segmenta trafego |
| Auditoria | CloudTrail / CloudWatch | Registra acesso e eventos |

---

## Exercicio de Design: Fechando a Fronteira do ZenShop

Pegue o e-commerce do desafio final e acrescente:

1. Login de cliente e de admin com papeis diferentes
2. Middleware de autorizacao para operacoes administrativas
3. Rate limiting em `/login`, `/checkout` e `/admin/*`
4. `tenant_id` explicito em todos os dados de negocio
5. Documento de trust boundaries
6. Tabela de secrets e sua origem

### Entrega esperada

Crie um documento respondendo:

```markdown
| Superficie | Risco | Controle | Trade-off |
|---|---|---|---|
| /login | Brute force | Rate limiting + captcha | Mais friccao para usuario |
| /admin/precos | Escalacao de privilegio | RBAC + auditoria | Mais logica de autorizacao |
| Redis | Vazamento de sessao | TTL + rede privada + auth | Mais complexidade operacional |
| DB compartilhado | Vazamento entre tenants | tenant_id + policy + testes | Mais rigor na camada de acesso |
```

---

## Checklist de Entrevista

Antes de encerrar qualquer design, responda em voz alta:

1. Quem e o ator principal: usuario, admin, servico ou parceiro externo?
2. Como ele autentica?
3. Como o sistema autoriza a acao?
4. Onde o rate limiting entra?
5. Onde existe risco de vazamento entre tenants?
6. Como segredos e credenciais sao gerenciados?

---

## Referencias para esta fase

Base usada para preencher esta lacuna do curso:

- `system-design-on-aws.pdf`
- `bytebytego-the-big-archive.pdf`
- `microservices-architecture-design-patterns.pdf`

Temas especialmente uteis nesses materiais:
- secure web API access
- SSO, HTTPS e password storage
- gateway pattern
- sidecar
- circuit breaker

---

## Reflexao Final

> "Sistema seguro" nao significa "sistema impossivel de atacar".
> Significa sistema com fronteiras claras, identidade verificavel,
> isolamento defensavel e blast radius controlado.
