# Modulo 03 - Computacao

## 1. Amazon EC2

### Tipos de Instancia

| Familia | Uso | Exemplos |
|---------|-----|----------|
| **General Purpose (M, T)** | Balanceado (CPU, memoria, rede) | t3, m6i, m7g |
| **Compute Optimized (C)** | Processamento intensivo, batch, ML inference | c6i, c7g |
| **Memory Optimized (R, X, z)** | Bancos in-memory, caches grandes | r6i, x2idn |
| **Storage Optimized (I, D, H)** | Alto I/O sequencial, data warehousing | i3, d3, h1 |
| **Accelerated Computing (P, G, Inf, Trn)** | GPU, ML training, HPC | p4d, g5, inf2 |

**Detalhes sobre familias T (burstable):**
- Instancias T3/T3a acumulam **CPU credits** quando ociosas
- Gastam credits quando precisam de mais CPU (burst)
- Modo **Unlimited** permite burst alem dos credits (custo adicional por vCPU-hora)
- Ideal para workloads com uso de CPU variavel (web servers pequenos, dev/test)

### Modelos de Precificacao

| Modelo | Descricao | Desconto | Compromisso |
|--------|-----------|----------|-------------|
| **On-Demand** | Paga por hora/segundo, sem compromisso | 0% | Nenhum |
| **Reserved Instances** | 1 ou 3 anos, Standard ou Convertible | Ate 72% | Tipo de instancia/regiao |
| **Savings Plans** | Compromisso de gasto por hora ($/hr) | Ate 72% | Gasto por hora |
| **Spot Instances** | Capacidade nao utilizada da AWS | Ate 90% | Nenhum (pode ser interrompido) |
| **Dedicated Hosts** | Servidor fisico dedicado | Varia | Licenciamento BYOL |
| **Dedicated Instances** | Instancias em hardware dedicado | Varia | Isolamento de hardware |

**Reserved Instances - detalhes:**
- **Standard RI** - ate 72% desconto, pode vender no Marketplace
- **Convertible RI** - ate 66% desconto, pode trocar familia/OS/tenancy
- Opcoes de pagamento: All Upfront (maior desconto) > Partial Upfront > No Upfront
- **Zonal RI** - reserva capacidade em uma AZ especifica
- **Regional RI** - desconto flexivel na regiao (sem reserva de capacidade)

**Savings Plans - detalhes:**
- **Compute Savings Plans** - mais flexivel: qualquer regiao, familia, OS, tenancy (ate 66%)
- **EC2 Instance Savings Plans** - vinculado a familia em uma regiao (ate 72%)

**Spot Instances - pontos importantes:**
- Podem ser interrompidas com 2 minutos de aviso
- Ideais para workloads tolerantes a falhas (batch, data analysis, CI/CD)
- **Spot Fleet** = colecao de Spot + opcionalmente On-Demand
- Estrategias de alocacao: **lowestPrice**, **diversified**, **capacityOptimized** (recomendada)
- **Spot Block** (descontinuado) - reservava por 1-6 horas

**Dedicated Hosts vs Dedicated Instances:**
- **Dedicated Host** - servidor fisico inteiro dedicado; visibilidade de sockets/cores (BYOL com licenciamento por socket/core); pode controlar o placement de instancias
- **Dedicated Instance** - instancia em hardware dedicado mas sem visibilidade/controle do servidor fisico; nao serve para BYOL baseado em hardware

### Placement Groups

| Tipo | Comportamento | Caso de Uso |
|------|--------------|-------------|
| **Cluster** | Instancias na mesma rack/AZ | HPC, baixa latencia entre nos |
| **Spread** | Instancias em hardware distinto (max 7/AZ) | Alta disponibilidade critica |
| **Partition** | Instancias em particoes isoladas (ate 7 particoes por AZ) | Hadoop, Cassandra, Kafka |

**Notas sobre Placement Groups:**
- Cluster: alta performance de rede (10 Gbps entre instancias com Enhanced Networking)
- Spread: cada instancia em um rack fisico distinto; falha de hardware afeta apenas uma instancia
- Partition: cada particao em um rack diferente; instancias na mesma particao compartilham rack; ideal para distributed systems que precisam de fault isolation

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon EC2 Instance Types](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-types.html)
- [EC2 Pricing](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html)
- [Reserved Instances](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-reserved-instances.html)
- [Spot Instances](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-spot-instances.html)
- [Placement Groups](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/placement-groups.html)
- [Dedicated Hosts](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/dedicated-hosts-overview.html)

### Practice Questions - Amazon EC2

**Question 1:**
A company runs a legacy enterprise application that requires per-socket licensing and needs visibility into the underlying physical server's core and socket count. The application must run on AWS. Which EC2 purchasing option meets these requirements?

A) Dedicated Instances
B) Reserved Instances with dedicated tenancy
C) Dedicated Hosts
D) Spot Instances with dedicated tenancy

**Answer: C**
Dedicated Hosts provide visibility into the physical server's sockets, cores, and host ID, which is required for bring-your-own-license (BYOL) software that uses per-socket or per-core licensing. Dedicated Instances run on dedicated hardware but do not provide this level of visibility.

---

**Question 2:**
A startup is launching a web application with unpredictable traffic patterns. The application has periods of low CPU usage with occasional spikes. The company wants to minimize costs. Which EC2 instance type is MOST cost-effective?

A) m6i.large
B) c6i.large
C) t3.large with unlimited mode disabled
D) r6i.large

**Answer: C**
T3 instances are burstable instances that accumulate CPU credits during idle periods and use them during spikes. With unlimited mode disabled, they stay within the baseline performance and credit system, making them the most cost-effective choice for variable workloads. M6i (general purpose non-burstable) and other families would be over-provisioned.

---

**Question 3:**
A company has a steady-state production workload running 24/7 on m5.xlarge instances. They want to reduce costs but need the flexibility to change instance families in the future as requirements evolve. Which purchasing option provides the BEST balance of savings and flexibility?

A) Standard Reserved Instances for 3 years
B) Convertible Reserved Instances for 3 years
C) Compute Savings Plans for 3 years
D) EC2 Instance Savings Plans for 1 year

**Answer: C**
Compute Savings Plans provide up to 66% savings and offer the most flexibility -- they apply across any EC2 instance family, size, AZ, region, OS, or tenancy, and also apply to Fargate and Lambda. This is the best balance of savings and flexibility when future instance family changes are anticipated.

---

**Question 4:**
A solutions architect is designing a high-performance computing (HPC) cluster on AWS. The application requires the lowest possible network latency between compute nodes with 10 Gbps bandwidth. Which combination of features should be used? (Select TWO.)

A) Spread placement group
B) Cluster placement group
C) Enhanced Networking with Elastic Network Adapter (ENA)
D) Partition placement group
E) Multiple Availability Zones for high availability

**Answer: B, C**
A Cluster placement group places instances in the same rack within a single AZ, providing the lowest network latency. Enhanced Networking with ENA provides high bandwidth (up to 100 Gbps) and low-latency networking. Spread and Partition groups distribute instances across hardware, increasing latency. Multiple AZs would add cross-AZ latency.

---

**Question 5:**
A company runs batch processing jobs that can tolerate interruptions. The jobs typically take 2 hours to complete and can checkpoint progress every 10 minutes. The architect wants to minimize costs while maintaining throughput. Which Spot Fleet allocation strategy should be used?

A) lowestPrice
B) diversified
C) capacityOptimized
D) priceCapacityOptimized

**Answer: C**
The capacityOptimized strategy launches instances from the Spot pool with the most available capacity, reducing the chance of interruption. Since the workload can checkpoint every 10 minutes and tolerate interruptions, Spot is appropriate, but minimizing interruptions improves throughput. The lowestPrice strategy may select pools with less capacity, leading to more frequent interruptions.

---

**Question 6:**
A company runs a critical database that requires high availability. They want to ensure that no two instances share the same underlying hardware. They need to deploy 20 instances across 3 Availability Zones. Which placement group type should they use?

A) Cluster placement group
B) Spread placement group
C) Partition placement group
D) No placement group is needed

