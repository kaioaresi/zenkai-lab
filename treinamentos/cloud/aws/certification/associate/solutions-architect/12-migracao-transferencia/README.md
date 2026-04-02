# Modulo 12 - Migracao e Transferencia

## 1. Estrategias de Migracao (7 Rs)

### Visao Geral

| Estrategia | Descricao | Esforco | Custo Inicial |
|-----------|-----------|---------|---------------|
| **Retire** | Descomissionar | Nenhum | Nenhum |
| **Retain** | Manter on-premises | Nenhum | Nenhum |
| **Rehost** | Lift & Shift | Baixo | Baixo |
| **Relocate** | Lift & Shift no hypervisor | Baixo | Baixo |
| **Replatform** | Lift, Tinker & Shift | Medio | Medio |
| **Repurchase** | Drop & Shop (SaaS) | Medio | Variavel |
| **Refactor** | Re-architect (cloud-native) | Alto | Alto |

### Detalhamento

#### Retire (Descomissionar)
- Identificar aplicacoes que nao sao mais necessarias
- Desligar e economizar custos
- Tipicamente 10-20% do portfolio

#### Retain (Manter)
- Manter on-premises por enquanto
- Razoes: compliance, dependencias, complexidade
- Reavaliar no futuro

#### Rehost (Lift & Shift)
- Mover para AWS **sem mudancas** no codigo
- Mais rapido e simples
- Usar **Application Migration Service (MGN)** para automacao
- Beneficio imediato: saida do data center, economia de hardware

#### Relocate (Hypervisor-Level Lift & Shift)
- Migrar infraestrutura VMware para **VMware Cloud on AWS**
- Sem comprar novo hardware
- Minima disrupcao

#### Replatform (Lift, Tinker & Shift)
- Pequenas otimizacoes durante migracao
- Exemplos:
  - MySQL on-premises -> Amazon RDS MySQL
  - Aplicacao -> Elastic Beanstalk
  - Windows Server -> EC2 com AMI otimizada
- Nao muda arquitetura core

#### Repurchase (Drop & Shop)
- Substituir por solucao SaaS
- Exemplos:
  - CRM on-premises -> Salesforce
  - Email server -> Amazon WorkMail / Microsoft 365
  - HR system -> Workday

#### Refactor / Re-architect
- Redesenhar para cloud-native
- Maior esforco mas maiores beneficios long-term
- Exemplos:
  - Monolito -> microsservicos em ECS/EKS
  - Banco relacional -> DynamoDB
  - Servidor de arquivos -> S3
- Aproveita: serverless, containers, managed services

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Migration Strategies - 7 Rs](https://docs.aws.amazon.com/prescriptive-guidance/latest/large-migration-guide/migration-strategies.html)
- [AWS Cloud Adoption Framework](https://aws.amazon.com/cloud-adoption-framework/)
- [AWS Migration Whitepaper](https://docs.aws.amazon.com/whitepapers/latest/aws-migration-whitepaper/welcome.html)

### Practice Questions - Migration Strategies (7 Rs)

**Question 1:**
A company is evaluating migration strategies for their application portfolio. They identified that their CRM system should be replaced with Salesforce. Which migration strategy does this represent?

A) Rehost
B) Replatform
C) Repurchase
D) Refactor

**Answer: C**
Repurchase (Drop & Shop) involves replacing an existing application with a SaaS solution. Moving from an on-premises CRM to Salesforce is a classic example of the Repurchase strategy.

---

**Question 2:**
A company is migrating a monolithic application to AWS. Initially, they want to lift-and-shift to EC2 (Phase 1), then gradually refactor into microservices (Phase 2). Which combination of strategies does this represent?

A) Rehost, then Refactor
B) Replatform, then Repurchase
C) Relocate, then Rehost
D) Retain, then Rehost

**Answer: A**
Phase 1 is Rehost (lift-and-shift to EC2 without changes), and Phase 2 is Refactor (re-architect into microservices). This is a common two-phase migration approach that provides immediate cloud benefits while allowing time for modernization.

---

**Question 3:**
A company has an on-premises MySQL database and wants to migrate it to Amazon RDS MySQL with minor configuration changes but no schema redesign. Which migration strategy is this?

A) Rehost
B) Replatform
C) Refactor
D) Repurchase

**Answer: B**
Replatform (Lift, Tinker & Shift) involves making small optimizations during migration without changing the core architecture. Moving from a self-managed MySQL to RDS MySQL is a classic Replatform example - the engine stays the same but the platform changes to a managed service.

---

**Question 4:**
During a migration assessment, a solutions architect identifies that 15% of the applications in the portfolio have not been used in over 12 months. What is the recommended migration strategy for these applications?

A) Retain - keep them on-premises for future evaluation
B) Retire - decommission unused applications
C) Rehost - move them to AWS for potential future use
D) Repurchase - replace them with SaaS alternatives

