# Modulo 04 - Armazenamento

## 1. Amazon S3

### Classes de Armazenamento

| Classe | Disponibilidade | Durabilidade | Min Storage | Retrieval | Caso de Uso |
|--------|----------------|-------------|-------------|-----------|-------------|
| **S3 Standard** | 99.99% | 11 9s | Nenhum | Nenhum custo | Dados acessados frequentemente |
| **S3 Intelligent-Tiering** | 99.9% | 11 9s | Nenhum | Nenhum custo | Padrao de acesso imprevisivel |
| **S3 Express One Zone** | 99.95% | 11 9s | Nenhum | Nenhum custo | Latencia de milissegundos, 1 AZ |
| **S3 Standard-IA** | 99.9% | 11 9s | 30 dias | Por GB recuperado | Acesso infrequente, multi-AZ |
| **S3 One Zone-IA** | 99.5% | 11 9s | 30 dias | Por GB recuperado | Acesso infrequente, 1 AZ |
| **Glacier Instant Retrieval** | 99.9% | 11 9s | 90 dias | Por GB recuperado | Arquivo com acesso instantaneo |
| **Glacier Flexible Retrieval** | 99.99% | 11 9s | 90 dias | Expedited/Standard/Bulk | Arquivo com retrieval flexivel |
| **Glacier Deep Archive** | 99.99% | 11 9s | 180 dias | 12h (Standard) / 48h (Bulk) | Retencao longo prazo, compliance |

**Durabilidade:** Todas as classes tem 99.999999999% (11 noves) de durabilidade.

### Glacier Retrieval Options

| Tipo | Glacier Flexible | Glacier Deep Archive |
|------|-----------------|---------------------|
| Expedited | 1-5 minutos | N/A |
| Standard | 3-5 horas | 12 horas |
| Bulk | 5-12 horas | 48 horas |

### S3 Lifecycle Policies
- Transition actions - mover objetos entre classes de armazenamento
- Expiration actions - deletar objetos apos periodo
- Podem ser aplicadas por prefixo ou tag
- Transicao segue "cascata": Standard -> Standard-IA -> One Zone-IA -> Glacier -> Deep Archive

### S3 Versioning
- Preserva todas as versoes de um objeto
- Protege contra delecao acidental (delete marker)
- Uma vez habilitado, nao pode ser desabilitado (apenas suspenso)
- Integra com lifecycle rules para gerenciar versoes antigas

### S3 Replication
- **Cross-Region Replication (CRR)** - compliance, menor latencia, replicacao entre contas
- **Same-Region Replication (SRR)** - agregacao de logs, replicacao entre contas na mesma regiao
- Requisitos: versioning habilitado em source e destination
- Objetos existentes **nao sao replicados** automaticamente (usar S3 Batch Replication)
- Delete markers podem ser replicados (opcional)

### S3 Encryption

| Tipo | Chave gerenciada por | Descricao |
|------|---------------------|-----------|
| **SSE-S3** | AWS (S3) | Padrao, transparente, AES-256 |
| **SSE-KMS** | AWS KMS | Controle sobre chaves, auditoria via CloudTrail |
| **SSE-C** | Cliente | Cliente envia chave em cada request |
| **Client-side** | Cliente | Criptografa antes de enviar |

**SSE-KMS** pode ter limites de throttling (GenerateDataKey API call por segundo).

### Outros Recursos S3

- **S3 Access Points** - endpoints nomeados com policies proprias (simplifica acesso para diferentes apps)
- **S3 Object Lock** - WORM (Write Once Read Many) - Governance mode (admin pode desbloquear) vs Compliance mode (ninguem pode deletar)
- **S3 Select / Glacier Select** - consulta SQL em objetos S3 sem baixar o arquivo inteiro
- **S3 Transfer Acceleration** - upload rapido usando Edge Locations
- **Bucket Policies** - resource-based policies no nivel do bucket (JSON)
- **Pre-signed URLs** - URLs temporarias com acesso limitado (upload/download)
- **S3 Event Notifications** - trigger Lambda, SQS, SNS, EventBridge em eventos do bucket
- **Multipart Upload** - obrigatorio para arquivos > 5 GB, recomendado > 100 MB

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon S3 User Guide](https://docs.aws.amazon.com/AmazonS3/latest/userguide/Welcome.html)
- [S3 Storage Classes](https://aws.amazon.com/s3/storage-classes/)
- [S3 Replication](https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html)
- [S3 Encryption](https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingEncryption.html)
- [S3 Object Lock](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html)
- [S3 Access Points](https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-points.html)
- [S3 Lifecycle Configuration](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html)
- [S3 FAQ](https://aws.amazon.com/s3/faqs/)

### Practice Questions - Amazon S3

**Question 1:**
A company needs to store 50 TB of log data that is rarely accessed but must be available within 12 hours when needed for compliance audits. The solution must be the MOST cost-effective. Which S3 storage class should be used?

A) S3 Standard
B) S3 Standard-IA
C) S3 Glacier Flexible Retrieval
D) S3 Glacier Deep Archive

**Answer: D**
S3 Glacier Deep Archive is the most cost-effective option for data that is rarely accessed. Standard retrieval takes up to 12 hours, which meets the compliance requirement. Glacier Flexible Retrieval would also work but costs more.

---

**Question 2:**
An S3 bucket receives objects with unpredictable access patterns. Some objects are accessed frequently for the first 30 days, then rarely accessed. Which S3 feature provides the MOST cost-effective solution without manual intervention?