**Answer: C**
Spread placement groups have a limit of 7 instances per AZ. With 20 instances across 3 AZs, a Spread group would not accommodate all instances (max 21, but distribution may not be even). More importantly, the scenario is about fault isolation for a distributed database, making Partition groups ideal -- they support more instances and provide rack-level isolation between partitions.

---

**Question 7:**
A company is comparing Reserved Instances and Savings Plans. They have workloads across EC2, Lambda, and Fargate. Which statement is correct?

A) EC2 Instance Savings Plans apply to EC2, Lambda, and Fargate
B) Compute Savings Plans apply only to EC2 instances
C) Compute Savings Plans apply to EC2, Lambda, and Fargate usage
D) Standard Reserved Instances can be exchanged for different instance families

**Answer: C**
Compute Savings Plans are the most flexible option and apply to EC2, Lambda, and Fargate usage across any region, instance family, OS, or tenancy. EC2 Instance Savings Plans only apply to EC2 in a specific region and instance family. Standard RIs cannot be exchanged (only Convertible RIs can).

---

**Question 8:**
A solutions architect needs to deploy an application that requires exactly 4 EC2 instances, each on separate physical hardware for fault isolation, within a single Availability Zone. Which placement strategy should be used?

A) Cluster placement group
B) Spread placement group
C) Partition placement group with 4 partitions
D) Default placement (no group)

**Answer: B**
Spread placement group ensures each instance is on distinct hardware (different racks), providing the highest level of instance-to-instance fault isolation. With only 4 instances in a single AZ, it is well within the 7-instance-per-AZ limit of Spread groups. Partition groups provide rack-level isolation between partitions but instances within the same partition may share hardware.

---

**Question 9:**
A company has a 1-year contract to run a production web server on EC2. They chose a Standard Reserved Instance with All Upfront payment for a c5.xlarge in us-east-1a. After 3 months, they realize they need more memory and want to switch to r5.xlarge. What can they do?

A) Modify the Reserved Instance to r5.xlarge
B) Exchange the Standard RI for an r5.xlarge RI
C) Sell the Standard RI on the Reserved Instance Marketplace and purchase a new r5.xlarge RI
D) Contact AWS Support to change the instance type

**Answer: C**
Standard Reserved Instances cannot be exchanged for different instance families (only Convertible RIs can be exchanged). The company can sell the remaining term on the RI Marketplace and purchase a new reservation. Modifications to Standard RIs are limited to changing AZ, scope (zonal to regional), and network platform within the same instance family.

---

**Question 10:**
A company wants to run a fault-tolerant, stateless image processing application. The processing is CPU-intensive and each task takes about 10 minutes. The company wants to minimize costs. Which combination of EC2 features provides the MOST cost-effective solution? (Select TWO.)

A) Spot Instances
B) On-Demand Instances
C) Compute Optimized (C family) instances
D) Memory Optimized (R family) instances
E) General Purpose (M family) instances

**Answer: A, C**
Spot Instances provide up to 90% discount over On-Demand and are ideal for fault-tolerant, stateless workloads that can handle interruptions. Compute Optimized (C family) instances are designed for CPU-intensive workloads, providing the best price-performance for this use case. Memory and General Purpose instances would not be optimally utilized for CPU-intensive work.

---

## 2. AMIs e User Data

### AMIs (Amazon Machine Images)
- Template para lancar instancias (OS, software, configuracao)
- Tipos: **Public**, **AWS Marketplace**, **Custom (privada)**
- AMIs sao **regionais** - para usar em outra regiao, deve copiar
- Podem ser compartilhadas entre contas
- AMIs custom permitem boot mais rapido (software ja pre-instalado, vs User Data que instala no boot)
- **Golden AMI** - AMI padronizada com todas as configuracoes/software necessarios; best practice para consistencia e velocidade de deploy

### EC2 User Data
- Script executado **apenas uma vez** no primeiro boot da instancia
- Roda como **root**
- Usado para: instalar pacotes, baixar arquivos, iniciar servicos
- Limitado a 16 KB
- Combinacao ideal: **Golden AMI** (software pre-instalado) + **User Data** (configuracao dinamica como hostname, environment variables)

### EC2 Instance Store vs EBS
- **Instance Store** - armazenamento efemero no hardware fisico (perdido ao parar/terminar)
  - Melhor performance de I/O (fisicamente conectado ao host)
  - Ideal para buffers, caches, scratch data
  - Nao pode ser detached/reattached
- **EBS** - armazenamento persistente em rede (persiste apos parar)
  - Pode ser detached e attached a outra instancia (mesma AZ)
  - Suporta snapshots para backup

### EC2 Instance Metadata
- Informacoes sobre a instancia acessiveis de dentro da instancia
- Endpoint: `http://169.254.169.254/latest/meta-data/`
- IMDSv2 (recomendado) - requer token de sessao (mais seguro)
- Usado para obter: instance-id, public-ip, IAM role credentials, security groups

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon Machine Images (AMI)](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/AMIs.html)
- [EC2 User Data](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/user-data.html)
- [Instance Store](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/InstanceStorage.html)
- [Instance Metadata Service](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-metadata.html)

### Practice Questions - AMIs and User Data

**Question 1:**
A company has a fleet of EC2 instances that must be launched quickly during peak periods. The instances require a specific set of software packages that take 15 minutes to install via User Data scripts. A solutions architect wants to reduce the launch time. What should they do?

A) Increase the instance type to speed up the installation
B) Create a custom AMI with the software pre-installed
C) Use EC2 Instance Store for faster installation
D) Enable Enhanced Networking on the instances

**Answer: B**
Creating a custom AMI (Golden AMI) with the software pre-installed eliminates the need to install packages during boot, significantly reducing launch time. This is a best practice for applications that require fast scaling.

---

**Question 2:**
A solutions architect is designing a disaster recovery strategy and needs to launch EC2 instances in a different region using a custom AMI that exists in us-east-1. What must be done first?

A) Share the AMI with the target region
B) Copy the AMI to the target region
C) Export the AMI to S3 and import it in the target region
D) Create a snapshot and restore it in the target region

**Answer: B**
AMIs are regional resources. To use an AMI in a different region, it must be copied to that region using the AMI Copy feature. The copy will have a different AMI ID in the destination region.

---

**Question 3:**
An application running on EC2 needs to discover its own public IP address at startup to register with an external DNS service. The solution must follow AWS security best practices. How should the instance retrieve this information?

A) Query the EC2 API using the AWS CLI
B) Use the Instance Metadata Service v2 (IMDSv2) at http://169.254.169.254/latest/meta-data/public-ipv4
C) Store the IP address in a Systems Manager Parameter Store parameter
D) Parse the output of ifconfig

**Answer: B**
The Instance Metadata Service (IMDS) allows EC2 instances to access metadata about themselves, including the public IP address. IMDSv2 is the recommended version as it requires a session token, providing protection against SSRF attacks. The EC2 API would work but requires IAM permissions and is not the simplest approach.

---

**Question 4:**
A company runs a real-time data processing application on EC2 that requires the HIGHEST possible I/O performance for temporary data. The data does not need to persist if the instance is stopped. Which storage option should be used?

A) EBS io2 Block Express volume
B) EBS gp3 volume with provisioned IOPS
C) EC2 Instance Store
D) Amazon EFS with Max I/O mode

**Answer: C**
EC2 Instance Store provides the highest I/O performance because the storage is physically attached to the host machine. Since the data is temporary and does not need to persist, Instance Store is the ideal choice. EBS volumes, while persistent, operate over the network and have lower performance than instance store.

---

**Question 5:**
A solutions architect is reviewing the security posture of an application that uses EC2 Instance Metadata to retrieve IAM role credentials. The security team has flagged a potential SSRF (Server-Side Request Forgery) vulnerability. What is the recommended mitigation?

A) Disable the Instance Metadata Service entirely
B) Enforce IMDSv2 (Instance Metadata Service Version 2)
C) Use a VPC endpoint for the metadata service
D) Restrict access to the metadata endpoint using security groups

**Answer: B**
IMDSv2 requires a PUT request to obtain a session token before accessing metadata, which mitigates SSRF attacks because the additional request with custom headers is not typically possible through SSRF. IMDSv1 only requires a simple GET request, making it vulnerable to SSRF exploitation.

---

**Question 6:**
A company creates a custom AMI from an EC2 instance in Account A and wants to allow Account B in a different AWS Organization to launch instances from this AMI. What steps are required? (Select TWO.)

