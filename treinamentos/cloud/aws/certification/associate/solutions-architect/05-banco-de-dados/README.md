# Modulo 05 - Banco de Dados

## 1. Amazon RDS (Relational Database Service)

### Engines Suportadas
- MySQL, PostgreSQL, MariaDB, Oracle, SQL Server, **Amazon Aurora**

### Multi-AZ Deployments
- **Standby replica** em outra AZ (sincrono)
- Failover automatico em caso de falha (DNS atualiza para standby)
- **Nao e usado para leitura** - apenas failover
- Disponivel para todas as engines
- Failover tipico em 60-120 segundos
- **Multi-AZ DB Cluster** (novo) - 1 writer + 2 readers em AZs diferentes, usa semi-synchronous replication

### Read Replicas
- Replicas **assincronas** para offload de leitura
- Ate **15 replicas** (Aurora) ou **5 replicas** (outras engines)
- Podem ser na mesma AZ, cross-AZ ou **cross-Region**
- Podem ser promovidas a instancia standalone
- **Cross-Region Read Replica** = custo de transferencia de dados entre regioes
- **Dentro da mesma regiao** = sem custo de transferencia de dados entre AZs para replicacao

### RDS Proxy
- Pool de conexoes gerenciado
- Reduz failover time em ate 66%
- Melhora eficiencia de conexoes (Lambda -> RDS)
- Enforce IAM authentication
- Totalmente gerenciado, serverless, auto-scaling
- Nunca acessivel publicamente (deve ser acessado de dentro da VPC)

### Backups
- **Automated Backups** - retencao de 1-35 dias, PITR (point-in-time recovery)
- **Manual Snapshots** - retidos ate voce deletar
- Backup window configuravel
- Backups automaticos podem ser replicados para outra regiao

### Encryption
- Encryption at rest com KMS (deve ser habilitado na criacao)
- Para criptografar DB nao criptografado: snapshot -> copy with encryption -> restore
- Encryption in transit com SSL/TLS
- Read Replicas de um DB criptografado tambem sao criptografadas

---

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon RDS Overview](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html)
- [Amazon RDS Multi-AZ](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.html)
- [Amazon RDS Read Replicas](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html)
- [Amazon RDS Proxy](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html)
- [Amazon RDS Backup and Restore](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.html)

### Practice Questions - Amazon RDS

**Question 1:**
A company runs a production MySQL database on Amazon RDS. They need to ensure the database remains available if an AZ experiences an outage. The standby must NOT serve read traffic. Which feature should they enable?

A) Read Replicas
B) Multi-AZ deployment
C) Aurora Global Database
D) Cross-Region Read Replicas

**Answer: B**
Multi-AZ deployment provides a synchronous standby replica in another AZ with automatic failover. The standby is not used for read traffic - it exists solely for failover purposes. Read Replicas serve read traffic but do not provide automatic failover.

---

**Question 2:**
A company has an RDS PostgreSQL database that is NOT encrypted. A compliance audit now requires all databases to be encrypted at rest. What is the correct procedure?

A) Enable encryption on the existing RDS instance through the console
B) Create a snapshot, copy the snapshot with encryption enabled, and restore the encrypted snapshot to a new RDS instance
C) Use AWS KMS to encrypt the existing EBS volumes attached to the RDS instance
D) Enable TLS on the database connection string

**Answer: B**
You cannot enable encryption on an existing unencrypted RDS instance. The correct process is to create a snapshot, copy it with encryption enabled, and restore from the encrypted snapshot to a new instance. Option D addresses encryption in transit, not at rest.

---

**Question 3:**
A serverless application uses AWS Lambda functions that frequently open and close connections to an RDS MySQL database, causing the database to reach its maximum connection limit. What is the MOST operationally efficient solution?

A) Increase the max_connections parameter on the RDS instance
B) Upgrade the RDS instance to a larger instance type
C) Configure Amazon RDS Proxy between Lambda and the RDS database
D) Implement connection pooling within the Lambda function code

**Answer: C**
RDS Proxy provides managed connection pooling, which is ideal for Lambda functions that create many short-lived connections. It reduces the number of connections to the database while improving Lambda's ability to reuse connections. Lambda functions cannot maintain persistent connection pools because each invocation may run in a different execution environment.

---

**Question 4:**
An application uses an RDS MySQL Multi-AZ deployment. The application experiences heavy read traffic that degrades write performance. The application can tolerate eventually consistent reads. What should the architect do? (Select TWO)

A) Create Read Replicas and direct read traffic to them
B) Enable Multi-AZ to distribute read traffic
C) Add an ElastiCache layer for frequently accessed queries
D) Convert to Aurora to use the Multi-AZ standby for reads
E) Upgrade to a larger instance type

**Answer: A, C**
Read Replicas offload read traffic from the primary instance (A). ElastiCache can cache frequently accessed query results, further reducing read load (C). Multi-AZ standby cannot serve read traffic (B is wrong). While Aurora provides better read scaling, simply converting does not automatically use standby for reads (D is misleading). Upgrading the instance (E) is not the most effective solution.

---

**Question 5:**
A company needs to replicate their RDS PostgreSQL database to another AWS Region for disaster recovery. They want to be able to promote the replica to a standalone database in case of a regional failure. Which approach should they use?

A) RDS Multi-AZ deployment
B) Cross-Region Read Replica
C) AWS Database Migration Service (DMS)
D) RDS automated backups with cross-region copy

**Answer: B**
Cross-Region Read Replicas provide asynchronous replication to another Region and can be promoted to a standalone database for DR. Multi-AZ only works within a single Region. DMS is for migration, not ongoing replication. Automated backup copies provide point-in-time recovery but require restoring from a snapshot, which takes longer.

---

**Question 6:**
A company has an RDS database that experiences predictable read traffic spikes every day between 9 AM and 5 PM. Outside these hours, traffic is minimal. They want to minimize costs while maintaining performance during peak hours. What is the BEST approach?

A) Use RDS On-Demand instances and manually scale up/down
B) Use RDS Read Replicas with scheduled scaling actions via AWS CLI/SDK
C) Migrate to Aurora Serverless v2
D) Use Reserved Instances for the peak capacity

**Answer: C**
Aurora Serverless v2 automatically scales capacity based on demand, scaling up during peak hours and down during off-peak, and you pay only for what you use. This is ideal for predictable but variable workloads. Reserved Instances for peak capacity would waste money during off-hours. Manual scaling is operationally inefficient.