A) S3 Standard with Lifecycle Policy to Glacier after 30 days
B) S3 Intelligent-Tiering
C) S3 Standard-IA
D) S3 One Zone-IA

**Answer: B**
S3 Intelligent-Tiering automatically moves objects between access tiers based on actual access patterns, with no retrieval fees. It's ideal when access patterns are unpredictable and eliminates the need for manual lifecycle management.

---

**Question 3:**
A company uses S3 for storing critical financial documents and needs to comply with regulations that require data to be immutable for 7 years. No user, including the root account, should be able to delete the data during this period. Which feature should they use?

A) S3 Versioning with MFA Delete
B) S3 Object Lock in Governance mode
C) S3 Object Lock in Compliance mode
D) S3 Bucket Policy with explicit deny

**Answer: C**
S3 Object Lock in Compliance mode prevents any user, including the root account, from deleting or overwriting an object for the retention period. Governance mode allows users with special permissions to override the lock, which doesn't meet the requirement.

---

**Question 4:**
A company stores sensitive customer data in S3 and must ensure that encryption keys are managed and audited through AWS KMS with full CloudTrail logging. Which encryption method should they use?

A) SSE-S3
B) SSE-KMS
C) SSE-C
D) Client-side encryption

**Answer: B**
SSE-KMS uses AWS KMS to manage encryption keys, providing CloudTrail audit logging for every use of the encryption key. This gives the company full visibility and control over key usage.

---

**Question 5:**
A company needs to replicate S3 objects to a bucket in another AWS account in a different region for disaster recovery. Versioning is enabled on both buckets. However, the existing 2 TB of data in the source bucket was not replicated. What should the architect do?

A) Delete and re-upload the existing objects
B) Use S3 Batch Replication to replicate existing objects
C) Enable Cross-Region Replication again — it will automatically replicate existing objects
D) Copy the objects manually using the AWS CLI

**Answer: B**
S3 replication only applies to new objects uploaded after replication is enabled. For existing objects, S3 Batch Replication must be used. This is a key exam concept.

---

**Question 6:**
A media company uploads large video files (10-50 GB) to S3. They are experiencing frequent upload failures due to network instability. What should they implement to improve upload reliability?

A) S3 Transfer Acceleration
B) S3 Multipart Upload
C) AWS Snowball
D) AWS DataSync

**Answer: B**
Multipart Upload breaks large files into parts that are uploaded independently and in parallel. If a part fails, only that part needs to be re-uploaded. It's required for files > 5 GB and recommended for files > 100 MB, especially on unstable networks.

---

**Question 7:**
A solutions architect needs to provide temporary access to a private S3 object for a third-party auditor for 24 hours without modifying bucket policies or IAM roles. What is the BEST approach?

A) Make the bucket public temporarily
B) Generate a pre-signed URL with 24-hour expiration
C) Create an IAM user for the auditor
D) Add the auditor's IP to the bucket policy

**Answer: B**
Pre-signed URLs provide temporary, time-limited access to private S3 objects without changing permissions or creating IAM users. The URL inherits the permissions of the user/role that generated it.

---

**Question 8:**
A company has an S3 bucket accessed by three different applications, each requiring different access permissions. The bucket policy has become complex and difficult to manage. Which S3 feature should simplify access management?

A) S3 ACLs
B) S3 Access Points
C) S3 Object Lambda
D) IAM Policies

**Answer: B**
S3 Access Points provide dedicated endpoints with their own access policies for each application. This simplifies management by replacing one complex bucket policy with multiple focused access point policies.

---

**Question 9:**
A company wants to speed up uploads from globally distributed clients to a centralized S3 bucket in us-east-1. Which feature should they enable?

A) S3 Cross-Region Replication
B) CloudFront with PUT support
C) S3 Transfer Acceleration
D) AWS Global Accelerator

**Answer: C**
S3 Transfer Acceleration uses CloudFront Edge Locations to accelerate uploads to S3. Data is transferred to the nearest edge location and then routed to S3 over AWS's optimized network backbone.

---

**Question 10:**
A company stores data in S3 Standard but wants to automatically move objects to S3 Standard-IA after 30 days and to S3 Glacier Flexible Retrieval after 90 days. Objects should be deleted after 365 days. Which feature should they configure?

A) S3 Intelligent-Tiering
B) S3 Lifecycle Policy with transition and expiration rules
C) S3 Replication with lifecycle rules
D) AWS Backup with S3 support

**Answer: B**
S3 Lifecycle Policies support both transition actions (moving between storage classes at specified intervals) and expiration actions (deleting after a specified period). This fully automates the storage cost optimization described.

---

## 2. Amazon EBS (Elastic Block Store)

### Tipos de Volume

| Tipo | API Name | IOPS Max | Throughput Max | Caso de Uso |
|------|----------|----------|----------------|-------------|
| **General Purpose SSD** | gp3 | 16.000 | 1.000 MB/s | Boot volumes, dev/test |
| **General Purpose SSD** | gp2 | 16.000 | 250 MB/s | Legado (prefer gp3) |
| **Provisioned IOPS SSD** | io2 Block Express | 256.000 | 4.000 MB/s | Bancos criticos, alta performance |
| **Provisioned IOPS SSD** | io1 | 64.000 | 1.000 MB/s | Workloads I/O intensivas |
| **Throughput Optimized HDD** | st1 | 500 | 500 MB/s | Big data, data warehouse |
| **Cold HDD** | sc1 | 250 | 250 MB/s | Dados acessados raramente |

