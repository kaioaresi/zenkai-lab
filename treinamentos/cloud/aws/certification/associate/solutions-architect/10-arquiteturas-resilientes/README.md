# Modulo 10 - Arquiteturas Resilientes

## 1. Estrategias de Disaster Recovery

### Conceitos Fundamentais
- **RPO (Recovery Point Objective)** - quanto de dados voce aceita perder (tempo entre ultimo backup e desastre)
- **RTO (Recovery Time Objective)** - quanto tempo ate o sistema voltar a operar

```
RPO <----dados perdidos----> DESASTRE <----tempo de recuperacao----> RTO
```

### Estrategias (do mais barato ao mais caro)

#### Backup & Restore
- **RPO/RTO:** Horas
- **Custo:** Mais baixo
- **Como funciona:**
  - Backups regulares para S3 (snapshots EBS, RDS, AMIs)
  - Em caso de desastre, restaura a partir dos backups
  - Pode usar Snow Family para grandes volumes
- **Quando usar:** Dados nao criticos, tolerancia a horas de downtime

#### Pilot Light
- **RPO/RTO:** Dezenas de minutos
- **Custo:** Baixo
- **Como funciona:**
  - Componentes **core** rodando minimos na DR region (ex: RDS replica)
  - Componentes nao-core desligados
  - Em caso de desastre, escala os componentes core e inicia os demais
- **Quando usar:** Sistemas criticos com tolerancia a minutos de downtime

#### Warm Standby
- **RPO/RTO:** Minutos
- **Custo:** Medio
- **Como funciona:**
  - Versao **reduzida** do sistema rodando na DR region
  - Todos os componentes ativos mas com capacidade menor
  - Em caso de desastre, escala para capacidade total
  - Route 53 failover redireciona trafego
- **Quando usar:** Sistemas importantes que precisam de recuperacao rapida

#### Multi-Site Active/Active
- **RPO/RTO:** Tempo real (near-zero)
- **Custo:** Mais alto
- **Como funciona:**
  - Sistema **completo** rodando em multiplas regioes
  - Trafego distribuido entre regioes (Route 53 latency/weighted)
  - DynamoDB Global Tables, Aurora Global Database
  - Em caso de falha, trafego redireciona automaticamente
- **Quando usar:** Sistemas mission-critical com zero-tolerance para downtime

### Comparacao Visual

| Estrategia | RPO | RTO | Custo | Complexidade |
|-----------|-----|-----|-------|-------------|
| Backup & Restore | Horas | Horas | $ | Baixa |
| Pilot Light | Minutos | Dezenas de min | $$ | Media |
| Warm Standby | Minutos | Minutos | $$$ | Media-Alta |
| Multi-Site Active/Active | Near-zero | Near-zero | $$$$ | Alta |

---

## 2. Multi-AZ vs Multi-Region

### Multi-AZ
- **Proposito:** Alta disponibilidade dentro de uma regiao
- **Protege contra:** Falha de AZ individual
- **Latencia:** Muito baixa entre AZs (mesma regiao)
- **Custo:** Moderado
- **Exemplos:**
  - RDS Multi-AZ (failover automatico)
  - ELB distribui trafego entre AZs
  - ASG em multiplas AZs
  - EFS (multi-AZ por padrao)

### Multi-Region
- **Proposito:** Disaster Recovery e latencia global
- **Protege contra:** Falha de regiao inteira
- **Latencia:** Maior entre regioes
- **Custo:** Mais alto (dados duplicados, infraestrutura duplicada)
- **Exemplos:**
  - Aurora Global Database
  - DynamoDB Global Tables
  - S3 Cross-Region Replication
  - Route 53 failover entre regioes

### Quando usar cada um
- **Multi-AZ** = padrao para qualquer aplicacao em producao
- **Multi-Region** = quando compliance exige, quando precisa de baixa latencia global, ou quando RPO/RTO precisa ser near-zero

---

## 3. Arquiteturas de Alta Disponibilidade

### Padroes Comuns

#### Web Application HA
```
Route 53 (DNS Failover)
    |
CloudFront (CDN)
    |
ALB (Multi-AZ)
    |
ASG (Multi-AZ) com EC2
    |
RDS Multi-AZ + Read Replicas
```

### Stateless vs Stateful

| Aspecto | Stateless | Stateful |
|---------|-----------|---------|
| Sessao | Armazenada externamente | Armazenada na instancia |
| Scaling | Facil (qualquer instancia serve) | Dificil (sessao presa) |
| Failover | Transparente | Pode perder sessao |
| Recomendacao | **Sempre preferir** | Evitar quando possivel |

### Gerenciamento de Sessao
- **ElastiCache (Redis)** - armazena sessoes externamente (rapido, in-memory)
- **DynamoDB** - armazena sessoes (duravel, serverless)
- **Sticky Sessions (ALB)** - nao recomendado para HA (mas util em casos especificos)
- **S3** - para dados de sessao maiores

