# System Design Essentials: O Minimo que Voce Precisa Saber em 2 Horas

> Aprenda o nucleo de system design sem virar refem de buzzword, decoracao de diagramas ou arquitetura de PowerPoint.

---

## Visao Geral

Este treinamento foi desenhado para um objetivo especifico: **te dar o modelo mental certo para pensar sistemas**.
Nao e um curso enciclopedico. Nao tenta cobrir todos os tipos de banco, todos os algoritmos de cache, nem todos
os padroes de microsservicos. Em 2 horas, isso seria desperdicio.

Aqui, o foco e no que realmente muda a qualidade das suas decisoes:

- Entender requisitos funcionais e nao funcionais
- Fazer estimativas simples antes de desenhar
- Reconhecer os blocos que aparecem em quase todo sistema grande
- Saber quando usar cache, fila, replica, API gateway e rate limiting
- Explicar trade-offs sem cair em resposta generica
- Produzir um desenho inicial defensavel em 15 a 20 minutos

**Tempo estimado**: 2 horas

---

## Base Bibliografica

Este treinamento foi sintetizado a partir dos PDFs em
`/home/aresi/Documentos/livros/livros/system-design-e-arquitetura`, com recorte focado no essencial:

- `fundamentos-basicos/system-design.pdf` - golden rules de cache, CDN, filas, sharding, load balancer, replicas, rate limiting e consistencia
- `fundamentos-basicos/o-que-e-uma-api.pdf` - modelo mental de API como interface entre cliente e backend
- `fundamentos-basicos/padroes-de-arquitetura.pdf` - monolito, microsservicos, orientacao a eventos, camadas e arquitetura hexagonal
- `intermediario/system-design-on-aws.pdf` - comunicacao, consistencia, disponibilidade, confiabilidade, escalabilidade, manutenibilidade, tolerancia a falhas, falacias e trade-offs
- `intermediario/sd-blueprint.pdf` - mapa visual dos blocos classicos: DNS, CDN, API gateway, load balancer, cache, fila, banco, replicas e storage
- `intermediario/microservices-architecture-design-patterns.pdf` - API Gateway, Circuit Breaker, Saga, CQRS e Bulkhead como proximos passos

---

## Filosofia de Ensino

Este modulo segue o padrao dos treinamentos atuais do repositorio, mas com cadencia inspirada em **CS50**:

- **Demo-first**: o curso comeca por um sistema sob pressao, nao por definicoes secas
- **Curiosity gap**: primeiro voce sente o problema, depois aprende o nome e a tecnica
- **Abstracao progressiva**: de um servidor unico ate um desenho distribuido simples
- **Checkpoint Feynman**: se voce nao consegue explicar em linguagem simples, ainda nao entendeu

**Distribuicao do tempo**:

- 35% conceito core
- 65% desenho, estimativa, analise e pratica guiada

---

## Indice