**Pontos importantes:**
- **gp3** - IOPS e throughput configurados independentemente (mais flexivel e barato que gp2)
- **gp2** - IOPS escalam com o tamanho do volume (3 IOPS/GB, burst ate 3.000 IOPS)
- **io2 Block Express** - suporta **Multi-Attach** (ate 16 instancias na mesma AZ)
- **st1/sc1** - NAO podem ser boot volumes
- EBS volumes sao **vinculados a uma AZ** - para mover, crie um snapshot e restaure em outra AZ

### EBS Snapshots
- Backup incremental (apenas blocos alterados)
- Armazenados em S3 (gerenciado pela AWS)
- Podem ser copiados entre regioes
- **Fast Snapshot Restore (FSR)** - elimina latencia no primeiro acesso (custo adicional)
- **EBS Snapshot Archive** - ate 75% mais barato, 24-72h para restaurar
- **Recycle Bin** - protege contra delecao acidental de snapshots (configura retencao)

### EBS Encryption
- Usa KMS (AES-256)
- Volumes criptografados = snapshots criptografados (e vice-versa)
- Para criptografar um volume nao criptografado: snapshot -> copy with encryption -> create volume
- Pode habilitar **EBS encryption by default** na conta

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon EBS User Guide](https://docs.aws.amazon.com/ebs/latest/userguide/what-is-ebs.html)
- [EBS Volume Types](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html)
- [EBS Snapshots](https://docs.aws.amazon.com/ebs/latest/userguide/EBSSnapshots.html)
- [EBS Encryption](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-encryption.html)
- [EBS Multi-Attach](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volumes-multi.html)
- [EBS FAQ](https://aws.amazon.com/ebs/faqs/)

### Practice Questions - Amazon EBS

**Question 1:**
An application requires a block storage volume that provides up to 256,000 IOPS and can be attached to multiple EC2 instances simultaneously in the same AZ. Which EBS volume type should be used?

A) gp3
B) io1
C) io2 Block Express
D) st1

**Answer: C**
io2 Block Express supports up to 256,000 IOPS and is the only EBS volume type that supports Multi-Attach for up to 16 instances in the same AZ.

---

**Question 2:**
A company wants to migrate an EBS volume from us-east-1a to us-east-1b. What is the correct process?

A) Detach the volume and reattach it to an instance in us-east-1b
B) Create a snapshot of the volume, then create a new volume from the snapshot in us-east-1b
C) Use EBS Replication to copy the volume to us-east-1b
D) Use AWS DataSync to move the volume

**Answer: B**
EBS volumes are tied to a specific AZ. To move data to another AZ, you must create a snapshot and then create a new volume from that snapshot in the target AZ.

---

**Question 3:**
A company is using gp2 EBS volumes and experiencing performance issues because their 200 GB volume only provides 600 baseline IOPS. They need consistent 5,000 IOPS without increasing volume size. What should they do?

A) Enable EBS burst credits
B) Migrate to a gp3 volume and configure 5,000 IOPS
C) Migrate to an io1 volume
D) Increase the gp2 volume size to 1.7 TB

**Answer: B**
gp3 allows configuring IOPS independently of volume size (up to 16,000 IOPS). This is more cost-effective than io1 for this use case. gp2 IOPS scale with volume size (3 IOPS/GB), so you'd need 1.7 TB to get 5,000 baseline IOPS.

---

**Question 4:**
A database administrator accidentally deleted critical EBS snapshots. How can the company prevent this from happening again?

A) Enable S3 Versioning for snapshots
B) Configure EBS Snapshot Recycle Bin with a retention rule
C) Enable MFA Delete on snapshots
D) Create a CloudWatch alarm for snapshot deletion

**Answer: B**
EBS Snapshot Recycle Bin protects against accidental deletion by retaining deleted snapshots for a configurable period, allowing recovery.

---

**Question 5:**
A company wants to restore a production EBS volume from a snapshot but is concerned about the slow first-access performance (latency on first read). What should they enable?

A) EBS Snapshot Archive
B) Fast Snapshot Restore (FSR)
C) EBS Enhanced Networking
D) EBS Provisioned IOPS

**Answer: B**
Fast Snapshot Restore (FSR) pre-initializes volumes created from snapshots, eliminating the first-access latency penalty. Without FSR, data is loaded lazily from S3 on first access.

---

**Question 6:**
A big data workload requires high throughput sequential reads and writes on large datasets. The data does not need SSD-level IOPS. Which EBS volume type is MOST cost-effective?

A) gp3
B) io2
C) st1
D) sc1

**Answer: C**
st1 (Throughput Optimized HDD) provides up to 500 MB/s throughput and is optimized for sequential workloads like big data and data warehouses. It's significantly cheaper than SSD options for throughput-heavy workloads.

---

**Question 7:**
A company has unencrypted EBS volumes attached to production instances and needs to encrypt them with minimal downtime. What is the correct approach?

A) Enable encryption on the existing volumes directly
B) Create a snapshot, copy the snapshot with encryption enabled, create an encrypted volume, and swap
C) Use AWS KMS to encrypt the volumes in-place
D) Detach the volumes and enable encryption

**Answer: B**
You cannot encrypt an existing unencrypted EBS volume in-place. The process is: snapshot -> copy snapshot with encryption -> create encrypted volume from encrypted snapshot -> swap volumes on the instance.

---

**Question 8:**
Which EBS volume types can be used as boot volumes for EC2 instances? (Select TWO)

A) gp3
B) io2 Block Express
C) st1
D) sc1
E) gp2

