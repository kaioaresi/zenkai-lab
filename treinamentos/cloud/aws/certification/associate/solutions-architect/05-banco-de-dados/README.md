# Modulo 05 - Banco de Dados

## 1. Amazon RDS (Relational Database Service)

### Engines Suportadas
- MySQL, PostgreSQL, MariaDB, Oracle, SQL Server, **Amazon Aurora**

### Multi-AZ Deployments
- **Standby replica** em outra AZ (sincrono)
- Failover automatico em caso de falha (DNS atualiza para standby)
- **Nao e usado para leitura** - apenas failover
- Disponivel para todas as engines

### Read Replicas
- Replicas **assincronas** para offload de leitura
- Ate **15 replicas** (Aurora) ou **5 replicas** (outras engines)
- Podem ser na mesma AZ, cross-AZ ou **cross-Region**
- Podem ser promovidas a instancia standalone
- **Cross-Region Read Replica** = custo de transferencia de dados entre regioes

### RDS Proxy
- Pool de conexoes gerenciado
- Reduz failover time em ate 66%
- Melhora eficiencia de conexoes (Lambda -> RDS)
- Enforce IAM authentication

### Backups
- **Automated Backups** - retencao de 1-35 dias, PITR (point-in-time recovery)
- **Manual Snapshots** - retidos ate voce deletar
- Backup window configuravel

### Encryption
- Encryption at rest com KMS (deve ser habilitado na criacao)
- Para criptografar DB nao criptografado: snapshot -> copy with encryption -> restore

---

## 2. Amazon Aurora

### Caracteristicas
- Compativel com **MySQL** e **PostgreSQL**
- Ate **5x** mais rapido que MySQL e **3x** mais rapido que PostgreSQL
- Storage auto-scaling de 10 GB ate **128 TB**
- **6 copias** dos dados em **3 AZs** (altamente duravel)

### Aurora Replicas
- Ate **15 replicas** de leitura com failover automatico
- Failover instantaneo (endpoint do reader redireciona)
- Replicas compartilham o mesmo storage (nao replicacao de dados)

### Aurora Endpoints
- **Cluster Endpoint (Writer)** - aponta para instancia primaria
- **Reader Endpoint** - load balancing entre replicas de leitura
- **Custom Endpoint** - subconjunto de instancias para workloads especificos

### Aurora Serverless
- Auto-scaling de capacidade (ACUs - Aurora Capacity Units)
- Paga por segundo, escala a zero (v2 escala ate zero)
- Ideal para workloads intermitentes ou imprevisiveis
- **Aurora Serverless v2** - escala mais granularmente, suporta read replicas

### Aurora Global Database
- 1 regiao primaria (read/write) + ate 5 regioes secundarias (read-only)
- Replicacao cross-region em **menos de 1 segundo**
- Promover regiao secundaria para primaria (RPO < 1s, RTO < 1min)
- Ideal para DR e leitura global com baixa latencia

### Aurora Multi-Master
- Todos os nos podem fazer read/write
- Alta disponibilidade de escrita imediata (sem failover)

---

## 3. Amazon DynamoDB

### Conceitos Fundamentais
- Banco de dados **NoSQL** (key-value e document)
- **Serverless** - sem gerenciamento de servidores
- Latencia de **milissegundos de um digito** em qualquer escala
- Durabilidade automatica em **3 AZs**

### Chaves
- **Partition Key (PK)** - chave de hash, determina a particao
- **Sort Key (SK)** - opcional, permite ordenacao e range queries
- **Primary Key** = PK sozinha (simple) ou PK + SK (composite)

### Indices Secundarios

| Tipo | Chave | Criacao | Limite | Consistencia |
|------|-------|---------|--------|-------------|
| **GSI** (Global Secondary Index) | PK e SK diferentes da tabela | A qualquer momento | 20 por tabela | Eventually consistent |
| **LSI** (Local Secondary Index) | Mesmo PK, SK diferente | Apenas na criacao | 5 por tabela | Eventually ou strongly consistent |

### Modos de Capacidade
- **Provisioned** - voce define RCU/WCU (mais barato para trafego previsivel)
  - RCU = 1 strongly consistent read/s (4 KB) ou 2 eventually consistent reads/s
  - WCU = 1 write/s (1 KB)
  - **Auto Scaling** disponivel
- **On-Demand** - escala automaticamente (mais caro, para trafego imprevisivel)