---

**Question 7:**
An application uses RDS Proxy for connection pooling. A developer wants to access the RDS Proxy endpoint from their local machine for testing. Why will this NOT work?

A) RDS Proxy does not support MySQL or PostgreSQL
B) RDS Proxy can only be accessed from within the VPC
C) RDS Proxy requires IAM authentication which is not available locally
D) RDS Proxy only works with Lambda functions

**Answer: B**
RDS Proxy is never publicly accessible. It must be accessed from within the VPC. This is a security feature by design. RDS Proxy supports multiple engines (A is wrong), works with both IAM and native DB authentication (C is misleading), and works with any application, not just Lambda (D is wrong).

---

**Question 8:**
A company creates a cross-AZ Read Replica for their RDS MySQL instance in the same Region. What are the data transfer charges for the replication traffic?

A) Standard inter-AZ data transfer charges apply
B) No charge for replication traffic within the same Region
C) Charges apply only for the first Read Replica
D) Charges depend on the amount of data replicated

**Answer: B**
AWS does not charge data transfer fees for replication traffic between the primary RDS instance and Read Replicas within the same AWS Region, even across AZs. Cross-Region replication does incur data transfer charges.

---

**Question 9:**
A company uses an RDS Multi-AZ deployment. During a planned maintenance window, how does AWS handle the update?

A) The primary instance is updated first, then the standby
B) The standby is updated first, then a failover occurs, and the old primary is updated
C) Both instances are updated simultaneously
D) The update is applied to the primary only; a new standby is created

**Answer: B**
For Multi-AZ deployments, AWS first applies maintenance to the standby, promotes it to primary (failover), then updates the old primary (now standby). This minimizes downtime to the failover duration.

---

**Question 10:**
A company has an RDS instance that needs point-in-time recovery to restore the database to a specific second within the last 30 days. Which backup strategy supports this requirement?

A) Manual snapshots taken every hour
B) Automated backups with a retention period of 30 days
C) AWS Backup with a 30-day retention policy
D) Read Replica promotion at the desired point in time

**Answer: B**
Automated backups support PITR (Point-in-Time Recovery), which allows restoring to any second within the retention period (up to 35 days). Manual snapshots only capture point-in-time of the snapshot itself, not arbitrary seconds. Read Replica promotion does not allow targeting a specific point in time.

---

## 2. Amazon Aurora

### Caracteristicas
- Compativel com **MySQL** e **PostgreSQL**
- Ate **5x** mais rapido que MySQL e **3x** mais rapido que PostgreSQL
- Storage auto-scaling de 10 GB ate **128 TB**
- **6 copias** dos dados em **3 AZs** (altamente duravel)
- Suporta perda de ate 2 copias para escrita e 3 copias para leitura

### Aurora Replicas
- Ate **15 replicas** de leitura com failover automatico
- Failover instantaneo (endpoint do reader redireciona)
- Replicas compartilham o mesmo storage (nao replicacao de dados)
- Failover priority tiers (0-15) para controlar ordem de promocao

### Aurora Endpoints
- **Cluster Endpoint (Writer)** - aponta para instancia primaria
- **Reader Endpoint** - load balancing entre replicas de leitura
- **Custom Endpoint** - subconjunto de instancias para workloads especificos
- **Instance Endpoint** - aponta para uma instancia especifica

### Aurora Serverless
- Auto-scaling de capacidade (ACUs - Aurora Capacity Units)
- Paga por segundo, escala a zero (v2 escala ate zero)
- Ideal para workloads intermitentes ou imprevisiveis
- **Aurora Serverless v2** - escala mais granularmente, suporta read replicas
- v2 pode escalar em incrementos tao pequenos quanto 0.5 ACU

### Aurora Global Database
- 1 regiao primaria (read/write) + ate 5 regioes secundarias (read-only)
- Replicacao cross-region em **menos de 1 segundo**
- Promover regiao secundaria para primaria (RPO < 1s, RTO < 1min)
- Ideal para DR e leitura global com baixa latencia
- Ate 16 read replicas por regiao secundaria

### Aurora Multi-Master
- Todos os nos podem fazer read/write
- Alta disponibilidade de escrita imediata (sem failover)
- Disponivel apenas para Aurora MySQL

### Aurora Cloning
- Cria nova instancia Aurora a partir de um cluster existente
- Usa copy-on-write - rapido e economico
- Ideal para criar ambientes de teste a partir de producao

---

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon Aurora Overview](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_AuroraOverview.html)
- [Aurora Replicas](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Replication.html)
- [Aurora Serverless v2](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2.html)
- [Aurora Global Database](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database.html)

### Practice Questions - Amazon Aurora

**Question 1:**
A company wants to deploy a relational database that stores 6 copies of data across 3 Availability Zones and supports up to 15 read replicas with automatic failover. Which database solution meets these requirements?

A) Amazon RDS MySQL with Multi-AZ
B) Amazon Aurora
C) Amazon RDS PostgreSQL with Read Replicas
D) Amazon DynamoDB with Global Tables

**Answer: B**
Aurora automatically stores 6 copies of data across 3 AZs and supports up to 15 read replicas with automatic failover. RDS MySQL Multi-AZ only has 1 standby (not 6 copies) and supports only 5 read replicas.

---

**Question 2:**
A company needs a disaster recovery solution for their Aurora MySQL database with an RPO of less than 1 second and the ability to promote a secondary region in less than 1 minute. Which feature should they use?

A) Aurora Read Replicas in another AZ
B) Aurora Multi-Master
C) Aurora Global Database
D) RDS Cross-Region Read Replicas

**Answer: C**
Aurora Global Database provides cross-region replication in less than 1 second (RPO < 1s) and can promote a secondary region to primary in less than 1 minute (RTO < 1min). Aurora Read Replicas are within the same Region. Multi-Master provides write HA within a Region, not cross-region DR.

---

**Question 3:**
An application runs on Aurora MySQL and requires that a specific set of larger read replicas handle analytics queries while smaller replicas handle application reads. How should this be configured?

A) Create two separate Aurora clusters
B) Use Aurora Custom Endpoints to group replicas by workload type
C) Use the Aurora Reader Endpoint with query routing rules
D) Configure different security groups for each replica set

**Answer: B**
Aurora Custom Endpoints allow you to define a group of instances and direct specific workloads to them. This is ideal for directing analytics queries to larger instances while application reads go to smaller instances via separate custom endpoints.