**Answer: A, B** (also E is correct - the question asks for TWO)
Only SSD-based EBS volumes (gp2, gp3, io1, io2) can be used as boot volumes. HDD-based volumes (st1, sc1) cannot be boot volumes. Any two of gp3, io2, gp2 would be correct selections.

---

**Question 9:**
A company needs to copy EBS snapshots from us-east-1 to eu-west-1 for disaster recovery. The snapshots are encrypted with a customer-managed KMS key. What additional step is required?

A) No additional steps — encrypted snapshots can be copied cross-region directly
B) Create a replica of the KMS key in eu-west-1
C) Specify a KMS key in the destination region when copying the snapshot
D) Decrypt the snapshot first, then copy and re-encrypt in the destination region

**Answer: C**
KMS keys are regional. When copying encrypted snapshots cross-region, you must specify a KMS key in the destination region for re-encryption. AWS handles the decryption/re-encryption transparently.

---

**Question 10:**
An EC2 instance uses an instance store volume for temporary processing. What happens to the data on the instance store if the instance is stopped and then started again?

A) Data is preserved
B) Data is lost
C) Data is backed up to S3 automatically
D) Data is moved to EBS automatically

**Answer: B**
Instance store data is ephemeral and is lost when the instance is stopped, terminated, or experiences hardware failure. Only EBS volumes persist data across stop/start cycles.

---

## 3. EFS e FSx

### Amazon EFS (Elastic File System)
- Sistema de arquivos **NFS** gerenciado (NFSv4.1)
- **Multi-AZ** por padrao (Regional) - tambem disponivel em **One Zone** (mais barato)
- Escala automaticamente (petabytes)
- Compativel apenas com **Linux** (POSIX)
- Pay-per-use (sem provisionar tamanho)

**Performance Modes:**
- **General Purpose** - latencia baixa (web serving, CMS)
- **Max I/O** - maior throughput, maior latencia (big data, media processing)

**Throughput Modes:**
- **Bursting** - escala com tamanho do file system
- **Provisioned** - throughput fixo independente do tamanho
- **Elastic** - escala automaticamente com workload (recomendado)

**Storage Classes:**
- **Standard** - acesso frequente
- **Infrequent Access (IA)** - ate 92% mais barato
- **EFS Lifecycle** - move automaticamente para IA

### Amazon FSx

| Servico | Protocolo | Caso de Uso |
|---------|-----------|-------------|
| **FSx for Windows File Server** | SMB | Workloads Windows, AD integration |
| **FSx for Lustre** | Lustre | HPC, ML, processamento de video |
| **FSx for NetApp ONTAP** | NFS, SMB, iSCSI | Migracao de NAS on-premises |
| **FSx for OpenZFS** | NFS | Migracao de ZFS on-premises |

**FSx for Lustre + S3:** pode ser linkado a bucket S3 (leitura/escrita transparente)
**FSx for Windows:** suporta Multi-AZ para alta disponibilidade, integra com Microsoft Active Directory

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon EFS User Guide](https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html)
- [Amazon FSx](https://docs.aws.amazon.com/fsx/)
- [FSx for Lustre](https://docs.aws.amazon.com/fsx/latest/LustreGuide/what-is.html)
- [FSx for Windows File Server](https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html)
- [FSx for NetApp ONTAP](https://docs.aws.amazon.com/fsx/latest/ONTAPGuide/what-is-fsx-ontap.html)
- [EFS FAQ](https://aws.amazon.com/efs/faqs/)

### Practice Questions - EFS and FSx

**Question 1:**
An application running on multiple EC2 instances across different Availability Zones needs shared file storage with POSIX compliance. Which storage solution should be used?

A) Amazon EBS with Multi-Attach
B) Amazon EFS
C) Amazon S3
D) Amazon FSx for Windows File Server

**Answer: B**
Amazon EFS provides POSIX-compliant shared file storage accessible from multiple EC2 instances across multiple AZs. EBS Multi-Attach is limited to the same AZ, S3 is object storage (not POSIX), and FSx for Windows uses SMB protocol.

---

**Question 2:**
A company is migrating a Windows-based file server that integrates with Active Directory. Users access files via SMB protocol. Which AWS service should replace the on-premises file server?

A) Amazon EFS
B) Amazon FSx for Windows File Server
C) Amazon S3 with S3 File Gateway
D) Amazon FSx for Lustre

**Answer: B**
FSx for Windows File Server provides native SMB protocol support and integrates with Microsoft Active Directory, making it the natural replacement for Windows file servers.

---

**Question 3:**
A high-performance computing cluster needs a shared file system that can process large datasets stored in S3 with sub-millisecond latencies. Which service should be used?

A) Amazon EFS with Max I/O mode
B) Amazon FSx for Lustre
C) Amazon FSx for Windows File Server
D) Amazon S3 with Transfer Acceleration

**Answer: B**
FSx for Lustre is designed for HPC workloads, provides sub-millisecond latencies, and can be natively linked to S3 buckets for transparent read/write access to S3 data.

---

**Question 4:**
A company needs a shared file system that supports both NFS and SMB protocols and can be accessed from both Linux and Windows instances. They are migrating from an on-premises NetApp NAS. Which service should they use?

A) Amazon EFS
B) Amazon FSx for Windows File Server
C) Amazon FSx for NetApp ONTAP
D) Use both EFS and FSx for Windows

**Answer: C**
FSx for NetApp ONTAP supports NFS, SMB, and iSCSI protocols simultaneously, making it ideal for mixed Linux/Windows environments and migrations from on-premises NetApp systems.