A) Copy the AMI to Account B
B) Modify the AMI permissions to add Account B's account ID
C) Share the underlying EBS snapshots with Account B
D) Create an IAM cross-account role in Account A
E) Upload the AMI to an S3 bucket accessible by Account B

**Answer: B, C**
To share a custom AMI across accounts, you must modify the AMI launch permissions to include the target account ID AND share the underlying EBS snapshots with that account. Both steps are required; sharing only the AMI without the snapshots will result in launch failures.

---

**Question 7:**
An EC2 instance running a web application suddenly loses its Instance Store volume data. What is the MOST likely cause?

A) The EBS volume was detached
B) The instance was stopped and started
C) The security group was modified
D) An EBS snapshot was taken

**Answer: B**
Instance Store data is ephemeral and is lost when an instance is stopped, terminated, or if the underlying hardware fails. When an EC2 instance is stopped and started, it may be moved to different physical hardware, causing the loss of Instance Store data. Note: a reboot does NOT lose Instance Store data.

---

**Question 8:**
A development team uses User Data scripts to configure EC2 instances at launch. They notice that the User Data script runs successfully on the first boot but does not run when the instance is rebooted. They need the configuration to re-run on every boot. What should they do?

A) Convert the User Data script to a cloud-init directive with "always" frequency
B) Increase the User Data script size limit
C) Use a cron job to run the script on boot
D) Store the script in Systems Manager Run Command

**Answer: A**
By default, EC2 User Data scripts run only on the first boot. To run scripts on every boot, you can use cloud-init with the "always" frequency setting in a MIME multi-part format or use a `[scripts-user, always]` cloud-config directive. A cron @reboot job would also work but is not the native AWS approach.

---

**Question 9:**
A solutions architect needs to deploy identical environments across three AWS regions for a global application. Each region needs the same custom AMI with specific security configurations. What is the MOST efficient approach?

A) Manually build the AMI in each region
B) Build the AMI in one region and copy it to the other two regions
C) Use AWS CloudFormation StackSets to create the AMI in all regions
D) Share the AMI publicly so all regions can access it

**Answer: B**
The most efficient approach is to build and validate the AMI once, then use the AMI Copy feature to replicate it to other regions. This ensures consistency and reduces effort. Making the AMI public would be a security risk and is not necessary for cross-region usage within the same account.

---

**Question 10:**
A company is running EC2 instances with critical applications. The operations team needs to ensure that if an instance's underlying hardware fails, the Instance Store data is NOT lost. What should the architect recommend?

A) Use RAID 1 across multiple Instance Store volumes
B) Replace Instance Store with EBS volumes for critical data
C) Enable Instance Store snapshots
D) Configure Instance Store replication across AZs

**Answer: B**
Instance Store data cannot be protected against hardware failure -- there are no snapshots, no replication, and RAID would not protect against host failure. For critical data, the architect should use EBS volumes, which are network-attached and independent of the physical host. Instance Store should only be used for temporary/expendable data.

---

## 3. Auto Scaling Groups (ASG)

### Componentes
- **Launch Template** (recomendado) ou Launch Configuration (legado)
- **Minimum capacity** - numero minimo de instancias
- **Desired capacity** - numero desejado (ASG tenta manter)
- **Maximum capacity** - numero maximo de instancias

### Scaling Policies

| Tipo | Descricao |
|------|-----------|
| **Target Tracking** | Mantem metrica em valor alvo (ex: CPU a 50%) |
| **Step Scaling** | Ajusta baseado em alarmes CloudWatch com steps |
| **Simple Scaling** | Ajusta com cooldown period fixo |
| **Scheduled** | Escala em horarios predefinidos |
| **Predictive** | Usa ML para prever demanda futura |

### Conceitos Importantes
- **Cooldown Period** - tempo de espera apos scaling action (default 300s)
- **Lifecycle Hooks** - permite executar acoes antes de instancia entrar/sair do ASG
  - `Pending:Wait` -> instancia entrando (instalar software, configurar)
  - `Terminating:Wait` -> instancia saindo (coletar logs, deregister)
- **Health Checks** - EC2 (padrao) ou ELB health checks
- **Warm Pools** - instancias pre-inicializadas para scaling mais rapido
- **Instance Refresh** - atualiza instancias no ASG de forma rolling (ex: nova AMI)
  - Define **minimum healthy percentage** (ex: 90% das instancias devem estar healthy durante o refresh)
- **Termination Policies** - controlam qual instancia e terminada no scale-in
  - Default: AZ com mais instancias -> instancia com launch config mais antiga -> instancia mais proxima do proximo billing hour
- **Suspension** - pode suspender processos de scaling individualmente (Launch, Terminate, HealthCheck, etc.)

### Scaling com base em metricas custom
- Alem de CPU, pode usar metricas custom do CloudWatch
- Exemplo: numero de requests por target no ALB (`ALBRequestCountPerTarget`)
- Pode usar SQS queue depth (`ApproximateNumberOfMessagesVisible`) para scaling baseado em fila

### 📖 Leitura Recomendada - Documentacao Oficial

- [Auto Scaling Groups](https://docs.aws.amazon.com/autoscaling/ec2/userguide/auto-scaling-groups.html)
- [Scaling Policies](https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-scale-based-on-demand.html)
- [Lifecycle Hooks](https://docs.aws.amazon.com/autoscaling/ec2/userguide/lifecycle-hooks.html)
- [Warm Pools](https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-warm-pools.html)
- [Instance Refresh](https://docs.aws.amazon.com/autoscaling/ec2/userguide/asg-instance-refresh.html)

### Practice Questions - Auto Scaling Groups

**Question 1:**
An Auto Scaling group needs to handle predictable traffic patterns that increase every day at 8 AM and decrease at 6 PM. Which scaling policy is MOST appropriate?

A) Target Tracking scaling
B) Step Scaling
C) Scheduled Scaling
D) Simple Scaling

**Answer: C**
Scheduled Scaling allows you to define scaling actions at specific times. For predictable, time-based patterns, this is the most appropriate choice as it proactively scales before the traffic arrives.

---

**Question 2:**
A company runs an application behind an ALB with an Auto Scaling group. During sudden traffic spikes, new instances take 5 minutes to install software and become ready. Users experience errors during this period. How can the architect reduce the time for new instances to start serving traffic? (Select TWO.)

A) Reduce the cooldown period to 60 seconds
B) Create a Golden AMI with pre-installed software
C) Configure Warm Pools for the Auto Scaling group
D) Increase the maximum capacity of the ASG
E) Enable Cross-Zone Load Balancing

**Answer: B, C**
A Golden AMI eliminates the software installation time during boot. Warm Pools maintain pre-initialized instances in a stopped or running state, ready to be launched quickly when scaling out. Both approaches reduce the time for new instances to become ready. Reducing cooldown or increasing max capacity would not help with instance readiness time.

---

**Question 3:**
A solutions architect wants to automatically scale an SQS message processing application based on the number of messages in the queue. The application runs on EC2 instances in an Auto Scaling group. Which metric should be used for scaling?

A) CPUUtilization of the EC2 instances
B) ApproximateNumberOfMessagesVisible in the SQS queue
C) NumberOfMessagesSent to the SQS queue
D) ApproximateAgeOfOldestMessage in the SQS queue

**Answer: B**
ApproximateNumberOfMessagesVisible represents the number of messages available for retrieval from the queue. This is the best metric for scaling the processing fleet because it directly reflects the backlog of work. For more precise scaling, you could use a custom metric: backlog per instance (messages / number of instances).

---

**Question 4:**
An Auto Scaling group is configured with a minimum of 2, desired of 4, and maximum of 8 instances. A scale-in event reduces the desired to 3. The ASG has instances across us-east-1a (2 instances) and us-east-1b (2 instances). Which instance will be terminated using the default termination policy?

A) The instance in us-east-1a that was launched most recently
B) The instance in us-east-1a with the oldest launch configuration
C) A random instance from either AZ
D) The instance in us-east-1b closest to the next billing hour

**Answer: B**
The default termination policy first selects the AZ with the most instances (both have 2, so the AZ with the oldest launch configuration is chosen). Then within that AZ, it selects the instance with the oldest launch configuration/template. If there's a tie, it selects the instance closest to the next billing hour.