---

**Question 4:**
A startup has an application with unpredictable traffic patterns, including periods of no activity. They want a MySQL-compatible relational database that minimizes costs during idle periods. Which solution is BEST?

A) RDS MySQL with Reserved Instances
B) Aurora Provisioned with Auto Scaling
C) Aurora Serverless v2
D) RDS MySQL On-Demand with scheduled stop/start

**Answer: C**
Aurora Serverless v2 automatically scales capacity based on demand and can scale down to near-zero during idle periods. You pay only for the capacity used, making it ideal for unpredictable traffic with idle periods. RDS stop/start has limitations (max 7 days stopped) and doesn't scale granularly.

---

**Question 5:**
A company needs to create a copy of their production Aurora database for testing purposes. The production database is 5 TB. They need the test environment ready within minutes and want to minimize storage costs. What is the MOST efficient approach?

A) Create a manual snapshot and restore to a new cluster
B) Use Aurora Cloning
C) Create a Read Replica and promote it
D) Use AWS DMS to copy the data

**Answer: B**
Aurora Cloning uses a copy-on-write protocol, creating a new cluster almost instantly regardless of data size. It shares the underlying storage with the source until data is modified, minimizing initial storage costs. Snapshot restore of 5 TB would take significantly longer.

---

**Question 6:**
A company has an Aurora PostgreSQL Global Database. During a regional disaster, they need to promote the secondary region. What happens to the replication from the original primary region after promotion?

A) Replication automatically reverses direction
B) Replication continues from the original primary
C) All replication is stopped; the old primary must be removed and re-added
D) The old primary automatically becomes a secondary

**Answer: C**
When promoting a secondary region in Aurora Global Database, all replication is stopped. The old primary region's cluster must be removed from the global database and can later be re-added as a secondary. Replication does not automatically reverse.

---

**Question 7:**
An Aurora MySQL cluster has 4 read replicas with the following failover priority tiers: Replica A (Tier 0), Replica B (Tier 1), Replica C (Tier 0), Replica D (Tier 15). Replica A and Replica C have the same tier. Which replica will be promoted if the primary instance fails?

A) Replica A, because it was created first
B) Replica C, because it is alphabetically last in Tier 0
C) The replica in Tier 0 with the largest instance size; if equal, an arbitrary one
D) A random replica from any tier

**Answer: C**
Aurora selects the replica with the lowest tier number (Tier 0 in this case). If multiple replicas share the same tier, Aurora promotes the one with the largest instance size. If they also have the same size, Aurora selects one arbitrarily.

---

**Question 8:**
A company uses Aurora MySQL and wants to ensure their writer endpoint always points to the active primary instance, even after failover. How does Aurora handle this?

A) The application must update the connection string after failover
B) Aurora automatically updates the Cluster Endpoint DNS to point to the new primary
C) A Lambda function must update Route 53 records
D) The application must use the Instance Endpoint of each replica

**Answer: B**
The Aurora Cluster Endpoint (Writer Endpoint) is a DNS record that automatically points to the current primary instance. After failover, Aurora updates this DNS record to point to the newly promoted primary, requiring no application changes.

---

**Question 9:**
A company has an Aurora Global Database with a primary Region in us-east-1 and a secondary Region in eu-west-1. They want to add read replicas in the secondary Region to handle local European read traffic. How many read replicas can the secondary Region support?

A) 5
B) 10
C) 15
D) 16

**Answer: D**
Each secondary Region in an Aurora Global Database can have up to 16 read replicas, providing significant read scaling capacity in each Region.

---

**Question 10:**
A company is evaluating Aurora Serverless v2 versus Aurora Provisioned for an application with steady baseline traffic but occasional unpredictable spikes. Which statement about Aurora Serverless v2 is correct?

A) Aurora Serverless v2 cannot have read replicas
B) Aurora Serverless v2 scales in increments of 0.5 ACU
C) Aurora Serverless v2 only supports MySQL
D) Aurora Serverless v2 requires a minimum of 8 ACUs

**Answer: B**
Aurora Serverless v2 scales in increments as small as 0.5 ACU, providing fine-grained scaling. It supports both MySQL and PostgreSQL (C is wrong), supports read replicas (A is wrong), and has a minimum capacity as low as 0.5 ACU (D is wrong).

---

## 3. Amazon DynamoDB

### Conceitos Fundamentais
- Banco de dados **NoSQL** (key-value e document)
- **Serverless** - sem gerenciamento de servidores
- Latencia de **milissegundos de um digito** em qualquer escala
- Durabilidade automatica em **3 AZs**
- Tamanho maximo de um item: **400 KB**

### Chaves
- **Partition Key (PK)** - chave de hash, determina a particao
- **Sort Key (SK)** - opcional, permite ordenacao e range queries
- **Primary Key** = PK sozinha (simple) ou PK + SK (composite)

### Indices Secundarios

| Tipo | Chave | Criacao | Limite | Consistencia |
|------|-------|---------|--------|-------------|
| **GSI** (Global Secondary Index) | PK e SK diferentes da tabela | A qualquer momento | 20 por tabela | Eventually consistent |
| **LSI** (Local Secondary Index) | Mesmo PK, SK diferente | Apenas na criacao | 5 por tabela | Eventually ou strongly consistent |

- GSI tem sua propria capacidade provisionada (RCU/WCU separados)
- LSI compartilha a capacidade da tabela base
- GSI pode ser adicionado/removido a qualquer momento; LSI apenas na criacao da tabela

### Modos de Capacidade
- **Provisioned** - voce define RCU/WCU (mais barato para trafego previsivel)
  - RCU = 1 strongly consistent read/s (4 KB) ou 2 eventually consistent reads/s
  - WCU = 1 write/s (1 KB)
  - **Auto Scaling** disponivel
- **On-Demand** - escala automaticamente (mais caro, para trafego imprevisivel)
- Pode alternar entre modos a cada 24 horas

### DAX (DynamoDB Accelerator)
- Cache in-memory compativel com DynamoDB
- Latencia de **microsegundos** (vs milissegundos)
- Cache de reads (GetItem, Query, Scan)
- Cluster de ate 10 nos
- Nao beneficia writes (write-through cache)
- Ideal para read-heavy workloads com dados repetitivos