---

**Question 5:**
A development team uses EFS for shared storage but wants to reduce costs. 80% of the files haven't been accessed in the last 30 days. What should they configure?

A) Move all files to S3
B) Enable EFS Lifecycle Management to transition files to EFS Infrequent Access
C) Switch to EBS volumes
D) Enable EFS Provisioned Throughput

**Answer: B**
EFS Lifecycle Management automatically moves files that haven't been accessed for a configurable period to the Infrequent Access storage class, which is up to 92% cheaper than Standard.

---

**Question 6:**
A company needs an EFS file system with the lowest possible cost for a non-critical development environment. Data loss of a single AZ would be acceptable. Which configuration should they use?

A) EFS Standard with General Purpose performance
B) EFS One Zone with Infrequent Access
C) FSx for Lustre
D) EFS Standard with Max I/O performance

**Answer: B**
EFS One Zone stores data in a single AZ (lower cost than Standard/Regional) and combined with Infrequent Access storage class provides the lowest cost option. Since AZ-level data loss is acceptable, this meets the requirements.

---

**Question 7:**
An application has variable throughput needs — sometimes requiring 1 GB/s and other times only 50 MB/s. Which EFS throughput mode is MOST cost-effective?

A) Bursting Throughput
B) Provisioned Throughput at 1 GB/s
C) Elastic Throughput
D) Max I/O performance mode

**Answer: C**
Elastic Throughput automatically scales up and down with the workload and you only pay for what you use. Provisioned would charge for 1 GB/s constantly, and Bursting depends on file system size.

---

**Question 8:**
Which Amazon FSx service can be directly integrated with an S3 bucket so that the file system transparently presents S3 objects as files?

A) FSx for Windows File Server
B) FSx for Lustre
C) FSx for NetApp ONTAP
D) FSx for OpenZFS

**Answer: B**
FSx for Lustre can be linked to an S3 bucket, allowing it to transparently present S3 objects as files and write results back to S3. This is commonly used for HPC and ML workloads that process S3 data.

---

**Question 9:**
A company running Windows workloads needs a highly available file system that can survive an AZ failure. Which FSx deployment option should they choose?

A) FSx for Windows File Server - Single-AZ deployment
B) FSx for Windows File Server - Multi-AZ deployment
C) FSx for Lustre - Persistent deployment
D) Amazon EFS

**Answer: B**
FSx for Windows File Server Multi-AZ deployment provides automatic failover to a standby file server in a different AZ, ensuring high availability across AZ failures.

---

**Question 10:**
An architect needs to choose between EFS and FSx for Lustre for a Linux-based analytics workload. The workload requires the HIGHEST possible throughput and lowest latency for processing a 100 TB dataset. Which should they choose and why?

A) EFS with Max I/O mode — it scales to petabytes
B) FSx for Lustre — it provides higher throughput and lower latency than EFS
C) EFS with Elastic throughput — it automatically scales
D) Either service would provide identical performance

**Answer: B**
FSx for Lustre is purpose-built for high-performance workloads and provides significantly higher throughput (hundreds of GB/s) and sub-millisecond latencies compared to EFS. EFS is more general-purpose.

---

## 4. AWS Storage Gateway

Gateway hibrido que conecta on-premises com armazenamento AWS.

| Tipo | Protocolo | Backend | Caso de Uso |
|------|-----------|---------|-------------|
| **S3 File Gateway** | NFS, SMB | S3 | Acesso a S3 como file share |
| **FSx File Gateway** | SMB | FSx for Windows | Cache local para FSx |
| **Volume Gateway - Cached** | iSCSI | S3 + cache local | Dados primarios na AWS, cache local |
| **Volume Gateway - Stored** | iSCSI | Local + backup S3 | Dados primarios local, backup na AWS |
| **Tape Gateway** | iSCSI (VTL) | S3 Glacier | Substituir fitas fisicas |

**Pontos-chave para diferenciar:**
- **S3 File Gateway** = acesso a S3 como NFS/SMB share local
- **Volume Gateway Cached** = dados primarios no S3, cache local para hot data
- **Volume Gateway Stored** = dados primarios local, async backup para S3
- **Tape Gateway** = virtual tape library, armazena em Glacier

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Storage Gateway User Guide](https://docs.aws.amazon.com/storagegateway/latest/userguide/WhatIsStorageGateway.html)
- [File Gateway](https://docs.aws.amazon.com/storagegateway/latest/userguide/StorageGatewayConcepts.html#file-gateway-concepts)
- [Volume Gateway](https://docs.aws.amazon.com/storagegateway/latest/userguide/StorageGatewayConcepts.html#volume-gateway-concepts)
- [Tape Gateway](https://docs.aws.amazon.com/storagegateway/latest/userguide/StorageGatewayConcepts.html#tape-gateway-concepts)
- [Storage Gateway FAQ](https://aws.amazon.com/storagegateway/faqs/)

### Practice Questions - Storage Gateway

**Question 1:**
A company has an on-premises Windows file server with Active Directory integration and needs to extend it to AWS with local caching for frequently accessed files. Which solution should they use?

A) Amazon EFS
B) Amazon FSx File Gateway
C) S3 File Gateway
D) Volume Gateway - Cached

**Answer: B**
FSx File Gateway provides a local cache for Amazon FSx for Windows File Server, supporting SMB protocol and Active Directory integration, which is exactly what Windows file servers need.

---

**Question 2:**
A company wants to replace their physical tape backup system with a cloud-based solution. Their backup software uses the iSCSI protocol. Which AWS service should they use?

A) S3 File Gateway
B) Volume Gateway - Stored
C) Tape Gateway
D) AWS Backup

