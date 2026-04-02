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

### 📖 Leitura Recomendada - Documentacao Oficial

- [Disaster Recovery of Workloads on AWS (Whitepaper)](https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html)
- [AWS Well-Architected - Reliability Pillar](https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/welcome.html)
- [RPO and RTO Concepts](https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/recovery-objectives.html)

### Practice Questions - DR Strategies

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
A company has a Pilot Light DR setup in a secondary region. The primary region fails. What steps are needed to activate the DR environment? (Select TWO)

A) Restore data from S3 backups
B) Scale up the core infrastructure (e.g., promote RDS read replica)
C) Deploy the entire application from scratch using CloudFormation
D) Start and scale non-core components (e.g., application servers via ASG)
E) Update DNS to point to the primary region

**Answer: B, D**
In a Pilot Light setup, core components (like database replicas) are already running at minimum capacity. During failover, you need to: (B) scale up/promote core infrastructure and (D) start and scale non-core components like application servers.

---

**Question 4:**
A solutions architect is comparing Warm Standby and Pilot Light DR strategies. Which statement correctly describes the difference?

A) Pilot Light runs all services at reduced capacity; Warm Standby runs only core services
B) Warm Standby runs all services at reduced capacity; Pilot Light runs only core services at minimum
C) Both strategies are identical but differ only in cost
D) Pilot Light has lower RTO than Warm Standby

**Answer: B**
Warm Standby runs a scaled-down version of the full environment (all services active at reduced capacity). Pilot Light runs only the core/critical services (like database replication) at minimum, with non-core services stopped until needed.

---

**Question 5:**
A company wants to implement Backup & Restore DR strategy for their application. They use EC2, RDS, and EBS volumes. Which combination of services should they use for backups? (Select TWO)

A) AWS Backup for centralized backup management
B) Real-time replication with DRS
C) AMIs for EC2 instances and automated RDS snapshots
D) DynamoDB Global Tables
E) Route 53 health checks

**Answer: A, C**
AWS Backup provides centralized backup management across multiple services. AMIs capture EC2 configurations and EBS data, while RDS automated snapshots backup databases. These are the core components of a Backup & Restore strategy.

---

**Question 6:**
A company runs a critical application with an RPO of 5 minutes and an RTO of 30 minutes. They want to minimize costs while meeting these requirements. Which DR strategy is MOST appropriate?

A) Backup & Restore
B) Pilot Light
C) Warm Standby
D) Multi-Site Active/Active

**Answer: B**
Pilot Light achieves RPO of minutes (through continuous data replication) and RTO of tens of minutes (by scaling up core and starting non-core components). It's less costly than Warm Standby while still meeting the 5-minute RPO and 30-minute RTO requirements.

---

**Question 7:**
During a DR drill, a company discovers that their Warm Standby environment in the secondary region takes 45 minutes to scale to full production capacity. The business requires an RTO of 15 minutes. What should they do?

A) Switch to Backup & Restore to reduce complexity
B) Pre-provision more capacity in the standby region to reduce scaling time
C) Switch to Multi-Site Active/Active
D) Add more Availability Zones in the primary region

**Answer: B**
If Warm Standby is too slow to scale, increasing the baseline capacity in the standby region reduces the time needed to reach full production capacity. Alternatively, switching to Multi-Site Active/Active (option C) would also work but at significantly higher cost. Pre-provisioning more capacity is the most direct improvement.

---

**Question 8:**
A company uses Pilot Light DR with an RDS read replica in the DR region. The primary region experiences a complete failure. What must happen to the database in the DR region?

A) Create a new RDS instance from the latest snapshot
B) Promote the read replica to a standalone primary instance
C) Enable Multi-AZ on the existing read replica
D) Restore the database from an S3 backup

**Answer: B**
In Pilot Light with an RDS read replica, the replica must be promoted to a standalone primary (writable) instance during failover. This is faster than restoring from snapshots and provides lower RPO since the replica has near-real-time data.

---

**Question 9:**
A global e-commerce company implements Multi-Site Active/Active DR. Which database solution allows writes in both regions simultaneously?