### Health Checks
- **ELB Health Checks** - verifica saude dos targets (HTTP, TCP)
- **Route 53 Health Checks** - verifica endpoints, outros health checks, CloudWatch alarms
- **ASG Health Checks** - EC2 status checks ou ELB health checks
- **Calculated Health Checks** - combina multiplos health checks (AND/OR)

---

## 4. AWS Backup

### Componentes
- **Backup Plans** - define frequencia, retencao, transicao para cold storage
- **Backup Vaults** - conteiners para backups (podem ter Vault Lock)
- **Backup Jobs** - execucoes individuais de backup
- **Recovery Points** - backups individuais

### Servicos Suportados
EC2, EBS, RDS, Aurora, DynamoDB, EFS, FSx, Storage Gateway, S3, DocumentDB, Neptune, Timestream, VMware (on-premises)

### Recursos
- **Cross-Region Backup** - copia backups para outra regiao (DR)
- **Cross-Account Backup** - copia backups para outra conta (seguranca)
- **Vault Lock** - WORM (Write Once Read Many)
  - Impede delecao de backups (compliance)
  - Nem o root pode deletar quando habilitado
- **Point-in-Time Recovery (PITR)** - para DynamoDB, RDS, Aurora
- **Backup Audit Manager** - monitorar compliance de backups

### Lifecycle
- Transition to cold storage apos N dias (reduz custo)
- Delete apos N dias (retencao)

---

## 5. AWS Fault Injection Service (FIS)

### Conceitos
- Servico de **chaos engineering** gerenciado
- Injeta falhas controladas para testar resiliencia

### Componentes
- **Experiment Templates** - define as acoes de falha
- **Actions** - tipos de falha a injetar:
  - **EC2:** stop/terminate/reboot instances
  - **ECS:** drain container instances
  - **RDS:** failover
  - **Network:** latencia, perda de pacotes, blackhole
  - **API:** throttle AWS API calls
- **Targets** - recursos afetados (filtros por tag, %, etc.)
- **Stop Conditions** - safety controls (CloudWatch alarm que para o experimento)

### Processo
1. Criar experiment template
2. Definir acoes e targets
3. Configurar stop conditions (safety)
4. Executar experimento
5. Observar comportamento do sistema
6. Melhorar resiliencia com base nos resultados

### Casos de Uso
- Validar que Auto Scaling funciona corretamente
- Testar failover de RDS Multi-AZ
- Verificar comportamento com latencia de rede
- Simular falha de AZ

---

## 6. AWS Elastic Disaster Recovery (DRS)

### Caracteristicas
- **Continuous block-level replication** de servidores para AWS
- Substitui o CloudEndure Disaster Recovery
- Funciona com servidores fisicos, VMware, Hyper-V, outros clouds

### Como Funciona
1. **Agente** instalado nos servidores de origem
2. Replicacao continua para **staging area** na AWS (instancias EC2 de baixo custo)
3. Em caso de desastre: **launch drill/recovery instances** (tamanho real)
4. Failback quando infraestrutura original estiver restaurada

### Beneficios
- RPO em segundos (replicacao continua)
- RTO em minutos (launch de instancias pre-configuradas)
- Sem impacto na performance do servidor de origem
- Drill testing sem afetar replicacao

### Diferenca de DR Tradicional
- DR Tradicional: manter data center secundario ocioso (caro)
- DRS: usa staging area de baixo custo, escala apenas quando necessario

---

## Pontos-Chave para o Exame

- **Backup & Restore** = mais barato, maior RPO/RTO; **Multi-Site** = mais caro, menor RPO/RTO
- **Pilot Light** = core services minimos; **Warm Standby** = todos services em escala reduzida
- **Multi-AZ** = HA padrao; **Multi-Region** = DR ou latencia global
- **Stateless** sempre preferivel; sessoes em **ElastiCache** ou **DynamoDB**
- **AWS Backup Vault Lock** = WORM para compliance (irrevogavel)
- **FIS** = chaos engineering gerenciado com safety controls
- **DRS** = replicacao continua, RPO segundos, RTO minutos
- Route 53 Failover = componente essencial de DR multi-region

---

## Practice Questions

**Question 1:**
A company needs a disaster recovery solution with an RPO of 1 hour and an RTO of 4 hours. The solution must be the MOST cost-effective. Which DR strategy should they use?

A) Multi-Site Active/Active
B) Warm Standby
C) Pilot Light
D) Backup & Restore

**Answer: D**
Backup & Restore typically achieves RPO/RTO of hours, which meets the requirement (1 hour RPO with frequent backups, 4 hour RTO). It's the most cost-effective DR strategy since no infrastructure runs in the DR region until needed.