**Answer: C**
Tape Gateway presents a virtual tape library (VTL) over iSCSI to existing backup software, storing virtual tapes in S3 and archiving to Glacier. This is a direct replacement for physical tape systems.

---

**Question 3:**
A company uses Volume Gateway in Stored mode on-premises. What happens to the data?

A) All data is stored in S3 with a local cache for frequently accessed data
B) All data is stored locally with asynchronous backups to S3 as EBS snapshots
C) Data is stored on Glacier with local cache
D) Data is split between local storage and S3

**Answer: B**
Volume Gateway in Stored mode keeps the entire dataset locally (low-latency access) and asynchronously backs up the data to S3 as EBS snapshots for disaster recovery.

---

**Question 4:**
An on-premises application needs to store files that are accessible both locally and from AWS services like Athena and Redshift Spectrum. The company wants the files stored in S3 but accessed locally via NFS. Which solution is BEST?

A) Volume Gateway - Cached
B) S3 File Gateway
C) FSx File Gateway
D) AWS DataSync

**Answer: B**
S3 File Gateway allows on-premises applications to access S3 objects through standard NFS/SMB protocols. Files stored via the gateway are directly accessible in S3 by other AWS services like Athena.

---

**Question 5:**
A company wants to ensure low-latency access to their most frequently used data on-premises while keeping the primary copy in AWS. Storage costs should be minimized. Which Storage Gateway type should they use?

A) Volume Gateway - Stored
B) Volume Gateway - Cached
C) S3 File Gateway
D) Tape Gateway

**Answer: B**
Volume Gateway Cached stores the primary data in S3 (lower cost) and keeps a local cache of frequently accessed data for low-latency access. Stored mode keeps all data locally, which is more expensive.

---

**Question 6:**
A company is migrating from physical tapes to AWS. They have a 500 TB tape library. After migration, tapes accessed less than once a year should be stored at the lowest cost. Where will Tape Gateway archive these virtual tapes?

A) S3 Standard
B) S3 Glacier Flexible Retrieval
C) S3 Glacier Deep Archive
D) S3 Standard-IA

**Answer: C**
Tape Gateway can archive virtual tapes to S3 Glacier Deep Archive for the lowest storage cost. Tapes accessed rarely (less than once a year) are ideal candidates for Deep Archive.

---

**Question 7:**
Which Storage Gateway type stores data as native S3 objects that can be directly accessed by other AWS services?

A) Volume Gateway - Cached
B) Volume Gateway - Stored
C) S3 File Gateway
D) Tape Gateway

**Answer: C**
S3 File Gateway stores each file as a native S3 object, allowing direct access from any AWS service. Volume Gateway stores data as EBS snapshots, and Tape Gateway stores data in a virtual tape format.

---

**Question 8:**
A company needs to provide iSCSI block storage to on-premises servers. They want the FASTEST local access to ALL data, with cloud backup for disaster recovery. Which solution should they choose?

A) S3 File Gateway
B) Volume Gateway - Cached
C) Volume Gateway - Stored
D) FSx File Gateway

**Answer: C**
Volume Gateway Stored provides iSCSI access and keeps all data locally for fastest access, while asynchronously backing up to S3. Cached mode only keeps frequently accessed data locally.

---

**Question 9:**
A solutions architect is comparing S3 File Gateway and FSx File Gateway. Which statement is TRUE?

A) S3 File Gateway supports SMB protocol but FSx File Gateway does not
B) FSx File Gateway provides Active Directory integration while S3 File Gateway does not
C) Both gateways store data in S3 behind the scenes
D) FSx File Gateway integrates with FSx for Windows File Server while S3 File Gateway stores data directly in S3

**Answer: D**
FSx File Gateway provides a local cache for FSx for Windows File Server. S3 File Gateway stores files as objects in S3. Both support SMB, but FSx File Gateway is specifically designed for Windows AD environments.

---

**Question 10:**
A company deployed Storage Gateway as a VM on-premises. The gateway is experiencing performance issues due to limited local disk space for caching. What is the BEST way to address this?

A) Increase the upload buffer and cache storage allocated to the gateway VM
B) Deploy a new gateway in AWS
C) Switch to AWS DataSync
D) Reduce the amount of data being stored

**Answer: A**
Storage Gateway uses local disks for caching and upload buffer. Increasing the allocated disk space improves cache hit rates and upload performance. This is a common operational consideration.

---

## 5. Snow Family

| Dispositivo | Capacidade | Computacao | Caso de Uso |
|-------------|-----------|-----------|-------------|
| **Snowcone** | 8 TB HDD / 14 TB SSD | 2 vCPUs, 4 GB RAM | Ambientes pequenos, edge |
| **Snowball Edge Storage** | 80 TB | 40 vCPUs | Migracao de dados em escala |
| **Snowball Edge Compute** | 42 TB | 52 vCPUs, GPU opcional | Computacao em edge |
| **Snowmobile** | 100 PB | N/A | Migracao massiva (exabytes) |

**Regra geral:** se a transferencia pela rede levaria mais de 1 semana, considere Snow Family.

**Snowcone:** pequeno e portatil, pode ser enviado pelo correio ou usar **DataSync** para transferir dados

**Snowball Edge:** disponivel em dois tipos — Storage Optimized (80 TB) e Compute Optimized (42 TB + GPU opcional). Suporta EC2 instances e Lambda functions localmente.