A) RDS MySQL with Cross-Region Read Replica
B) Aurora Global Database
C) DynamoDB Global Tables
D) RDS Multi-AZ with standby in another region

**Answer: C**
DynamoDB Global Tables provide active-active multi-region replication, allowing writes in any region. Aurora Global Database has one writable primary region and read-only secondary regions. RDS read replicas and Multi-AZ standby are also read-only.

---

**Question 10:**
A company is implementing DR across two AWS regions. They need Route 53 to automatically redirect traffic to the DR region when the primary becomes unhealthy. Which Route 53 routing policy and feature should they use?

A) Simple routing with health checks
B) Failover routing policy with health checks
C) Weighted routing policy with equal weights
D) Latency-based routing with health checks

**Answer: B**
Route 53 Failover routing policy with health checks is specifically designed for DR scenarios. It routes traffic to the primary region when healthy and automatically fails over to the secondary region when the primary health check fails.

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
  - ElastiCache Multi-AZ (Redis)

### Multi-Region
- **Proposito:** Disaster Recovery e latencia global
- **Protege contra:** Falha de regiao inteira
- **Latencia:** Maior entre regioes
- **Custo:** Mais alto (dados duplicados, infraestrutura duplicada)
- **Exemplos:**
  - Aurora Global Database (1 writer region, ate 5 read regions, failover < 1 min)
  - DynamoDB Global Tables (active-active, multi-region writes)
  - S3 Cross-Region Replication (CRR)
  - Route 53 failover entre regioes
  - CloudFront para distribuicao global de conteudo

### Quando usar cada um
- **Multi-AZ** = padrao para qualquer aplicacao em producao
- **Multi-Region** = quando compliance exige, quando precisa de baixa latencia global, ou quando RPO/RTO precisa ser near-zero

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Global Infrastructure](https://aws.amazon.com/about-aws/global-infrastructure/)
- [Multi-AZ Deployments for RDS](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.html)
- [Aurora Global Database](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database.html)
- [DynamoDB Global Tables](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GlobalTables.html)

### Practice Questions - Multi-AZ vs Multi-Region

**Question 1:**
A company runs a production web application and wants to protect against the failure of a single data center. They want automatic failover with minimal latency impact. What is the recommended approach?

A) Deploy across multiple AWS Regions
B) Deploy across multiple Availability Zones within a single Region
C) Deploy to a single AZ with frequent backups
D) Deploy to an on-premises data center as a backup

**Answer: B**
Multi-AZ deployment protects against single data center (AZ) failures with very low latency between AZs. It's the standard approach for production workloads and more cost-effective than Multi-Region for this requirement.

---

**Question 2:**
A company needs their database to survive a complete AWS Region failure with minimal data loss. They currently use Amazon Aurora MySQL. Which feature should they enable?

A) Aurora Multi-AZ with Read Replicas
B) Aurora Global Database
C) Aurora Serverless v2
D) RDS Cross-Region Read Replicas

**Answer: B**
Aurora Global Database replicates data across Regions with typically less than 1 second of replication lag. In case of a Region failure, a secondary Region can be promoted to primary in less than 1 minute, providing cross-Region DR with minimal data loss.

---

**Question 3:**
A company has users on three continents and needs to provide low-latency read access to their DynamoDB data globally. Writes occur primarily in us-east-1. Which solution should they implement?

A) DynamoDB with DAX in us-east-1
B) DynamoDB Global Tables in regions close to each continent
C) DynamoDB with CloudFront caching
D) DynamoDB cross-region replication with Lambda

**Answer: B**
DynamoDB Global Tables replicate data across multiple Regions, providing low-latency read (and write) access to users on each continent from the nearest Region.

---

**Question 4:**
An application uses RDS MySQL Multi-AZ. The primary instance fails. What is the expected behavior?

A) Manual intervention is required to promote the standby
B) AWS automatically updates the DNS CNAME to point to the standby instance
C) A new instance is launched from the latest automated backup
D) The application must reconnect using a new endpoint