---

**Question 5:**
A company is deploying a new AMI across all instances in an Auto Scaling group without causing downtime. They want to ensure that at least 90% of instances are healthy during the process. What feature should they use?

A) Rolling deployment with Elastic Beanstalk
B) Instance Refresh with minimum healthy percentage set to 90%
C) Blue/Green deployment with Route 53
D) Manual replacement of instances one at a time

**Answer: B**
Instance Refresh is a native ASG feature that replaces instances in a rolling fashion. Setting the minimum healthy percentage to 90% ensures that at least 90% of instances remain healthy throughout the update process.

---

**Question 6:**
A solutions architect is configuring an ASG to perform custom initialization tasks when new instances launch, such as registering the instance with an external monitoring system. The registration takes about 3 minutes. If the ASG starts routing traffic before registration is complete, the monitoring system will miss the instance. What should the architect configure?

A) Increase the health check grace period to 5 minutes
B) Add a Lifecycle Hook on the Pending:Wait state
C) Add a sleep command in the User Data script
D) Configure a longer cooldown period

**Answer: B**
Lifecycle Hooks allow custom actions to be performed during instance launch (Pending:Wait) or termination (Terminating:Wait). The hook pauses the instance in the Pending:Wait state until the action completes (or the timeout expires), preventing the ASG from marking the instance as InService before it is fully ready.

---

**Question 7:**
A company uses an Auto Scaling group with Target Tracking scaling to maintain average CPU utilization at 50%. During a sudden traffic spike, the application experiences degraded performance for several minutes before new instances are added. The architect wants scaling to react faster. What should they do?

A) Switch to Step Scaling with a lower threshold
B) Add a Predictive Scaling policy alongside Target Tracking
C) Reduce the health check grace period
D) Change Target Tracking target to 30% CPU

**Answer: B**
Predictive Scaling uses machine learning to analyze historical patterns and proactively scales before the anticipated traffic arrives. When combined with Target Tracking, it provides both proactive and reactive scaling, reducing the delay during traffic spikes. Lowering the CPU target would work but wastes resources during normal periods.

---

**Question 8:**
An application processes video files uploaded to S3. Each file takes 30 minutes to process. The ASG health check type is set to ELB. During processing, instances do not respond to ELB health checks and are terminated by the ASG, restarting the processing. How should the architect fix this?

A) Increase the ELB health check interval
B) Change the health check type from ELB to EC2
C) Increase the deregistration delay to 30 minutes
D) Configure a custom health check that accounts for processing state

**Answer: B**
Since the instances are busy processing video files and cannot respond to ELB health checks, the ASG incorrectly marks them as unhealthy and terminates them. Changing to EC2 health checks (which only check if the instance is running) prevents this issue. Alternatively, the architecture should separate the processing from the web-serving tier.

---

**Question 9:**
A company has an Auto Scaling group in us-east-1 spanning three AZs (1a, 1b, 1c). The minimum is 3 and desired is 6. Currently there are 2 instances in each AZ. AZ us-east-1c experiences an outage. What happens?

A) The ASG terminates the 2 instances in us-east-1c and launches 2 new instances split between us-east-1a and us-east-1b
B) The ASG waits for us-east-1c to recover before taking action
C) The ASG launches 2 new instances in us-east-1a and us-east-1b to maintain the desired count
D) The desired capacity is reduced to 4

**Answer: C**
When an AZ becomes unavailable, the ASG launches replacement instances in the remaining healthy AZs to maintain the desired capacity. The ASG will try to balance instances across the available AZs. The instances in the failed AZ are not explicitly terminated but become unreachable.

---

**Question 10:**
A solutions architect needs to scale a fleet of EC2 instances based on a custom business metric: the number of active user sessions per instance. This metric is not available as a default CloudWatch metric. What approach should the architect take?

A) Use Target Tracking with a predefined ALB metric
B) Publish a custom CloudWatch metric from the instances and use it in a Target Tracking or Step Scaling policy
C) Use Predictive Scaling based on historical session data
D) Use Scheduled Scaling during peak hours

**Answer: B**
Custom business metrics can be published to CloudWatch from the application running on the instances. Once the custom metric is available in CloudWatch, it can be used with Target Tracking or Step Scaling policies. This allows the ASG to scale based on actual business demand rather than infrastructure metrics.

---

## 4. Elastic Load Balancing (ELB)

### Application Load Balancer (ALB) - Layer 7
- Roteamento HTTP/HTTPS
- **Path-based routing** (`/api/*` -> target group A)
- **Host-based routing** (`api.example.com` -> target group B)
- **Query string/header routing**
- Suporta WebSocket e HTTP/2
- **Sticky Sessions** (affinity) via cookie
  - **Application-based cookie** - gerado pela aplicacao (AWSALBAPP) ou custom
  - **Duration-based cookie** - gerado pelo ALB (AWSALB)
- Targets: EC2, ECS, Lambda, IP addresses
- Integra nativamente com **WAF**
- Suporta autenticacao (Cognito, OIDC)
- **Slow Start Mode** - novas instancias recebem trafego gradualmente

### Network Load Balancer (NLB) - Layer 4
- TCP, UDP, TLS
- **Ultra-baixa latencia** (~100ms vs ~400ms do ALB)
- **IP estatico** por AZ (ou Elastic IP)
- Milhoes de requests por segundo
- Targets: EC2, IP addresses, ALB
- Preserva o IP de origem do cliente
- Ideal para: gaming, IoT, media streaming
- **TLS Termination** - pode fazer offload de TLS no NLB
- NLB pode ter um ALB como target (combinar Layer 4 + Layer 7 features)

### Gateway Load Balancer (GWLB) - Layer 3
- Deploy de appliances de rede de terceiros (firewalls, IDS/IPS)
- Opera na camada de rede (IP)
- Usa protocolo **GENEVE** na porta 6081
- Targets: EC2, IP addresses
- Transparente para o trafego - inspeciona todo o trafego antes de chegar ao destino

### Conceitos Comuns
- **Cross-Zone Load Balancing** - distribui trafego igualmente entre todas AZs
  - ALB: habilitado por padrao (sem custo)
  - NLB/GWLB: desabilitado por padrao (custo por inter-AZ)
- **Connection Draining / Deregistration Delay** - tempo para completar requests in-flight (default 300s)
- **Health Checks** - verifica saude dos targets
  - ALB: HTTP/HTTPS health checks
  - NLB: TCP, HTTP, HTTPS health checks
- **SSL/TLS Certificates** - gerenciados via ACM (AWS Certificate Manager)
- **SNI (Server Name Indication)** - permite multiplos certificados SSL em um unico ALB/NLB (nao suportado pelo CLB)
- **Access Logs** - logs de requests podem ser salvos no S3

### 📖 Leitura Recomendada - Documentacao Oficial

- [Application Load Balancer](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/introduction.html)
- [Network Load Balancer](https://docs.aws.amazon.com/elasticloadbalancing/latest/network/introduction.html)
- [Gateway Load Balancer](https://docs.aws.amazon.com/elasticloadbalancing/latest/gateway/introduction.html)
- [Sticky Sessions](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/sticky-sessions.html)
- [Cross-Zone Load Balancing](https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/how-elastic-load-balancing-works.html#cross-zone-load-balancing)
- [SNI Support](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/create-https-listener.html#sni-certificate-list)

### Practice Questions - Elastic Load Balancing

**Question 1:**
A solutions architect needs to design a system that routes HTTP requests to different microservices based on the URL path. The system also needs to authenticate users via Amazon Cognito before allowing access. Which load balancer should be used?

A) Classic Load Balancer
B) Network Load Balancer
C) Application Load Balancer
D) Gateway Load Balancer

**Answer: C**
ALB operates at Layer 7 and supports path-based routing and native integration with Amazon Cognito for user authentication. NLB operates at Layer 4 and does not support path-based routing or built-in authentication.

---

**Question 2:**
An application requires a static IP address for whitelisting by a partner company's firewall, while also handling millions of TCP connections per second with ultra-low latency. Which load balancer should be used?

A) Application Load Balancer with Elastic IP
B) Network Load Balancer
C) Gateway Load Balancer
D) Classic Load Balancer with Elastic IP

