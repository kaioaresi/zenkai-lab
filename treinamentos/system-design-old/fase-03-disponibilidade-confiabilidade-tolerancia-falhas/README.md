# Fase 3: Disponibilidade, Confiabilidade e Tolerancia a Falhas

> Se voce nao projetou para falha, voce projetou para falhar. Em producao, a pergunta nunca e
> "se" algo vai quebrar -- e "quando", e o quanto do sistema vai junto.

---

## Menu da fase

Use este menu como mapa de navegacao. A ordem segue a progressao do treinamento: primeiro capacidade de sobreviver a falhas, depois deteccao, contencao e resiliencia entre datacenters.

| Bloco | Topicos |
|---|---|
| **Contexto** | [O que voce vai aprender](#o-que-voce-vai-aprender) · [Por que isso importa para SRE/Platform](#por-que-isso-importa-para-sreplatform) · [Como ler esta fase](#como-ler-esta-fase) · [Como esta fase se organiza](#como-esta-fase-se-organiza) · [Zenkai Level Zero](#zenkai-level-zero-o-vocabulario-minimo) |
| **Parte 1 - Mantendo o Sistema de Pe** | [Redundancia](#redundancia) · [O que redundancia resolve](#o-que-redundancia-resolve-e-o-que-nao-resolve) · [Tipos de redundancia](#tipos-de-redundancia) · [Redundancia em camadas](#redundancia-em-camadas) · [Disponibilidade em serie vs paralelo](#disponibilidade-em-serie-vs-paralelo) · [Case AWS EBS](#case-real-aws-ebs-e-redundancia-entre-azs-2011) |
| **Failover** | [Failover](#failover) · [Metricas de failover](#metricas-de-failover) · [Modos de failover](#modos-de-failover) · [Como escolher o modo](#como-escolher-o-modo) · [A decisao correta antes do mecanismo](#a-decisao-correta-antes-do-mecanismo) · [Failover automatico vs manual](#failover-automatico-vs-manual) · [STONITH](#stonith-shoot-the-other-node-in-the-head) · [Case real GitLab.com](#case-real-gitlabcom-database-outage-2017) |
| **Autoridade e consenso** | [Leader Election](#leader-election) · [Onde leader election aparece](#onde-leader-election-aparece-no-dia-a-dia) · [Como funciona](#como-funciona) · [Raft, Paxos e ZooKeeper](#protocolos-de-consenso-raft-paxos-e-zookeeper) · [Exemplos reais](#exemplos-reais) · [Kafka Controller](#kafka-controller-caso-pratico) · [Case Kubernetes](#case-real-kubernetes-controllers-e-leader-election) |
| **Parte 2 - Detectando e Contendo a Falha** | [Health Checks](#health-checks) · [Tipos](#tipos) · [Armadilhas comuns](#armadilhas-comuns) · [Modelo mental correto](#modelo-mental-correto) · [Progressao correta de health check](#progressao-correta-de-health-check) · [Case Google SRE](#case-real-google-sre-e-health-checks-em-cascata) |
| **Contencao local** | [Circuit Breaker](#circuit-breaker) · [Os tres estados](#os-tres-estados) · [Configuracao tipica](#configuracao-tipica) · [Fallback](#fallback) · [Circuit breaker nao substitui timeout](#circuit-breaker-nao-substitui-timeout) · [Quando nao usar fallback](#quando-nao-usar-fallback) · [Case Netflix Hystrix](#case-real-netflix-hystrix-e-circuit-breaker) · [Bulkhead](#bulkhead) · [Tipos de isolamento](#tipos-de-isolamento) · [Circuit breaker vs bulkhead](#circuit-breaker-vs-bulkhead) · [Case Hystrix bulkhead](#case-real-hystrix-thread-pool-isolation) |
| **Blast radius** | [Blast Radius](#blast-radius) · [Estrategias de contencao](#estrategias-de-contencao) · [Cell-based architecture](#cell-based-architecture) · [Escada de maturidade](#escada-de-maturidade-de-blast-radius) · [Case AWS Route 53](#case-real-aws-route-53-e-shuffle-sharding) |
| **Parte 3 - Multiplos Datacenters** | [Cross-Datacenter Replication](#cross-datacenter-replication) · [Modelos de replicacao](#modelos-de-replicacao) · [Kafka Cross-Cluster Mirroring](#kafka-cross-cluster-mirroring) · [ISR e min.insync.replicas](#isr-e-mininsyncreplicas) · [Case GitHub multi-DC](#case-real-github-e-particionamento-entre-datacenters-2018) |
| **Sintese e pratica** | [Tabela de Trade-offs](#tabela-de-trade-offs) · [Anti-patterns](#anti-patterns) · [Labs](#labs) · [Como rodar](#como-rodar) · [O que observar](#o-que-observar) · [Modelo de Diagnostico](#modelo-de-diagnostico-falha-parcial-e-health-check-enganoso) · [Desafio da fase](#desafio-da-fase) |
| **Aprofundamento** | [Aprofundamento nos Livros](#aprofundamento-nos-livros) · [Leituras para esta fase](#leituras-para-esta-fase) · [Livros usados neste modulo](#livros-usados-neste-modulo) · [Cases reais de uso](#cases-reais-de-uso) · [Case Netflix Hystrix](#case-1-netflix-hystrix-e-isolamento-de-dependencias) · [Case AWS Route 53](#case-2-aws-route-53-e-shuffle-sharding-para-reduzir-blast-radius) · [Checklist de Competencia](#checklist-de-competencia) |

---

## O que voce vai aprender

Nesta fase, voce vai construir um modelo incremental de resiliencia. A ordem importa:

| Degrau | Pergunta que ele responde | Conceitos |
|---|---|---|
| 1. Falhas acontecem | O que pode quebrar e como isso aparece para o usuario? | failure modes, falha parcial, SPOF |
| 2. Capacidade sobrevive | Se uma instancia cai, existe outra capaz de atender? | redundancia, active-passive, active-active, N+1 |
| 3. Trafego muda de lugar | Como o sistema para de enviar carga para o componente ruim? | health checks, failover, RTO, RPO, MTTR |
| 4. Autoridade nao duplica | Quem pode assumir sem criar dois primarios? | leader election, quorum, fencing, STONITH |
| 5. Falha nao se espalha | Como impedir que lentidao em uma dependencia derrube tudo? | timeout, circuit breaker, bulkhead, blast radius |
| 6. Regiao inteira pode falhar | Como manter servico quando um datacenter ou regiao falha? | cross-datacenter replication, ISR, `min.insync.replicas` |

O objetivo nao e decorar nomes. E saber olhar para uma arquitetura e responder:
**quando algo falhar, quem detecta, quem assume, o que fica indisponivel e quanto dado pode ser perdido?**

## Por que isso importa para SRE/Platform

Disponibilidade e tolerancia a falhas sao o nucleo do trabalho de SRE. Tudo que voce opera vai falhar em algum momento -- disco, rede, processo, datacenter inteiro. O que separa um sistema maduro de um fragil e a resposta a essa falha:

- **Redundancia mal planejada**: voce paga por 3 replicas mas o failover nunca foi testado. Quando o primario cai, o secundario tambem nao assume porque o health check nao detectou a falha.
- **Blast radius sem contencao**: um bug em um unico servico derruba toda a plataforma porque nao ha isolamento. Um timeout em uma dependencia externa trava todas as threads e o sistema inteiro para.
- **Failover manual**: voce precisa de intervencao humana as 3h da manha para promover uma replica. O MTTR sobe de segundos para minutos (ou horas).
- **Cross-datacenter sem teste**: voce replica dados entre regioes mas nunca validou se o failover regional funciona. Quando precisa, descobre que o RPO era maior do que imaginava.

A maioria dos incidentes graves em producao nao e causada por falha de um componente -- e causada pela **propagacao descontrolada** dessa falha. Esta fase te ensina a construir o escudo.

---

## Como ler esta fase

Esta fase rende mais se voce acompanhar tres perguntas, nesta ordem:

1. Como manter capacidade de resposta quando um componente falha?
2. Como garantir que a troca de lider ou de primario nao corrompa o estado?
3. Como limitar o raio da falha antes que ela se espalhe para o resto da plataforma?

Se for sua primeira leitura, foque primeiro em `redundancia`, `failover`, `leader election`, `circuit breaker` e `blast radius`. Os detalhes de replicacao entre datacenters servem melhor como consolidacao no final.

---

## Como esta fase se organiza

Esta fase combina dois blocos que, em muitos cursos, aparecem separados:

1. **resiliencia local**
timeouts, circuit breaker, bulkhead, health checks, failover e blast radius.

2. **coordenacao distribuida**
leader election, quorum, fencing, ISR e `min.insync.replicas`.

O motivo para juntar os dois aqui e simples: um sistema altamente disponivel nao depende apenas de ter replicas; depende tambem de saber **quem pode assumir autoridade sem corromper estado** quando a falha acontece.

### Zenkai Level Zero: o vocabulario minimo

Antes de entrar nos padroes, fixe cinco ideias:

| Conceito | Definicao simples | Por que importa |
|---|---|---|
| **Falha parcial** | Uma parte do sistema falha enquanto o resto continua respondendo | E a falha mais perigosa, porque o sistema parece vivo mas produz erro, lentidao ou dado incompleto |
| **SPOF** | Single Point of Failure: um componente unico cuja falha derruba o caminho inteiro | Replica na aplicacao nao resolve se banco, DNS, fila ou storage continuam unicos |
| **Degradacao** | O sistema continua operando com capacidade ou funcionalidade reduzida | Melhor perder recomendacao, avatar ou relatorio do que derrubar checkout |
| **Propagacao** | Uma falha local consome recursos de outros componentes e vira falha global | Timeouts longos, retries agressivos e pools compartilhados amplificam incidentes |
| **Autoridade** | O direito de aceitar escrita, coordenar estado ou decidir roteamento | Sem autoridade unica, failover pode virar split brain |

Leia todos os padroes desta fase como respostas a uma dessas perguntas:

```text
1. Tenho copia suficiente?                 -> redundancia
2. Sei que a copia atual esta ruim?        -> health check
3. Consigo mover trafego com seguranca?    -> failover
4. Sei quem pode virar primario?           -> leader election + quorum
5. O antigo primario foi isolado?          -> fencing / STONITH
6. A falha ficou contida?                  -> circuit breaker + bulkhead + blast radius
```

---

## Parte 1 - Mantendo o Sistema de Pe

## Redundancia

Redundancia e ter **componentes duplicados** prontos para assumir quando o primario falha. Parece simples, mas a implementacao tem nuances criticas.

O conceito existe porque disponibilidade nao nasce de um componente "muito confiavel"; nasce da capacidade do sistema continuar servindo quando um componente inevitavelmente falha. Um servidor com 99.9% de disponibilidade ainda pode cair. Dois servidores independentes, atras de um mecanismo que sabe escolher o saudavel, reduzem muito a chance de indisponibilidade total.

Mas redundancia so e real quando as copias sao **independentes o suficiente**. Tres instancias na mesma maquina, no mesmo volume, atras do mesmo load balancer unico ou dependentes do mesmo banco unico nao eliminam o ponto de falha principal.

```mermaid
flowchart TD
    User[Usuario] --> LB[Load balancer]
    HC[Health check] --> LB

    LB --> App1[App 1 saudavel]
    LB --> App2[App 2 saudavel]
    LB -. remove do pool .-> App3[App 3 com falha]

    App1 --> DBPrimary[(Banco primario)]
    App2 --> DBPrimary
    App3 -. falha .-> DBPrimary

    DBPrimary --> Replica[(Replica pronta)]
    DBPrimary -. falha detectada .-> Failover[Failover]
    Failover --> Replica

    App3 --> Blast[Blast radius limitado]
    Blast -->|sem isolamento| Global[Sistema inteiro afetado]
    Blast -->|com health check + failover| Local[Apenas capacidade reduzida]
```

### O que redundancia resolve e o que nao resolve

| Resolve | Nao resolve sozinha |
|---|---|
| Falha de instancia individual | Deteccao de instancia ruim |
| Manutencao sem downtime total | Promocao segura de primario |
| Capacidade degradada em vez de zero capacidade | Split brain |
| Tolerancia a falha de hardware/processo | Dependencia compartilhada como banco, DNS ou fila unica |

Por isso redundancia sempre vem acompanhada de health check, failover e isolamento de estado.

### Tipos de redundancia

| Tipo | Como funciona | Exemplo | Trade-off |
|---|---|---|---|
| **Active-passive** | Primario processa, secundario espera em standby | RDS Multi-AZ, Redis Sentinel | Recurso ocioso, failover tem gap |
| **Active-active** | Todos processam simultaneamente | Cluster de app servers atras de LB, DynamoDB Global Tables | Sem recurso ocioso, mas exige consistencia entre nos |
| **N+1** | N nos necessarios + 1 extra para absorver falha | Auto Scaling Group com 4 instancias onde 3 aguentam a carga | Equilibrio entre custo e resiliencia |
| **N+2** | N nos necessarios + 2 extras | Clusters criticos que precisam sobreviver a falha + manutencao simultanea | Mais caro, necessario para sistemas criticos |

### Redundancia em camadas

Redundancia precisa existir em **todas** as camadas do sistema, nao so na aplicacao:

```
DNS (Route 53 health checks + failover routing)
  |
Load Balancer (multi-AZ, cross-zone balancing)
  |
App Servers (N+1 instancias em multiplas AZs)
  |
Cache (Redis cluster com replicas, ou ElastiCache multi-AZ)
  |
Database (replicas sincronas em AZs, async entre regioes)
  |
Storage (S3 cross-region replication, EBS snapshots)
```

Se voce tem redundancia na aplicacao mas um unico banco sem replica, o banco e seu **single point of failure**. A disponibilidade do sistema e limitada pelo componente menos redundante.

### Disponibilidade em serie vs paralelo

**Em serie** (componentes dependentes): a disponibilidade total **cai**.

```
A_total = A1 x A2 x A3
        = 0.999 x 0.999 x 0.999
        = 0.997 (99.7%)
```

**Em paralelo** (componentes redundantes): a disponibilidade **sobe**.

```
A_total = 1 - (1 - A1) x (1 - A2)
        = 1 - (0.001 x 0.001)
        = 0.999999 (99.9999%)
```

Isso explica por que redundancia funciona: dois componentes de 99.9% em paralelo dao 99.9999%. Mas lembre: redundancia em paralelo numa camada nao ajuda se outra camada esta em serie sem redundancia.

### Case real: AWS EBS e redundancia entre AZs (2011)

Em abril de 2011, uma falha no Amazon EBS na regiao US-East afetou volumes e instancias que dependiam daquela infraestrutura. Muitos sistemas descobriram, durante o incidente, que "rodar na nuvem" nao era o mesmo que ter redundancia efetiva entre zonas, dependencias e modos de recuperacao.

Referencia: [AWS - Summary of the Amazon EC2 and Amazon RDS Service Disruption in the US East Region](https://aws.amazon.com/message/65648/)

| Conceito aprendido | Como aparece no incidente |
|---|---|
| **Redundancia em camadas** | Ter multiplas instancias nao bastava se storage, banco ou plano de recuperacao continuavam acoplados ao mesmo ponto de falha |
| **Independencia real** | Replicas precisam estar distribuidas em dominios de falha diferentes, nao apenas duplicadas logicamente |
| **Disponibilidade em serie** | Um componente compartilhado com baixa disponibilidade limita o sistema inteiro |
| **Teste de recuperacao** | Arquiteturas que nunca tinham exercitado perda de zona ou restore sofreram mais para voltar |

Licoes praticas:

- desenhe redundancia por dominio de falha: processo, maquina, rack, AZ, regiao e provider quando fizer sentido;
- valide se cada camada critica tem alternativa real: app, load balancer, banco, storage, fila, DNS e segredos;
- nao assuma que replica e independente sem provar onde ela roda e de quais dependencias compartilha;
- teste perda de AZ e indisponibilidade de storage como cenario operacional, nao como teoria.

---

## Failover

Failover e o mecanismo de **troca automatica** do componente com falha para o componente redundante. Sem failover, redundancia e desperdicio de dinheiro.

Pense em failover como a ponte entre "tenho uma copia" e "o usuario continua sendo atendido". A copia so ajuda se o sistema souber:

1. detectar que o primario nao deve receber trafego;
2. escolher uma alternativa saudavel;
3. redirecionar requests ou promover uma replica;
4. impedir que o primario antigo volte aceitando escrita sem coordenacao.

O ponto central: failover e um processo operacional, nao apenas uma configuracao. Ele precisa ser testado, medido e ensaiado.

### Metricas de failover

Metricas de failover existem para transformar "o sistema precisa ser resiliente" em contrato operacional. Sem numero, a discussao vira opiniao: um time acha que 30 minutos fora e aceitavel, outro assume que sao 30 segundos. Durante incidente, essa ambiguidade custa caro.

O problema que elas resolvem e separar quatro perguntas diferentes:

1. **quanto tempo posso ficar fora?**
2. **quanto dado posso perder?**
3. **quanto tempo levo para perceber a falha?**
4. **quanto tempo levo para voltar a operar depois de perceber?**

| Metrica | Problema que resolve | Como usar | Ponto de atencao |
|---|---|---|---|
| **RTO (Recovery Time Objective)** | Define o tempo maximo aceitavel de indisponibilidade | Use para decidir se precisa de failover automatico, standby quente ou restauracao manual | RTO nao e promessa se nunca foi testado em game day |
| **RPO (Recovery Point Objective)** | Define a perda maxima aceitavel de dados | Use para escolher replicacao sincrona, assincrona, quorum ou backup/restore | RPO baixo aumenta custo, latencia e complexidade de escrita |
| **MTTD (Mean Time To Detect)** | Mede quanto tempo o sistema demora para detectar a falha | Use para calibrar health checks, thresholds e alertas | MTTD baixo demais pode gerar falso positivo e failover desnecessario |
| **MTTR (Mean Time To Recovery)** | Mede o tempo real ate o servico recuperar | Use para validar runbook, automacao, rollback e capacidade de operacao | MTTR inclui deteccao, decisao, execucao e verificacao; nao conte so o tempo de promocao |

Exemplo: se o negocio exige **RTO de 2 minutos** e o health check demora 90 segundos para detectar a falha, sobram apenas 30 segundos para promover replica, redirecionar trafego e validar recuperacao. Esse desenho provavelmente esta apertado demais. A metrica revela o problema antes do incidente.

Use metricas de failover quando:

- o sistema tem SLO/SLA explicito;
- ha dados persistentes, fila, cache critico ou estado de sessao;
- a falha de um componente pode afetar receita, seguranca ou operacao;
- existe dependencia entre times, por exemplo aplicacao, banco, DNS e plataforma.

Nao complique com metricas sofisticadas quando:

- o servico e experimental e pode ficar fora sem impacto real;
- o estado e descartavel e a recuperacao e simplesmente recriar a instancia;
- o custo de instrumentar e ensaiar failover e maior que o dano de uma queda curta.

**Dica pratica**: sempre decomponha o RTO em etapas observaveis:

```text
RTO real = tempo de deteccao + tempo de decisao + tempo de promocao + tempo de roteamento + tempo de validacao
```

Se voce nao mede cada etapa, nao sabe onde o failover realmente esta lento.

### Modos de failover

Modos de failover respondem a uma pergunta economica e tecnica: **quanto recurso deixo pronto antes da falha acontecer?** Quanto mais pronto, menor o RTO. Quanto menos pronto, menor o custo normal e maior o trabalho durante o incidente.

| Modo | O que fica pronto | Problema que resolve | RTO tipico | RPO tipico | Quando usar | Quando evitar |
|---|---|---|---|---|---|---|
| **Hot standby** | Replica pronta, atualizada e capaz de assumir quase imediatamente | Minimiza indisponibilidade em workloads criticos | Segundos | Zero ou quase zero | Banco primario, checkout, pagamentos, controle operacional critico | Quando o custo de capacidade duplicada e replicacao forte nao se justifica |
| **Warm standby** | Ambiente parcialmente ativo, com dados replicados e capacidade menor | Equilibra custo e recuperacao razoavelmente rapida | Minutos | Segundos a minutos | Sistemas importantes que toleram degradacao curta | Quando qualquer perda de dado ou demora de promocao e inaceitavel |
| **Cold standby** | Infra, backup ou imagem existem, mas nada esta pronto para assumir imediatamente | Reduz custo para sistemas com baixa criticidade | Horas | Variavel | Ambientes internos, relatorios, sistemas secundarios, DR basico | Em path de usuario, receita, seguranca ou operacao 24x7 |
| **Pilot light** | O minimo vital fica ligado: rede, banco replicado, configs, segredos e automacao | Permite DR cross-region sem manter tudo duplicado | Minutos a horas | Depende da replicacao | Recuperacao regional com custo controlado | Quando a automacao de scale-up, DNS e validacao nao foi ensaiada |

Uma forma simples de visualizar:

```text
Hot standby   = tudo pronto, caro, recupera rapido
Warm standby  = quase pronto, custo medio, recupera em minutos
Cold standby  = quase nada pronto, barato, recupera devagar
Pilot light   = nucleo pronto, escala sob demanda, bom para DR regional
```

#### Dicas de escolha

- Comece pelo **dano de negocio**, nao pela tecnologia. Se 5 minutos fora custam pouco, hot standby pode ser exagero.
- Trate **RPO zero** como decisao cara. Replicacao sincrona pode aumentar latencia, reduzir throughput e travar escrita quando uma replica fica indisponivel.
- Diferencie failover de **roteamento stateless** e failover de **autoridade stateful**. Mover trafego HTTP entre replicas e mais simples que promover um banco primario.
- Para workloads stateful, defina antes quem pode aceitar escrita, como a promocao acontece e como o primario antigo sera isolado.
- Ensaiar failover em pre-producao nao basta. Tambem faca game days controlados em producao ou em ambiente que represente limites reais de rede, DNS, credenciais e volume.

#### Pontos de atencao por modo

| Modo | Armadilha comum | Como mitigar |
|---|---|---|
| **Hot standby** | Achar que replica pronta significa failover seguro | Testar promocao, fencing, quorum, rollback e consistencia apos failover |
| **Warm standby** | Subdimensionar a capacidade do standby e descobrir durante incidente | Definir capacidade minima, tempo de scale-up e teste de carga pos-promocao |
| **Cold standby** | Backup existe, mas restore nunca foi validado | Medir tempo real de restore e testar credenciais, dependencias e ordem de subida |
| **Pilot light** | Componentes minimos sobem, mas integracoes, DNS ou segredos quebram | Automatizar o runbook inteiro e validar a aplicacao de ponta a ponta |

### Como escolher o modo

Nao escolha failover pelo nome da arquitetura. Escolha pelo dano de negocio.

```mermaid
flowchart TD
    Failure[Falha do primario] --> Question{Quanto tempo e dado\nposso perder?}
    Question -->|segundos e zero perda| Hot[Hot standby]
    Question -->|minutos e pequeno gap| Warm[Warm standby]
    Question -->|horas aceitaveis| Cold[Cold standby]
    Question -->|DR com custo menor| Pilot[Pilot light]
```

Exemplo: checkout e banco de pagamentos normalmente pedem RTO baixo e RPO proximo de zero. Um ambiente de relatorios pode aceitar restauracao mais lenta. O erro comum e desenhar tudo como hot standby e descobrir depois que o custo operacional nao se paga.

### A decisao correta antes do mecanismo

Antes de escolher hot, warm, cold ou pilot light, responda:

| Pergunta | Se a resposta for baixa tolerancia | Se a resposta for alta tolerancia |
|---|---|---|
| Quanto tempo posso ficar fora? | RTO baixo: automacao e standby quente | RTO alto: restore manual pode bastar |
| Quanto dado posso perder? | RPO baixo: replicacao sincrona ou quorum | RPO maior: replicacao assincrona e backup podem bastar |
| Quanto custa manter capacidade ociosa? | Justifica hot standby em path critico | Prefira warm/cold para workloads secundarios |
| Qual o risco de promocao errada? | Exige quorum e fencing | Pode aceitar failover manual controlado |

### Failover automatico vs manual

Failover automatico e o ideal, mas tem riscos:

- **Split brain**: dois nos acreditam ser o primario. Ambos aceitam escritas, dados divergem. Isso e pior que downtime.
- **Flapping**: failover vai e volta rapidamente porque a deteccao e instavel. Cada troca causa disrupcao.
- **False positive**: health check detecta falha que nao existe (network blip), promove o secundario desnecessariamente.

**Para SRE**: failover automatico precisa de health checks confiaveis, quorum para decisao de promocao, e fencing do no antigo (STONITH) para evitar split brain.

#### STONITH (Shoot The Other Node In The Head)

**Por que existe**: quando o health check detecta que o primario pode ter falhado e um secundario e promovido, existe uma janela perigosa: e se o primario **nao** falhou de verdade? Ele pode estar apenas lento (GC pause, rede instavel), e agora temos dois nodes acreditando ser o primario -- split brain. Os dois aceitam escritas, dados divergem. Isso e pior que downtime.

**Como funciona**: fencing e o mecanismo de garantir que o no suspeito **realmente para** antes de o secundario assumir. STONITH e a forma mais agressiva -- literalmente desligar o no fisico ou virtual:

```
Health check detecta: Node A nao responde por 30s
Quorum de 3 sentinels vota: promover Node B

Antes de promover B:
  Sistema envia comando STONITH para Node A:
  - IPMI/BMC: desliga o servidor fisicamente
  - AWS: `ec2:StopInstances` via API
  - VMware: desliga a VM
  - SAN: revoga acesso ao storage de A

Apenas APOS confirmacao de que A foi isolado:
  Node B e promovido a primario
```

**Por que e necesario**: sem fencing, voce pode ter dois primarios gravando dados diferentes. Com fencing, mesmo que A ainda esteja "vivo" mas lento, ele foi isolado do storage/rede antes de B assumir.

**Onde usar**: Redis Sentinel, Patroni (PostgreSQL), Pacemaker/Corosync (Linux HA). Em Kubernetes, o controller manager usa lease locks como forma de fencing logico.

**Para SRE**: sistemas sem fencing nao devem ter failover automatico -- so manual. Se voce opera um banco com failover automatico sem fencing configurado, voce tem split brain latente esperando acontecer. Teste o STONITH periodicamente -- um fence que nao funciona quando precisa e tao ruim quanto nao ter.

### Case real: GitLab.com database outage (2017)

Em 31 de janeiro de 2017, o GitLab.com sofreu um incidente grave no banco de dados. Durante uma tentativa de lidar com replicacao atrasada e recuperar um secundario, dados do banco primario foram removidos acidentalmente. A recuperacao foi dificultada porque os mecanismos de backup e replicacao existentes nao estavam funcionando de forma confiavel. O resultado foi muitas horas de indisponibilidade e perda de dados de producao.

Referencia: [Postmortem oficial do GitLab - Database outage of January 31](https://about.gitlab.com/blog/postmortem-of-database-outage-of-january-31/)

O caso e valioso porque mostra que failover nao falha apenas por ausencia de replicas. Ele tambem falha quando deteccao, replicacao, runbook, backup, restore e autoridade operacional nao foram validados juntos.

| Conceito aprendido | Como aparece no incidente |
|---|---|
| **RPO** | A perda de dados revelou que o sistema nao estava protegido contra um intervalo real de perda aceitavel |
| **RTO / MTTR** | A recuperacao levou muitas horas porque restaurar servico dependia de backup, diagnostico, copia de dados e validacao manual |
| **Replicacao** | Replicacao atrasada e fragil aumentou a pressao operacional durante o incidente |
| **Backup testado** | Backup que existe mas nao restaura dentro do tempo necessario nao atende ao objetivo de recuperacao |
| **Runbook** | Procedimentos manuais perigosos em crise aumentam risco de erro humano |
| **Failover stateful** | Banco de dados nao e apenas "trocar trafego"; envolve autoridade de escrita, consistencia e recuperacao de estado |

Licoes praticas:

- nao conte backup como protecao enquanto restore nao for testado;
- nao conte replica como failover enquanto promocao e retorno nao forem ensaiados;
- monitore replication lag como sinal de risco para RPO;
- mantenha comandos destrutivos longe de runbooks de emergencia sem guardrails;
- defina claramente quem pode promover, quem pode restaurar e quem valida consistencia;
- depois do failover, valide dados, filas, caches, jobs e integracoes, nao apenas HTTP 200.

**Pergunta de entrevista staff**: se voce estivesse revisando essa arquitetura antes do incidente, que evidencia pediria para acreditar no RTO e no RPO declarados?

---

## Leader Election

Leader election entra nesta fase porque disponibilidade real depende de uma resposta robusta para a pergunta: **quem e o lider agora?** Sem isso, failover automatico vira split brain com outro nome.

Em sistemas distribuidos, muitas vezes um unico no precisa ser o **lider** -- quem coordena escritas, quem executa uma tarefa agendada, quem toma decisoes de roteamento. Leader election e o mecanismo para escolher esse no e lidar com a troca quando ele falha.

Este conceito e relevante porque redundancia cria uma nova pergunta: se existem varias copias capazes de fazer o trabalho, qual delas tem permissao para tomar decisoes? Sem resposta formal, duas copias podem agir ao mesmo tempo. Em leitura isso pode ser aceitavel; em escrita, scheduler, lock, pagamento ou metadata de cluster, pode corromper o sistema.

### Onde leader election aparece no dia a dia

| Cenario | Por que precisa de lider |
|---|---|
| Banco primario/replica | Apenas um primario deve aceitar escrita |
| Kafka partition | Apenas um broker lider deve receber escrita daquela partition |
| Scheduler distribuido | Apenas uma instancia deve disparar o job |
| Kubernetes controller | Apenas um controller ativo deve reconciliar o estado |
| Lock distribuido | Apenas um processo deve possuir o recurso critico |

### Como funciona

1. Nos participam de uma eleicao usando um sistema de consenso (ZooKeeper, etcd, Raft)
2. Um no e eleito lider; os outros sao followers
3. O lider envia heartbeats periodicos para provar que esta vivo
4. Se os followers nao recebem heartbeat em N segundos, iniciam nova eleicao
5. Novo lider e eleito; sistema continua

### Protocolos de Consenso: Raft, Paxos e ZooKeeper

Esses tres nomes aparecem constantemente em sistemas distribuidos. Cada um resolve o mesmo problema fundamental de formas diferentes.

Nao leia consenso como "algoritmo academico distante". Leia como o mecanismo que permite que um cluster tome uma decisao unica mesmo com falha parcial. Sempre que voce ve `leader election`, `quorum`, `controller`, `lease`, `lock distribuido` ou `metadata log`, existe alguma forma de consenso ou coordenacao por tras.

#### Por que protocolos de consenso existem

O problema: como fazer N nodes concordarem sobre **um unico valor** (quem e o lider, qual e o proximo offset, qual e a configuracao atual) quando nodes podem falhar e a rede pode particionar?

Sem um protocolo formal, dois nodes podem acreditar simultaneamente que sao lideres -- o famoso **split brain**. Isso resulta em dados corrompidos ou divergentes.

#### Raft

**Por que existe**: Paxos (o algoritmo original de consenso) e notoriamente dificil de entender e implementar corretamente. Raft foi desenhado em 2014 especificamente para ser **compreensivel** -- mesmas garantias, design mais explicito.

**Como funciona**:
```
3 nos: A, B, C. A e o lider atual.

Operacao normal:
  Cliente escreve para A
  A propoe a B e C ("vamos gravar X no offset 42?")
  B e C respondem OK (maioria = 2 de 3 = quorum)
  A confirma a escrita para o cliente
  A notifica B e C para commitar

A falha:
  B e C param de receber heartbeat de A (timeout: 150-300ms)
  B incrementa seu term (era term 1, agora term 2)
  B se candidata e pede votos para B e C
  C vota em B (nao votou ainda no term 2)
  B vira lider do term 2
  B retoma operacao
```

**Garantia**: em qualquer momento, so um lider por term. Qualquer no com term antigo que receber mensagem do lider atual descarta suas proprias propostas.

**Onde usar**: etcd usa Raft. CockroachDB usa Raft. Kafka usa Raft (via KRaft desde 3.x). Consul usa Raft.

#### ZooKeeper e Zab

**Por que existe**: ZooKeeper foi criado para resolver um problema especifico em sistemas distribuidos do Yahoo em 2007: como manter configuracao e coordenacao de forma confiavel para clusters grandes (Hadoop, HBase)?

**Como funciona**: ZooKeeper usa o protocolo **Zab** (ZooKeeper Atomic Broadcast) -- similar ao Raft mas desenvolvido independentemente. Mantem um registro hierarquico de nodes (znodes) que podem ser criados, lidos e deletados atomicamente.

```
Znode criado atomicamente:
  /kafka/controller  -> {broker_id: 3, epoch: 7}

Kafka controller election:
  Todos os brokers tentam criar /kafka/controller
  Apenas um ganha (operacao atomica no ZooKeeper)
  Os outros ficam assistindo (watcher)
  Se /kafka/controller desaparece, nova eleicao
```

**Para SRE**: ZooKeeper precisa de maioria para funcionar (cluster de 3 tolera 1 falha, cluster de 5 tolera 2). Se mais da metade dos nos ZooKeeper caem, o cluster Kafka fica sem controller e para de aceitar novos producers. Monitore `zookeeper_avg_latency` e o numero de connections.

#### KRaft: Kafka sem ZooKeeper

**Por que existe**: ZooKeeper era uma dependencia externa que o Kafka precisava operar separadamente. Isso complicava o deployment, criava outro sistema para monitorar e limitar a escalabilidade (ZooKeeper tem limite pratico de ~100k znodes). A proposta **KIP-500** (2019) iniciou a migracao para Raft nativo no Kafka.

**Como funciona**: em vez de delegar eleicao ao ZooKeeper, os proprios brokers Kafka implementam o protocolo Raft internamente. O metadata (topicos, particoes, replicas, configuracoes) e armazenado em um topico interno `__cluster_metadata` replicado entre os nos do quorum de controllers.

```
Kafka com ZooKeeper (legado):
  [Broker 1] [Broker 2] [Broker 3]
       |           |           |
       +-----[ZooKeeper]-------+
       Controller eleito via ZK

Kafka com KRaft (moderno):
  [Broker 1 - controller] [Broker 2] [Broker 3]
  Raft interno entre brokers -- sem ZooKeeper
```

**Vantagens do KRaft**: deployment simplificado, suporte a clusters com 1M+ particoes (vs ~200k com ZooKeeper), metadata mais rapido (log em vez de ZK znodes).

**Para SRE**: em Kafka moderno, KRaft e o caminho recomendado para novos clusters, e ZooKeeper ficou no caminho de depreciacao/remocao nas versoes maiores. Se voce opera clusters antigos com ZooKeeper, trate a migracao para KRaft como projeto planejado: valide compatibilidade, automacao, backup de metadata e estrategia de rollback.

### Exemplos reais

| Sistema | Mecanismo | O que o lider faz |
|---|---|---|
| **Kafka** | Controller election via ZooKeeper/KRaft | Gerencia atribuicao de partitions, ISR, broker registration |
| **etcd** | Raft consensus | Lider aceita todas as escritas, replica para followers |
| **Redis Sentinel** | Quorum de sentinels | Detecta falha do master, promove replica, reconfigura clientes |
| **Kubernetes** | Leader election via Lease objects | Apenas um controller-manager/scheduler ativo por vez |

### Kafka Controller: caso pratico

No Kafka, o controller e o broker responsavel por operacoes administrativas criticas: eleicao de partition leaders, deteccao de brokers falhados, reassignment de replicas.

- O primeiro broker a criar o node `/controller` no ZooKeeper se torna o controller
- Se o controller cai, o ZooKeeper notifica os outros brokers via watcher
- Um novo broker assume criando o node `/controller`
- Com KRaft (Kafka sem ZooKeeper), o protocolo Raft elege o controller diretamente

**Para SRE**: monitore a estabilidade do controller. Trocas frequentes de controller indicam instabilidade no cluster -- pode ser GC pause, network partition, ou ZooKeeper sob pressao.

### Case real: Kubernetes controllers e leader election

No Kubernetes, componentes como `kube-controller-manager` e `kube-scheduler` podem rodar com multiplas replicas, mas apenas uma replica deve atuar como lider por vez. A coordenacao e feita usando objetos `Lease`, que funcionam como um lock renovavel dentro do cluster.

Referencia: [Kubernetes Docs - Leases](https://kubernetes.io/docs/concepts/architecture/leases/)

| Conceito aprendido | Como aparece no Kubernetes |
|---|---|
| **Autoridade unica** | Apenas um controller ativo deve reconciliar objetos para evitar acoes duplicadas |
| **Heartbeat / lease** | O lider renova periodicamente sua permissao de atuar |
| **Falha parcial** | Se o lider para de renovar o lease, outro participante pode assumir |
| **Quorum indireto** | A decisao depende da disponibilidade do control plane e do armazenamento consistente do estado |

Licoes praticas:

- leader election nao e otimizacao; e protecao contra dois processos fazendo a mesma acao critica;
- monitore troca frequente de lider, porque ela indica instabilidade de rede, GC, API server ou etcd;
- ajuste timeouts com cuidado: timeout curto demais causa troca falsa, timeout longo demais aumenta tempo de recuperacao;
- sempre pergunte qual componente guarda a verdade sobre o lider atual.

---

Se ate aqui o foco foi manter redundancia e autoridade corretas durante a falha, a proxima parte entra nos mecanismos que detectam degradacao cedo e impedem que ela se espalhe pelo caminho critico.

## Parte 2 - Detectando e Contendo a Falha

## Health Checks

Health checks sao o mecanismo de **deteccao de falha**. Sem health check confiavel, failover nao funciona.

Eles respondem a uma pergunta muito especifica: **esta instancia deve continuar recebendo trafego agora?** Essa pergunta e diferente de "o processo existe?". Um processo pode estar vivo, mas incapaz de atender porque perdeu conexao com banco, esta com pool saturado, travou em GC ou nao terminou startup.

O erro comum e tratar health check como endpoint decorativo. Em resiliencia, health check e sensor de controle: ele alimenta load balancer, orquestrador, auto-healing e failover.

### Tipos

| Tipo | O que verifica | Exemplo |
|---|---|---|
| **Liveness** | O processo esta rodando? | TCP connect na porta, `GET /healthz` retorna 200 |
| **Readiness** | O processo esta pronto para receber trafego? | `GET /readyz` verifica conexao com banco, cache quente |
| **Startup** | O processo terminou de inicializar? | Evita que liveness mate o container durante startup lento |
| **Deep health** | As dependencias estao saudaveis? | Verifica banco, cache, filas, servicos downstream |

### Armadilhas comuns

- **Health check que so verifica o processo**: o servico responde 200 mas o banco esta fora. Trafego continua chegando e falhando.
- **Deep health check em cascata**: servico A verifica B que verifica C. Se C esta lento, A e B tambem reportam unhealthy. Todo o sistema e removido do pool.
- **Intervalo muito curto**: sobrecarrega o servico e o sistema de monitoramento. Intervalo muito longo: demora para detectar falha.
- **Sem threshold de falha**: uma unica falha de health check remove o no. Network blip causa failover desnecessario.

**Regra pratica**: liveness simples (processo vivo), readiness com dependencias diretas (nao transitivas), threshold de pelo menos 3 falhas consecutivas antes de remover do pool, intervalo de 5-15 segundos para a maioria dos casos.

### Modelo mental correto

```mermaid
flowchart LR
    Liveness["Liveness\nprocesso vivo"] --> Restart[reinicia container]
    Readiness["Readiness\npronto para trafego"] --> LoadBalancer[remove/adiciona no pool]
    Startup["Startup\ninicializacao longa"] --> Protect[evita restart prematuro]
```

Liveness nao deve testar banco, fila e todos os downstreams. Se fizer isso, uma dependencia lenta pode causar restart em massa de servicos saudaveis. Readiness pode verificar dependencias diretas porque decide se a instancia deve receber trafego agora. Startup existe para aplicacoes que demoram a inicializar e nao devem ser mortas antes de terminar boot.

### Progressao correta de health check

Comece simples e adicione profundidade apenas onde ela muda uma decisao operacional:

1. **Liveness**: "devo reiniciar este processo?"
2. **Startup**: "devo esperar a inicializacao antes de aplicar liveness?"
3. **Readiness**: "devo enviar trafego para esta instancia?"
4. **Deep health limitado**: "uma dependencia direta essencial impede atendimento agora?"

Se o check nao muda uma acao concreta, ele provavelmente pertence a observabilidade, nao ao health check.

### Case real: Google SRE e health checks em cascata

O livro Site Reliability Engineering do Google descreve health checks como parte critica de sistemas distribuidos, mas tambem alerta que checks profundos e mal desenhados podem amplificar falhas. Se um servico marca a si mesmo como indisponivel porque uma dependencia transitiva esta ruim, o sistema pode remover capacidade saudavel do pool e transformar degradacao parcial em indisponibilidade maior.

Referencia: [Google SRE Book - Addressing Cascading Failures](https://sre.google/sre-book/addressing-cascading-failures/)

| Conceito aprendido | Como aparece no caso |
|---|---|
| **Readiness vs observabilidade** | Nem todo sinal ruim deve remover a instancia do trafego |
| **Deep health perigoso** | Checks que atravessam muitas dependencias podem propagar uma falha pequena |
| **Thresholds** | Uma falha transiente nao deve causar retirada imediata de capacidade |
| **Capacidade efetiva** | Health check ruim pode reduzir capacidade justamente durante degradacao |

Licoes praticas:

- liveness deve responder se o processo precisa reiniciar, nao se o mundo inteiro esta saudavel;
- readiness deve testar apenas o que impede aquela instancia de atender agora;
- dependencia lenta deve gerar metrica e alerta antes de virar remocao automatica em massa;
- health check e parte do sistema de controle, entao precisa de teste, threshold e revisao como qualquer logica critica.

---

## Circuit Breaker

Circuit breaker e um **fusivel** que protege seu servico de ficar chamando uma dependencia que esta falhando.

Voce viu o conceito na Fase 1 como problema de comunicacao. Aqui o foco e operacional: thresholds, fallback, metricas e como evitar que uma dependencia lenta vire incidente global.

O conceito e relevante porque falhas distribuidas raramente chegam como "erro imediato". Muitas chegam como lentidao. Sem circuit breaker, cada request continua tentando uma chamada que provavelmente vai falhar, ocupando thread, conexao, memoria e tempo de usuario. O sistema gasta recursos provando repetidamente que a dependencia esta ruim.

Circuit breaker troca insistencia por controle: quando a evidencia mostra degradacao, ele para de chamar temporariamente, falha rapido e da tempo para a dependencia recuperar.

### O problema

```
Servico A --> Servico B (fora do ar)

Sem circuit breaker:
  Cada request para A tenta chamar B
  B nao responde, A espera ate timeout (5s)
  Threads de A ficam presas esperando
  A fica lento para todos os clientes
  Clientes de A comecam a timeout
  Cascading failure completa
```

### Os tres estados

```
        sucesso
  +------+------+
  |              |
  v              |
CLOSED ------> OPEN ------> HALF-OPEN
  ^     falhas    |    timer     |
  |    > threshold|    expira    |
  |               |              |
  +---------------+--------------+
    sucesso em         falha em
    half-open          half-open
```

| Estado | Comportamento |
|---|---|
| **CLOSED** | Trafego passa normalmente. Contabiliza falhas. |
| **OPEN** | Todas as chamadas sao rejeitadas imediatamente (fail-fast). Nao tenta chamar a dependencia. |
| **HALF-OPEN** | Permite um numero limitado de chamadas de teste. Se sucesso, volta para CLOSED. Se falha, volta para OPEN. |

### Configuracao tipica

- **Failure threshold**: 5 falhas consecutivas ou 50% de falha em janela de 60s
- **Open timeout**: 30-60 segundos antes de tentar half-open
- **Half-open requests**: 1-3 requests de teste

### Fallback

Quando o circuit esta aberto, o que o servico faz?

- **Retorna cache stale**: dados antigos sao melhores que erro
- **Retorna default**: valor padrao aceitavel para o caso de uso
- **Retorna erro gracioso**: mensagem clara para o cliente, sem expor detalhes internos
- **Degrada funcionalidade**: feature desabilitada temporariamente

**Para SRE**: circuit breaker sem metricas e invisivel. Instrumente: quantas vezes abriu, tempo em cada estado, taxa de fallback. Se o circuit esta abrindo frequentemente, a dependencia tem um problema estrutural.

### Circuit breaker nao substitui timeout

Timeout responde: "por quanto tempo espero esta chamada?"

Circuit breaker responde: "devo tentar esta chamada agora?"

Os dois trabalham juntos. Sem timeout, a chamada pode ficar presa antes de o circuit contabilizar falha. Sem circuit breaker, cada request continua pagando o custo do timeout mesmo quando a dependencia ja esta claramente degradada.

### Quando nao usar fallback

Fallback ruim e pior que erro claro. Nao retorne valor padrao quando o dominio exige corretude.

| Cenario | Fallback aceitavel? | Por que |
|---|---|---|
| recomendacao de produto falhou | Sim | lista popular ainda entrega experiencia util |
| preco do produto falhou | Nao | preco errado causa perda financeira/compliance |
| autorizacao falhou | Nao | liberar acesso por default e falha de seguranca |
| avatar do usuario falhou | Sim | placeholder nao corrompe negocio |

**Regra pratica**: fallback e bom para experiencia opcional. Para dinheiro, permissao, estoque e identidade, prefira erro claro ou fail closed.

### Case real: Netflix Hystrix e circuit breaker

A Netflix criou o Hystrix para lidar com falhas em um ambiente de microservicos com muitas dependencias remotas. O objetivo era impedir que uma dependencia lenta ou indisponivel consumisse recursos do chamador e causasse falhas em cascata.

Referencia: [Netflix Hystrix Wiki - How it Works](https://github.com/Netflix/Hystrix/wiki/How-it-Works)

| Conceito aprendido | Como aparece no Hystrix |
|---|---|
| **Circuit breaker** | Chamadas para dependencias ruins passam a falhar rapido quando o limite de erro e atingido |
| **Timeout** | Cada dependencia tem limite explicito de espera |
| **Fallback** | Algumas funcionalidades retornam cache, valor padrao ou resposta degradada |
| **Metricas** | Estado do circuit, latencia e falhas ficam visiveis para operacao |

Licoes praticas:

- configure circuit breaker por dependencia, nao como regra global unica;
- defina fallback apenas onde resposta degradada e semanticamente segura;
- monitore circuit aberto como sintoma de problema real, nao como sucesso da resiliencia;
- combine timeout, retry com backoff, circuit breaker e limite de concorrencia.

---

## Bulkhead

Bulkhead e o padrao de **isolamento de recursos** inspirado nos compartimentos estanques de um navio. Se um compartimento alaga, os outros continuam intactos.

A Fase 1 apresentou o efeito do acoplamento entre chamadas. Nesta fase, bulkhead entra como desenho deliberado de isolamento de recursos e blast radius.

O conceito existe porque circuit breaker impede chamadas ruins, mas nao garante que os recursos do seu servico estejam protegidos. Se endpoints criticos e secundarios compartilham o mesmo pool de threads, conexoes ou workers, uma funcao lenta pode consumir tudo antes do circuit abrir.

Bulkhead transforma capacidade compartilhada em capacidade reservada ou limitada. Ele define quem pode consumir quanto antes da falha acontecer.

### O problema

```
Servico com pool unico de 100 threads:

  Endpoint /checkout  --> usa 10 threads (rapido)
  Endpoint /relatorio --> usa 90 threads (lento, consulta pesada)

  /relatorio fica lento --> consome todas as 100 threads
  /checkout para de funcionar --> usuario nao consegue comprar
```

### A solucao

Isolar recursos por funcionalidade critica:

```
Pool de threads para /checkout:    50 threads (reservado, protegido)
Pool de threads para /relatorio:   30 threads (limitado)
Pool de threads para /outros:      20 threads (best-effort)

Se /relatorio consume todos os 30 threads:
  /checkout continua funcionando com seus 50 threads dedicados
```

### Tipos de isolamento

| Tipo | Granularidade | Exemplo |
|---|---|---|
| **Thread pool isolation** | Por dependencia ou endpoint | Hystrix thread pools, Go goroutine pools com semaforo |
| **Process isolation** | Por servico | Microservicos separados, containers distintos |
| **Infrastructure isolation** | Por workload | Clusters separados para producao/batch, databases dedicados |
| **Account isolation** | Por tenant | AWS accounts separadas para blast radius maximo |

**Para SRE**: bulkhead e o que impede que um problema localizado se torne um problema global. Sem bulkhead, qualquer dependencia lenta pode consumir todos os recursos e derrubar o servico inteiro.

### Circuit breaker vs bulkhead

| Padrao | Protege contra | Exemplo de pergunta |
|---|---|---|
| **Circuit breaker** | Dependencia falhando ou lenta | "Ainda devo chamar este servico?" |
| **Bulkhead** | Consumo excessivo de recursos compartilhados | "Quanto recurso este caminho pode usar?" |

Em sistemas maduros, os dois aparecem juntos: circuit breaker reduz chamadas ruins; bulkhead garante que uma area degradada nao consuma recursos de outra area.

### Case real: Hystrix thread pool isolation

O Hystrix tambem popularizou isolamento por thread pool: cada dependencia podia ter seu proprio limite de execucao. Assim, uma dependencia lenta nao consumia todas as threads disponiveis da aplicacao.

Referencia: [Netflix Hystrix Wiki - How it Works](https://github.com/Netflix/Hystrix/wiki/How-it-Works)

| Conceito aprendido | Como aparece no Hystrix |
|---|---|
| **Bulkhead** | Dependencias diferentes podem ter pools separados |
| **Limite de dano** | Uma dependencia lenta esgota seu proprio pool, nao o servico inteiro |
| **Degradacao controlada** | Funcionalidades menos criticas podem falhar sem afetar paths criticos |
| **Capacidade reservada** | Recursos sao protegidos antes do incidente, nao improvisados durante ele |

Licoes praticas:

- isole caminhos criticos de caminhos caros ou secundarios;
- limite concorrencia por dependencia externa, tenant ou endpoint;
- trate pool saturado como sinal operacional, nao apenas erro de aplicacao;
- revise se um pool compartilhado ainda faz sentido quando o sistema cresce.

---

## Blast Radius

Blast radius e a **extensao do dano** causado por uma falha. O objetivo e minimizar o blast radius de qualquer falha individual.

Este e o conceito que conecta todos os anteriores. Redundancia, failover, health check, circuit breaker e bulkhead nao sao metas isoladas; todos existem para responder: **se isso falhar, quem sofre e por quanto tempo?**

Um design resiliente nao promete "nunca falhar". Ele promete que falhas ficam pequenas, observaveis e recuperaveis.

### Estrategias de contencao

| Estrategia | O que faz | Blast radius |
|---|---|---|
| **Monolito sem isolamento** | Uma falha derruba tudo | Sistema inteiro |
| **Circuit breaker** | Isola dependencias com falha | Funcionalidade especifica |
| **Bulkhead** | Isola pools de recursos | Endpoint ou workload especifico |
| **Cell-based architecture** | Sistema dividido em celulas independentes | Uma celula (% dos usuarios) |
| **Multi-region active-active** | Regioes independentes | Uma regiao |
| **Canary deploy** | Novas versoes para % pequeno de trafego | % do trafego no canary |

### Cell-based architecture

Modelo usado por AWS, Slack, e outros sistemas de larga escala:

```
Sistema dividido em celulas independentes:

  Celula 1: usuarios A-F    (infra propria, banco proprio)
  Celula 2: usuarios G-M    (infra propria, banco proprio)
  Celula 3: usuarios N-T    (infra propria, banco proprio)
  Celula 4: usuarios U-Z    (infra propria, banco proprio)

Router de celula direciona cada request para a celula correta.

Falha na Celula 2: apenas usuarios G-M afetados.
Celulas 1, 3, 4 continuam operando normalmente.
```

**Para SRE**: blast radius e o framework mental para avaliar qualquer mudanca. Antes de fazer deploy, pergunte: "se isso falhar, qual e o blast radius?". Se a resposta e "sistema inteiro", voce precisa de mais contencao.

### Escada de maturidade de blast radius

| Nivel | Estado do sistema | Sinal de maturidade |
|---|---|---|
| 0 | Uma falha derruba tudo | SPOFs ainda dominam |
| 1 | Replica absorve falha de instancia | Redundancia e failover basicos |
| 2 | Dependencia lenta nao derruba o chamador | Timeouts e circuit breakers |
| 3 | Workload secundario nao consome recurso critico | Bulkheads e limites por path |
| 4 | Tenant, celula ou regiao falha sem afetar todos | Cell-based, shuffle sharding, multi-region |

### Case real: AWS Route 53 e shuffle sharding

A AWS usa shuffle sharding em servicos como Route 53 para reduzir o blast radius. Em vez de todos os clientes dependerem do mesmo conjunto amplo de recursos, cada cliente recebe uma combinacao menor de recursos. Se uma parte falha, apenas os clientes associados aquela combinacao sao afetados.

Referencia: [AWS Builders Library - Workload isolation using shuffle-sharding](https://aws.amazon.com/builders-library/workload-isolation-using-shuffle-sharding/)

| Conceito aprendido | Como aparece no Route 53 |
|---|---|
| **Blast radius** | Falha de um subconjunto de recursos afeta uma fracao menor de clientes |
| **Isolamento por cliente** | Clientes diferentes nao compartilham exatamente o mesmo conjunto de recursos |
| **Cell-based thinking** | O sistema e dividido para que falhas sejam locais |
| **Escala operacional** | O modelo reduz impacto sem exigir um cluster separado por cliente |

Licoes praticas:

- isole por tenant, celula, shard ou regiao quando o impacto global for inaceitavel;
- evite que todos os clientes dependam do mesmo pool compartilhado;
- combine isolamento com roteamento explicito e observabilidade por celula;
- avalie blast radius antes de deploy, migracao, mudanca de config e alteracao de dependencia comum.

---

## Parte 3 - Expandindo a Resiliencia para Multiplos Datacenters

## Cross-Datacenter Replication

Para sobreviver a falhas regionais (datacenter inteiro fora, desastre natural, falha de provider), voce precisa de dados e servicos em multiplas localizacoes.

Este topico vem depois dos anteriores por um motivo: multi-datacenter amplifica tudo. Se voce nao sabe detectar falha local, promover lider, controlar split brain e limitar blast radius dentro de uma regiao, adicionar outra regiao multiplica o risco.

Cross-datacenter replication responde duas perguntas:

1. se a regiao primaria morrer, existe copia dos dados em outro lugar?
2. essa copia esta recente o bastante para o RPO do negocio?

O desafio nao e apenas copiar bytes. E preservar semantica: ordem de eventos, offsets, permissoes, configuracoes, identidade de consumidores e decisao clara de qual regiao aceita escrita.

### Modelos de replicacao

| Modelo | Consistencia | Latencia | Complexidade | Quando usar |
|---|---|---|---|---|
| **Sync replication** | Forte | Alta (round-trip entre DCs) | Media | Dados criticos com RPO=0 |
| **Async replication** | Eventual | Baixa (nao espera o DC remoto) | Baixa | Maioria dos casos, RPO>0 aceitavel |
| **Semi-sync** | Pelo menos 1 replica sync | Media | Media | Equilibrio entre consistencia e latencia |

### Kafka Cross-Cluster Mirroring

Kafka nao replica nativamente entre clusters. Ferramentas como MirrorMaker 2 copiam dados entre clusters:

```
Datacenter A (primario)         Datacenter B (DR)
+-------------------+          +-------------------+
| Kafka Cluster A   |  ------> | Kafka Cluster B   |
| Topic: pedidos    | MirrorMaker| Topic: pedidos   |
| Topic: pagamentos |          | Topic: pagamentos |
+-------------------+          +-------------------+
```

**Desafios**:
- **Lag de replicacao**: MM2 tem latencia inerente. Em failover, mensagens em transito podem ser perdidas.
- **Offset translation**: offsets no cluster A e B sao diferentes. Consumers precisam de mapeamento.
- **Topicos de configuracao**: ACLs, configs de topic, consumer groups -- tudo precisa ser replicado.
- **Ciclos**: em setup active-active, evitar que dados repliquem de volta ao cluster original.

### ISR e min.insync.replicas

No Kafka, **ISR (In-Sync Replicas)** e o conjunto de replicas que estao up-to-date com o lider. A configuracao `min.insync.replicas` define quantas replicas precisam confirmar uma escrita para ela ser considerada duravel.

Esse conceito e importante porque `replication.factor = 3` sozinho nao garante durabilidade na pratica. Ele diz quantas copias deveriam existir. O ISR diz quantas copias estao realmente acompanhando o lider agora. `min.insync.replicas` transforma essa observacao em regra de escrita: se nao houver replicas suficientes em sync, o producer deve falhar em vez de confirmar uma escrita fragil.

```
Configuracao tipica para durabilidade:
  replication.factor = 3
  min.insync.replicas = 2
  acks = all

Significado:
  - 3 copias de cada partition
  - Escrita so e confirmada quando pelo menos 2 replicas recebem
  - Se apenas 1 replica esta em sync, producer recebe NotEnoughReplicas
```

**Para SRE**: monitore o tamanho do ISR. Se ISR < replication.factor, voce esta operando com menos redundancia do que planejou. ISR encolhendo e sinal de broker lento, disco cheio, ou network issues.

### Case real: GitHub e particionamento entre datacenters (2018)

Em 21 de outubro de 2018, o GitHub sofreu um incidente causado por perda de conectividade entre datacenters. A falha afetou a camada de dados, gerou divergencia operacional e exigiu recuperacao cuidadosa para restaurar consistencia e disponibilidade.

Referencia: [GitHub Engineering - October 21 post-incident analysis](https://github.blog/2018-10-30-oct21-post-incident-analysis/)

| Conceito aprendido | Como aparece no incidente |
|---|---|
| **Cross-datacenter replication** | Replicacao entre locais diferentes precisa lidar com particionamento real de rede |
| **Autoridade de escrita** | Em multi-DC, e critico saber qual lado pode aceitar escrita durante falha parcial |
| **RPO / RTO** | Recuperacao envolve decidir quanto dado pode ser perdido e quanto tempo leva para voltar com seguranca |
| **Consistencia antes de pressa** | Restaurar servico sem validar estado pode piorar a divergencia |

Licoes praticas:

- multi-DC exige plano explicito de escrita, leitura, promocao e retorno;
- particionamento de rede e diferente de queda total: os dois lados podem parecer vivos;
- automatize observabilidade de replication lag, fila de eventos e divergencia de estado;
- pratique failover e failback, porque voltar para a topologia normal tambem e parte do incidente.

---

## Tabela de Trade-offs

| Decisao | Ganho | Perda |
|---|---|---|
| Active-active em vez de active-passive | Zero downtime em failover, uso total de recursos | Complexidade de consistencia, conflito de escritas |
| Sync replication entre DCs | RPO = 0, nenhum dado perdido | Latencia de escrita sobe (round-trip entre DCs) |
| Circuit breaker agressivo | Falha rapida, protege recursos | Pode abrir em falhas transientes, rejeitar requests validos |
| Bulkhead por endpoint | Isolamento de falha, protege paths criticos | Fragmentacao de recursos, subutilizacao em cenarios normais |
| Cell-based architecture | Blast radius minimo | Complexidade operacional, routing layer adicional |
| Health check com deep check | Detecta falhas reais end-to-end | Pode causar cascata de unhealthy se dependencia transiente falha |
| min.insync.replicas = 2 | Durabilidade garantida | Producer bloqueia se replicas caem abaixo do minimo |

---

## Anti-patterns

| Anti-pattern | Por que e perigoso | O que fazer |
|---|---|---|
| **Redundancia sem failover testado** | Paga por replicas que nunca vao funcionar quando precisar | Game days regulares, chaos engineering, teste de failover em pre-prod |
| **Health check que so verifica o processo** | Servico "saudavel" mas incapaz de processar requests | Readiness check que valida dependencias diretas |
| **Timeout infinito em chamadas externas** | Uma dependencia lenta trava todo o servico | Timeout explicito + circuit breaker em toda chamada externa |
| **Retry sem backoff em cenario de falha** | Amplifica a carga no servico ja degradado (retry storm) | Exponential backoff + jitter + limite de tentativas |
| **Failover cross-region nunca testado** | Descobre na hora do incidente que nao funciona | Failover drill trimestral, runbook atualizado, automacao |
| **Single point of failure escondido** | "Temos 3 replicas" mas todas dependem do mesmo EBS volume | Mapear SPOFs em todas as camadas, incluindo DNS, LB, storage |
| **Circuit breaker sem metricas** | Nao sabe que o circuit abriu, nao sabe quantos requests falham | Instrumentar estados, alertar em transicoes, dashboard visivel |

---

## Labs

| Lab | Arquivo | O que exercita |
|---|---|---|
| Disponibilidade e Falhas | `labs-golang/lab_03_escudo/main.go` | Redundancia, failover e health check com load balancer simulado |

### Como rodar

```bash
cd labs-golang/lab_03_escudo && go run main.go
```

### O que observar

1. **Cenario 1 (sem redundancia)**: servidor unico cai e disponibilidade despenca. Sem backup, qualquer falha e downtime total.
2. **Cenario 2 (com redundancia)**: 3 servidores, health check remove nos com falha do pool. Sistema continua operando com capacidade reduzida.
3. **Cenario 3 (failover + recovery)**: servidor cai, trafego e redirecionado, servidor volta e e readicionado ao pool. Disponibilidade proxima de 100%.

Compare os numeros finais de disponibilidade entre os cenarios. A diferenca entre "sem redundancia" e "com failover + recovery" e o valor concreto do escudo.

### Modelo de Diagnostico: Falha Parcial e Health Check Enganoso

Situacao real:

```text
O processo esta vivo e responde /health, mas nao consegue falar com banco ou fila.
O load balancer continua enviando trafego para a instancia.
Usuarios recebem erro mesmo com "tudo verde" no painel basico.
```

Antes de adicionar mais replicas, diagnostique:

1. O health check mede liveness ou readiness?
2. O load balancer remove instancia ruim do pool?
3. Quanto tempo leva para detectar e remover a instancia?
4. Existe failover automatico ou alguem precisa agir manualmente?
5. Qual e o blast radius quando uma instancia ou dependencia falha?
6. Qual RTO/RPO realista do modelo atual?
7. Existe runbook para recovery?

Use esta leitura para classificar:

| Evidencia | Diagnostico provavel |
|---|---|
| Processo vivo, requests falham | readiness ausente ou fraca |
| Todas replicas dependem do mesmo recurso | SPOF compartilhado |
| Falha de um no derruba tudo | falta de redundancia efetiva |
| Failover demora demais | health interval/threshold mal calibrado |
| Retry amplifica falha | resiliencia sem backoff/circuit breaker |
| Recuperacao depende de pessoa | RTO alto e operacionalmente fragil |

Roteiro da analise:

```text
1. Compare servidor unico, redundancia e failover com recovery.
2. Registre disponibilidade e eventos de failover.
3. Explique diferenca entre liveness e readiness.
4. Estime RTO/RPO para o modelo sem redundancia.
5. Proponha health checks, failover, circuit breaker e reducao de blast radius.
```

Se nao puder rodar o lab, use as evidencias prontas em
[`exercicios/evidencias/desafio_03_resultados_exemplo.md`](../exercicios/evidencias/desafio_03_resultados_exemplo.md).

### Desafio da fase

Depois de rodar os labs ou analisar as evidencias prontas, faca o
[Desafio 03 - Diagnostico de Falha Parcial](../exercicios/desafio_03_diagnostico.md).

Use o template em [`exercicios/resposta_desafio_03_template.md`](../exercicios/resposta_desafio_03_template.md)
e avalie com a rubrica em [`exercicios/desafio_03_rubrica.md`](../exercicios/desafio_03_rubrica.md).

---

## Aprofundamento nos Livros

Os titulos dos livros e caminhos dos PDFs estao centralizados em [REFERENCIAS.md](../REFERENCIAS.md). As tabelas abaixo ainda usam atalhos curtos para economizar espaco.

### Leituras para esta fase

| Topico | Livro | Paginas | O que voce vai aprender |
|---|---|---|---|
| Handling a large-scale outage | BBG | p.49-50 | Como grandes empresas respondem a falhas massivas, war rooms, comunicacao |
| How to scale a website to millions | BBG | p.55-57 | Progressao de redundancia: single server -> LB -> replicas -> multi-DC |
| AWS Lambda behind the scenes | BBG | p.51-52 | Como a infra serverless da AWS implementa redundancia e isolamento |
| Kafka Internals: controller e leader election | KDG | cap 5, p.95-97 | Como o Kafka elege o controller, o que acontece quando o controller cai |
| Cross-Cluster Data Mirroring | KDG | cap 8, p.157-180 | MirrorMaker, replicacao entre clusters, active-standby e active-active |
| Reliable delivery: ISR e min.insync.replicas | KDG | cap 6, p.118-121 | Como ISR garante durabilidade, configuracao de replication factor e acks |
| Circuit Breaker Pattern | MSP | Circuit Breaker | Implementacao do pattern, estados, thresholds, fallback strategies |
| Bulkhead Pattern | MSP | Bulkhead | Isolamento de recursos por pool, por processo, por infraestrutura |
| Availability: medicao e nines | SDA | cap 1, p.9-11 | Medicao de disponibilidade, nines, availability em sequencia vs paralelo |
| Failover patterns: active-active e active-passive | SDA | cap 1, p.12 | Diagramas de failover, trade-offs de cada modelo |
| Reliability: MTBF e MTTR | SDA | cap 1, p.15-16 | Como medir confiabilidade, relacao entre reliability e availability, SLOs |
| Fault Tolerance: replication e checkpointing | SDA | cap 1, p.18-20 | Replication-based e checkpointing-based fault tolerance, RTO e RPO |

---

## Livros usados neste modulo

- System Design on AWS
- Kafka - The Definitive Guide
- ByteByteGo - The Big Archive
- Microservices Architecture Design Patterns

---

## Cases reais de uso

### Case 1: Netflix Hystrix e isolamento de dependencias

Fontes oficiais:

- [Netflix/Hystrix - GitHub](https://github.com/Netflix/Hystrix)
- [Netflix/Hystrix Wiki - Home](https://github.com/Netflix/Hystrix/wiki)

**Contexto**

Hystrix nasceu para isolar pontos de acesso a sistemas remotos, parar falhas em cascata e permitir degradacao controlada. O problema era que uma dependencia lenta podia consumir threads, travar chamadas e derrubar a experiencia inteira.

**Design**

```mermaid
flowchart LR
    Caller[Servico chamador] --> Command[Hystrix Command]
    Command --> Circuit[Circuit breaker]
    Command --> Pool[Thread/Semaphore isolation]
    Pool --> Dependency[Dependencia remota]
    Circuit -->|open| Fallback[Fallback / fail fast]
    Dependency -->|erro ou timeout| Metrics[Metricas em tempo real]
    Metrics --> Circuit
```

**Por que esse design faz sentido**

- limita concorrencia por dependencia, em vez de compartilhar todos os recursos
- abre circuito quando erro/latencia passam do limite
- falha rapido quando insistir so aumentaria saturacao
- expoe metricas para operacao decidir e ajustar rapidamente

**Licao para o dia a dia**

Circuit breaker sem bulkhead e incompleto. Se todos os caminhos compartilham o mesmo pool, uma dependencia lenta ainda pode consumir recursos do sistema inteiro. Proteja por dependencia e monitore abertura de circuito como sinal de degradacao real.

### Case 2: AWS Route 53 e shuffle sharding para reduzir blast radius

Fonte oficial:

- [AWS Architecture Blog - Shuffle Sharding: Massive and Magical Fault Isolation](https://aws.amazon.com/blogs/architecture/shuffle-sharding-massive-and-magical-fault-isolation/)

**Contexto**

Em sistemas multi-tenant, espalhar todos os clientes por todos os workers parece eficiente, mas aumenta blast radius: um cliente com trafego problemático ou poison request pode afetar todos. A AWS descreve shuffle sharding como tecnica para isolar grupos pequenos de recursos por cliente/objeto.

**Design**

```mermaid
flowchart TD
    CustomerA[Cliente A] --> ShardA["Workers 1, 4, 8"]
    CustomerB[Cliente B] --> ShardB["Workers 2, 4, 9"]
    CustomerC[Cliente C] --> ShardC["Workers 3, 6, 10"]
    ShardA --> Fleet[Frota compartilhada]
    ShardB --> Fleet
    ShardC --> Fleet
```

**Por que esse design faz sentido**

- preserva redundancia sem colocar todos os clientes no mesmo destino
- reduz chance de dois clientes compartilharem exatamente o mesmo conjunto
- limita impacto de um cliente problemático a um subconjunto da frota
- combina horizontal scaling com isolamento probabilistico

**Licao para o dia a dia**

Alta disponibilidade nao e apenas ter mais instancias. Se todo mundo usa todas as instancias, falhas causadas por carga ou dados ruins podem se espalhar. Pergunte sempre: "qual e o menor grupo de usuarios afetado por esta falha?"

## Checklist de Competencia

Antes de avancar para a Fase 4, voce deve saber responder:

- [ ] Qual a diferenca entre active-active e active-passive? Quando cada modelo e mais adequado?
- [ ] O que e split brain e como leader election e fencing previnem esse problema?
- [ ] Como funciona o circuit breaker? Descreva os 3 estados e quando cada transicao acontece.
- [ ] O que e bulkhead e como ele limita o blast radius de uma dependencia lenta?
- [ ] Qual a diferenca entre liveness e readiness health check? Por que separar os dois?
- [ ] No Kafka, o que e ISR e por que min.insync.replicas importa para durabilidade?
- [ ] Como cross-datacenter replication funciona no Kafka? Quais os desafios de offset translation?
- [ ] Dado um sistema com RTO de 5 minutos e RPO de zero, qual modelo de failover voce escolhe?
- [ ] O que os cases Hystrix e shuffle sharding ensinam sobre limitar blast radius?

Se alguma resposta for vaga, releia a secao correspondente ou consulte os livros referenciados.

---

**Proximo**: [Fase 4 - Escalabilidade](../fase-04-escalabilidade/README.md) - Escalabilidade, capacity planning e estrategias de crescimento