### DynamoDB Streams
- Captura mudancas na tabela em tempo real (CDC)
- Eventos: INSERT, MODIFY, DELETE
- Retencao de 24 horas
- Pode triggerar **Lambda** para processamento
- Util para replicacao, analytics, triggers
- Kinesis Data Streams for DynamoDB e uma alternativa com maior retencao e throughput

### DynamoDB Global Tables
- Tabelas replicadas em multiplas regioes
- **Active-active** (read/write em qualquer regiao)
- Requer Streams habilitado
- Replicacao em menos de 1 segundo
- Resolucao de conflitos: last writer wins

### DynamoDB Transactions
- Operacoes ACID em multiplos itens/tabelas
- TransactWriteItems e TransactGetItems
- Consomem 2x a capacidade normal (RCU/WCU)

---

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon DynamoDB Overview](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html)
- [DynamoDB Core Components](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.CoreComponents.html)
- [DynamoDB Secondary Indexes](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/SecondaryIndexes.html)
- [DynamoDB DAX](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DAX.html)
- [DynamoDB Streams](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Streams.html)
- [DynamoDB Global Tables](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GlobalTables.html)

### Practice Questions - Amazon DynamoDB

**Question 1:**
A company uses DynamoDB with provisioned capacity. They need to add a new access pattern that queries items by a different attribute than the current partition key. The table already has data and cannot be recreated. Which index type should they use?

A) Local Secondary Index (LSI)
B) Global Secondary Index (GSI)
C) Primary Key modification
D) DynamoDB Scan with filter expression

**Answer: B**
GSI can be created at any time on an existing table with a completely different partition key and sort key. LSI can only be created at table creation time. Scan with filter would read the entire table, which is inefficient and expensive.

---

**Question 2:**
A gaming application uses DynamoDB to store player profiles. The table uses player_id as the partition key. The application needs to query players by clan_id and sort by score. The results can be eventually consistent. What is the BEST approach?

A) Create an LSI with clan_id as the sort key
B) Create a GSI with clan_id as the partition key and score as the sort key
C) Use a Scan operation with a filter expression
D) Create a separate DynamoDB table for clan rankings

**Answer: B**
A GSI with clan_id as PK and score as SK allows efficient querying by clan and sorting by score. LSI cannot change the partition key (A is wrong). Scan is inefficient (C). A separate table adds complexity (D).

---

**Question 3:**
A company uses DynamoDB On-Demand mode for a table that now has predictable, steady traffic after 6 months of operation. The monthly bill is high. What should the architect recommend to reduce costs?

A) Add DAX to reduce read costs
B) Switch to Provisioned capacity mode with Auto Scaling
C) Enable DynamoDB Streams to batch operations
D) Migrate to Amazon RDS

**Answer: B**
Provisioned capacity with Auto Scaling is significantly cheaper than On-Demand for predictable traffic patterns. On-Demand charges per request and is designed for unpredictable workloads. Switching saves money while Auto Scaling handles any variations.

---

**Question 4:**
A DynamoDB table has a partition key of user_id and stores user session data. The application performs 10,000 strongly consistent reads per second, each reading items of 6 KB. How many RCUs are needed?

A) 10,000
B) 15,000
C) 20,000
D) 5,000

**Answer: C**
Each strongly consistent read of up to 4 KB requires 1 RCU. A 6 KB item requires ceiling(6/4) = 2 RCUs per read. 10,000 reads x 2 RCUs = 20,000 RCUs.

---

**Question 5:**
A company needs to process DynamoDB table changes in real-time to update a search index in OpenSearch. The processing must handle high throughput and retain change records for 7 days. Which approach is BEST?

A) DynamoDB Streams with Lambda
B) Kinesis Data Streams for DynamoDB with Lambda
C) DynamoDB Streams with Kinesis Data Firehose
D) CloudWatch Events triggered by DynamoDB

**Answer: B**
Kinesis Data Streams for DynamoDB provides higher throughput than DynamoDB Streams and supports up to 1 year of data retention (vs 24 hours for DynamoDB Streams). Since the requirement is 7 days of retention, Kinesis Data Streams is the better choice.

---

**Question 6:**
A company uses DynamoDB Global Tables for a multi-region application. Two users in different regions simultaneously update the same item's "balance" attribute. How does DynamoDB resolve this conflict?

A) The first write wins
B) The last writer wins based on timestamp
C) Both writes are rejected and the application must retry
D) DynamoDB merges the two updates

**Answer: B**
DynamoDB Global Tables uses a "last writer wins" reconciliation strategy based on timestamps. The update with the latest timestamp prevails. Applications dealing with financial data should implement application-level conflict resolution (e.g., using conditional writes).

---

**Question 7:**
A company performs DynamoDB transactions that write 5 items of 2 KB each in a single TransactWriteItems call. How many WCUs does this transaction consume?

A) 5
B) 10
C) 15
D) 20

**Answer: B**
Each transactional write consumes 2 WCUs per item (double the normal 1 WCU for items up to 1 KB). Each 2 KB item requires 2 WCU normally (ceiling(2/1) = 2), but transactional writes double this to 4 WCU per item... Actually, let me recalculate: each item is 2 KB = 2 WCU normal. Transactions double this = 4 WCU per item. 5 items x 4 = 20 WCU. Wait - the transactional cost is 2x the normal cost. Normal: ceiling(2 KB / 1 KB) = 2 WCU per item. Transaction: 2 x 2 = 4 WCU per item. 5 items x 4 = 20. The answer is D.

**Corrected Answer: D**
Each 2 KB item normally requires 2 WCUs (ceiling of item size / 1 KB). Transactional writes cost 2x normal, so each item costs 4 WCUs. 5 items x 4 WCUs = 20 WCUs total.

---

**Question 8:**
An application reads the same set of popular items from DynamoDB thousands of times per second. The data changes infrequently. The team wants to reduce costs and improve read latency. Which solution is BEST?

A) Enable DynamoDB Auto Scaling
B) Switch to On-Demand capacity mode
C) Deploy DAX in front of DynamoDB
D) Use DynamoDB Global Tables

**Answer: C**
DAX (DynamoDB Accelerator) is a fully managed in-memory cache for DynamoDB that reduces read latency from milliseconds to microseconds. It's ideal for read-heavy workloads with repeated access to the same items, reducing both latency and the number of reads hitting the table (reducing costs).

---

**Question 9:**
A company stores IoT sensor data in DynamoDB with device_id as the partition key. They have 100,000 devices but 80% of reads go to just 100 "hot" devices, causing throttling. What is the MOST effective solution?

