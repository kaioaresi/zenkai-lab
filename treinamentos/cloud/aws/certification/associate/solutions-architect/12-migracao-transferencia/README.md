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

---

## 3. AWS DMS (Database Migration Service)

### Funcao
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

---

## 4. AWS Schema Conversion Tool (SCT)

### Funcao
- Converte **schema de banco de dados** entre engines diferentes
- Necessario para migracoes **heterogeneas** (antes de usar DMS)

### Processo
1. SCT analisa schema do banco de origem
2. Converte para schema compativel com o destino
3. Gera **assessment report** com itens que nao puderam ser convertidos automaticamente
4. Itens nao convertidos precisam de intervencao manual

### Quando NAO e necessario
- Migracoes homogeneas (MySQL -> MySQL) nao precisam de SCT
- DMS faz a migracao direta

---

## 5. AWS DataSync

### Funcao
- Transferencia de dados **rapida e automatizada** entre storage systems
- Online (via internet ou Direct Connect)

### Caracteristicas
- **Agente** instalado on-premises (VM ou EC2)
- **Velocidade** - ate 10 Gbps por task
- **Agendamento** - pode ser configurado para rodar periodicamente
- **Bandwidth throttling** - limita uso de banda
- **Data integrity** - verificacao automatica (checksum)
- **Incremental** - apenas dados alterados apos primeira transferencia

### Sources e Destinations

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

---

## 6. AWS Transfer Family

### Funcao
- Servico gerenciado para transferencia de arquivos para/de **S3 ou EFS**
- Suporta protocolos legacy

### Protocolos Suportados
- **SFTP** (SSH File Transfer Protocol)
- **FTPS** (FTP over SSL)
- **FTP** (File Transfer Protocol)
- **AS2** (Applicability Statement 2)

### Casos de Uso
- Parceiros de negocio que enviam arquivos via SFTP
- Migracao de workflows FTP existentes
- Integracao B2B com AS2

### Autenticacao
- Service-managed (usuarios gerenciados no Transfer Family)
- Custom (Lambda + API Gateway para autenticacao personalizada)
- AWS Directory Service (AD)

---

## 7. AWS Application Discovery Service

### Funcao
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

---

## 8. AWS Application Migration Service (MGN)

### Funcao
- **Lift-and-shift** automatizado de servidores para AWS
- Substitui CloudEndure Migration

### Como Funciona
1. **Instalar agente** nos servidores de origem
2. **Replicacao continua** em nivel de bloco para AWS (staging area)
   - Instancias de staging de baixo custo
3. **Test instances** - lanca instancias de teste para validacao
4. **Cutover instances** - lanca instancias finais (production-ready)
5. **Post-launch actions** - scripts para configuracao pos-migracao

### Vantagens
- Replicacao continua (nao precisa parar servidor durante migracao)
- Suporta: servidores fisicos, VMware, Hyper-V, Azure VMs, GCP VMs
- **Non-disruptive testing** - testa sem afetar servidor de origem
- Automatiza conversao de OS/drivers para AWS

### MGN vs DRS (Elastic Disaster Recovery)
- **MGN** = migracao permanente para AWS (um direcao)
- **DRS** = disaster recovery (replicacao continua com failback)

---

## Resumo: Qual Servico Usar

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

---

## Pontos-Chave para o Exame

- **7 Rs** - saber cada estrategia e quando usar
- **DMS** = migracao de banco com minimo downtime; **SCT** = conversao de schema (heterogeneo)
- **MGN** = lift-and-shift automatizado; **DRS** = disaster recovery
- **DataSync** = transferencia rapida com agente; **Storage Gateway** = acesso hibrido continuo
- **Transfer Family** = SFTP/FTP gerenciado para S3/EFS
- **Application Discovery** = agentless (VMware) ou agent-based (detalhado)
- **Migration Hub** = painel centralizado de progresso
- CDC do DMS permite migracao com **downtime minimo**

---

## Practice Questions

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
A company needs to migrate 200 physical servers from their data center to EC2 instances with minimal changes. The migration should cause minimal disruption to running applications. Which service should they use?

A) AWS DataSync
B) AWS DMS
C) AWS Application Migration Service (MGN)
D) AWS Elastic Disaster Recovery (DRS)