**Answer: B**
NLB provides a static IP per AZ (or Elastic IP), handles millions of requests per second, and offers ultra-low latency. ALBs do not support Elastic IP assignment. NLB is the only load balancer that supports static IP addresses.

---

**Question 3:**
A company hosts multiple websites (app1.example.com and app2.example.com) on the same set of EC2 instances behind a single ALB. Each website uses a different SSL certificate. How should the architect configure this?

A) Use two separate ALBs, one for each domain
B) Use one ALB with SNI (Server Name Indication) to host multiple SSL certificates
C) Use a wildcard certificate for *.example.com
D) Use an NLB with two listeners

**Answer: B**
SNI allows a single ALB (or NLB) to serve multiple SSL certificates for different domain names. The client indicates the hostname during the TLS handshake, and the load balancer selects the appropriate certificate. While a wildcard certificate would work for subdomains of the same domain, SNI is the more general and scalable solution.

---

**Question 4:**
A company needs to deploy third-party firewall appliances to inspect all inbound traffic before it reaches their application. The solution should be transparent and not require changes to the application. Which load balancer type should be used?

A) Application Load Balancer
B) Network Load Balancer
C) Gateway Load Balancer
D) Classic Load Balancer

**Answer: C**
Gateway Load Balancer operates at Layer 3 and is designed specifically for deploying, scaling, and managing third-party network virtual appliances (firewalls, IDS/IPS). It uses the GENEVE protocol and is transparent to the application, requiring no changes to the application architecture.

---

**Question 5:**
A company has an ALB distributing traffic across two AZs. AZ-1 has 4 instances and AZ-2 has 1 instance. With cross-zone load balancing enabled, how is traffic distributed?

A) 80% to AZ-1 and 20% to AZ-2
B) 50% to AZ-1 and 50% to AZ-2
C) Each of the 5 instances receives 20% of traffic
D) 4 instances in AZ-1 receive 12.5% each and 1 instance in AZ-2 receives 50%

**Answer: C**
With cross-zone load balancing enabled, traffic is distributed evenly across all registered instances in all AZs, regardless of the number of instances per AZ. Each of the 5 instances receives approximately 20% of the total traffic. Without cross-zone balancing, each AZ would receive 50% of traffic, causing the single instance in AZ-2 to be overloaded.

---

**Question 6:**
An application uses an ALB with sticky sessions. During a scale-in event, users bound to terminated instances lose their session data. What is the BEST long-term solution?

A) Enable Connection Draining with a longer timeout
B) Store session data in Amazon ElastiCache or DynamoDB instead of on the instances
C) Increase the sticky session cookie duration
D) Use a Spread placement group to prevent instances from being terminated

**Answer: B**
Externalizing session state to ElastiCache (Redis/Memcached) or DynamoDB is the best long-term solution. This eliminates dependency on specific instances and allows any instance to serve any user. Connection Draining only delays the problem; longer cookie durations do not help when instances are terminated.

---

**Question 7:**
A solutions architect needs to configure an NLB to route traffic to an ALB for path-based routing while maintaining a static IP address for client whitelisting. Is this possible, and how?

A) No, NLB and ALB cannot work together
B) Yes, register the ALB as a target of the NLB target group
C) Yes, use VPC peering between NLB and ALB
D) Yes, use AWS PrivateLink to connect the NLB and ALB

**Answer: B**
NLB supports ALB as a target type. This allows combining NLB's static IP and Layer 4 capabilities with ALB's Layer 7 routing features. The NLB forwards traffic to the ALB, which then performs path-based or host-based routing.

---

**Question 8:**
During a deployment, new instances are being added to a target group behind an ALB. The new instances are receiving full traffic immediately and experiencing high error rates because the application takes 30 seconds to warm up. How should the architect solve this?

A) Increase the health check interval
B) Enable the ALB slow start mode for the target group
C) Reduce the deregistration delay
D) Use an NLB instead of an ALB

**Answer: B**
Slow Start Mode gradually increases the amount of traffic that the ALB sends to newly registered targets instead of sending full traffic immediately. This gives the application time to warm up (load caches, establish connections). The ramp-up duration is configurable (30-900 seconds).

---

**Question 9:**
A company has an application behind an ALB that serves traffic from multiple regions. They want to reduce latency for global users while keeping the ALB as the origin. Which AWS service should be placed in front of the ALB?

A) Amazon CloudFront
B) Amazon Route 53 with latency-based routing
C) AWS Global Accelerator
D) Amazon API Gateway

**Answer: C**
AWS Global Accelerator provides static anycast IP addresses that route traffic over the AWS global network to the optimal ALB endpoint. It reduces latency for global users by entering the AWS network at the nearest edge location. CloudFront is for caching content; Global Accelerator is for non-cacheable, dynamic traffic to ALB/NLB endpoints.

---

**Question 10:**
A solutions architect is reviewing an NLB configuration. The NLB has targets in two AZs but cross-zone load balancing is disabled. AZ-1 has 3 targets and AZ-2 has 1 target. The AZ-2 target is experiencing performance degradation. What is the root cause?

A) The NLB is not performing health checks on the AZ-2 target
B) AZ-2 target receives 50% of total traffic while AZ-1 targets share the other 50%
C) The NLB does not support targets in multiple AZs
D) Cross-zone load balancing being disabled has no impact on traffic distribution

**Answer: B**
Without cross-zone load balancing, the NLB distributes traffic equally between AZs (50/50). AZ-1's 50% is shared among 3 targets (~16.7% each), while AZ-2's single target receives the entire 50%. This imbalance causes the AZ-2 target to be overloaded. Enabling cross-zone load balancing would distribute traffic evenly across all 4 targets (25% each).

---

## 5. AWS Lambda

### Caracteristicas
- Serverless - sem gerenciar servidores
- Paga por numero de requests + duracao (GB-second)
- Escala automaticamente (concorrente)
- Integra com praticamente todos os servicos AWS

### Limites Importantes

| Limite | Valor |
|--------|-------|
| Timeout | Max 15 minutos |
| Memoria | 128 MB - 10 GB |
| Tamanho do pacote (zip) | 50 MB (compactado), 250 MB (descompactado) |
| Concorrencia por regiao | 1.000 (padrao, pode aumentar) |
| /tmp storage | 512 MB - 10 GB |
| Environment variables | 4 KB total |

### Concorrencia
- **Reserved Concurrency** - garante um numero minimo de execucoes simultaneas para uma funcao (deduz do pool da conta)
- **Provisioned Concurrency** - pre-inicializa ambientes de execucao para eliminar cold starts (custo adicional)
- Cold starts acontecem quando nao ha ambiente de execucao disponivel (primeira invocacao ou escala)

### Lambda@Edge e CloudFront Functions
- **Lambda@Edge** - executa em Edge Locations, ate 5s (viewer) / 30s (origin)
- **CloudFront Functions** - mais leve, ate 1ms, manipulacao de headers/URL
- Lambda@Edge suporta Node.js e Python; CloudFront Functions suporta apenas JavaScript

### Lambda em VPC
- Por padrao, Lambda roda fora da VPC
- Pode ser configurada para rodar dentro da VPC (acesso a RDS, ElastiCache)
- Precisa de **NAT Gateway** para acessar internet quando em VPC
- Usa ENIs (Elastic Network Interfaces) na subnet
- Usa **Hyperplane ENI** (compartilhada) para melhor performance de cold start em VPC

### Integracao com outros servicos
- **Triggers (Event Sources):** S3, DynamoDB Streams, Kinesis, SQS, SNS, API Gateway, EventBridge, ALB, Cognito, CloudWatch Logs
- **Destinations** (para invocacoes assincronas): SQS, SNS, Lambda, EventBridge
- **Dead Letter Queue (DLQ)** - SQS ou SNS para mensagens que falharam apos retries (invocacoes assincronas)
- **Event Source Mapping** - Lambda polls de Kinesis, DynamoDB Streams, SQS