A) Increase provisioned RCUs
B) Add DAX to cache reads for hot devices
C) Redesign the partition key to distribute reads more evenly
D) Switch to On-Demand capacity mode

**Answer: B**
DAX caches the frequently accessed items (hot partition keys), absorbing the repeated reads and preventing throttling on those partitions. Increasing RCUs or switching to On-Demand doesn't solve the hot partition problem. Redesigning the key for 100 specific devices isn't practical.

---

**Question 10:**
A company needs to track all changes to items in a DynamoDB table for auditing purposes. They need both the old and new images of each modified item. The audit records must be stored for 30 days. Which configuration meets these requirements?

A) DynamoDB Streams with NEW_AND_OLD_IMAGES view type, processed by Lambda to store in S3
B) DynamoDB Streams with KEYS_ONLY view type
C) Enable CloudTrail data events for DynamoDB
D) Use DynamoDB Point-in-Time Recovery

**Answer: A**
DynamoDB Streams with NEW_AND_OLD_IMAGES captures both the old and new versions of each item on every change. Since Streams only retain data for 24 hours, a Lambda function should process the stream and store records in S3 (or another durable store) for the 30-day retention requirement. CloudTrail captures API calls, not item-level changes.

---

## 4. Amazon ElastiCache

### Engines

| Caracteristica | Redis OSS / Valkey | Memcached |
|---------------|-------------------|-----------|
| Estruturas de dados | Sim (lists, sets, hashes) | Apenas key-value simples |
| Persistencia | Sim | Nao |
| Replicacao | Sim (Multi-AZ) | Nao |
| Cluster Mode | Sim (sharding) | Sim (sharding) |
| Backup/Restore | Sim | Nao |
| Pub/Sub | Sim | Nao |
| Multi-threaded | Nao | Sim |
| Compliance (HIPAA) | Sim | Nao |

### Estrategias de Caching

| Estrategia | Descricao | Pros | Contras |
|-----------|-----------|------|---------|
| **Lazy Loading** | Carrega no cache apenas quando requisitado | Sem dados desnecessarios | Cache miss = latencia extra |
| **Write-Through** | Escreve no cache em cada write no DB | Cache sempre atualizado | Write penalty, dados pode nao ser lidos |
| **TTL (Time to Live)** | Expira dados apos periodo | Limpa dados stale | Pode retornar dados expirados |

### Redis Cluster Mode
- **Cluster Mode Disabled** - 1 shard, 1 primary + ate 5 replicas, Multi-AZ
- **Cluster Mode Enabled** - multiplos shards, cada shard com primary + replicas
- Cluster Mode Enabled escala horizontalmente (mais shards = mais throughput)

### Casos de Uso
- Session stores (sessoes de usuario)
- Gaming leaderboards (Redis Sorted Sets)
- Cache de queries de banco de dados
- Resultados de computacao intensiva
- Rate limiting
- Pub/Sub messaging

---

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon ElastiCache Overview](https://docs.aws.amazon.com/AmazonElastiCache/latest/red-ug/WhatIs.html)
- [ElastiCache for Redis](https://docs.aws.amazon.com/AmazonElastiCache/latest/red-ug/WhatIs.html)
- [ElastiCache for Memcached](https://docs.aws.amazon.com/AmazonElastiCache/latest/mem-ug/WhatIs.html)
- [Caching Strategies](https://docs.aws.amazon.com/AmazonElastiCache/latest/red-ug/Strategies.html)

### Practice Questions - Amazon ElastiCache

**Question 1:**
A company needs to implement a caching layer for their application. The cache must support automatic failover, data persistence, and complex data structures like sorted sets for a real-time leaderboard. Which solution should they choose?

A) ElastiCache Memcached with multi-threaded nodes
B) ElastiCache Redis with Multi-AZ and cluster mode enabled
C) DynamoDB DAX
D) CloudFront caching

**Answer: B**
ElastiCache Redis supports sorted sets (for leaderboards), data persistence, and Multi-AZ with automatic failover. Memcached does not support persistence, complex data structures, or replication. DAX is specific to DynamoDB. CloudFront is for content delivery, not application-level caching.

---

**Question 2:**
A company uses a write-through caching strategy with ElastiCache Redis. They notice that most cached data is never read. What should they add to optimize cache memory usage?

A) Switch to lazy loading strategy
B) Add TTL to cached items
C) Enable Redis cluster mode
D) Increase the node size

**Answer: B**
Adding TTL (Time to Live) to cached items ensures that data written to the cache but never read will eventually expire, freeing memory. Switching entirely to lazy loading (A) would solve the problem but introduce cache misses. The best approach is combining write-through with TTL.

---

**Question 3:**
A company needs a simple, high-performance caching layer that can scale horizontally by adding more nodes. The cache only needs to store simple key-value pairs and does NOT need persistence or replication. Which solution is MOST cost-effective?

A) ElastiCache Redis with cluster mode enabled
B) ElastiCache Redis with cluster mode disabled
C) ElastiCache Memcached
D) DynamoDB DAX

**Answer: C**
Memcached is ideal for simple key-value caching with horizontal scaling (adding nodes). It's more cost-effective than Redis when persistence, replication, and complex data structures are not needed. Memcached is also multi-threaded, providing better performance for simple operations.

---

**Question 4:**
An application uses ElastiCache Redis as a session store. The Redis primary node fails. What happens in a Multi-AZ deployment?

A) All sessions are lost and users must re-authenticate
B) ElastiCache automatically promotes a read replica to primary with minimal downtime
C) The application must manually connect to a read replica
D) ElastiCache launches a new primary node from the latest backup

**Answer: B**
In a Multi-AZ Redis deployment, ElastiCache automatically detects the primary node failure and promotes a read replica to become the new primary. The DNS endpoint is updated to point to the new primary, minimizing downtime and preserving session data.

---

**Question 5:**
A company uses ElastiCache Redis Cluster Mode Enabled with 3 shards. They need to handle significantly more write throughput. What should they do?

A) Add read replicas to each shard
B) Increase the node type for each shard
C) Add more shards to the cluster
D) Enable Multi-AZ for failover

**Answer: C**
In Cluster Mode Enabled, adding more shards distributes the keyspace across more nodes, increasing write throughput (each shard has its own primary that handles writes). Adding read replicas (A) only increases read throughput. Increasing node type (B) provides vertical scaling but is limited.