**Answer: B**
Applications that have not been used for an extended period should be considered for Retirement. Retiring unused applications reduces costs (hosting, licensing, maintenance) and simplifies the portfolio. Typically 10-20% of applications fall into this category.

---

**Question 5:**
A company runs a large VMware vSphere environment on-premises and wants to move it to AWS quickly with minimal changes to their existing VMware tools and processes. Which migration strategy and AWS service should they use?

A) Rehost using AWS Application Migration Service (MGN)
B) Relocate using VMware Cloud on AWS
C) Replatform using Amazon EC2
D) Refactor using Amazon ECS

**Answer: B**
Relocate (Hypervisor-Level Lift & Shift) using VMware Cloud on AWS allows moving the entire VMware environment to AWS without changing VMs, tools, or processes. This provides minimal disruption and preserves existing VMware operational procedures.

---

**Question 6:**
A company wants to migrate a legacy monolithic application to a microservices architecture using containers on Amazon EKS with a serverless database. Which migration strategy applies?

A) Rehost
B) Replatform
C) Relocate
D) Refactor

**Answer: D**
Refactor (Re-architect) involves fundamentally redesigning the application for cloud-native capabilities. Breaking a monolith into microservices on EKS with a serverless database represents a significant architectural change for long-term cloud benefits.

---

**Question 7:**
A company has a legacy application with strict compliance requirements that prevent it from being moved to any cloud environment at this time. Which migration strategy should they apply?

A) Retire
B) Retain
C) Rehost with compliance controls
D) Relocate to AWS GovCloud

**Answer: B**
Retain means keeping the application on-premises for now, often due to compliance, regulatory, or dependency constraints. The application should be reassessed in the future when conditions change.

---

**Question 8:**
A company plans to migrate 500 applications to AWS over 18 months. They want to use the fastest migration approach for most applications to meet the timeline, then optimize later. Which strategy should they prioritize for the majority of applications?

A) Refactor for all applications
B) Rehost for the majority, then optimize post-migration
C) Replatform for all applications
D) Repurchase all applications with SaaS alternatives

**Answer: B**
Rehost (Lift & Shift) is the fastest migration strategy with minimal effort per application. For large-scale migrations with tight timelines, rehosting the majority of applications and then optimizing (replatforming or refactoring) post-migration is the recommended approach.

---

**Question 9:**
A company wants to migrate their self-managed Apache Kafka cluster to AWS with minimal operational overhead. They choose Amazon MSK (Managed Streaming for Apache Kafka). Which migration strategy does this represent?

A) Rehost
B) Replatform
C) Repurchase
D) Refactor

**Answer: B**
Moving from self-managed Kafka to Amazon MSK is a Replatform strategy. The core technology (Kafka) remains the same, but the platform changes from self-managed to an AWS-managed service, reducing operational overhead.

---

**Question 10:**
During a migration assessment, a solutions architect must categorize applications into migration strategies. Which factor would MOST likely indicate that an application should be Refactored rather than Rehosted?

A) The application uses a standard LAMP stack
B) The application has significant scalability limitations due to its monolithic architecture
C) The application runs on Windows Server 2019
D) The application uses Oracle Database Standard Edition

**Answer: B**
Applications with fundamental architectural limitations (like scalability issues from monolithic design) benefit most from Refactoring to cloud-native architectures (microservices, serverless). Rehosting would simply move the same limitations to the cloud.

---

## 2. AWS Migration Hub

### Funcao
- **Painel centralizado** para rastrear progresso de migracoes
- Agrega informacoes de multiplas ferramentas de migracao

### Componentes
- **Discovery** - integra com Application Discovery Service
- **Migration Tracking** - visualiza status de migracoes de MGN, DMS, etc.
- **Strategy Recommendations** - recomenda estrategia de migracao por aplicacao
- **Refactor Spaces** - cria ambiente para refatoracao incremental (strangler fig pattern)

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Migration Hub](https://docs.aws.amazon.com/migrationhub/latest/ug/whatishub.html)
- [Migration Hub Strategy Recommendations](https://docs.aws.amazon.com/migrationhub-strategy/latest/userguide/what-is-mhub-strategy.html)
- [Migration Hub Refactor Spaces](https://docs.aws.amazon.com/migrationhub-refactor-spaces/latest/userguide/what-is-mhub-refactor-spaces.html)

### Practice Questions - AWS Migration Hub

**Question 1:**
A company needs to track the migration progress of databases (using DMS), servers (using MGN), and identify dependencies between on-premises applications. Which service provides a centralized view?

A) AWS CloudWatch
B) AWS Migration Hub
C) AWS Config
D) AWS Systems Manager

**Answer: B**
AWS Migration Hub provides a centralized dashboard to track migration progress from multiple tools including DMS and MGN. It also integrates with Application Discovery Service to identify application dependencies.

---

**Question 2:**
A company is migrating a large monolithic application to microservices incrementally. They want to route traffic between the legacy monolith and new microservices during the transition, using the strangler fig pattern. Which AWS service facilitates this?