### Versioning e Aliases
- **Versions** - snapshots imutaveis do codigo + configuracao
- **Aliases** - ponteiros nomeados para versoes (ex: "prod" -> v5, "dev" -> v6)
- **Traffic Shifting** - aliases podem dividir trafego entre duas versoes (canary deployments)

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Lambda Overview](https://docs.aws.amazon.com/lambda/latest/dg/welcome.html)
- [Lambda Quotas](https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html)
- [Lambda Concurrency](https://docs.aws.amazon.com/lambda/latest/dg/configuration-concurrency.html)
- [Lambda VPC Configuration](https://docs.aws.amazon.com/lambda/latest/dg/configuration-vpc.html)
- [Lambda@Edge](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/lambda-at-the-edge.html)
- [Lambda Aliases and Traffic Shifting](https://docs.aws.amazon.com/lambda/latest/dg/configuration-aliases.html)

### Practice Questions - AWS Lambda

**Question 1:**
A Lambda function needs to access an Amazon RDS database in a private subnet. After configuring the Lambda to run in the VPC, the function can no longer access external APIs on the internet. What should the architect do?

A) Attach an Internet Gateway to the Lambda function
B) Deploy a NAT Gateway in a public subnet and update the route table
C) Enable VPC peering with the internet
D) Use a VPC endpoint for the external API

**Answer: B**
Lambda functions in a VPC lose internet access by default. A NAT Gateway in a public subnet with proper route table configuration allows the Lambda function to access the internet while remaining in the private subnet. VPC endpoints only work for specific AWS services, not general internet APIs.

---

**Question 2:**
A Lambda function processes images uploaded to S3. The processing takes approximately 20 minutes per image. How should the architect redesign this solution?

A) Increase the Lambda timeout to 20 minutes
B) Use Lambda with provisioned concurrency
C) Process the images using an ECS Fargate task triggered by S3 events via EventBridge
D) Use Lambda@Edge for faster processing

**Answer: C**
Lambda has a maximum timeout of 15 minutes, so it cannot handle 20-minute processing. ECS Fargate tasks can run for as long as needed and can be triggered by S3 events via EventBridge. Lambda@Edge has even shorter timeouts (5-30 seconds).

---

**Question 3:**
A company's Lambda function experiences intermittent cold start latency of 3-5 seconds, which impacts their customer-facing API response times. The function uses 512 MB of memory and connects to a VPC. What is the MOST effective way to eliminate cold starts?

A) Increase the Lambda memory to 10 GB
B) Configure Provisioned Concurrency for the function
C) Move the Lambda function outside the VPC
D) Reduce the deployment package size

**Answer: B**
Provisioned Concurrency keeps a specified number of Lambda execution environments initialized and ready to respond immediately, eliminating cold starts. While increasing memory, moving outside VPC, or reducing package size may help reduce cold start duration, Provisioned Concurrency is the only solution that eliminates them entirely.

---

**Question 4:**
A solutions architect is implementing a canary deployment for a Lambda function that currently serves production traffic. They want to route 10% of traffic to the new version while keeping 90% on the current version. How should this be implemented?

A) Create two separate Lambda functions and use Route 53 weighted routing
B) Use Lambda aliases with traffic shifting (weighted alias)
C) Deploy the new version and manually route 10% of clients
D) Use API Gateway canary deployments

**Answer: B**
Lambda aliases support traffic shifting, allowing you to specify a weighted split between two function versions (e.g., 90% to v1 and 10% to v2). This is the native Lambda approach for canary deployments and works with any trigger (not just API Gateway).

---

**Question 5:**
A Lambda function is triggered by an SQS queue. The function occasionally fails to process messages. The architect wants failed messages to be sent to a separate queue for investigation after 3 retry attempts. What should they configure?

A) Lambda Dead Letter Queue (DLQ) on the function
B) SQS Dead Letter Queue on the source queue with maxReceiveCount of 3
C) Lambda Destinations for failure events
D) CloudWatch Alarms to detect failed invocations

**Answer: B**
When Lambda uses SQS as an event source (via event source mapping), the DLQ should be configured on the SQS queue, not on the Lambda function. The SQS DLQ with maxReceiveCount of 3 will move messages to the DLQ after 3 failed processing attempts. Lambda DLQs are for asynchronous invocations, not for SQS event source mappings.

---

**Question 6:**
A company runs a Lambda function that processes Kinesis Data Stream records. The function needs to process records in order within each shard. If a record fails processing, subsequent records in the same shard must not be processed until the failed record succeeds. How does Lambda handle this by default?

A) Lambda skips the failed record and continues processing
B) Lambda retries the entire batch, blocking the shard until the record succeeds or the data expires
C) Lambda sends the failed record to a DLQ and continues
D) Lambda invokes a new function instance for the failed record

**Answer: B**
By default, Lambda retries the entire batch when processing Kinesis (or DynamoDB Streams) records fails. The shard is blocked until the record succeeds or the data expires from the stream. To avoid blocking, you can configure bisect batch on function error, maximum retry attempts, or a destination for failed records.

---

**Question 7:**
A serverless application uses API Gateway and Lambda. The Lambda function needs to access a secret stored in AWS Secrets Manager. To minimize latency and avoid fetching the secret on every invocation, what approach should the architect use?

A) Store the secret in a Lambda environment variable
B) Cache the secret in the Lambda execution environment (outside the handler function)
C) Store the secret in the /tmp directory
D) Use Lambda layers to include the secret

**Answer: B**
Variables initialized outside the handler function persist across invocations within the same execution environment. By fetching the secret during initialization (cold start) and caching it, subsequent invocations reuse the cached value without making additional API calls. Storing secrets in environment variables is less secure and not dynamic.

---

**Question 8:**
A Lambda function processes events from an S3 bucket. During a traffic spike, some events are being dropped and not processed. What is the MOST likely cause?

A) The Lambda function has reached its maximum memory limit
B) The Lambda function has reached the account's concurrency limit
C) S3 event notifications are rate-limited
D) The Lambda function's timeout is too short

**Answer: B**
When Lambda reaches the account's concurrency limit (default 1,000), additional invocations are throttled and events may be dropped for synchronous invocations or retried for asynchronous invocations (S3 events are asynchronous). The architect should request a concurrency limit increase or configure reserved concurrency to guarantee capacity for this function.

---

**Question 9:**
A solutions architect needs to run lightweight code at CloudFront edge locations to manipulate HTTP headers on viewer requests. The code must execute in under 1 millisecond and handle millions of requests per second. Which option should be used?

A) Lambda@Edge with viewer request trigger
B) CloudFront Functions
C) Lambda with provisioned concurrency
D) API Gateway with Lambda integration

**Answer: B**
CloudFront Functions are designed for lightweight, high-volume operations like header manipulation with sub-millisecond execution times and can handle millions of requests per second. Lambda@Edge supports up to 5 seconds for viewer requests, which is more than needed and would be more expensive for simple header manipulation.

---

**Question 10:**
A company has a Lambda function that occasionally needs to process very large payloads (up to 500 MB). The current deployment package is 45 MB compressed. The function needs additional libraries totaling 100 MB. What should the architect do? (Select TWO.)

A) Increase the Lambda deployment package size limit
B) Use Lambda Layers for the additional libraries
C) Use Amazon EFS mounted to the Lambda function for large payloads
D) Store the large payloads in the Lambda /tmp directory
E) Use S3 to store and retrieve the large payloads

**Answer: C, E**
Lambda's /tmp directory supports up to 10 GB, and EFS can be mounted to Lambda for virtually unlimited storage. For 500 MB payloads, the function should read from S3 or use EFS. Lambda Layers have a combined limit of 250 MB (uncompressed) including the deployment package. Using S3 for payloads and EFS for persistent large datasets are the most scalable solutions.

---

## 6. ECS, EKS e Fargate

### Amazon ECS (Elastic Container Service)
- Orquestracao de containers Docker
- **Task Definition** - blueprint do container (imagem, CPU, memoria, portas, volumes, environment variables)
- **Service** - mantem numero desejado de tasks rodando
- **Cluster** - agrupamento logico de tasks ou services
- **Launch Types:**
  - **EC2 Launch Type** - voce gerencia as instancias EC2 (ECS Agent instalado)
  - **Fargate Launch Type** - serverless (AWS gerencia a infraestrutura)

### ECS com EC2 Launch Type
- Voce provisiona e mantem as instancias EC2
- Cada instancia EC2 roda o **ECS Container Agent**
- Voce controla o tipo de instancia, AMI, scaling do cluster
- Pode usar Spot Instances para reduzir custos
- Ideal quando precisa de controle granular ou GPUs