---

**Question 6:**
A company processes user requests that require complex database queries taking 5 seconds each. The same queries are repeated frequently. They implement lazy loading with ElastiCache Redis. What is the expected behavior for a cache miss?

A) The request fails and returns an error
B) The application queries the database, returns the result, and stores it in the cache for future requests
C) ElastiCache automatically queries the database and caches the result
D) The request is queued until the cache is populated

**Answer: B**
With lazy loading, on a cache miss, the application queries the database, returns the result to the user, and populates the cache. Subsequent requests for the same data will be served from the cache (cache hit). ElastiCache does not automatically query the database - the application logic handles this.

---

**Question 7:**
A healthcare application needs a caching solution that is HIPAA-eligible. The cache must support encryption at rest and in transit, and provide automatic failover. Which solution meets these requirements?

A) ElastiCache Memcached with encryption
B) ElastiCache Redis with encryption and Multi-AZ
C) DynamoDB DAX with encryption
D) Amazon CloudFront with field-level encryption

**Answer: B**
ElastiCache Redis is HIPAA-eligible and supports encryption at rest (using KMS), encryption in transit (TLS), and Multi-AZ with automatic failover. Memcached does not support encryption at rest or HIPAA compliance. DAX and CloudFront serve different purposes.

---

**Question 8:**
A company wants to implement a Pub/Sub messaging pattern for real-time notifications across multiple application servers. Which caching solution natively supports this?

A) ElastiCache Memcached
B) ElastiCache Redis
C) DynamoDB Streams
D) Amazon SQS

**Answer: B**
ElastiCache Redis natively supports Pub/Sub messaging, allowing publishers to send messages to channels and subscribers to receive them in real-time. Memcached does not support Pub/Sub. DynamoDB Streams and SQS are different messaging patterns.

---

**Question 9:**
An application uses ElastiCache Redis (Cluster Mode Disabled) with 1 primary and 2 replicas. The team wants to scale read throughput beyond what 2 replicas can handle without redesigning the architecture. What should they do?

A) Enable Cluster Mode to add more shards
B) Add more read replicas (up to the maximum of 5)
C) Switch to Memcached for multi-threaded read performance
D) Increase the node type of existing replicas

**Answer: B**
In Cluster Mode Disabled, you can have up to 5 read replicas per shard. Adding more replicas (from 2 to up to 5) scales read throughput without redesigning. Enabling Cluster Mode (A) requires creating a new cluster and migrating data.

---

**Question 10:**
A company has a global application and needs to cache user session data with sub-millisecond read latency. The cache must be accessible from multiple AWS Regions. Which approach is BEST?

A) ElastiCache Redis with Global Datastore
B) ElastiCache Memcached in each Region
C) DynamoDB Global Tables with DAX in each Region
D) ElastiCache Redis in one Region with cross-Region replication

**Answer: A**
ElastiCache Redis Global Datastore provides fully managed cross-Region replication, allowing sub-millisecond reads from local Redis clusters in each Region. DynamoDB Global Tables with DAX (C) would work but adds complexity with two services. Redis Global Datastore is purpose-built for this use case.

---

## 5. Amazon Redshift

### Caracteristicas
- **Data warehouse** baseado em PostgreSQL (nao para OLTP)
- Armazenamento **colunar** (otimizado para analytics/OLAP)
- Compressao massiva de dados
- **Massively Parallel Processing (MPP)**
- Ate **petabytes** de dados

### Componentes
- **Leader Node** - recebe queries e planeja execucao
- **Compute Nodes** - executam as queries
- Node types: **RA3** (managed storage, recomendado), **DC2** (dense compute), **DS2** (dense storage, legado)

### Redshift Spectrum
- Consulta dados diretamente no **S3** sem carregar no Redshift
- Processa no lado do Spectrum (serverless)
- Util para consultar dados historicos no data lake
- Requer um cluster Redshift ativo para executar queries

### Redshift Serverless
- Sem gerenciar clusters
- Paga por uso (RPU - Redshift Processing Units)
- Auto-scaling de capacidade
- Ideal para analytics ad-hoc e workloads imprevisiveis

### Concurrency Scaling
- Adiciona capacidade automaticamente para lidar com picos de queries concorrentes
- Paga apenas pelo tempo de uso adicional
- Creditos gratuitos diarios para uso normal

### Backups
- Automated snapshots (1-35 dias)
- Snapshots podem ser copiados para outra regiao
- Redshift automaticamente copia snapshots para outra regiao se configurado

### Redshift Data Sharing
- Compartilha dados em tempo real entre clusters Redshift sem copiar dados
- Cross-account e cross-Region (com RA3 nodes)

---

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon Redshift Overview](https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html)
- [Redshift Spectrum](https://docs.aws.amazon.com/redshift/latest/dg/c-using-spectrum.html)
- [Redshift Serverless](https://docs.aws.amazon.com/redshift/latest/mgmt/working-with-serverless.html)
- [Redshift Concurrency Scaling](https://docs.aws.amazon.com/redshift/latest/dg/concurrency-scaling.html)

### Practice Questions - Amazon Redshift

**Question 1:**
A company needs to run complex analytical queries on petabytes of structured data. They also need to occasionally query historical data stored in S3 without loading it into the warehouse. Which solution is BEST?

A) Amazon RDS PostgreSQL with read replicas
B) Amazon Redshift with Redshift Spectrum
C) Amazon Athena
D) Amazon DynamoDB with DAX

**Answer: B**
Redshift is designed for OLAP workloads on petabytes of data. Redshift Spectrum enables querying data directly in S3 without loading it. While Athena can also query S3, Redshift provides better performance for complex analytical queries on large datasets when you already have a data warehouse.

---

**Question 2:**
A company uses Amazon Redshift for business intelligence. During month-end reporting, dozens of concurrent users run complex queries, causing performance degradation. What feature should they enable?

A) Redshift Spectrum
B) Concurrency Scaling
C) Additional compute nodes
D) Workload Management (WLM) only

**Answer: B**
Concurrency Scaling automatically adds transient capacity to handle burst periods of concurrent queries. It's designed exactly for this use case - periodic spikes in query concurrency. Adding compute nodes (C) is a permanent (and more expensive) solution.

---

**Question 3:**
A data engineering team wants to use Redshift for ad-hoc analytics without managing infrastructure. They only run queries a few times per week. What is the MOST cost-effective option?