**Answer: B**
In RDS Multi-AZ, failover is automatic. AWS updates the DNS CNAME record to point to the standby instance, which is promoted to primary. Applications using the RDS endpoint automatically connect to the new primary with no endpoint change required.

---

**Question 5:**
A company replicates S3 data to a secondary region for disaster recovery using Cross-Region Replication (CRR). Which statement about CRR is TRUE?

A) CRR replicates existing objects automatically when enabled
B) CRR only replicates new objects added after replication is enabled
C) CRR provides synchronous replication
D) CRR automatically fails over read requests to the secondary region

**Answer: B**
S3 CRR only replicates new objects added after replication rules are configured. To replicate existing objects, S3 Batch Replication must be used separately. CRR is asynchronous and does not provide automatic failover.

---

**Question 6:**
A company has an ElastiCache Redis cluster in a single AZ. They want to protect against AZ failure. What should they do?

A) Create a backup to S3 and restore in another AZ if needed
B) Enable Multi-AZ with automatic failover and read replicas in other AZs
C) Use ElastiCache Memcached instead
D) Deploy the application in a single AZ with the cache

**Answer: B**
ElastiCache Redis supports Multi-AZ with automatic failover. Replica nodes in different AZs provide high availability, and if the primary fails, a replica is automatically promoted to primary.

---

**Question 7:**
A global application needs to serve both reads and writes from any region with single-digit millisecond latency. Which database solution supports this?

A) Aurora Global Database
B) RDS Multi-AZ with Read Replicas
C) DynamoDB Global Tables
D) ElastiCache Global Datastore

**Answer: C**
DynamoDB Global Tables provide active-active multi-region capability where both reads and writes can occur in any region with single-digit millisecond latency. Aurora Global Database only supports writes in the primary region.

---

**Question 8:**
A company needs to ensure that their Auto Scaling group instances are distributed across multiple Availability Zones. If one AZ becomes unhealthy, traffic should be automatically routed to healthy AZs. Which components are needed? (Select TWO)

A) Route 53 failover routing policy
B) Application Load Balancer configured with multiple AZ subnets
C) ASG configured with subnets in multiple AZs
D) CloudFront distribution
E) VPC peering between AZs

**Answer: B, C**
An ALB configured across multiple AZ subnets automatically distributes traffic and stops routing to unhealthy targets. An ASG configured with subnets in multiple AZs launches instances across AZs and replaces unhealthy instances.

---

**Question 9:**
A company wants to use Aurora Global Database for DR. During a regional failover, how long does it typically take to promote a secondary region?

A) Less than 1 minute
B) 5-10 minutes
C) 30 minutes
D) 1-2 hours

**Answer: A**
Aurora Global Database can promote a secondary region to the primary role in typically less than 1 minute. The replication lag is usually less than 1 second, providing near-zero RPO.

---

**Question 10:**
A company deploys their application using Multi-AZ architecture but discovers that a regional AWS service outage affects all AZs in their region. What additional measure should they implement?

A) Add more AZs within the same region
B) Implement a Multi-Region DR strategy
C) Increase the number of instances in each AZ
D) Use dedicated hosts for better isolation

**Answer: B**
A regional outage affects all AZs in that region. Multi-Region architecture is required to protect against full regional failures. This can be any DR strategy (Pilot Light, Warm Standby, or Active/Active) depending on RPO/RTO requirements.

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

### Auto Healing
- **ASG** - substitui instancias que falham nos health checks
- **ECS Service** - mantem desired count de tasks
- **Lambda** - sem infraestrutura para falhar, auto retry
- **RDS Multi-AZ** - failover automatico para standby

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Well-Architected - Reliability Pillar](https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/welcome.html)
- [Elastic Load Balancing Health Checks](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html)
- [Route 53 Health Checks](https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/health-checks-types.html)
- [Auto Scaling Groups](https://docs.aws.amazon.com/autoscaling/ec2/userguide/auto-scaling-groups.html)

### Practice Questions - High Availability Architectures

**Question 1:**
A company runs a web application on EC2 instances behind an ALB. Users report that when instances are replaced during scaling events, their shopping cart data is lost. How should the architect fix this?

A) Enable sticky sessions on the ALB
B) Store session data in Amazon ElastiCache Redis
C) Increase the instance size to prevent scaling
D) Use EC2 instance store for session data