---

**Question 2:**
A financial services company requires near-zero RPO and RTO for their trading application. Users are located globally and need low-latency access. Which DR strategy should they implement?

A) Backup & Restore
B) Pilot Light
C) Warm Standby
D) Multi-Site Active/Active

**Answer: D**
Multi-Site Active/Active provides near-zero RPO and RTO with the application running at full capacity in multiple regions. It also provides low-latency access for global users since traffic is routed to the nearest region.

---

**Question 3:**
A company runs a web application on EC2 instances behind an ALB. Users report that when instances are replaced during scaling events, their shopping cart data is lost. How should the architect fix this?

A) Enable sticky sessions on the ALB
B) Store session data in Amazon ElastiCache Redis
C) Increase the instance size to prevent scaling
D) Use EC2 instance store for session data

**Answer: B**
Storing session data externally in ElastiCache Redis makes the application stateless. Sessions persist regardless of which instance serves the request or when instances are added/removed. Sticky sessions are not reliable during scale-in events.

---

**Question 4:**
A company wants to test whether their Auto Scaling group properly handles the loss of an entire Availability Zone. Which AWS service can help simulate this scenario safely?

A) AWS CloudFormation
B) AWS Fault Injection Service (FIS)
C) Amazon Inspector
D) AWS Trusted Advisor

**Answer: B**
AWS FIS is a managed chaos engineering service that can simulate AZ failures by stopping/terminating instances in a specific AZ. Stop conditions ensure the experiment can be halted if it causes unexpected issues.

---

**Question 5:**
A company needs to replicate their on-premises VMware servers to AWS for disaster recovery with an RPO of seconds and RTO of minutes. Which service should they use?

A) AWS DataSync
B) AWS Migration Hub
C) AWS Elastic Disaster Recovery (DRS)
D) AWS Backup

**Answer: C**
AWS Elastic Disaster Recovery provides continuous block-level replication (RPO in seconds) and can launch recovery instances in minutes (RTO in minutes). It supports VMware and other on-premises environments.

---

**Question 6:**
A company stores critical backups using AWS Backup. Regulatory requirements mandate that backups cannot be deleted by anyone, including the root user, for 7 years. Which feature should they enable?

A) S3 Object Lock
B) AWS Backup Vault Lock
C) IAM policy denying backup deletion
D) AWS Config rule for backup compliance

**Answer: B**
AWS Backup Vault Lock implements WORM (Write Once Read Many) policy. Once enabled in compliance mode, even the root user cannot delete backups before the retention period expires. This meets regulatory requirements for immutable backups.

---

**Question 7:**
A company has a Pilot Light DR setup in a secondary region. The primary region fails. What steps are needed to activate the DR environment? (Select TWO)

A) Restore data from S3 backups
B) Scale up the core infrastructure (e.g., promote RDS read replica)
C) Deploy the entire application from scratch
D) Start and scale non-core components (e.g., application servers via ASG)
E) Update DNS to point to the primary region

**Answer: B, D**
In a Pilot Light setup, core components (like database replicas) are already running at minimum capacity. During failover, you need to: (B) scale up/promote core infrastructure and (D) start and scale non-core components like application servers.

---

**Question 8:**
An application uses RDS MySQL with Multi-AZ. The primary instance fails. What happens?

A) The application must be manually reconfigured to connect to the standby
B) AWS automatically updates the DNS CNAME to point to the standby instance
C) A new instance is launched from the latest backup
D) The application experiences downtime until a new instance is provisioned

**Answer: B**
In RDS Multi-AZ, failover is automatic. AWS updates the DNS CNAME record to point to the standby instance, which is promoted to primary. Applications using the RDS endpoint automatically connect to the new primary without configuration changes.

---

**Question 9:**
A company wants to implement DR for their application across two AWS regions. They need the database to be writable in both regions simultaneously. Which database solution supports this?

A) RDS MySQL with Cross-Region Read Replica
B) Aurora Global Database
C) DynamoDB Global Tables
D) RDS Multi-AZ

**Answer: C**
DynamoDB Global Tables provide active-active multi-region replication, allowing writes in any region. Aurora Global Database has one writable primary region and read-only secondary regions. RDS Read Replicas are also read-only.

---

**Question 10:**
A solutions architect is comparing Warm Standby and Pilot Light DR strategies. Which statement correctly describes the difference?

A) Pilot Light runs all services at reduced capacity; Warm Standby runs only core services
B) Warm Standby runs all services at reduced capacity; Pilot Light runs only core services at minimum
C) Both strategies are identical but differ in cost
D) Pilot Light has lower RTO than Warm Standby

**Answer: B**
Warm Standby runs a scaled-down version of the full environment (all services active at reduced capacity). Pilot Light runs only the core/critical services (like database replication) at minimum, with non-core services stopped until needed.