A) AWS App Mesh
B) Amazon API Gateway
C) AWS Migration Hub Refactor Spaces
D) AWS Cloud Map

**Answer: C**
Migration Hub Refactor Spaces provides an environment for incremental application refactoring using the strangler fig pattern. It manages routing between legacy and new services during the transition period.

---

**Question 3:**
A solutions architect needs to determine the best migration strategy (Rehost, Replatform, or Refactor) for each application in a portfolio of 200 applications. Which AWS service can automate strategy recommendations?

A) AWS Migration Hub Strategy Recommendations
B) AWS Application Discovery Service
C) AWS Trusted Advisor
D) AWS Well-Architected Tool

**Answer: A**
Migration Hub Strategy Recommendations analyzes application data and provides automated recommendations for the appropriate migration strategy for each application in the portfolio.

---

**Question 4:**
A company is using AWS DMS for database migrations and AWS MGN for server migrations simultaneously. The project manager needs a single dashboard to view the status of all migrations across both tools. Which service should they use?

A) AWS CloudFormation
B) AWS Migration Hub
C) AWS Systems Manager OpsCenter
D) Amazon CloudWatch Dashboards

**Answer: B**
AWS Migration Hub aggregates migration status from multiple AWS migration tools (DMS, MGN, etc.) into a single centralized dashboard, providing unified visibility into all ongoing migrations.

---

**Question 5:**
A company wants to group related servers and databases that make up a single application before migrating them together. Which Migration Hub feature supports this?

A) Migration Hub Strategy Recommendations
B) Migration Hub Application Grouping
C) Migration Hub Refactor Spaces
D) Migration Hub Journey

**Answer: B**
Migration Hub allows grouping resources (servers, databases) into application groups. This ensures related components are migrated together, maintaining application dependencies and reducing migration risks.

---

**Question 6:**
A company has completed their migration to AWS using MGN and DMS. They now want to incrementally refactor their application by replacing components with serverless services. Which Migration Hub feature helps manage this refactoring process?

A) Migration Hub Discovery
B) Migration Hub Strategy Recommendations
C) Migration Hub Refactor Spaces
D) Migration Hub Migration Tracking

**Answer: C**
Migration Hub Refactor Spaces helps manage incremental refactoring by providing routing and infrastructure management for the strangler fig pattern, allowing gradual replacement of application components.

---

**Question 7:**
Which of the following migration tools integrates with AWS Migration Hub for tracking purposes? (Select TWO)

A) AWS Application Migration Service (MGN)
B) AWS CloudFormation
C) AWS Database Migration Service (DMS)
D) Amazon CloudWatch
E) AWS CodeDeploy

**Answer: A, C**
Both MGN and DMS integrate with AWS Migration Hub. MGN reports server migration status and DMS reports database migration status to the centralized Migration Hub dashboard for unified tracking.

---

**Question 8:**
A company is planning a large-scale migration and wants to understand application dependencies, identify migration candidates, and get strategy recommendations. What is the correct order of Migration Hub services to use?

A) Strategy Recommendations -> Discovery -> Migration Tracking
B) Discovery -> Strategy Recommendations -> Migration Tracking
C) Migration Tracking -> Discovery -> Strategy Recommendations
D) Refactor Spaces -> Discovery -> Migration Tracking

**Answer: B**
The correct sequence is: Discovery (understand what you have and dependencies), Strategy Recommendations (determine how to migrate each application), and then Migration Tracking (track the actual migration progress).

---

**Question 9:**
A company is using Migration Hub and notices that some migration tasks from MGN are not appearing in the dashboard. What is the MOST likely cause?

A) MGN and Migration Hub are in different AWS regions
B) The Migration Hub home region has not been set or differs from where MGN is running
C) Migration Hub requires a separate license for MGN integration
D) MGN does not integrate with Migration Hub

**Answer: B**
Migration Hub requires setting a home region, and all migration tools must report to that same home region. If MGN is operating in a different region than the Migration Hub home region, its tasks will not appear in the dashboard.

---

**Question 10:**
A solutions architect is designing a migration plan for 50 applications. Some applications should be migrated together because they have dependencies. Which combination of Migration Hub features should they use to plan and execute this migration?

A) Application Discovery Service for dependency mapping + Migration Hub for grouping and tracking
B) AWS Config for dependency mapping + CloudWatch for tracking
C) AWS X-Ray for dependency mapping + Migration Hub for tracking
D) VPC Flow Logs for dependency mapping + AWS Systems Manager for tracking

**Answer: A**
Application Discovery Service identifies dependencies between applications. This data feeds into Migration Hub, where applications can be grouped based on dependencies and their migration progress tracked in the centralized dashboard.

---

## 3. DMS (Database Migration Service) e SCT

### DMS - Funcao
- Migra bancos de dados para AWS com **minimo downtime**
- Servidor de replicacao EC2 roda tasks de migracao

### Tipos de Migracao