### DAX (DynamoDB Accelerator)
- Cache in-memory compativel com DynamoDB
- Latencia de **microsegundos** (vs milissegundos)
- Cache de reads (GetItem, Query, Scan)
- Cluster de ate 10 nos

### DynamoDB Streams
- Captura mudancas na tabela em tempo real (CDC)
- Eventos: INSERT, MODIFY, DELETE
- Retencao de 24 horas
- Pode triggerar **Lambda** para processamento
- Util para replicacao, analytics, triggers

### DynamoDB Global Tables
- Tabelas replicadas em multiplas regioes
- **Active-active** (read/write em qualquer regiao)
- Requer Streams habilitado
- Replicacao em menos de 1 segundo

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

### Estrategias de Caching

| Estrategia | Descricao | Pros | Contras |
|-----------|-----------|------|---------|
| **Lazy Loading** | Carrega no cache apenas quando requisitado | Sem dados desnecessarios | Cache miss = latencia extra |
| **Write-Through** | Escreve no cache em cada write no DB | Cache sempre atualizado | Write penalty, dados pode nao ser lidos |
| **TTL (Time to Live)** | Expira dados apos periodo | Limpa dados stale | Pode retornar dados expirados |

### Casos de Uso
- Session stores (sessoes de usuario)
- Gaming leaderboards (Redis Sorted Sets)
- Cache de queries de banco de dados
- Resultados de computacao intensiva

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

### Redshift Spectrum
- Consulta dados diretamente no **S3** sem carregar no Redshift
- Processa no lado do Spectrum (serverless)
- Util para consultar dados historicos no data lake

### Redshift Serverless
- Sem gerenciar clusters
- Paga por uso (RPU - Redshift Processing Units)
- Auto-scaling de capacidade

### Backups
- Automated snapshots (1-35 dias)
- Snapshots podem ser copiados para outra regiao

---

## 6. Bancos de Dados Especializados

### Amazon DocumentDB
- Compativel com **MongoDB**
- Gerenciado, escalavel, altamente disponivel
- Storage auto-scaling ate 64 TB
- Replicacao em 3 AZs

### Amazon Neptune
- Banco de dados de **grafos**
- Suporta modelos **Property Graph** e **RDF**
- Casos de uso: redes sociais, deteccao de fraude, knowledge graphs, recommendation engines
- Altamente disponivel com ate 15 read replicas

### Amazon Timestream
- Banco de dados de **series temporais**
- Ate 1000x mais rapido e 1/10 do custo vs bancos relacionais para dados temporais
- Casos de uso: IoT, DevOps monitoring, analytics de aplicacoes
- Armazenamento automatico em tiers (in-memory -> magnetic)

### Amazon QLDB (Quantum Ledger Database)
- Banco de dados de **ledger** imutavel
- Historico completo e verificavel de todas as mudancas
- Casos de uso: sistemas financeiros, supply chain, registros regulatorios

### Amazon Keyspaces
- Compativel com **Apache Cassandra**
- Serverless, escalavel
- Casos de uso: workloads Cassandra existentes

---

## Pontos-Chave para o Exame

- **RDS Multi-AZ** = alta disponibilidade (failover); **Read Replicas** = performance de leitura
- **Aurora** = melhor performance + disponibilidade que RDS padrao; 6 copias em 3 AZs
- **Aurora Global Database** = DR cross-region com replicacao < 1 segundo
- **Aurora Serverless** = workloads intermitentes/imprevisiveis
- **DynamoDB** = NoSQL, serverless, milissegundos; **DAX** = microsegundos
- **DynamoDB Global Tables** = multi-region active-active
- **ElastiCache Redis** = persistencia, replicacao, pub/sub; **Memcached** = simples, multi-threaded
- **Redshift** = data warehouse (OLAP); **RDS** = transacional (OLTP)
- **Redshift Spectrum** = consultar S3 sem carregar dados
- **Neptune** = grafos; **Timestream** = series temporais; **DocumentDB** = MongoDB

---

## Practice Questions

**Question 1:**
A company runs a production MySQL database on RDS. They need to ensure high availability with automatic failover in case of an AZ failure. Which feature should they enable?

A) Read Replicas
B) Multi-AZ deployment
C) Aurora Global Database
D) Cross-Region Read Replicas

**Answer: B**
Multi-AZ deployment provides a synchronous standby replica in another AZ with automatic failover. Read Replicas are asynchronous and designed for read performance, not automatic failover.

---