### ECS IAM Roles
- **EC2 Instance Role** - role usada pelo ECS Agent para chamar APIs ECS (pull de imagens, logs)
- **ECS Task Role** - role atribuida a cada task individualmente (ex: task A acessa S3, task B acessa DynamoDB)
- **ECS Task Execution Role** - role usada pelo ECS para pull de imagens do ECR e envio de logs ao CloudWatch

### Amazon EKS (Elastic Kubernetes Service)
- Kubernetes gerenciado pela AWS
- Suporta EC2 e Fargate como worker nodes
- Compativel com ferramentas Kubernetes existentes (kubectl, Helm)
- Ideal quando ja tem expertise em Kubernetes ou precisa de portabilidade multi-cloud
- **EKS Anywhere** - permite rodar Kubernetes on-premises com ferramentas EKS

### AWS Fargate
- Motor de computacao serverless para containers
- Funciona com ECS e EKS
- Sem necessidade de provisionar/gerenciar EC2
- Paga por vCPU e memoria usados pelo container
- Cada task roda em seu proprio ambiente isolado (kernel-level isolation)

### Comparacao

| Aspecto | ECS + EC2 | ECS + Fargate | EKS |
|---------|-----------|---------------|-----|
| Gerenciamento | Voce gerencia EC2 | Serverless | Control plane gerenciado |
| Portabilidade | AWS-specific | AWS-specific | Multi-cloud/hybrid |
| Custo | Menor (gerencia EC2) | Paga por task | Mais caro (control plane $0.10/hr) |
| GPU | Sim | Nao | Sim (com EC2 nodes) |
| Spot support | Sim | Fargate Spot | Sim |

### Amazon ECR (Elastic Container Registry)
- Registro de imagens Docker privado (ou publico)
- Integrado com ECS/EKS
- Suporta image scanning para vulnerabilidades
- Lifecycle policies para limpar imagens antigas

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon ECS](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/Welcome.html)
- [Amazon EKS](https://docs.aws.amazon.com/eks/latest/userguide/what-is-eks.html)
- [AWS Fargate](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html)
- [ECS Task Definitions](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_definitions.html)
- [ECS IAM Roles](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task-iam-roles.html)
- [Amazon ECR](https://docs.aws.amazon.com/AmazonECR/latest/userguide/what-is-ecr.html)

### Practice Questions - ECS, EKS, and Fargate

**Question 1:**
A company wants to deploy a containerized application without managing the underlying infrastructure. The team has no Kubernetes experience. Which solution is MOST appropriate?

A) Amazon EKS with EC2 nodes
B) Amazon ECS with Fargate
C) Amazon EC2 with Docker installed
D) Amazon EKS with Fargate

**Answer: B**
ECS with Fargate is serverless (no infrastructure management) and is the simpler container orchestration option when the team has no Kubernetes experience. EKS would add unnecessary Kubernetes complexity.

---

**Question 2:**
A company runs containers on ECS with the EC2 launch type. Each container needs to access different AWS services -- one container reads from S3 and another writes to DynamoDB. Following the principle of least privilege, how should permissions be configured?

A) Attach IAM policies to the EC2 instance role
B) Define separate ECS Task Roles for each task definition
C) Use environment variables to pass AWS credentials to each container
D) Create a single IAM role with all required permissions and assign it to all tasks

**Answer: B**
ECS Task Roles allow each task definition to have its own IAM role with specific permissions. This follows the principle of least privilege -- one task role allows S3 read access, another allows DynamoDB write access. Attaching permissions to the EC2 instance role would give all containers the same broad permissions.

---

**Question 3:**
A company is running a multi-cloud strategy and wants to use the same container orchestration tooling across AWS and their on-premises data center. Which AWS service should they use?

A) Amazon ECS
B) Amazon EKS
C) AWS Fargate
D) AWS App Runner

**Answer: B**
Amazon EKS provides managed Kubernetes, which is cloud-agnostic and compatible with standard Kubernetes tooling (kubectl, Helm, etc.). This allows the same orchestration approach on AWS, on-premises (via EKS Anywhere), or other cloud providers. ECS is AWS-specific.

---

**Question 4:**
A company runs containerized machine learning workloads that require GPU access. They want to use a container orchestration service on AWS with the ability to use Spot Instances for cost savings. Which combination should they use?

A) ECS with Fargate and Fargate Spot
B) ECS with EC2 launch type and Spot Instances
C) EKS with Fargate
D) AWS Lambda with container image support

**Answer: B**
Fargate does not support GPU instances. ECS with the EC2 launch type allows the use of GPU-enabled instance types (P and G families) and supports Spot Instances for cost savings. Lambda has a 15-minute timeout and limited resources, making it unsuitable for ML workloads.

---

**Question 5:**
A solutions architect is designing a containerized application on ECS Fargate. The application needs to store 50 GB of temporary data during processing. Which storage option should be used?

A) EBS volumes attached to the Fargate task
B) EFS mounted to the Fargate task
C) Fargate ephemeral storage (up to 200 GB)
D) S3 accessed via the AWS SDK

**Answer: C**
Fargate supports ephemeral storage of up to 200 GB per task (configurable). This is ideal for temporary data that does not need to persist after the task completes. EBS cannot be directly attached to Fargate tasks. EFS would work but adds complexity and cost for temporary data.

---

**Question 6:**
A company uses ECS with Fargate and wants to reduce costs for non-critical batch processing workloads that can tolerate interruptions. Which feature should they use?

A) Fargate Spot capacity providers
B) ECS Capacity Providers with Spot Instances
C) Reserved Fargate capacity
D) Savings Plans for Fargate

**Answer: A**
Fargate Spot runs tasks on spare Fargate capacity at up to 70% discount. Tasks may be interrupted with a 30-second warning. It is ideal for fault-tolerant batch processing workloads. ECS Capacity Providers with Spot Instances apply to the EC2 launch type, not Fargate.

---

**Question 7:**
An ECS task needs to pull a Docker image from Amazon ECR and send container logs to CloudWatch Logs. Which IAM role provides these permissions?

A) ECS Task Role
B) ECS Task Execution Role
C) EC2 Instance Role
D) ECS Service Role

**Answer: B**
The ECS Task Execution Role is used by the ECS agent (or Fargate) to perform actions on behalf of the task, such as pulling container images from ECR and sending logs to CloudWatch. The ECS Task Role is for the application running inside the container to access other AWS services.

---

**Question 8:**
A company is migrating from on-premises Kubernetes to AWS. They want minimal changes to their existing Kubernetes manifests and Helm charts. They also want AWS to manage the Kubernetes control plane. Which solution meets these requirements?

A) Install Kubernetes on EC2 instances
B) Amazon ECS with Fargate
C) Amazon EKS with managed node groups
D) AWS Elastic Beanstalk with Docker

**Answer: C**
Amazon EKS provides a managed Kubernetes control plane that is compatible with existing Kubernetes manifests and Helm charts. Managed node groups simplify the management of worker nodes. ECS would require rewriting configurations to ECS task definitions.

---

**Question 9:**
A solutions architect is comparing ECS and EKS for a new containerized application. The team is small, has no Kubernetes experience, and wants the simplest operational model. The application runs on Linux and needs to integrate tightly with other AWS services. Which should they choose and why?

A) EKS because it provides more features
B) ECS because it is simpler to operate and integrates natively with AWS services
C) EKS because it supports Fargate
D) Neither -- use Lambda with container images

**Answer: B**
ECS is simpler to operate than EKS and integrates more deeply with AWS services (IAM, CloudWatch, ALB, etc.) without Kubernetes overhead. For a small team with no Kubernetes experience, ECS provides a lower learning curve. EKS would add operational complexity without providing benefits for this use case.

---

**Question 10:**
A company runs a microservices architecture on ECS Fargate. One of the services needs to mount a shared file system to access configuration files updated by another service. Which storage option should be used?

A) EBS Multi-Attach volumes
B) Amazon EFS
C) Fargate ephemeral storage
D) Amazon S3

**Answer: B**
Amazon EFS can be mounted to multiple Fargate tasks simultaneously, providing shared file system access. This is ideal for configuration files that need to be shared across services. EBS cannot be attached to Fargate, ephemeral storage is not shared between tasks, and S3 is object storage (not a file system mount).