| Tipo | Descricao | Exemplo |
|------|-----------|---------|
| **Homogenea** | Mesmo engine | MySQL -> RDS MySQL |
| **Heterogenea** | Engines diferentes | Oracle -> Aurora PostgreSQL |

### Metodos de Migracao
- **Full Load** - migra todos os dados existentes
- **Full Load + CDC** - migra dados + captura mudancas continuas
- **CDC Only** - apenas mudancas (quando dados ja foram carregados por outro metodo)

### CDC (Change Data Capture)
- Captura mudancas no banco de origem em tempo real
- Permite **migracoes com downtime minimo** (aplicacao continua rodando)
- Mudancas sao aplicadas no banco de destino continuamente

### Endpoints
- **Source** - banco de origem (on-premises, EC2, RDS, S3, etc.)
- **Target** - banco de destino (RDS, Aurora, DynamoDB, S3, Redshift, etc.)

### Sources suportados
- Oracle, SQL Server, MySQL, PostgreSQL, MariaDB, MongoDB, SAP ASE, IBM Db2
- Amazon S3 (como source)

### Targets suportados
- RDS (todas engines), Aurora, DynamoDB, S3, Redshift, OpenSearch
- Kinesis Data Streams, DocumentDB, Neptune

### SCT (Schema Conversion Tool) - Funcao
- Converte **schema de banco de dados** entre engines diferentes
- Necessario para migracoes **heterogeneas** (antes de usar DMS)

### Processo SCT
1. SCT analisa schema do banco de origem
2. Converte para schema compativel com o destino
3. Gera **assessment report** com itens que nao puderam ser convertidos automaticamente
4. Itens nao convertidos precisam de intervencao manual

### Quando NAO e necessario SCT
- Migracoes homogeneas (MySQL -> MySQL) nao precisam de SCT
- DMS faz a migracao direta

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS DMS](https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html)
- [DMS Sources and Targets](https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Introduction.Sources.html)
- [AWS Schema Conversion Tool](https://docs.aws.amazon.com/SchemaConversionTool/latest/userguide/CHAP_Welcome.html)
- [DMS CDC](https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Task.CDC.html)

### Practice Questions - DMS and SCT

**Question 1:**
A company wants to migrate their on-premises Oracle database to Amazon Aurora PostgreSQL with minimal downtime. Which combination of tools should they use?

A) AWS DMS only
B) AWS Schema Conversion Tool (SCT) + AWS DMS
C) AWS DataSync + AWS DMS
D) AWS Application Migration Service (MGN)

**Answer: B**
This is a heterogeneous migration (Oracle to Aurora PostgreSQL). SCT is needed to convert the database schema, and DMS handles the actual data migration with CDC for minimal downtime.

---

**Question 2:**
A company has an on-premises MySQL database that they want to migrate to Amazon RDS MySQL. The database is 500 GB and they can tolerate 1 hour of downtime. Which is the simplest approach?

A) AWS SCT + DMS with CDC
B) AWS DMS with Full Load
C) mysqldump and restore
D) AWS DataSync

**Answer: B**
For a homogeneous migration (MySQL to MySQL), SCT is not needed. DMS with Full Load is the simplest approach. Since 1 hour of downtime is acceptable and the database is relatively small, a full load without CDC is sufficient.

---

**Question 3:**
A company is migrating a SQL Server database to Aurora PostgreSQL using DMS. After running SCT, the assessment report shows that 15% of stored procedures cannot be automatically converted. What should they do?

A) Abandon the migration and keep SQL Server
B) Manually rewrite the unconverted stored procedures for PostgreSQL
C) Use DMS to migrate the stored procedures automatically
D) Ignore the unconverted procedures as they will work in PostgreSQL

**Answer: B**
When SCT cannot automatically convert certain database objects (like stored procedures), they must be manually rewritten for the target database engine. This is expected in heterogeneous migrations and the assessment report helps identify the scope of manual work.

---

**Question 4:**
A company needs to continuously replicate database changes from an on-premises PostgreSQL database to Amazon S3 in near-real-time for analytics purposes, while the source database continues serving production traffic. Which service and method should they use?

A) AWS DataSync with scheduled transfers
B) AWS DMS with CDC to S3 target
C) AWS Transfer Family with SFTP
D) AWS Backup with cross-region copy

**Answer: B**
AWS DMS supports CDC (Change Data Capture) which continuously replicates changes from the source database to the target (S3 in this case) with minimal impact on the production database. S3 is a supported DMS target.

---

**Question 5:**
A company is using DMS to migrate a 2 TB Oracle database to Aurora MySQL. They want to minimize downtime and the migration must be completed within a maintenance window of 30 minutes. Which DMS migration method should they use?

A) Full Load only during the maintenance window
B) Full Load + CDC: start full load before maintenance window, use CDC to sync remaining changes, then cutover during the window
C) CDC only during the maintenance window
D) Export to S3 and import into Aurora