**Answer: C**
MGN (Application Migration Service) automates lift-and-shift migrations of physical or virtual servers to EC2. It uses continuous block-level replication, causing minimal disruption to running applications.

---

**Question 3:**
A company wants to migrate 50 TB of NFS file data from on-premises to Amazon EFS. The migration should be as fast as possible over their 1 Gbps Direct Connect link. Which service should they use?

A) AWS Transfer Family
B) AWS DataSync
C) AWS Storage Gateway File Gateway
D) S3 CLI sync command

**Answer: B**
AWS DataSync is optimized for fast data transfer (up to 10 Gbps) and supports NFS as a source and EFS as a destination. It can use Direct Connect for the transfer and includes automatic data integrity verification.

---

**Question 4:**
A company has an on-premises MySQL database that they want to migrate to Amazon RDS MySQL. The database is 500 GB and they can tolerate 1 hour of downtime. Which is the simplest approach?

A) AWS SCT + DMS with CDC
B) AWS DMS with Full Load
C) mysqldump and restore
D) AWS DataSync

**Answer: B**
For a homogeneous migration (MySQL to MySQL), SCT is not needed. DMS with Full Load is the simplest approach. Since 1 hour of downtime is acceptable and the database is relatively small, a full load without CDC is sufficient.

---

**Question 5:**
A company needs to track the migration progress of databases (using DMS), servers (using MGN), and identify dependencies between on-premises applications. Which service provides a centralized view?

A) AWS CloudWatch
B) AWS Migration Hub
C) AWS Config
D) AWS Systems Manager

**Answer: B**
AWS Migration Hub provides a centralized dashboard to track migration progress from multiple tools including DMS and MGN. It also integrates with Application Discovery Service to identify application dependencies.

---

**Question 6:**
A company is evaluating migration strategies for their application portfolio. They identified that their CRM system should be replaced with Salesforce. Which migration strategy does this represent?

A) Rehost
B) Replatform
C) Repurchase
D) Refactor

**Answer: C**
Repurchase (Drop & Shop) involves replacing an existing application with a SaaS solution. Moving from an on-premises CRM to Salesforce is a classic example of the Repurchase strategy.

---

**Question 7:**
A company has business partners that upload files daily via SFTP. The company wants to move this workflow to AWS and store the files in S3. Which service should they use?

A) AWS DataSync
B) AWS Transfer Family
C) AWS Storage Gateway File Gateway
D) Amazon MQ

**Answer: B**
AWS Transfer Family provides a managed SFTP (and FTPS/FTP/AS2) service that stores files directly in S3 or EFS. Partners can continue using their existing SFTP clients without changes.

---

**Question 8:**
A company wants to discover all servers and applications in their on-premises VMware environment, including network dependencies between applications, before planning their migration. Which approach should they use?

A) Application Discovery Service with Agentless Discovery (VMware connector)
B) Application Discovery Service with Agent-based Discovery
C) AWS Migration Hub Strategy Recommendations
D) AWS CloudFormation drift detection

**Answer: B**
Agent-based Discovery provides the most detailed information including running processes, network connections (dependencies), and detailed performance data. Agentless Discovery via VMware only provides basic server configuration data without network dependency mapping.

---

**Question 9:**
A company is migrating a monolithic application to AWS. Initially, they want to lift-and-shift to EC2 (Phase 1), then gradually refactor into microservices (Phase 2). Which combination of strategies does this represent?

A) Rehost, then Refactor
B) Replatform, then Repurchase
C) Relocate, then Rehost
D) Retain, then Rehost

**Answer: A**
Phase 1 is Rehost (lift-and-shift to EC2 without changes), and Phase 2 is Refactor (re-architect into microservices). This is a common two-phase migration approach that provides immediate cloud benefits while allowing time for modernization.

---

**Question 10:**
A company needs to continuously replicate database changes from an on-premises PostgreSQL database to Amazon S3 in near-real-time for analytics purposes, while the source database continues serving production traffic. Which service should they use?

A) AWS DataSync
B) AWS DMS with CDC to S3 target
C) AWS Transfer Family
D) AWS Backup

**Answer: B**
AWS DMS supports CDC (Change Data Capture) which continuously replicates changes from the source database to the target (S3 in this case) with minimal impact on the production database. S3 is a supported DMS target.