**Snowmobile:** caminhao com container. Usado para migracoes acima de 10 PB. Abaixo disso, use Snowball.

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Snow Family](https://aws.amazon.com/snow/)
- [Snowcone User Guide](https://docs.aws.amazon.com/snowball/latest/snowcone-guide/snowcone-what-is-snowcone.html)
- [Snowball Edge User Guide](https://docs.aws.amazon.com/snowball/latest/developer-guide/whatisedge.html)
- [Snow Family FAQ](https://aws.amazon.com/snow/faqs/)

### Practice Questions - Snow Family

**Question 1:**
A company wants to migrate 80 TB of data from on-premises to S3. Their internet connection is 100 Mbps. What is the FASTEST migration method?

A) S3 Transfer Acceleration
B) AWS DataSync
C) AWS Snowball Edge
D) Direct upload to S3

**Answer: C**
At 100 Mbps, transferring 80 TB would take approximately 74 days. Snowball Edge can transfer 80 TB and be shipped back to AWS much faster (typically within a week including shipping time).

---

**Question 2:**
A research vessel needs to collect and process sensor data in a remote location with no internet connectivity. They need 10 TB of storage and basic compute capability. Which device should they use?

A) Snowball Edge Storage Optimized
B) Snowcone
C) Snowmobile
D) AWS Outposts

**Answer: B**
Snowcone is small, portable, and rugged, with 14 TB SSD storage and 2 vCPUs for basic compute. It's designed for remote and edge environments where space and connectivity are limited.

---

**Question 3:**
A company needs to migrate 50 PB of data to AWS. Which Snow Family device should they consider?

A) Multiple Snowball Edge devices
B) AWS Snowmobile
C) AWS Snowcone
D) AWS Direct Connect

**Answer: B**
For migrations above 10 PB, Snowmobile is recommended. A single Snowmobile can transport up to 100 PB. Using Snowball Edge for 50 PB would require hundreds of devices.

---

**Question 4:**
A Snowball Edge device is deployed at a remote mining site for edge computing. The site needs to run ML inference models locally. Which Snowball Edge type should be used?

A) Snowball Edge Storage Optimized
B) Snowball Edge Compute Optimized with GPU
C) Snowcone
D) AWS Wavelength

**Answer: B**
Snowball Edge Compute Optimized with an optional GPU is designed for ML inference and other compute-intensive workloads at edge locations without reliable connectivity.

---

**Question 5:**
A company plans to use Snowball Edge for data migration. After data is transferred to S3, how should they securely dispose of the data on the device?

A) The company must manually wipe the device before returning it
B) AWS performs a software erasure following NIST 800-88 guidelines when the device is returned
C) The data is automatically deleted when the device connects to AWS
D) The company must physically destroy the device

**Answer: B**
AWS performs a software erasure following NIST 800-88 guidelines on returned Snow devices. The company does not need to (and cannot) manually wipe the device.

---

**Question 6:**
A Snowcone device has been deployed at a remote location. After collecting data, the team wants to transfer the data to S3 without physically shipping the device. Is this possible?

A) No, Snow devices can only transfer data by physical shipping
B) Yes, by using AWS DataSync agent installed on Snowcone
C) Yes, by using S3 Transfer Acceleration
D) No, Snowcone does not support data transfer

**Answer: B**
Snowcone supports AWS DataSync for transferring data over a network connection, in addition to physical shipping. This is a unique capability of Snowcone among the Snow Family.

---

**Question 7:**
When should a solutions architect recommend Snowball Edge Storage Optimized over DataSync for data migration? (Select TWO)

A) When the data is less than 10 GB
B) When the available network bandwidth would make transfer take more than a week
C) When real-time data synchronization is required
D) When data must be transferred in an air-gapped environment with no network
E) When the migration needs to happen within a business day

**Answer: B, D**
Snowball Edge is recommended when network transfer would take too long (more than 1 week) or when there's no network connectivity. DataSync is better for smaller datasets and when real-time sync is needed.

---

**Question 8:**
How many Snowball Edge Storage Optimized devices would a company need to migrate approximately 400 TB of data?

A) 2
B) 4
C) 5
D) 10

**Answer: C**
Each Snowball Edge Storage Optimized device holds 80 TB. For 400 TB, you need 400/80 = 5 devices.

---

**Question 9:**
A company wants to run EC2-compatible instances at an edge location for local data processing. Which Snow Family device supports this capability?

A) Snowcone only
B) Snowball Edge only
C) Both Snowcone and Snowball Edge
D) Neither — Snow devices don't support EC2

**Answer: C**
Both Snowcone and Snowball Edge support running EC2-compatible instances locally, although Snowball Edge supports more instance types and higher compute capacity.

---

**Question 10:**
What is the typical end-to-end time for a Snowball Edge data transfer job, from ordering the device to having data available in S3?

A) 24-48 hours
B) Approximately 1 week
C) Approximately 1 month
D) Approximately 3 months

**Answer: B**
A typical Snowball Edge job takes about 1 week end-to-end: order, receive (2-3 days shipping), load data (1-2 days depending on volume), ship back (2-3 days), and AWS ingests data to S3.

---

## 6. AWS Backup