**Answer: B**
Full Load + CDC is the optimal approach: DMS performs the full load in advance (which may take hours for 2 TB), then CDC captures and applies ongoing changes. During the 30-minute window, the final CDC changes are applied and the cutover is performed with minimal downtime.

---

**Question 6:**
Which of the following is a valid DMS source-to-target migration path?

A) Amazon DynamoDB (source) to Amazon RDS MySQL (target)
B) Amazon S3 (source) to Amazon DynamoDB (target)
C) Amazon Redshift (source) to Amazon Aurora (target)
D) Amazon ElastiCache (source) to Amazon RDS (target)

**Answer: B**
DMS supports S3 as a source and DynamoDB as a target. DynamoDB cannot be a DMS source, Redshift is a target-only endpoint, and ElastiCache is not supported by DMS.

---

**Question 7:**
A company wants to migrate multiple databases from different engines (Oracle, SQL Server, MySQL) to Aurora PostgreSQL. Which approach is MOST efficient?

A) Use DMS only for all migrations
B) Use SCT to convert all schemas first, then DMS with CDC for data migration
C) Use native export/import tools for each database engine
D) Use AWS Backup to restore databases in Aurora

**Answer: B**
Since all source databases are different engines than the target (Aurora PostgreSQL), SCT is needed first to convert each schema. Then DMS with CDC handles the data migration with minimal downtime for each database.

---

**Question 8:**
A DMS replication instance is running a migration task but performance is slow. The replication instance CPU is at 90%. What should the solutions architect do?

A) Increase the source database instance size
B) Scale up the DMS replication instance to a larger instance type
C) Add more DMS replication instances
D) Reduce the network bandwidth throttling

**Answer: B**
When the DMS replication instance is the bottleneck (high CPU), scaling up to a larger instance type provides more CPU, memory, and network capacity to improve migration performance.

---

**Question 9:**
A company migrates their on-premises Oracle database to Aurora PostgreSQL using SCT and DMS. After the migration, they discover that some Oracle-specific SQL functions used by the application are not available in PostgreSQL. What should they have done during the planning phase?

A) Used DMS without SCT to preserve Oracle functions
B) Reviewed the SCT assessment report and tested the application with the converted schema before cutover
C) Used Oracle on RDS instead of Aurora PostgreSQL
D) Created custom PostgreSQL extensions for all Oracle functions

**Answer: B**
The SCT assessment report identifies items that cannot be automatically converted, including Oracle-specific functions. Reviewing this report and testing the application against the converted schema before cutover would have identified these issues early.

---

**Question 10:**
A company wants to use DMS for an ongoing data replication from an on-premises MySQL database to Amazon Redshift for analytics. The replication must run indefinitely. Which DMS task type should they configure?

A) Full Load only
B) Full Load + CDC with the task set to stop after full load
C) Full Load + CDC with the task set to continue replication indefinitely
D) CDC only

**Answer: C**
Full Load + CDC with indefinite replication first migrates all existing data (Full Load), then continuously captures and applies changes (CDC) from the source MySQL database to the Redshift target. This is the standard approach for ongoing replication.

---

## 4. DataSync e Transfer Family

### DataSync - Funcao
- Transferencia de dados **rapida e automatizada** entre storage systems
- Online (via internet ou Direct Connect)

### DataSync - Caracteristicas
- **Agente** instalado on-premises (VM ou EC2)
- **Velocidade** - ate 10 Gbps por task
- **Agendamento** - pode ser configurado para rodar periodicamente
- **Bandwidth throttling** - limita uso de banda
- **Data integrity** - verificacao automatica (checksum)
- **Incremental** - apenas dados alterados apos primeira transferencia

### DataSync - Sources e Destinations

**Sources:**
- NFS, SMB (on-premises)
- HDFS (Hadoop)
- Object storage (outro cloud)
- Amazon S3, EFS, FSx

**Destinations:**
- Amazon S3 (todas as classes)
- Amazon EFS
- Amazon FSx (Windows, Lustre, OpenZFS, NetApp ONTAP)

### DataSync vs Storage Gateway
- **DataSync** = migracao/sincronizacao de dados (one-time ou periodica)
- **Storage Gateway** = uso hibrido continuo (acesso on-premises a dados na AWS)

### Transfer Family - Funcao
- Servico gerenciado para transferencia de arquivos para/de **S3 ou EFS**
- Suporta protocolos legacy

### Transfer Family - Protocolos Suportados
- **SFTP** (SSH File Transfer Protocol)
- **FTPS** (FTP over SSL)
- **FTP** (File Transfer Protocol)
- **AS2** (Applicability Statement 2)

### Transfer Family - Casos de Uso
- Parceiros de negocio que enviam arquivos via SFTP
- Migracao de workflows FTP existentes
- Integracao B2B com AS2

