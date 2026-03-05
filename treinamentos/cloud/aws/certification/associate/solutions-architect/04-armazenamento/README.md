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
- **io2 Block Express** - suporta **Multi-Attach** (ate 16 instancias na mesma AZ)
- **st1/sc1** - NAO podem ser boot volumes
- EBS volumes sao **vinculados a uma AZ** - para mover, crie um snapshot e restaure em outra AZ

### EBS Snapshots
- Backup incremental (apenas blocos alterados)
- Armazenados em S3 (gerenciado pela AWS)
- Podem ser copiados entre regioes
- **Fast Snapshot Restore (FSR)** - elimina latencia no primeiro acesso
- **EBS Snapshot Archive** - ate 75% mais barato, 24-72h para restaurar

### EBS Encryption
- Usa KMS (AES-256)
- Volumes criptografados = snapshots criptografados (e vice-versa)
- Para criptografar um volume nao criptografado: snapshot -> copy with encryption -> create volume

---

## 3. EFS e FSx

### Amazon EFS (Elastic File System)
- Sistema de arquivos **NFS** gerenciado (NFSv4.1)
- **Multi-AZ** por padrao (Regional)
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

---

## 5. Snow Family

| Dispositivo | Capacidade | Computacao | Caso de Uso |
|-------------|-----------|-----------|-------------|
| **Snowcone** | 8 TB HDD / 14 TB SSD | 2 vCPUs, 4 GB RAM | Ambientes pequenos, edge |
| **Snowball Edge Storage** | 80 TB | 40 vCPUs | Migracao de dados em escala |
| **Snowball Edge Compute** | 42 TB | 52 vCPUs, GPU opcional | Computacao em edge |
| **Snowmobile** | 100 PB | N/A | Migracao massiva (exabytes) |

**Regra geral:** se a transferencia pela rede levaria mais de 1 semana, considere Snow Family.

---

## 6. AWS Backup

- Servico centralizado para gerenciar backups de multiplos servicos AWS
- **Backup Plans** - politicas de backup (frequencia, retencao, transicao para cold storage)
- Servicos suportados: EC2, EBS, RDS, Aurora, DynamoDB, EFS, FSx, Storage Gateway, S3
- **Cross-Region Backup** - copia backups para outra regiao (DR)
- **Cross-Account Backup** - copia backups para outra conta (seguranca)
- **Vault Lock** - WORM policy para backups (compliance)
- **Point-in-Time Recovery (PITR)** - para servicos como DynamoDB e RDS

---

## Pontos-Chave para o Exame

- **S3 Standard** = acesso frequente; **S3 IA** = acesso infrequente; **Glacier** = arquivo
- **S3 Intelligent-Tiering** = quando nao sabe o padrao de acesso (sem retrieval fee)
- **SSE-KMS** = quando precisa de auditoria de acesso a chaves
- **EBS gp3** > gp2 (mais barato, IOPS independente)
- **EBS io2** = unico que suporta Multi-Attach
- **EFS** = NFS, Linux, multi-AZ; **FSx for Windows** = SMB, Windows, AD
- **Storage Gateway** = ponte hibrida on-premises <-> AWS
- **Snow Family** = migracao offline quando rede e lenta/insuficiente

---

## Practice Questions

**Question 1:**
A company needs to store 50 TB of log data that is rarely accessed but must be available within 12 hours when needed for compliance audits. The solution must be the MOST cost-effective. Which S3 storage class should be used?

A) S3 Standard
B) S3 Standard-IA
C) S3 Glacier Flexible Retrieval
D) S3 Glacier Deep Archive

**Answer: D**
S3 Glacier Deep Archive is the most cost-effective option for data that is rarely accessed. Standard retrieval takes up to 12 hours, which meets the compliance requirement.

---

**Question 2:**
An application running on multiple EC2 instances across different Availability Zones needs shared file storage with POSIX compliance. Which storage solution should be used?

A) Amazon EBS with Multi-Attach
B) Amazon EFS
C) Amazon S3
D) Amazon FSx for Windows File Server