**Answer: B**
Storing session data externally in ElastiCache Redis makes the application stateless. Sessions persist regardless of which instance serves the request or when instances are added/removed. Sticky sessions are not reliable during scale-in events or instance failures.

---

**Question 2:**
A three-tier web application needs to be highly available. The application tier uses EC2 instances in an ASG behind an ALB. The ALB health check returns healthy, but the application is returning errors. What should the architect change?

A) Switch from TCP health checks to HTTP health checks targeting the application endpoint
B) Increase the health check interval
C) Decrease the healthy threshold
D) Use EC2 status checks instead of ELB health checks

**Answer: A**
TCP health checks only verify that the port is open, not that the application is functioning correctly. HTTP health checks with a specific path (e.g., /health) verify that the application can process requests and return expected responses.

---

**Question 3:**
A web application stores user sessions on the local file system of EC2 instances. During peak hours, the ASG adds instances, but new instances don't have existing user sessions. What is the BEST solution?

A) Use NFS to share session files across instances
B) Migrate session storage to DynamoDB
C) Configure ALB sticky sessions with long duration
D) Pre-warm new instances with session data from S3

**Answer: B**
Migrating session storage to DynamoDB externalizes state, making the application truly stateless. DynamoDB provides low-latency, highly available, serverless session storage that all instances can access equally.

---

**Question 4:**
An application uses Route 53 with a failover routing policy. The primary endpoint health check fails, but Route 53 doesn't redirect traffic to the secondary. What could be the issue?

A) The secondary endpoint doesn't have a health check configured
B) The failover record type is set to Primary for both records
C) Route 53 health checks take 24 hours to propagate
D) The TTL on the DNS record is set too high

**Answer: B**
For failover routing to work, one record must be set as Primary and the other as Secondary. If both are set to Primary, Route 53 cannot determine which is the failover target. Also, the primary must have health checks enabled and associated with the record.

---

**Question 5:**
A company wants to implement a highly available architecture that automatically replaces unhealthy EC2 instances. Which combination of services achieves this? (Select TWO)

A) Auto Scaling Group with ELB health checks
B) CloudWatch Events to manually restart instances
C) Application Load Balancer with health checks
D) Route 53 with simple routing
E) EC2 Auto Recovery

**Answer: A, C**
An ALB performs health checks on targets and routes traffic only to healthy instances. An ASG configured with ELB health checks detects unhealthy instances (as reported by the ALB) and automatically replaces them, maintaining the desired capacity.

---

**Question 6:**
A company runs a stateless web application across 3 AZs with an ASG minimum of 6 instances. During a simulated AZ failure (one AZ goes down), 2 instances are lost. How many instances does the ASG need to maintain availability?

A) 4 instances across 2 remaining AZs
B) 6 instances across 2 remaining AZs
C) 6 instances across 3 AZs after recovery
D) 8 instances across 2 remaining AZs

**Answer: B**
The ASG maintains the minimum capacity of 6 instances. When 2 instances are lost due to AZ failure, the ASG launches 2 new instances in the remaining healthy AZs to maintain the minimum of 6.

---

**Question 7:**
An architect needs to design a system where the application can handle the failure of an entire Availability Zone without any manual intervention. Which services should be used for the compute and database layers? (Select TWO)

A) EC2 instances in a single AZ with EBS snapshots
B) Auto Scaling Group spanning multiple AZs behind an ALB
C) RDS Single-AZ with automated backups
D) RDS Multi-AZ deployment
E) DynamoDB single-region table

**Answer: B, D**
An ASG spanning multiple AZs with an ALB automatically distributes traffic and replaces failed instances across AZs. RDS Multi-AZ provides automatic database failover to a standby in a different AZ with no manual intervention.

---

**Question 8:**
A company uses Route 53 Calculated Health Checks to monitor their application. They have 5 individual health checks and want the application to be considered unhealthy only if 3 or more health checks fail. How should they configure the Calculated Health Check?