### Transfer Family - Autenticacao
- Service-managed (usuarios gerenciados no Transfer Family)
- Custom (Lambda + API Gateway para autenticacao personalizada)
- AWS Directory Service (AD)

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS DataSync](https://docs.aws.amazon.com/datasync/latest/userguide/what-is-datasync.html)
- [DataSync Transfer Locations](https://docs.aws.amazon.com/datasync/latest/userguide/working-with-locations.html)
- [AWS Transfer Family](https://docs.aws.amazon.com/transfer/latest/userguide/what-is-aws-transfer-family.html)
- [DataSync vs Storage Gateway](https://docs.aws.amazon.com/datasync/latest/userguide/how-datasync-works.html)

### Practice Questions - DataSync and Transfer Family

**Question 1:**
A company wants to migrate 50 TB of NFS file data from on-premises to Amazon EFS. The migration should be as fast as possible over their 1 Gbps Direct Connect link. Which service should they use?

A) AWS Transfer Family
B) AWS DataSync
C) AWS Storage Gateway File Gateway
D) S3 CLI sync command

**Answer: B**
AWS DataSync is optimized for fast data transfer (up to 10 Gbps) and supports NFS as a source and EFS as a destination. It can use Direct Connect for the transfer and includes automatic data integrity verification.

---

**Question 2:**
A company has business partners that upload files daily via SFTP. The company wants to move this workflow to AWS and store the files in S3. Which service should they use?

A) AWS DataSync
B) AWS Transfer Family
C) AWS Storage Gateway File Gateway
D) Amazon MQ

**Answer: B**
AWS Transfer Family provides a managed SFTP (and FTPS/FTP/AS2) service that stores files directly in S3 or EFS. Partners can continue using their existing SFTP clients without changes.

---

**Question 3:**
A company needs to synchronize data between an on-premises NFS share and Amazon S3 on a weekly schedule. Only changed files should be transferred after the initial sync. Which service BEST fits this requirement?

A) AWS Transfer Family with SFTP
B) AWS DataSync with scheduled tasks
C) AWS Storage Gateway File Gateway
D) S3 Cross-Region Replication

**Answer: B**
DataSync supports scheduled transfers and performs incremental sync (only changed data after the initial transfer). It natively supports NFS as a source and S3 as a destination, making it ideal for periodic synchronization.

---

**Question 4:**
A company uses AWS Storage Gateway File Gateway for hybrid storage. They now need to perform a one-time migration of 100 TB of data from their on-premises NAS to S3. Which approach is MOST efficient?

A) Use the existing Storage Gateway File Gateway
B) Use AWS DataSync for the initial migration, then continue using Storage Gateway for hybrid access
C) Use AWS Snowball Edge for offline transfer
D) Use AWS Transfer Family with SFTP

**Answer: B**
DataSync is optimized for fast, large-scale data migration with up to 10 Gbps throughput. After the initial migration, the existing Storage Gateway can continue providing hybrid access. DataSync is specifically designed for migration/sync, while Storage Gateway is for ongoing hybrid access.

---

**Question 5:**
A company needs to transfer files from an on-premises Hadoop HDFS cluster to Amazon S3. The cluster has 200 TB of data. Which service supports HDFS as a source?

A) AWS DMS
B) AWS DataSync
C) AWS Transfer Family
D) AWS Snow Family only

**Answer: B**
AWS DataSync supports HDFS as a source location. A DataSync agent can be deployed on-premises to read from HDFS and transfer data to S3, EFS, or FSx destinations.

---

**Question 6:**
A company wants to set up a managed SFTP server that authenticates users against their existing Microsoft Active Directory. Where should the files be stored, and which authentication method should they configure?

A) Transfer Family with S3 storage and service-managed authentication
B) Transfer Family with S3 or EFS storage and AWS Directory Service authentication
C) EC2 instance running an SFTP server with AD integration
D) DataSync with SMB source and S3 destination

**Answer: B**
AWS Transfer Family supports AWS Directory Service (Active Directory) authentication and stores files in S3 or EFS. This provides a fully managed SFTP solution with AD-based user authentication.

---

**Question 7:**
A company is migrating data from a third-party cloud storage provider (not AWS) to Amazon S3. Which AWS service can perform this cloud-to-cloud transfer?

A) AWS Transfer Family
B) AWS DataSync
C) AWS DMS
D) S3 Transfer Acceleration

**Answer: B**
AWS DataSync supports object storage from other cloud providers as a source. It can transfer data directly from third-party cloud storage to Amazon S3 without routing through on-premises infrastructure.

---

**Question 8:**
A company needs to transfer files between Amazon S3 in us-east-1 and Amazon EFS in eu-west-1. Which service can perform this cross-region, cross-service transfer?

A) S3 Cross-Region Replication
B) AWS DataSync
C) AWS Transfer Family
D) VPC Peering with file copy

**Answer: B**
DataSync supports transfers between AWS storage services, including S3 to EFS (and vice versa) across regions. It handles cross-region, cross-service transfers natively with automatic data integrity verification.

---