1. [O Problema que Quebra Iniciantes](#1-o-problema-que-quebra-iniciantes)
2. [A Analogia Feynman: Black Friday no Shopping](#2-a-analogia-feynman-black-friday-no-shopping)
3. [O Modelo Mental Correto](#3-o-modelo-mental-correto)
4. [Os 6 Numeros Antes do Desenho](#4-os-6-numeros-antes-do-desenho)
5. [A Arquitetura Minima que Voce Deve Reconhecer](#5-a-arquitetura-minima-que-voce-deve-reconhecer)
6. [Trade-offs que Decidem a Arquitetura](#6-trade-offs-que-decidem-a-arquitetura)
7. [Framework para Responder Qualquer Design](#7-framework-para-responder-qualquer-design)
8. [Treino de 2 Horas](#8-treino-de-2-horas)
9. [Erros Mais Comuns](#9-erros-mais-comuns)
10. [Checkpoint Final](#10-checkpoint-final)

---

## Pre-requisitos

- Saber o basico de HTTP (`GET`, `POST`, request, response)
- Saber o que e banco relacional e cache em alto nivel
- Ter papel, quadro, draw.io ou Excalidraw para desenhar

> Regra pratica: para aprender system design, voce nao precisa comecar por Kubernetes.
> Precisa comecar por carga, gargalo, falha e trade-off.

---

## 1. O Problema que Quebra Iniciantes

> **Pergunta Gatilho:** Seu sistema de venda de ingressos tinha 500 usuarios por hora.
> Hoje, um artista anuncia show e entram 200.000 usuarios em 10 minutos. O que quebra primeiro?

Quase todo iniciante responde errado porque pensa assim:

- "Talvez precise de microsservicos"
- "Talvez precise de Kafka"
- "Talvez precise de um banco NoSQL"

Esse raciocinio esta invertido.

**System design nao comeca com tecnologia.**
System design comeca com 5 perguntas:

1. O que o sistema precisa fazer?
2. O que nao pode falhar?
3. Onde esta a pressao principal: leitura, escrita, CPU, rede ou dados?
4. Qual consistencia e realmente necessaria?
5. O que pode ser processado depois, em background?

Se voce responder isso, a tecnologia quase se escolhe sozinha.

---

## 2. A Analogia Feynman: Black Friday no Shopping

Imagine um shopping em Black Friday.

```text
PESSOAS NA RUA -> entrada -> fila -> vendedores -> caixa -> estoque -> entrega
```

Agora traduza isso para system design:

| Mundo real | Sistema |
|---|---|
| Pessoas chegando | Usuarios e requests |
| Portaria do shopping | DNS / CDN / load balancer |
| Recepcionista organizando fila | API gateway / rate limiter |
| Vendedores atendendo | Servidores de aplicacao |
| Caixa registrando compra | Banco de dados transacional |
| Estoque consultado rapidamente | Cache |
| Senhas para atendimento posterior | Fila / processamento assincrono |
| Camera e painel de controle | Logs, metricas e alertas |

Se todo mundo tentar falar diretamente com o caixa, o shopping trava.

Se produtos populares ja estiverem separados na vitrine, o fluxo anda.

Se pedidos demorados forem enviados para retirada posterior, a fila principal respira.

**Feynman diria:** system design e organizar fluxo e pressao, nao desenhar caixa colorida.

---

## 3. O Modelo Mental Correto

O livro `system-design-on-aws.pdf` destaca os conceitos que sustentam qualquer sistema grande.
Voce nao precisa decorar definicoes formais. Precisa saber a pergunta que cada conceito te obriga a fazer.

| Conceito | Pergunta que voce deve fazer |
|---|---|
| Comunicacao | Isso precisa ser sincrono ou pode ser assincrono? |
| Consistencia | O usuario precisa ver o dado atualizado imediatamente? |
| Disponibilidade | Quanto downtime o negocio aguenta? |
| Confiabilidade | O sistema funciona corretamente de forma repetida? |
| Escalabilidade | O que acontece quando a carga sobe 10x? |
| Manutenibilidade | O time consegue mudar isso sem quebrar o resto? |
| Tolerancia a falhas | O que acontece quando uma parte morre? |

### O mapa mental minimo

```text
Requisito -> Carga -> Gargalo -> Componente -> Falha -> Medicao
```

Se faltar um desses elos, seu desenho fica fraco.

### Regras de ouro que valem quase sempre

Sintese direta do `system-design.pdf`:

- Sistema read-heavy: pense em `cache`
- Latencia global baixa: pense em `cache + CDN`
- Sistema write-heavy ou com tarefas lentas: pense em `fila + processamento async`
- Precisa de transacao forte: pense em `SQL/RDBMS`
- Dado pouco estruturado ou muito flexivel: pense em `NoSQL` ou `object storage`
- Alta disponibilidade: pense em `load balancer + redundancia + replicas`
- Busca complexa: pense em `indice` ou `search engine`
- Protecao e controle de abuso: pense em `rate limiting`

---

## 4. Os 6 Numeros Antes do Desenho

Sem estimativa, arquitetura vira chute.

Antes de desenhar qualquer sistema, anote pelo menos estes 6 numeros:

1. Usuarios ativos por dia ou por mes
2. Pico de requests por segundo
3. Razao leitura/escrita
4. Tamanho medio de request e response
5. Crescimento de armazenamento por dia ou por mes
6. SLO principal de latencia ou disponibilidade

### Mini exemplo

Sistema de ingressos:

- 200.000 usuarios em 10 minutos
- cada usuario faz 5 acoes em media
- 95% das acoes sao leitura
- payload medio de 2 KB

Estimativa rapida:

```text
1.000.000 acoes / 600 segundos = ~1.666 req/s
95% leitura = ~1.582 reads/s
5% escrita = ~84 writes/s
1.666 req/s x 2 KB = ~3,3 MB/s de trafego bruto
```

Isso ja te diz varias coisas:

- o caminho de leitura e o primeiro candidato a cache
- o banco de escrita nao esta tao pressionado quanto o catalogo
- o gargalo pode aparecer antes na aplicacao, no cache ou no banco de leitura
- o desenho precisa considerar pico, nao media diaria

> Ordem de grandeza basta. Nao perca 20 minutos tentando ser perfeito.

---

## 5. A Arquitetura Minima que Voce Deve Reconhecer

Se voce so decorar **um** desenho de referencia, decore este:

```text
Cliente
  |
  v
DNS / CDN
  |
  v
Load Balancer / API Gateway
  |
  v
Servidores de Aplicacao
  | \
  |  \----> Cache
  | 
  +-------> Banco Principal
  |
  +-------> Fila -> Workers -> Banco / Object Storage / Notificacao
  |
  +-------> Logs / Metricas / Traces
```

### O que cada bloco resolve

| Bloco | Funcao | Quando entra |
|---|---|---|
| DNS | Resolve nome e direciona trafego | Quase sempre |
| CDN | Aproxima conteudo estatico do usuario | Assets, paginas, imagens, video |
| Load Balancer | Distribui carga e reduz single point of failure | Mais de uma instancia |
| API Gateway | Autenticacao, roteamento, throttling, observabilidade de borda | APIs publicas ou multiplos servicos |
| Aplicacao | Regras de negocio | Sempre |
| Cache | Responde rapido sem ir ao banco toda hora | Leitura repetida, hot data |
| Banco principal | Estado canonico do sistema | Quase sempre |
| Fila + workers | Tira trabalho lento do caminho critico | Email, processamento, retriable jobs |
| Object Storage | Arquivos grandes, midia, backups | Upload, documentos, imagens |
| Observabilidade | Detecta falhas, gargalos e regressao | Sempre |

### O que voce deve saber decidir

#### Cache

Use quando:

- a mesma informacao e lida muitas vezes
- a leitura pode tolerar pequeno atraso
- o banco esta virando gargalo

Cuidado com:

- invalidacao
- dados stale
- cache stampede

#### Fila

Use quando:

- o usuario nao precisa da resposta final imediatamente
- a tarefa e lenta ou sujeita a retry
- voce quer absorver picos de carga

Cuidado com:

- idempotencia
- ordem de processamento
- mensagens presas ou duplicadas

#### Replica

Use quando:

- a leitura esta muito maior que a escrita
- voce quer reduzir pressao sobre o primario
- disponibilidade de leitura importa

Cuidado com:

- replication lag
- stale reads
- promocao de replica em failover

#### Rate limiting

Use quando:

- voce precisa proteger o sistema contra abuso
- uma pequena minoria pode derrubar todo mundo
- o negocio precisa tratar picos com justica

---

## 6. Trade-offs que Decidem a Arquitetura

Arquitetura boa nao e a que maximiza tudo.
Arquitetura boa e a que escolhe onde perder menos.

| Escolha | Quando tende a fazer sentido | Custo ou efeito colateral |
|---|---|---|
| Sincrono | Resposta imediata e obrigatoria | Mais acoplamento e latencia |
| Assincrono | Resultado pode chegar depois | Mais complexidade operacional |
| Monolito | Time pequeno, dominio simples, fase inicial | Limite de deploy e escala por componente |
| Microsservicos | Times multiplos, dominios claros, escala desigual | Mais rede, mais operacao, mais depuracao |
| SQL | Integridade, transacao, relacoes fortes | Escala de escrita mais sensivel |
| NoSQL | Flexibilidade, escala horizontal, acesso especifico | Menos garantias universais |
| Strong consistency | Dinheiro, estoque, saldo, unicidade critica | Mais latencia e menor disponibilidade sob falha |
| Eventual consistency | Feed, notificacao, analytics, contadores | Usuario pode ver atraso temporario |
| Vertical scaling | Solucao rapida no inicio | Limite fisico e custo crescente |
| Horizontal scaling | Carga imprevisivel e crescimento continuo | Mais coordenacao e distribuicao |

### O trade-off que mais cai

Do `system-design-on-aws.pdf` e do `system-design.pdf`:

- alta disponibilidade e forte consistencia total ao mesmo tempo ficam mais caras e mais dificeis, especialmente sob particionamento
- replicas ajudam disponibilidade e leitura, mas podem introduzir atraso
- cache reduz latencia, mas aumenta risco de desatualizacao
- processamento async aumenta throughput, mas complica rastreabilidade

Se voce souber dizer isso com clareza, ja esta acima da media.

---

## 7. Framework para Responder Qualquer Design

Use este roteiro sempre.

### Passo 1: Clarifique o problema

Pergunte:

- Quais funcoes sao obrigatorias?
- Qual o pico de trafego?
- O sistema e mais leitura ou mais escrita?
- Qual dado precisa de consistencia forte?
- Qual o SLO: latencia, disponibilidade ou ambos?
- Ha requisito geografico?

### Passo 2: Estime rapido

Calcule:

- req/s medio e de pico
- leitura vs escrita
- armazenamento
- banda aproximada

### Passo 3: Desenhe o caminho feliz minimo

Nao comece por 12 servicos.
Comece pelo fluxo principal:

```text
cliente -> API -> aplicacao -> banco
```

### Passo 4: Ache o gargalo dominante

Normalmente e um destes:

- leitura repetida
- escrita concorrente
- computacao lenta
- assets pesados
- dependencia externa
- fan-out de notificacao

### Passo 5: Adicione apenas o componente que resolve o gargalo

Exemplos:

- leitura repetida -> cache
- upload grande -> object storage
- tarefa lenta -> fila + worker
- pico de acesso -> load balancer + horizontal scaling
- abuso -> rate limiter
- leitura global -> CDN

### Passo 6: Pense em falha

Responda:

- e se um servidor cair?
- e se o banco atrasar?
- e se a fila duplicar mensagem?
- e se a API externa ficar indisponivel?

### Passo 7: Feche com trade-offs

Nao termine com "e isso".
Termine com:

- o que voce priorizou
- o que ficou simplificado
- o que seria o proximo passo se a carga dobrar

---

## 8. Treino de 2 Horas

### Agenda

| Bloco | Tempo | Objetivo |
|---|---|---|
| Problema e curiosity gap | 10 min | Sentir onde o sistema quebra |
| Conceitos core | 20 min | Fixar o vocabulario minimo |
| Estimativa rapida | 15 min | Tirar o desenho do campo da opiniao |
| Blocos essenciais | 20 min | Reconhecer cache, fila, replica, gateway, banco |
| Trade-offs | 15 min | Saber justificar escolhas |
| Lab guiado | 30 min | Desenhar um sistema completo simples |
| Desafio final | 5 min | Refinar com nova restricao |
| Checkpoint Feynman | 5 min | Ver se entendeu de verdade |

### Lab Guiado: Flash Sale de Ingressos

**Cenario**

Voce precisa desenhar uma plataforma de venda de ingressos para uma abertura de vendas:

- 200.000 usuarios tentando comprar em 10 minutos
- catalogo de eventos e assentos e muito lido
- pagamento nao pode cobrar em duplicidade
- email e notificacao podem atrasar alguns segundos
- sistema precisa aguentar pico sem derrubar tudo

### Passo 1: Requisitos

Funcionais:

- listar eventos
- visualizar disponibilidade
- reservar ingresso
- pagar
- receber confirmacao

Nao funcionais:

- alta disponibilidade na abertura
- baixa latencia para navegacao
- consistencia forte em cobranca e reserva final
- tolerancia a pico

### Passo 2: Estimativa minima

Use o exemplo da secao 4 como base:

- ~1.666 req/s no pico
- maioria esmagadora de leitura
- escrita sensivel na etapa de reserva e pagamento

### Passo 3: Desenho inicial

```text
Cliente
  |
  v
CDN
  |
  v
API Gateway + Rate Limit
  |
  v
App Servers
  | \
  |  \----> Cache de catalogo / disponibilidade agregada
  |
  +-------> Banco SQL primario
  |
  +-------> Fila de confirmacao -> Workers -> Email / Notificacao
```

### Passo 4: Onde cada decisao entra

- `CDN`: assets e paginas mais estaticas
- `Rate limiting`: evita burst destrutivo e bots simples
- `Cache`: evento, catalogo, metadata, respostas de leitura quentes
- `SQL`: reserva e pagamento exigem integridade
- `Fila`: email, recibo, confirmacao e tarefas nao criticas para a resposta imediata

### Passo 5: O que NAO pode ficar eventual

- cobranca
- confirmacao final da compra
- decremento definitivo de inventario

### Passo 6: O que PODE ficar eventual

- email de confirmacao
- analytics
- contador publico de visualizacoes
- sugestoes e recomendacoes

### Passo 7: Refino importante

Se varios usuarios tentarem o mesmo assento ao mesmo tempo, voce precisa controlar concorrencia.

Opcoes:

- lock pessimista curto no banco
- reserva temporaria com expiracao
- idempotency key no pagamento

### Desafio de 5 minutos

Agora adicione uma nova restricao:

> 30% do trafego vem de bots tentando comprar em massa.

O que voce muda?

Resposta esperada:

- endurecer `rate limiting`
- adicionar fila virtual ou token bucket
- reforcar autenticacao e deteccao de abuso
- proteger o caminho critico antes do banco

---

## 9. Erros Mais Comuns

- Comecar falando de tecnologia antes de falar de requisito
- Sugerir microsservicos quando um monolito bem desenhado resolveria
- Ignorar estimativa e falar apenas em termos vagos
- Colocar tudo no caminho sincrono
- Usar cache sem explicar invalidacao
- Falar em replicas sem citar lag
- Confundir disponibilidade com confiabilidade
- Ignorar observabilidade, idempotencia e rate limiting
- Citar produto especifico antes de citar a funcao do componente

> Boa resposta de system design normalmente e simples na primeira camada e sofisticada so onde a pressao exige.

---

## 10. Checkpoint Final

Se voce conseguir responder estas perguntas sem consultar nada, o treinamento cumpriu o papel:

1. Quando voce escolhe sincrono e quando escolhe assincrono?
2. Qual a diferenca pratica entre disponibilidade e confiabilidade?
3. Em um sistema read-heavy, qual o primeiro componente que voce considera e por que?
4. O que replicas resolvem e que problema novo elas introduzem?
5. Quais partes de um e-commerce precisam de consistencia forte?
6. Por que estimativa simples vem antes do desenho?
7. Quando um monolito ainda e a melhor escolha?

### Teste Feynman

Explique isto em 5 frases, como se fosse para um engenheiro junior:

> "Por que cache, fila e banco principal nao sao a mesma coisa, e como cada um protege o sistema sob carga?"

Se travar, volte nas secoes 3, 5 e 6.

---

## Proximo Passo

Se este modulo ficou claro, o proximo salto natural no repositorio e:

- [`treinamentos/cloud/aws/system-design/`](../aws/system-design/) para aprofundar fundamentos com labs e mapeamento para AWS

---

> "Boa arquitetura nao e adivinhar o futuro. E deixar claro onde o sistema dobra, onde ele quebra e como ele se recupera."