---

## 7. Elastic Beanstalk

### Caracteristicas
- PaaS - deploy automatico de aplicacoes
- Suporta: Java, .NET, PHP, Node.js, Python, Ruby, Go, Docker
- Gerencia automaticamente: EC2, ASG, ELB, RDS, CloudWatch
- Voce mantem **controle total** sobre os recursos provisionados
- Sem custo adicional - paga apenas pelos recursos AWS utilizados

### Tipos de Ambiente
- **Web Server Environment** - processa requests HTTP (com ELB)
- **Worker Environment** - processa tarefas de background (SQS queue + daemon que faz polling)

### Deployment Policies

| Politica | Downtime | Velocidade | Rollback |
|----------|----------|-----------|----------|
| **All at once** | Sim | Rapido | Re-deploy |
| **Rolling** | Nao | Medio | Re-deploy |
| **Rolling with additional batch** | Nao | Medio | Re-deploy |
| **Immutable** | Nao | Lento | Terminar novas |
| **Traffic splitting** | Nao | Lento | Redirecionar trafego |
| **Blue/Green** | Nao | Medio | Swap URL (CNAME swap) |

### Configuracao e Extensoes
- **.ebextensions/** - pasta com arquivos `.config` (YAML/JSON) para personalizar o ambiente
  - Adicionar recursos AWS (RDS, ElastiCache, etc.)
  - Configurar software, commands, environment properties
- **Saved Configurations** - salvar configuracao do ambiente para reutilizar
- **Custom Platforms** - criar plataforma custom com Packer

### RDS com Beanstalk
- **Dentro do ambiente Beanstalk** - RDS e criado e deletado junto com o ambiente (apenas para dev/test)
- **Fora do ambiente Beanstalk** - RDS independente, referenciado via environment properties (recomendado para producao)

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Elastic Beanstalk](https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/Welcome.html)
- [Deployment Policies](https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/using-features.deploy-existing-version.html)
- [Environment Types](https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/using-features-managing-env-types.html)
- [.ebextensions](https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/ebextensions.html)
- [Worker Environments](https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/using-features-managing-env-tiers.html)

### Practice Questions - Elastic Beanstalk

**Question 1:**
A company wants to deploy a new version of their Elastic Beanstalk application with zero downtime and the ability to quickly roll back if issues are detected. Cost is not a primary concern. Which deployment policy should they use?

A) All at once
B) Rolling
C) Immutable
D) Rolling with additional batch

**Answer: C**
Immutable deployment creates a completely new set of instances with the new version in a temporary ASG. If issues are detected, rollback is fast -- simply terminate the new instances. It ensures zero downtime and provides the safest rollback option. Traffic splitting could also work but is used more for A/B testing.

---

**Question 2:**
A development team uses Elastic Beanstalk and wants to add an Amazon ElastiCache Redis cluster to their environment that persists even if the Beanstalk environment is terminated. What is the recommended approach?

A) Add the ElastiCache cluster using .ebextensions configuration files
B) Create the ElastiCache cluster independently and reference it via environment properties
C) Add the ElastiCache cluster through the Beanstalk console
D) Include the ElastiCache cluster in the Beanstalk Docker configuration

**Answer: B**
Resources created within the Beanstalk environment (via .ebextensions or console) are tied to the environment lifecycle and will be deleted when the environment is terminated. For resources that need to persist, create them independently and reference them through Beanstalk environment properties (environment variables).

---

**Question 3:**
A company has a Beanstalk application that needs to process background tasks from an SQS queue. The processing should be decoupled from the web-facing application. How should this be architected?

A) Add an SQS consumer to the Web Server environment
B) Create a separate Worker environment tier
C) Use Lambda to process the SQS queue
D) Add a cron job to the existing EC2 instances

**Answer: B**
The Worker Environment tier is specifically designed for background processing. It includes a daemon that automatically polls an SQS queue and forwards messages to the application for processing. This decouples background tasks from the web-serving tier.

---

**Question 4:**
A solutions architect is migrating a legacy application to Elastic Beanstalk. The application requires a specific runtime that is not supported by the standard Beanstalk platforms. What should the architect do?

A) Install the runtime via User Data scripts
B) Use a custom Docker platform with the required runtime
C) Modify the Beanstalk platform source code
D) Run the application directly on EC2 instead

**Answer: B**
Elastic Beanstalk supports Docker, which allows any runtime to be containerized and deployed. If the standard platforms do not support the required runtime, using a Docker platform (single or multi-container) is the recommended approach. Alternatively, custom platforms can be created using Packer.

---

**Question 5:**
A company has a production Elastic Beanstalk environment running version 1.0 and wants to deploy version 2.0 with the ability to test it with a subset of production traffic before full rollout. Which deployment strategy should they use?

A) Immutable deployment
B) Traffic splitting deployment
C) Rolling deployment
D) All at once deployment

**Answer: B**
Traffic splitting deployment allows you to deploy the new version to a fresh set of instances and split a configurable percentage of production traffic to the new version for testing. If the new version performs well, all traffic is shifted to it. This is ideal for canary-style testing in production.

---

**Question 6:**
A Beanstalk application uses a Rolling deployment policy. During deployment, users report that some requests succeed while others fail because different instances are running different application versions. Which deployment policy would prevent this inconsistency while still avoiding downtime?

A) All at once
B) Rolling with additional batch
C) Immutable
D) Blue/Green with CNAME swap

**Answer: C**
Immutable deployment creates a completely new set of instances with the new version before switching traffic. All instances serve the same version at any given time, preventing version inconsistency. "All at once" also ensures version consistency but causes downtime. Rolling with additional batch still has mixed versions during deployment.

---

**Question 7:**
A company wants to customize the Nginx configuration on their Elastic Beanstalk environment to add custom headers and increase the proxy timeout. What is the recommended way to make these changes persist across deployments and environment rebuilds?

A) SSH into the instances and modify the Nginx configuration directly
B) Use .ebextensions configuration files to customize the Nginx configuration
C) Modify the Nginx configuration through the Beanstalk console
D) Create a custom AMI with the modified Nginx configuration

**Answer: B**
.ebextensions configuration files are version-controlled with the application and automatically applied during deployment, ensuring the customizations persist across deployments and environment rebuilds. Manual SSH changes would be lost when instances are replaced.

---

**Question 8:**
A company runs a Beanstalk application with an RDS database created within the Beanstalk environment. They want to take the application to production but are concerned about data loss if the environment is terminated. What should they do?

A) Take a snapshot of the RDS instance before any environment termination
B) Migrate the RDS database out of the Beanstalk environment to a standalone RDS instance
C) Enable RDS Multi-AZ within the Beanstalk environment
D) Enable RDS automated backups within the Beanstalk environment

**Answer: B**
When RDS is created within a Beanstalk environment, it is tied to the environment lifecycle -- terminating the environment deletes the database. For production, the RDS instance should be created independently (outside Beanstalk) and connected via environment properties. This decouples the database lifecycle from the application environment.

---

**Question 9:**
A solutions architect is deploying a new Elastic Beanstalk environment and needs to ensure that instances have specific packages installed and services running before the application is deployed. Which feature should be used?

A) EC2 User Data
B) .ebextensions with commands and packages sections
C) Beanstalk hooks
D) CloudFormation custom resources

**Answer: B**
.ebextensions support a `commands` section (run before the application is deployed) and a `packages` section (install packages from yum, apt, etc.). These run during the environment setup phase, ensuring prerequisites are in place before the application starts.

---

**Question 10:**
A company uses Elastic Beanstalk to deploy a web application. They want to perform a blue/green deployment to minimize risk. What is the Beanstalk approach for blue/green deployment?

A) Use the immutable deployment policy
B) Create a new environment with the new version and swap the environment URLs (CNAME swap)
C) Use traffic splitting to gradually shift traffic
D) Use CodeDeploy blue/green deployment integration

**Answer: B**
Elastic Beanstalk's blue/green deployment involves creating a completely separate environment (green) with the new version, testing it, and then using the "Swap Environment URLs" feature to exchange the CNAMEs of the blue and green environments. This provides instant rollback by swapping back.

---