**Question 9:**
A healthcare company receives medical imaging files from hospitals via AS2 protocol. They want to store these files in S3 and trigger processing workflows. Which service supports AS2 protocol?

A) AWS DataSync
B) Amazon MQ
C) AWS Transfer Family
D) Amazon API Gateway

**Answer: C**
AWS Transfer Family supports the AS2 (Applicability Statement 2) protocol, commonly used in healthcare and B2B file exchanges. Files are stored directly in S3, where S3 event notifications can trigger processing workflows.

---

**Question 10:**
A company is evaluating whether to use AWS DataSync or AWS Storage Gateway for their file storage needs. Their primary requirement is to provide a local file share for on-premises users that automatically syncs to S3 with local caching for frequently accessed files. Which service should they use?

A) AWS DataSync with scheduled tasks
B) AWS Storage Gateway File Gateway
C) AWS Transfer Family
D) AWS DataSync with NFS agent

**Answer: B**
Storage Gateway File Gateway provides an on-premises file share (NFS/SMB) that caches frequently accessed files locally while storing all data in S3. DataSync is for migration/sync tasks, not for providing persistent local file share access with caching.

---

## 5. Application Discovery Service e MGN

### Application Discovery Service - Funcao
- **Descobre** servidores e aplicacoes on-premises para planejar migracao
- Coleta dados de: configuracao, performance, dependencias de rede

### Modos de Descoberta

| Modo | Metodo | Dados Coletados |
|------|--------|----------------|
| **Agentless Discovery** | VMware vCenter connector | CPU, memoria, disco, IP, MAC, VMs |
| **Agent-based Discovery** | Agente no servidor | Tudo acima + processos, conexoes de rede, performance detalhada |

### Integracao
- Dados enviados para **Migration Hub**
- Pode exportar dados para analise
- Ajuda a mapear dependencias entre servidores

### Application Migration Service (MGN) - Funcao
- **Lift-and-shift** automatizado de servidores para AWS
- Substitui CloudEndure Migration

### Como Funciona o MGN
1. **Instalar agente** nos servidores de origem
2. **Replicacao continua** em nivel de bloco para AWS (staging area)
   - Instancias de staging de baixo custo
3. **Test instances** - lanca instancias de teste para validacao
4. **Cutover instances** - lanca instancias finais (production-ready)
5. **Post-launch actions** - scripts para configuracao pos-migracao

### Vantagens do MGN
- Replicacao continua (nao precisa parar servidor durante migracao)
- Suporta: servidores fisicos, VMware, Hyper-V, Azure VMs, GCP VMs
- **Non-disruptive testing** - testa sem afetar servidor de origem
- Automatiza conversao de OS/drivers para AWS

### MGN vs DRS (Elastic Disaster Recovery)
- **MGN** = migracao permanente para AWS (um direcao)
- **DRS** = disaster recovery (replicacao continua com failback)

### Resumo: Qual Servico Usar

| Cenario | Servico |
|---------|---------|
| Migrar banco de dados | **DMS** (+ SCT se heterogeneo) |
| Migrar servidores (lift & shift) | **MGN** |
| Migrar dados/arquivos de storage | **DataSync** |
| Migrar petabytes de dados offline | **Snow Family** |
| Migrar VMware para AWS | **VMware Cloud on AWS** (Relocate) |
| Transferencia de arquivos via SFTP/FTP | **Transfer Family** |
| Planejar migracao (discovery) | **Application Discovery Service** |
| Rastrear progresso de migracao | **Migration Hub** |
| DR com replicacao continua | **DRS** (nao MGN) |

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Application Discovery Service](https://docs.aws.amazon.com/application-discovery/latest/userguide/what-is-appdiscovery.html)
- [AWS Application Migration Service (MGN)](https://docs.aws.amazon.com/mgn/latest/ug/what-is-application-migration-service.html)
- [AWS Elastic Disaster Recovery (DRS)](https://docs.aws.amazon.com/drs/latest/userguide/what-is-drs.html)
- [MGN vs DRS](https://docs.aws.amazon.com/mgn/latest/ug/mgn-drs-comparison.html)

### Practice Questions - Application Discovery Service and MGN

**Question 1:**
A company needs to migrate 200 physical servers from their data center to EC2 instances with minimal changes. The migration should cause minimal disruption to running applications. Which service should they use?

A) AWS DataSync
B) AWS DMS
C) AWS Application Migration Service (MGN)
D) AWS Elastic Disaster Recovery (DRS)

**Answer: C**
MGN (Application Migration Service) automates lift-and-shift migrations of physical or virtual servers to EC2. It uses continuous block-level replication, causing minimal disruption to running applications.

---

**Question 2:**
A company wants to discover all servers and applications in their on-premises VMware environment, including network dependencies between applications, before planning their migration. Which approach should they use?

A) Application Discovery Service with Agentless Discovery (VMware connector)
B) Application Discovery Service with Agent-based Discovery
C) AWS Migration Hub Strategy Recommendations
D) AWS CloudFormation drift detection