A) Set the health threshold to 3 with OR logic
B) Set the health threshold to 3 with AND logic
C) Set the health threshold to 2 (report unhealthy when fewer than 3 are healthy)
D) Create 3 separate failover records

**Answer: C**
A Calculated Health Check with a health threshold of 2 means the application is considered healthy when at least 3 out of 5 child health checks are healthy. If 3 or more fail (fewer than 3 healthy), the calculated check reports unhealthy.

---

**Question 9:**
A serverless application uses API Gateway, Lambda, and DynamoDB. The company wants to ensure high availability. Which statement is TRUE about the availability of this architecture?

A) Lambda needs Multi-AZ configuration for high availability
B) DynamoDB requires Multi-AZ configuration to be enabled
C) All three services are inherently highly available across multiple AZs
D) API Gateway requires ALB for high availability

**Answer: C**
API Gateway, Lambda, and DynamoDB are all managed services that are inherently highly available across multiple AZs within a Region. No additional Multi-AZ configuration is needed for these services.

---

**Question 10:**
A company has an ALB with sticky sessions enabled. They notice that during high-traffic periods, some instances are overloaded while others are underutilized. What is the BEST long-term solution?

A) Increase the stickiness duration
B) Remove sticky sessions and externalize session state to ElastiCache
C) Add more instances to handle the load
D) Switch from ALB to NLB

**Answer: B**
Sticky sessions cause uneven load distribution because returning users are always sent to the same instance. Removing sticky sessions and externalizing state (to ElastiCache or DynamoDB) allows the ALB to distribute traffic evenly across all instances.

---

## 4. AWS Backup e Estrategias de Backup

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
- **Legal Hold** - previne delecao de recovery points especificos para fins legais

### Lifecycle
- Transition to cold storage apos N dias (reduz custo)
- Delete apos N dias (retencao)

### Estrategias de Backup
- **RPO-driven** - frequencia de backup baseada no RPO desejado
- **Tiered storage** - mover backups antigos para cold storage (custo menor)
- **Cross-region** - protecer contra falhas regionais
- **Cross-account** - protecer contra comprometimento de conta
- **Tag-based** - usar tags para selecionar recursos para backup automaticamente

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Backup Overview](https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html)
- [AWS Backup Vault Lock](https://docs.aws.amazon.com/aws-backup/latest/devguide/vault-lock.html)
- [AWS Backup Cross-Account Management](https://docs.aws.amazon.com/aws-backup/latest/devguide/manage-cross-account.html)
- [AWS Backup Audit Manager](https://docs.aws.amazon.com/aws-backup/latest/devguide/backup-audit-manager.html)

### Practice Questions - AWS Backup

**Question 1:**
A company stores critical backups using AWS Backup. Regulatory requirements mandate that backups cannot be deleted by anyone, including the root user, for 7 years. Which feature should they enable?

A) S3 Object Lock in Governance mode
B) AWS Backup Vault Lock in Compliance mode
C) IAM policy denying backup deletion
D) AWS Config rule for backup compliance

**Answer: B**
AWS Backup Vault Lock in Compliance mode implements WORM (Write Once Read Many) policy. Once enabled, even the root user cannot delete backups before the retention period expires. Governance mode allows authorized users to override, but Compliance mode is irrevocable.

---

**Question 2:**
A company needs to backup resources across 5 AWS accounts in their organization centrally. Each account has EC2, RDS, and DynamoDB resources. What is the MOST efficient approach?

A) Create backup plans in each individual account
B) Use AWS Backup with cross-account management via AWS Organizations
C) Use Lambda functions to copy backups between accounts
D) Create AMIs and database snapshots manually in each account

**Answer: B**
AWS Backup supports cross-account backup management through AWS Organizations. A central backup account can create and manage backup policies across all member accounts, providing centralized control and compliance.

---

**Question 3:**
A company has a backup plan that retains backups for 90 days. They want to reduce storage costs for backups older than 30 days. What should they configure?

A) Delete backups older than 30 days
B) Configure lifecycle policy to transition backups to cold storage after 30 days
C) Use S3 Intelligent-Tiering for backup storage
D) Compress backups older than 30 days