**Answer: B**
Amazon EFS provides POSIX-compliant shared file storage accessible from multiple EC2 instances across multiple AZs. EBS Multi-Attach is limited to the same AZ, S3 is object storage (not POSIX), and FSx for Windows uses SMB protocol.

---

**Question 3:**
A company wants to migrate 80 TB of data from on-premises to S3. Their internet connection is 100 Mbps. What is the FASTEST migration method?

A) S3 Transfer Acceleration
B) AWS DataSync
C) AWS Snowball Edge
D) Direct upload to S3

**Answer: C**
At 100 Mbps, transferring 80 TB would take approximately 74 days. Snowball Edge can transfer 80 TB and be shipped back to AWS much faster (typically within a week including shipping time).

---

**Question 4:**
A company uses S3 to store objects and wants to ensure that deleted objects can be recovered. What should they enable?

A) S3 Cross-Region Replication
B) S3 Versioning
C) S3 Object Lock
D) S3 Lifecycle Policies

**Answer: B**
S3 Versioning preserves all versions of objects. When an object is deleted, a delete marker is placed, but previous versions are retained and can be recovered.

---

**Question 5:**
An application requires a block storage volume that provides up to 256,000 IOPS and can be attached to multiple EC2 instances simultaneously in the same AZ. Which EBS volume type should be used?

A) gp3
B) io1
C) io2 Block Express
D) st1

**Answer: C**
io2 Block Express supports up to 256,000 IOPS and is the only EBS volume type that supports Multi-Attach for up to 16 instances in the same AZ.

---

**Question 6:**
A company stores sensitive documents in S3 and must ensure that encryption keys are managed and audited through AWS KMS with full CloudTrail logging. Which encryption method should they use?

A) SSE-S3
B) SSE-KMS
C) SSE-C
D) Client-side encryption

**Answer: B**
SSE-KMS uses AWS KMS to manage encryption keys, providing CloudTrail audit logging for every use of the encryption key. This gives the company full visibility and control over key usage.

---

**Question 7:**
A company has an on-premises Windows file server with Active Directory integration and needs to extend it to AWS with local caching for frequently accessed files. Which solution should they use?

A) Amazon EFS
B) Amazon FSx File Gateway
C) S3 File Gateway
D) Volume Gateway - Cached

**Answer: B**
FSx File Gateway provides a local cache for Amazon FSx for Windows File Server, supporting SMB protocol and Active Directory integration, which is exactly what Windows file servers need.

---

**Question 8:**
An S3 bucket receives objects with unpredictable access patterns. Some objects are accessed frequently for the first 30 days, then rarely accessed. Which S3 feature provides the MOST cost-effective solution without manual intervention?

A) S3 Standard with Lifecycle Policy to Glacier after 30 days
B) S3 Intelligent-Tiering
C) S3 Standard-IA
D) S3 One Zone-IA

**Answer: B**
S3 Intelligent-Tiering automatically moves objects between access tiers based on actual access patterns, with no retrieval fees. It's ideal when access patterns are unpredictable and eliminates the need for manual lifecycle management.

---

**Question 9:**
A high-performance computing cluster needs a shared file system that can process large datasets stored in S3 with sub-millisecond latencies. Which service should be used?

A) Amazon EFS with Max I/O mode
B) Amazon FSx for Lustre
C) Amazon FSx for Windows File Server
D) Amazon S3 with Transfer Acceleration

**Answer: B**
FSx for Lustre is designed for HPC workloads, provides sub-millisecond latencies, and can be natively linked to S3 buckets for transparent read/write access to S3 data.

---

**Question 10:**
A company uses Volume Gateway in Stored mode on-premises. What happens to the data?

A) All data is stored in S3 with a local cache for frequently accessed data
B) All data is stored locally with asynchronous backups to S3 as EBS snapshots
C) Data is stored on Glacier with local cache
D) Data is split between local storage and S3

**Answer: B**
Volume Gateway in Stored mode keeps the entire dataset locally (low-latency access) and asynchronously backs up the data to S3 as EBS snapshots for disaster recovery.