**Answer: B**
Agent-based Discovery provides the most detailed information including running processes, network connections (dependencies), and detailed performance data. Agentless Discovery via VMware only provides basic server configuration data without network dependency mapping.

---

**Question 3:**
A company is using MGN to migrate 50 servers. Before the final cutover, they want to verify that the migrated applications work correctly on AWS without affecting the on-premises servers. What should they do?

A) Perform the cutover and rollback if issues are found
B) Use MGN's Test launch functionality to create test instances
C) Stop the on-premises servers and test the AWS instances
D) Use AWS CloudFormation to create a test environment

**Answer: B**
MGN's Test launch creates test instances from the replicated data without affecting the source servers or the replication process. This allows non-disruptive testing before the actual cutover.

---

**Question 4:**
A company wants to migrate virtual machines from Azure to AWS EC2. Which service supports this cross-cloud migration?

A) AWS DataSync
B) AWS DMS
C) AWS Application Migration Service (MGN)
D) VMware Cloud on AWS

**Answer: C**
MGN supports migration from multiple sources including Azure VMs, GCP VMs, physical servers, VMware, and Hyper-V. The MGN agent is installed on the source VM to enable block-level replication to AWS.

---

**Question 5:**
A company has an on-premises data center with 500 servers running a mix of physical and virtual machines. They need to understand the server configurations, utilization, and network dependencies before planning the migration. They want the MOST detailed data. Which discovery method should they use?

A) Application Discovery Service - Agentless Discovery
B) Application Discovery Service - Agent-based Discovery
C) AWS Migration Hub - manual inventory
D) Network packet capture analysis

**Answer: B**
Agent-based Discovery provides the most comprehensive data including system configuration, performance metrics, running processes, and network connections between servers. This level of detail is essential for understanding dependencies and planning migrations for a complex environment.

---

**Question 6:**
A company completed their migration using MGN and wants to set up ongoing disaster recovery for the same servers on AWS. Which service should they use?

A) Continue using MGN for disaster recovery
B) AWS Elastic Disaster Recovery (DRS)
C) AWS Backup
D) AWS CloudEndure

**Answer: B**
AWS Elastic Disaster Recovery (DRS) is designed for ongoing disaster recovery with continuous replication and failback capabilities. MGN is for one-directional permanent migration. After migration is complete, DRS provides the appropriate disaster recovery solution.

---

**Question 7:**
During the MGN migration process, the staging area uses low-cost instances for replication. When is the conversion to production-grade instances performed?

A) During the initial replication setup
B) During the Test launch or Cutover launch
C) After the migration is marked as complete
D) When the MGN agent is installed

**Answer: B**
MGN uses low-cost staging instances for continuous replication. When Test launch or Cutover launch is initiated, MGN converts the replicated data and launches appropriately sized instances based on the defined launch template settings.

---

**Question 8:**
A company has a VMware vCenter environment with 200 VMs. They want a quick inventory of all VMs including CPU, memory, and disk information without installing agents on each VM. Which discovery method is MOST appropriate?

A) Application Discovery Service - Agent-based Discovery
B) Application Discovery Service - Agentless Discovery using VMware vCenter connector
C) MGN discovery through agent installation
D) Manual inventory using VMware tools

**Answer: B**
Agentless Discovery using the VMware vCenter connector can collect basic configuration data (CPU, memory, disk, IP, MAC) from all VMs without installing agents. This is ideal for quick inventory of VMware environments.

---

**Question 9:**
A company is planning a large-scale migration. They need to ensure that the web servers, application servers, and database servers that make up their e-commerce application are all migrated together in the correct order. Which approach should they use?

A) Migrate all servers simultaneously using MGN
B) Use Application Discovery Service to identify dependencies, group them in Migration Hub, and create a migration wave plan
C) Migrate servers alphabetically by hostname
D) Migrate databases first using DMS, then use MGN for all servers simultaneously

**Answer: B**
Application Discovery Service identifies server dependencies and network connections. This data in Migration Hub allows grouping related servers into application groups and planning migration waves that respect dependencies, ensuring the e-commerce application components migrate in the correct order.

---

**Question 10:**
A company wants to perform a cutover migration of their servers from on-premises to AWS during a weekend maintenance window. They have been replicating with MGN for the past 2 weeks. What is the correct sequence of steps for the cutover?

A) Stop on-premises servers -> Launch cutover instances -> Verify -> Update DNS
B) Launch cutover instances -> Verify they work -> Stop on-premises servers -> Update DNS
C) Ensure replication is current -> Launch cutover instances -> Verify -> Stop on-premises servers -> Update DNS
D) Stop MGN replication -> Export AMIs -> Launch instances manually

**Answer: C**
The correct cutover sequence is: ensure replication is fully synchronized, launch cutover instances from MGN, verify the new instances work correctly, stop on-premises servers, and update DNS/routing to point to the new AWS instances.