**Answer: B**
AWS Backup lifecycle policies can transition recovery points from warm to cold storage after a specified number of days. Cold storage is significantly cheaper, reducing costs for older backups while still maintaining them for the full retention period.

---

**Question 4:**
A company uses AWS Backup to protect their DynamoDB tables. They need to restore a table to a specific point in time (3 hours ago) when a bad deployment corrupted data. Which feature supports this?

A) AWS Backup on-demand backup and restore
B) DynamoDB Point-in-Time Recovery (PITR) through AWS Backup
C) DynamoDB table export to S3
D) DynamoDB Streams replay

**Answer: B**
DynamoDB PITR, managed through AWS Backup, allows restoring a table to any second within the last 35 days. This is ideal for recovering from data corruption events by restoring to a point before the corruption occurred.

---

**Question 5:**
A company wants to ensure all their EC2 instances and RDS databases are backed up according to policy. They need to receive alerts when resources are not compliant. Which AWS Backup feature should they use?

A) AWS CloudTrail
B) AWS Backup Audit Manager
C) Amazon CloudWatch Alarms
D) AWS Config Rules

**Answer: B**
AWS Backup Audit Manager monitors backup compliance against defined policies (backup frequency, retention, encryption, etc.) and generates compliance reports. It can alert when resources are not being backed up according to policy.

---

**Question 6:**
A company needs to copy their AWS Backup recovery points to a different region for disaster recovery. The destination region must also have immutable backups. How should they configure this?

A) Create separate backup plans in each region
B) Configure cross-region copy in the backup plan and enable Vault Lock in the destination vault
C) Use S3 Cross-Region Replication for backup data
D) Manually copy backups using AWS CLI scripts

**Answer: B**
AWS Backup supports cross-region copy rules within backup plans. The destination backup vault in the DR region can have Vault Lock enabled for immutability, providing both geographic redundancy and compliance protection.

---

**Question 7:**
A company manages 500 EC2 instances with varying backup requirements. Production instances need daily backups retained for 90 days, while development instances need weekly backups retained for 30 days. What is the MOST efficient way to manage this?

A) Create individual backup plans for each instance
B) Use tag-based backup plans (tag instances as "prod" or "dev" and create two backup plans)
C) Create a single backup plan with the most conservative settings
D) Use Lambda to create custom backup scripts

**Answer: B**
Tag-based resource assignment in AWS Backup allows automatic backup plan association based on resource tags. Two backup plans (production and development) with different schedules and retention can automatically protect resources based on their tags.

---

**Question 8:**
An auditor asks for proof that all EBS volumes in the company's AWS account are backed up daily. Which approach provides this evidence?

A) Export CloudTrail logs showing backup API calls
B) Generate an AWS Backup Audit Manager report showing backup compliance
C) List all EBS snapshots in the account
D) Check AWS Config for EBS volume configurations

**Answer: B**
AWS Backup Audit Manager provides compliance reports that show whether resources meet backup policies. It can demonstrate that all EBS volumes are backed up according to the required schedule, providing auditable evidence.

---

**Question 9:**
A company uses AWS Backup Vault Lock in Compliance mode. A developer accidentally created a backup with incorrect data and wants to delete it. What can be done?

A) The root user can delete the backup
B) An administrator with full AWS Backup permissions can delete it
C) The backup cannot be deleted until the retention period expires
D) AWS Support can delete the backup upon request

**Answer: C**
Vault Lock in Compliance mode is immutable and irrevocable. Once applied, no one (including root and AWS Support) can delete backups before the retention period expires. This is by design for regulatory compliance.

---

**Question 10:**
A company has a legal hold requirement that prevents deletion of specific backups related to an ongoing lawsuit, even after the normal retention period expires. Which AWS Backup feature supports this?

A) Extend the backup retention period manually
B) Create a copy of the backup in a separate vault
C) Apply a Legal Hold to the relevant recovery points
D) Enable Vault Lock in Governance mode

**Answer: C**
AWS Backup Legal Hold prevents deletion of specific recovery points regardless of lifecycle policies or retention settings. It's designed for legal and compliance scenarios where specific backups must be preserved indefinitely.