A) Redshift cluster with Reserved Nodes
B) Redshift cluster with On-Demand pricing
C) Redshift Serverless
D) Redshift cluster that is paused when not in use

**Answer: C**
Redshift Serverless automatically provisions and scales capacity, charging only for actual compute usage (RPU-hours). For infrequent, ad-hoc queries, this is far more cost-effective than maintaining a cluster. Pausing a cluster (D) still incurs storage costs.

---

**Question 4:**
A company has two Redshift clusters in different AWS accounts. Team A owns the raw data in their cluster, and Team B needs to run analytics on that data without copying it. Which feature should they use?

A) Redshift Spectrum pointing to a shared S3 bucket
B) Redshift Data Sharing
C) AWS Glue ETL to copy data between clusters
D) Cross-account IAM roles with COPY command

**Answer: B**
Redshift Data Sharing allows sharing live data between Redshift clusters (including cross-account) without copying data. Consumers see up-to-date data instantly. Spectrum (A) would require unloading data to S3 first.

---

**Question 5:**
A company uses Redshift with RA3 nodes. They want an automated DR strategy that replicates snapshots to another Region. What should they configure?

A) Manually copy snapshots using a scheduled Lambda function
B) Enable cross-Region snapshot copy on the Redshift cluster
C) Use AWS Backup with cross-Region replication
D) Set up Redshift Data Sharing across Regions

**Answer: B**
Redshift supports automated cross-Region snapshot copy as a built-in feature. Once enabled, snapshots are automatically replicated to the target Region. This is simpler and more reliable than Lambda-based solutions.

---

**Question 6:**
Which statement correctly describes the difference between Amazon Redshift and Amazon RDS?

A) Redshift is optimized for OLTP; RDS is optimized for OLAP
B) Redshift stores data in rows; RDS stores data in columns
C) Redshift is optimized for OLAP with columnar storage; RDS is optimized for OLTP with row-based storage
D) Both services are optimized for the same workloads but differ in pricing

**Answer: C**
Redshift uses columnar storage optimized for analytics (OLAP) - aggregations, joins on large datasets. RDS uses row-based storage optimized for transactions (OLTP) - inserts, updates, lookups by primary key.

---

**Question 7:**
A company wants to query data stored in S3 using Redshift Spectrum. They do NOT have an existing Redshift cluster. Can they use Redshift Spectrum?

A) Yes, Redshift Spectrum works independently of any cluster
B) No, Redshift Spectrum requires an active Redshift cluster or Redshift Serverless endpoint
C) Yes, but only with Redshift Serverless
D) No, they must load the data into Redshift first

**Answer: B**
Redshift Spectrum requires an active Redshift cluster (or Redshift Serverless endpoint) to execute queries. The cluster's leader node plans the query, and Spectrum processes the S3 data. Without a cluster, you should use Amazon Athena instead for serverless S3 querying.

---

**Question 8:**
A Redshift cluster has a leader node and 4 compute nodes. A user submits a query. What is the leader node's role?

A) The leader node executes the query across all data
B) The leader node receives the query, creates an execution plan, distributes work to compute nodes, and aggregates results
C) The leader node only stores metadata; compute nodes handle everything
D) The leader node caches results for future queries

**Answer: B**
The leader node receives SQL queries from clients, parses them, creates an optimized execution plan, distributes the work to compute nodes for parallel execution, and aggregates the results before returning them to the client.

---

**Question 9:**
A company is evaluating Redshift node types for a new data warehouse. They need the ability to scale storage independently of compute and want managed storage that automatically tiers between SSD and S3. Which node type should they choose?

A) DC2
B) DS2
C) RA3
D) Any node type supports this

**Answer: C**
RA3 nodes use Redshift Managed Storage (RMS), which automatically tiers data between high-performance SSD and S3 based on access patterns. This allows scaling storage independently of compute. DC2 (dense compute) has fixed local SSD storage. DS2 is legacy.

---

**Question 10:**
A company migrates their on-premises Oracle data warehouse to Amazon Redshift. They notice that queries on a large fact table are slow. The table has a timestamp column used in most WHERE clauses. What Redshift feature should they use to improve performance?

A) Create a Global Secondary Index on the timestamp column
B) Define the timestamp column as the sort key
C) Enable Concurrency Scaling
D) Add more compute nodes

**Answer: B**
Redshift uses sort keys to physically order data on disk. Defining the timestamp column as the sort key allows Redshift to skip blocks of data that don't match the WHERE clause filter (zone maps), dramatically improving query performance. Redshift does not support secondary indexes like DynamoDB.

---

## 6. Bancos de Dados Especializados

### Amazon DocumentDB
- Compativel com **MongoDB**
- Gerenciado, escalavel, altamente disponivel
- Storage auto-scaling ate 64 TB
- Replicacao em 3 AZs
- Ate 15 read replicas com failover automatico

### Amazon Neptune
- Banco de dados de **grafos**
- Suporta modelos **Property Graph** (Gremlin) e **RDF** (SPARQL)
- Casos de uso: redes sociais, deteccao de fraude, knowledge graphs, recommendation engines
- Altamente disponivel com ate 15 read replicas
- Storage replicado em 3 AZs (6 copias)

### Amazon Timestream
- Banco de dados de **series temporais**
- Ate 1000x mais rapido e 1/10 do custo vs bancos relacionais para dados temporais
- Casos de uso: IoT, DevOps monitoring, analytics de aplicacoes
- Armazenamento automatico em tiers (in-memory -> magnetic)
- Queries SQL com funcoes temporais built-in

### Amazon QLDB (Quantum Ledger Database)
- Banco de dados de **ledger** imutavel
- Historico completo e verificavel de todas as mudancas (cryptographic hash chain)
- **Centralizado** (diferente de blockchain que e descentralizado)
- Casos de uso: sistemas financeiros, supply chain, registros regulatorios

### Amazon Keyspaces
- Compativel com **Apache Cassandra**
- Serverless, escalavel
- Casos de uso: workloads Cassandra existentes
- Paga por leitura/escrita ou capacidade provisionada

### Amazon MemoryDB for Redis
- Banco de dados in-memory duravel compativel com Redis
- Durabilidade Multi-AZ com transaction log
- Diferente do ElastiCache Redis: MemoryDB e um banco de dados primario, nao apenas cache