**Question 2:**
An application requires a relational database that can handle unpredictable workloads with periods of no activity, and the company wants to minimize costs during idle periods. Which solution is BEST?

A) RDS MySQL with Reserved Instances
B) Aurora Serverless v2
C) RDS MySQL On-Demand
D) DynamoDB On-Demand

**Answer: B**
Aurora Serverless v2 automatically scales capacity (including down to near-zero) based on demand, making it ideal for unpredictable workloads. You only pay for the capacity used, minimizing costs during idle periods.

---

**Question 3:**
A gaming application uses DynamoDB to store player scores and needs to display a real-time leaderboard. The read latency must be in microseconds. What should the architect add?

A) DynamoDB Global Tables
B) ElastiCache Redis
C) DynamoDB Accelerator (DAX)
D) DynamoDB Streams

**Answer: C**
DAX is an in-memory cache for DynamoDB that provides microsecond read latency. It's compatible with DynamoDB API calls, requiring minimal code changes. ElastiCache would work but requires more code changes.

---

**Question 4:**
A company needs to replicate a DynamoDB table across 3 AWS regions for a globally distributed application where users need to read AND write in their nearest region. Which feature should they use?

A) DynamoDB Streams with Lambda
B) DynamoDB Global Tables
C) DynamoDB Read Replicas
D) DynamoDB DAX in multiple regions

**Answer: B**
DynamoDB Global Tables provide active-active multi-region replication, allowing reads and writes in any region with replication in less than 1 second. DynamoDB doesn't have "Read Replicas" as a feature.

---

**Question 5:**
A company needs to run complex analytical queries on petabytes of structured data from their data warehouse. They also need to occasionally query historical data stored in S3 without loading it. Which solution is BEST?

A) Amazon RDS with read replicas
B) Amazon Redshift with Redshift Spectrum
C) Amazon Athena
D) Amazon DynamoDB with DAX

**Answer: B**
Redshift is designed for data warehouse workloads (OLAP) on petabytes of data. Redshift Spectrum allows querying data directly in S3 without loading it into Redshift, meeting both requirements.

---

**Question 6:**
An application needs a fully managed graph database to store and query highly connected data for a social network's recommendation engine. Which service should be used?

A) Amazon DynamoDB
B) Amazon Neptune
C) Amazon DocumentDB
D) Amazon Redshift

**Answer: B**
Amazon Neptune is a fully managed graph database that supports Property Graph and RDF models. It's ideal for highly connected data like social networks, recommendation engines, and fraud detection.

---

**Question 7:**
A company is migrating from MongoDB on-premises to AWS. They want a fully managed solution with minimal code changes. Which service should they choose?

A) Amazon RDS for MySQL
B) Amazon DynamoDB
C) Amazon DocumentDB
D) Amazon Neptune

**Answer: C**
Amazon DocumentDB is MongoDB-compatible, allowing migration from MongoDB with minimal code changes. It's fully managed with automatic scaling and high availability.

---

**Question 8:**
An RDS PostgreSQL database is experiencing heavy read traffic that is degrading write performance. The application can tolerate slightly stale data for reads. What is the MOST effective solution?

A) Enable Multi-AZ deployment
B) Create Read Replicas and direct read traffic to them
C) Upgrade to a larger instance type
D) Enable RDS Proxy

**Answer: B**
Read Replicas offload read traffic from the primary instance, improving write performance. Since the application tolerates slightly stale data (eventual consistency), asynchronous Read Replicas are ideal.

---

**Question 9:**
A company needs to cache database query results. The cache must support complex data structures (sorted sets, lists), persistence, and automatic failover. Which solution should be used?

A) ElastiCache Memcached
B) ElastiCache Redis with cluster mode
C) DynamoDB DAX
D) CloudFront caching

**Answer: B**
ElastiCache Redis supports complex data structures (sorted sets, lists, hashes), persistence, and Multi-AZ with automatic failover. Memcached doesn't support persistence or complex data structures.

---

**Question 10:**
A company wants a disaster recovery solution for their Aurora MySQL database with an RPO of less than 1 second and the ability to promote a secondary region to primary in less than 1 minute. Which feature should they use?

A) Aurora Read Replicas
B) Aurora Multi-Master
C) Aurora Global Database
D) RDS Cross-Region Read Replicas

**Answer: C**
Aurora Global Database replicates data across regions in less than 1 second (RPO < 1s) and can promote a secondary region to primary in less than 1 minute (RTO < 1min), meeting both requirements.