---

## 5. FIS e Elastic Disaster Recovery

### AWS Fault Injection Service (FIS)

#### Conceitos
- Servico de **chaos engineering** gerenciado
- Injeta falhas controladas para testar resiliencia

#### Componentes
- **Experiment Templates** - define as acoes de falha
- **Actions** - tipos de falha a injetar:
  - **EC2:** stop/terminate/reboot instances
  - **ECS:** drain container instances
  - **RDS:** failover
  - **Network:** latencia, perda de pacotes, blackhole
  - **API:** throttle AWS API calls
  - **AZ:** simulate AZ outage
- **Targets** - recursos afetados (filtros por tag, %, etc.)
- **Stop Conditions** - safety controls (CloudWatch alarm que para o experimento)

#### Processo
1. Criar experiment template
2. Definir acoes e targets
3. Configurar stop conditions (safety)
4. Executar experimento
5. Observar comportamento do sistema
6. Melhorar resiliencia com base nos resultados

#### Casos de Uso
- Validar que Auto Scaling funciona corretamente
- Testar failover de RDS Multi-AZ
- Verificar comportamento com latencia de rede
- Simular falha de AZ
- Validar alarmes e runbooks de operacao

### AWS Elastic Disaster Recovery (DRS)

#### Caracteristicas
- **Continuous block-level replication** de servidores para AWS
- Substitui o CloudEndure Disaster Recovery
- Funciona com servidores fisicos, VMware, Hyper-V, outros clouds

#### Como Funciona
1. **Agente** instalado nos servidores de origem
2. Replicacao continua para **staging area** na AWS (instancias EC2 de baixo custo)
3. Em caso de desastre: **launch drill/recovery instances** (tamanho real)
4. Failback quando infraestrutura original estiver restaurada

#### Beneficios
- RPO em segundos (replicacao continua)
- RTO em minutos (launch de instancias pre-configuradas)
- Sem impacto na performance do servidor de origem
- Drill testing sem afetar replicacao

#### Diferenca de DR Tradicional
- DR Tradicional: manter data center secundario ocioso (caro)
- DRS: usa staging area de baixo custo, escala apenas quando necessario

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Fault Injection Service Overview](https://docs.aws.amazon.com/fis/latest/userguide/what-is.html)
- [FIS Experiment Templates](https://docs.aws.amazon.com/fis/latest/userguide/experiment-templates.html)
- [AWS Elastic Disaster Recovery Overview](https://docs.aws.amazon.com/drs/latest/userguide/what-is-drs.html)
- [DRS Architecture](https://docs.aws.amazon.com/drs/latest/userguide/architecture.html)
- [DRS Failback](https://docs.aws.amazon.com/drs/latest/userguide/failback.html)

### Practice Questions - FIS and Elastic Disaster Recovery

**Question 1:**
A company wants to test whether their Auto Scaling group properly handles the loss of an entire Availability Zone. Which AWS service can help simulate this scenario safely?

A) AWS CloudFormation
B) AWS Fault Injection Service (FIS)
C) Amazon Inspector
D) AWS Trusted Advisor

**Answer: B**
AWS FIS is a managed chaos engineering service that can simulate AZ failures by stopping/terminating instances in a specific AZ. Stop conditions ensure the experiment can be halted if it causes unexpected issues.

---

**Question 2:**
A company needs to replicate their on-premises VMware servers to AWS for disaster recovery with an RPO of seconds and RTO of minutes. Which service should they use?

A) AWS DataSync
B) AWS Migration Hub
C) AWS Elastic Disaster Recovery (DRS)
D) AWS Backup

**Answer: C**
AWS Elastic Disaster Recovery provides continuous block-level replication (RPO in seconds) and can launch recovery instances in minutes (RTO in minutes). It supports VMware and other on-premises environments.

---

**Question 3:**
A company is running an FIS experiment to test application resilience. During the experiment, a critical CloudWatch alarm triggers. What happens if stop conditions are properly configured?