---

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon DocumentDB](https://docs.aws.amazon.com/documentdb/latest/developerguide/what-is.html)
- [Amazon Neptune](https://docs.aws.amazon.com/neptune/latest/userguide/intro.html)
- [Amazon Timestream](https://docs.aws.amazon.com/timestream/latest/developerguide/what-is-timestream.html)
- [Amazon QLDB](https://docs.aws.amazon.com/qldb/latest/developerguide/what-is.html)
- [Amazon Keyspaces](https://docs.aws.amazon.com/keyspaces/latest/devguide/what-is-keyspaces.html)
- [Amazon MemoryDB](https://docs.aws.amazon.com/memorydb/latest/devguide/what-is-memorydb-for-redis.html)

### Practice Questions - Purpose-Built Databases

**Question 1:**
A company is migrating a MongoDB application to AWS. They want a fully managed database service that requires minimal code changes. Which service should they use?

A) Amazon RDS for MySQL
B) Amazon DynamoDB
C) Amazon DocumentDB
D) Amazon Neptune

**Answer: C**
Amazon DocumentDB is MongoDB-compatible, allowing migration from MongoDB with minimal code changes. It provides a fully managed experience with automatic scaling and high availability across 3 AZs.

---

**Question 2:**
A social media company needs to build a recommendation engine that finds connections between users based on friendships, interests, and group memberships. The queries involve traversing relationships multiple levels deep. Which database is BEST suited?

A) Amazon DynamoDB
B) Amazon Neptune
C) Amazon RDS PostgreSQL
D) Amazon Redshift

**Answer: B**
Amazon Neptune is a graph database that excels at traversing relationships (edges) between entities (nodes). Graph queries for recommendations, friend-of-friend lookups, and multi-level relationship traversals are Neptune's core strength.

---

**Question 3:**
An IoT platform collects sensor data from 10,000 devices every second. The data includes timestamps and sensor readings. The company needs to run time-based aggregations and detect anomalies in real-time. Which database should they use?

A) Amazon DynamoDB
B) Amazon Timestream
C) Amazon Redshift
D) Amazon RDS PostgreSQL

**Answer: B**
Amazon Timestream is purpose-built for time-series data with built-in time-based functions, automatic data tiering (in-memory for recent data, magnetic for historical), and is up to 1000x faster than relational databases for time-series workloads.

---

**Question 4:**
A financial services company needs an immutable database that maintains a complete, cryptographically verifiable history of all transactions for regulatory compliance. Which service should they use?

A) Amazon DynamoDB with Streams
B) Amazon QLDB
C) Amazon Neptune
D) Amazon RDS with audit logging

**Answer: B**
Amazon QLDB is a ledger database that provides an immutable, cryptographically verifiable transaction log. Every change is tracked and cannot be altered, meeting regulatory requirements for financial transaction history.

---

**Question 5:**
A company is evaluating Amazon QLDB and a blockchain solution for tracking supply chain events. The data is owned by a single organization, and they need a verifiable history of changes. Which statement is correct?

A) QLDB is decentralized like blockchain and suitable for multi-party trust
B) QLDB is centralized and suitable when a single trusted authority owns the data
C) QLDB supports smart contracts like blockchain
D) QLDB requires a network of peer nodes

**Answer: B**
QLDB is centralized - owned and managed by a single trusted entity. It's ideal when you need an immutable ledger but don't need decentralized consensus (multi-party trust). For multi-party scenarios, Amazon Managed Blockchain is more appropriate.

---

**Question 6:**
A company wants to migrate their existing Apache Cassandra workload to AWS with minimal changes to their application code. They want a serverless, fully managed solution. Which service should they choose?

A) Amazon DynamoDB
B) Amazon DocumentDB
C) Amazon Keyspaces
D) Amazon ElastiCache

**Answer: C**
Amazon Keyspaces is Apache Cassandra-compatible and serverless. Existing Cassandra applications can connect to Keyspaces with minimal code changes using existing Cassandra drivers and tools.

---

**Question 7:**
A company needs an in-memory database that is Redis-compatible but must serve as the primary database (not just a cache). The data must be durable and survive node failures. Which service is BEST?

A) ElastiCache Redis with Multi-AZ
B) Amazon MemoryDB for Redis
C) DynamoDB with DAX
D) Amazon RDS with enhanced monitoring

**Answer: B**
Amazon MemoryDB for Redis is designed as a durable, Redis-compatible in-memory database. Unlike ElastiCache (which is primarily a cache), MemoryDB uses a Multi-AZ transaction log for durability, making it suitable as a primary database.

---

**Question 8:**
A fraud detection system needs to analyze relationships between entities (accounts, transactions, IP addresses) to identify suspicious patterns. Queries need to traverse multiple levels of connections in real-time. Which combination is BEST?

A) Amazon RDS with complex SQL joins
B) Amazon Neptune with Gremlin queries
C) Amazon DynamoDB with GSIs
D) Amazon Redshift with Spectrum

**Answer: B**
Amazon Neptune with Gremlin (Property Graph model) is ideal for fraud detection. Graph databases efficiently traverse multi-hop relationships between entities, making it easy to identify patterns like circular transactions, shared addresses, or suspicious connection networks.

---

**Question 9:**
A company needs to choose between Amazon DocumentDB and Amazon DynamoDB for a new application. The application has a flexible schema with nested JSON documents and requires complex queries with aggregation pipelines. Which database is BEST?

A) DynamoDB, because it supports JSON documents
B) DocumentDB, because it supports MongoDB-style aggregation pipelines and complex queries on nested documents
C) Either service works equally well for this use case
D) Neither; Amazon RDS is required for complex queries

**Answer: B**
DocumentDB (MongoDB-compatible) excels at complex queries on nested JSON documents, including aggregation pipelines, ad-hoc queries, and indexing on nested fields. While DynamoDB stores JSON, it has limited query flexibility compared to DocumentDB's rich query language.

---

**Question 10:**
A company is building a DevOps monitoring dashboard that displays infrastructure metrics over time. They need to query average CPU utilization for the last 7 days, grouped by hour. Which database provides the MOST efficient solution?

A) Amazon RDS with time-based SQL queries
B) Amazon Timestream with built-in time-series functions
C) Amazon Redshift for analytical processing
D) Amazon DynamoDB with time-based sort keys

**Answer: B**
Timestream has built-in time-series functions for aggregations (AVG, SUM, etc.) over time intervals. It automatically manages data tiering and provides SQL-like queries with time-specific functions, making it the most efficient choice for time-series metrics dashboards.