- Servico centralizado para gerenciar backups de multiplos servicos AWS
- **Backup Plans** - politicas de backup (frequencia, retencao, transicao para cold storage)
- Servicos suportados: EC2, EBS, RDS, Aurora, DynamoDB, EFS, FSx, Storage Gateway, S3
- **Cross-Region Backup** - copia backups para outra regiao (DR)
- **Cross-Account Backup** - copia backups para outra conta (seguranca)
- **Vault Lock** - WORM policy para backups (compliance)
- **Point-in-Time Recovery (PITR)** - para servicos como DynamoDB e RDS

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Backup User Guide](https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html)
- [AWS Backup Plans](https://docs.aws.amazon.com/aws-backup/latest/devguide/about-backup-plans.html)
- [AWS Backup Vault Lock](https://docs.aws.amazon.com/aws-backup/latest/devguide/vault-lock.html)
- [AWS Backup FAQ](https://aws.amazon.com/backup/faqs/)

### Practice Questions - AWS Backup

**Question 1:**
A company runs multiple AWS services (EC2, RDS, EFS, DynamoDB) and needs a centralized, policy-based backup solution that can manage backups across all of these services. Which solution should they use?

A) Create individual backup scripts for each service
B) Use AWS Backup with a backup plan
C) Use EBS Snapshots and RDS automated backups
D) Use AWS Lambda to trigger backups on a schedule

**Answer: B**
AWS Backup provides a centralized, policy-based service to manage backups across multiple AWS services from a single console, with consistent backup plans and compliance reporting.

---

**Question 2:**
A company needs to ensure backup data cannot be deleted by anyone, including administrators, for a minimum of 5 years to comply with financial regulations. Which AWS Backup feature should they use?

A) Backup Plans with 5-year retention
B) AWS Backup Vault Lock
C) S3 Object Lock on backup vault
D) IAM policy denying backup deletion

**Answer: B**
AWS Backup Vault Lock enforces a WORM (Write Once Read Many) policy on the backup vault, preventing anyone — including the root account — from deleting backups during the retention period.

---

**Question 3:**
A company wants to automatically copy backups from us-east-1 to eu-west-1 for disaster recovery. Which AWS Backup feature enables this?

A) Cross-Region Backup in the backup plan
B) S3 Cross-Region Replication
C) AWS DataSync
D) Manual snapshot copy

**Answer: A**
AWS Backup supports Cross-Region Backup as a configuration in the backup plan, automatically copying recovery points to a destination region for disaster recovery.

---

**Question 4:**
A large organization with multiple AWS accounts wants to centrally manage and monitor backups across all accounts using AWS Organizations. Which approach should they take?

A) Deploy AWS Backup independently in each account
B) Use AWS Backup with cross-account management through AWS Organizations
C) Create a central Lambda function to manage backups
D) Use S3 replication between accounts

**Answer: B**
AWS Backup integrates with AWS Organizations to provide cross-account backup management, allowing centralized backup policies and monitoring across all member accounts.

---

**Question 5:**
A backup plan is configured to take daily backups of RDS databases and transition them to cold storage after 30 days with a total retention of 1 year. After 30 days, what happens to the backup costs?

A) Costs remain the same
B) Storage costs decrease because cold storage is cheaper
C) Costs increase because cold storage charges for retrieval
D) The backup is deleted after 30 days

**Answer: B**
AWS Backup supports transitioning recovery points to cold storage, which offers significantly lower storage costs. This reduces ongoing backup costs for data that doesn't need immediate access.

---

**Question 6:**
Which of the following AWS services is NOT supported by AWS Backup?

A) Amazon RDS
B) Amazon DynamoDB
C) Amazon ElastiCache
D) Amazon EFS

**Answer: C**
Amazon ElastiCache is not supported by AWS Backup. Supported services include EC2, EBS, RDS, Aurora, DynamoDB, EFS, FSx, Storage Gateway, S3, and others.

---

**Question 7:**
A company accidentally deleted a backup from their AWS Backup vault. They did NOT have Vault Lock enabled. Can they recover the deleted backup?

A) Yes, backups have a 30-day recycle bin
B) Yes, using the AWS Backup point-in-time recovery
C) No, once a backup is deleted without Vault Lock, it cannot be recovered
D) Yes, by contacting AWS Support

**Answer: C**
Without Vault Lock, deleted backups cannot be recovered. This highlights the importance of enabling Vault Lock for compliance-critical backups.

---

**Question 8:**
A company needs to restore a DynamoDB table to a specific point in time from 3 hours ago. Which AWS Backup feature supports this?

A) Cross-Region Backup
B) Point-in-Time Recovery (PITR)
C) Backup Plan with hourly frequency
D) Vault Lock

**Answer: B**
Point-in-Time Recovery (PITR) allows restoring DynamoDB tables (and RDS databases) to any specific second within the backup window, not just to discrete backup snapshots.

---

**Question 9:**
A security team requires that all backup-related API calls are logged and auditable. Which AWS service provides this capability for AWS Backup operations?

A) Amazon CloudWatch
B) AWS CloudTrail
C) AWS Config
D) Amazon Inspector

**Answer: B**
AWS CloudTrail logs all API calls made to AWS Backup, providing a complete audit trail of backup operations including who created, deleted, or restored backups.

---

**Question 10:**
A company wants to optimize backup costs by using different retention policies: daily backups kept for 30 days, weekly backups kept for 3 months, and monthly backups kept for 1 year. Can AWS Backup handle this with a single backup plan?

A) No, each retention policy requires a separate backup plan
B) Yes, a single backup plan can have multiple rules with different schedules and retention periods
C) Yes, but only with AWS Backup Advanced tier
D) No, AWS Backup only supports a single schedule per plan

**Answer: B**
A single AWS Backup plan can contain multiple rules, each with its own schedule (daily, weekly, monthly) and retention period. This allows complex backup strategies within one plan.