A) The experiment continues but results are flagged
B) The experiment is automatically stopped to prevent further impact
C) An SNS notification is sent but the experiment continues
D) The experiment pauses and waits for manual approval

**Answer: B**
FIS stop conditions are safety mechanisms linked to CloudWatch alarms. When the alarm triggers, FIS automatically stops the experiment and rolls back actions where possible, preventing further impact to the system.

---

**Question 4:**
A company uses AWS DRS to replicate servers to AWS. During normal operations, what type of resources run in the AWS staging area?

A) Full production-sized EC2 instances
B) Lightweight, low-cost EC2 instances for replication only
C) Lambda functions processing replication data
D) No resources run until a disaster is declared

**Answer: B**
DRS uses a staging area with lightweight, low-cost EC2 instances that receive continuous block-level replication from source servers. These are not production-sized instances, keeping costs low during normal operations. Full-sized instances are only launched during drill or actual recovery.

---

**Question 5:**
A company has replicated their on-premises servers to AWS using DRS. They want to perform a disaster recovery drill without affecting ongoing replication. Is this possible?

A) No, drills stop replication and require re-initialization
B) Yes, DRS supports drill instances that don't affect ongoing replication
C) Only if replication is paused first
D) Drills can only be performed during maintenance windows

**Answer: B**
DRS supports non-disruptive recovery drills. Drill instances can be launched from the replicated data without affecting ongoing replication from the source servers, allowing regular testing of DR procedures.

---

**Question 6:**
An FIS experiment template targets 50% of EC2 instances with the tag "Environment=Production" for termination. The company has 20 production instances. How many instances will be terminated?

A) All 20 instances
B) 10 instances (50% of tagged instances)
C) A random subset of up to 10 instances
D) The experiment will fail because production instances cannot be targeted

**Answer: C**
FIS selects a random subset based on the percentage defined in the target configuration. With 50% targeting, approximately 10 of the 20 production-tagged instances will be terminated during the experiment.

---

**Question 7:**
After a disaster, a company successfully fails over to AWS using DRS. The original on-premises infrastructure is now repaired. What should they do to return to normal operations?

A) Set up a new DRS replication from AWS to on-premises
B) Use the DRS failback feature to replicate from AWS back to the original infrastructure
C) Manually copy data from AWS to on-premises
D) Continue running on AWS permanently

**Answer: B**
DRS provides a failback feature that reverses the replication direction, copying data from the AWS recovery instances back to the original on-premises infrastructure. This enables return to normal operations.

---

**Question 8:**
A company wants to validate that their RDS Multi-AZ failover works correctly and measures the actual failover time. Which FIS action should they use?

A) aws:rds:terminate-db-instance
B) aws:rds:failover-db-cluster
C) aws:ec2:stop-instances targeting the RDS instance
D) aws:rds:reboot-db-instance

**Answer: B**
FIS provides the aws:rds:failover-db-cluster action that triggers an RDS failover, allowing teams to measure actual failover time and validate that applications handle the failover gracefully.

---

**Question 9:**
A company uses DRS to replicate 50 servers. They notice high network bandwidth consumption on their source servers. What is the expected behavior after initial sync?

A) Bandwidth consumption remains high as full disk images are continuously sent
B) Only changed blocks are replicated after initial sync, reducing bandwidth
C) DRS uses application-level replication, consuming minimal bandwidth
D) Bandwidth depends on the number of DRS agents, not data changes

**Answer: B**
After the initial full sync, DRS performs continuous block-level replication, sending only changed blocks to AWS. This significantly reduces bandwidth consumption compared to the initial synchronization.

---

**Question 10:**
A company wants to use FIS to inject network latency between their application tier and database tier. The application runs on EC2 instances in a VPC. Which FIS action achieves this?

A) aws:ec2:terminate-instances
B) aws:network:disrupt-connectivity
C) aws:ec2:send-spot-instance-interruptions
D) aws:rds:failover-db-cluster

**Answer: B**
FIS provides network disruption actions (aws:network:disrupt-connectivity) that can inject latency, packet loss, or completely block connectivity between resources in a VPC. This is used to test application resilience to network degradation.

---
