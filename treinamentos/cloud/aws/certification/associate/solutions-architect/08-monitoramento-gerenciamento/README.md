# Modulo 08 - Monitoramento e Gerenciamento

## 1. CloudWatch (Metrics, Logs, Alarms, Dashboards)

### Metricas
- **Standard Metrics** - fornecidas automaticamente pelos servicos AWS (intervalo de 5 min)
  - EC2: CPU, Network, Disk (nao inclui memoria ou disco do OS)
  - EBS: VolumeReadOps, VolumeWriteOps
  - S3: BucketSizeBytes, NumberOfObjects
- **Detailed Monitoring** - intervalo de 1 minuto (custo adicional)
- **Custom Metrics** - metricas enviadas pela aplicacao via `PutMetricData`
  - Standard resolution: 1 minuto
  - High resolution: 1 segundo
- **CloudWatch Agent** - instala no EC2 para coletar metricas de OS (memoria, disco, processos)

### Logs
- **Log Groups** - agrupam log streams (ex: /aws/lambda/my-function)
- **Log Streams** - sequencia de eventos de log de uma fonte
- **Metric Filters** - extraem metricas de logs (ex: contar erros 500)
- **CloudWatch Logs Insights** - query interativa em logs (linguagem propria)
- **Subscription Filters** - enviam logs em tempo real para Lambda, Kinesis, Firehose
- **Cross-account log sharing** - via Subscription Filters
- **Retention** - configuravel (1 dia a 10 anos ou nunca expirar)

### Alarmes
- **Estados:** OK, ALARM, INSUFFICIENT_DATA
- Acoes: SNS notification, Auto Scaling action, EC2 action (stop/terminate/reboot)
- **Composite Alarms** - combinam multiplos alarmes com AND/OR
- **Period** - intervalo de avaliacao (60s, 300s, etc.)
- **Evaluation Periods** - numero de periodos para avaliar
- **Datapoints to Alarm** - quantos periodos devem estar em breach

### Dashboards
- Visualizacao personalizada de metricas
- **Cross-account** e **cross-region** dashboards
- Podem incluir metricas, logs, alarmes, texto

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon CloudWatch Concepts](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/cloudwatch_concepts.html)
- [CloudWatch Agent](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Install-CloudWatch-Agent.html)
- [CloudWatch Logs Concepts](https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/CloudWatchLogsConcepts.html)
- [CloudWatch Alarms](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/AlarmThatSendsEmail.html)
- [CloudWatch Dashboards](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Dashboards.html)
- [CloudWatch Logs Insights](https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/AnalyzingLogData.html)

### Practice Questions - CloudWatch

**Question 1:**
A company wants to monitor memory utilization and disk space usage on their EC2 instances. Standard CloudWatch metrics do not include this data. What should they do?

A) Enable Detailed Monitoring on the EC2 instances
B) Install the CloudWatch Agent on the instances to publish custom metrics
C) Use CloudWatch Logs Insights to extract memory data
D) Enable Enhanced Monitoring on the instances

**Answer: B**
The CloudWatch Agent must be installed on EC2 instances to collect OS-level metrics like memory and disk usage. Detailed Monitoring only increases the frequency of standard metrics (CPU, network) to 1 minute but doesn't add new metrics.

---

**Question 2:**
A company needs to count the number of HTTP 500 errors in their application logs stored in CloudWatch Logs and trigger an alarm when the error rate exceeds a threshold. Which CloudWatch feature should they use?

A) CloudWatch Logs Insights with scheduled queries
B) CloudWatch Metric Filters to extract a metric, then create a CloudWatch Alarm
C) CloudWatch Subscription Filters to Lambda
D) CloudWatch Anomaly Detection

**Answer: B**
Metric Filters parse log data and create custom CloudWatch metrics (e.g., count of 500 errors). You can then create a CloudWatch Alarm on that metric to trigger notifications or actions when the threshold is breached.

---

**Question 3:**
A DevOps team manages applications across three AWS Regions and wants a single dashboard showing key metrics from all Regions. Which CloudWatch feature supports this?

A) CloudWatch Logs aggregation
B) Cross-Region CloudWatch Dashboards
C) CloudWatch Metric Streams
D) CloudWatch Synthetics

**Answer: B**
CloudWatch Dashboards support cross-Region widgets, allowing you to display metrics from multiple Regions in a single dashboard. You can also create cross-account dashboards for multi-account visibility.

---

**Question 4:**
An application team wants to reduce alarm noise. They have separate alarms for CPU, memory, and network utilization. They only want to be notified when at least two of the three metrics are in alarm state simultaneously. Which feature should they use?

A) CloudWatch Metric Math
B) CloudWatch Composite Alarms
C) CloudWatch Anomaly Detection
D) Multiple SNS topics with filtering

**Answer: B**
Composite Alarms combine multiple alarms using AND/OR logic. In this case, a composite alarm with OR logic for any two of the three child alarms would reduce noise by only alerting when multiple indicators show issues.

---

**Question 5:**
A company sends custom metrics with 1-second resolution using PutMetricData. They want to set up an alarm that evaluates every 10 seconds. Is this possible?

A) Yes, high-resolution alarms can evaluate at 10-second periods
B) No, the minimum alarm evaluation period is 60 seconds regardless of metric resolution
C) Yes, but only with Detailed Monitoring enabled
D) No, custom metrics cannot use periods less than 60 seconds

**Answer: A**
High-resolution custom metrics (1-second resolution) support alarm periods of 10 seconds, 30 seconds, or multiples of 60 seconds. This enables near-real-time alerting for critical metrics.

---

**Question 6:**
A company needs to stream CloudWatch Logs in real-time to an Amazon OpenSearch Service cluster for analysis. Which feature should they use?

A) CloudWatch Logs Insights
B) CloudWatch Subscription Filters with Amazon Kinesis Data Firehose
C) CloudWatch Metric Filters
D) CloudWatch Log export to S3

**Answer: B**
Subscription Filters stream log data in near real-time to destinations including Kinesis Data Firehose (which can deliver to OpenSearch), Lambda, and Kinesis Data Streams. S3 export is near-real-time but not suitable for real-time streaming to OpenSearch.

---

**Question 7:**
An EC2 instance has Detailed Monitoring enabled. What is the metric collection interval?

A) 5 minutes
B) 1 minute
C) 30 seconds
D) 10 seconds

**Answer: B**
Detailed Monitoring for EC2 provides metrics at 1-minute intervals instead of the default 5-minute intervals with Basic Monitoring. This is useful for Auto Scaling or when finer-grained monitoring is needed.

---

**Question 8:**
A company wants to receive an alarm notification when an EC2 instance's CPU utilization exceeds 80% for 3 consecutive 5-minute periods. How should they configure the alarm?

A) Period: 300 seconds, Evaluation Periods: 3, Datapoints to Alarm: 3
B) Period: 900 seconds, Evaluation Periods: 1, Datapoints to Alarm: 1
C) Period: 300 seconds, Evaluation Periods: 3, Datapoints to Alarm: 1
D) Period: 60 seconds, Evaluation Periods: 15, Datapoints to Alarm: 15

**Answer: A**
Period of 300 seconds (5 minutes), with 3 Evaluation Periods and 3 Datapoints to Alarm means all 3 consecutive periods must be in breach. This matches "3 consecutive 5-minute periods exceeding 80%."

---

**Question 9:**
A company stores application logs in CloudWatch Logs with a default retention of "never expire." They want to reduce costs by moving logs older than 30 days to cheaper storage. What should they do?

A) Set CloudWatch Logs retention to 30 days and export logs to S3 before expiry
B) CloudWatch Logs automatically tiers old logs to cheaper storage
C) Use S3 Lifecycle policies on CloudWatch Logs
D) Move all logs to Kinesis Data Firehose instead

**Answer: A**
Set the log group retention policy to 30 days. Before logs expire, create an export task to S3 (or use Subscription Filters to stream to S3 via Firehose in real time). S3 with lifecycle policies to Glacier provides cheaper long-term storage.

---

**Question 10:**
A company wants to detect unusual patterns in their CloudWatch metrics without manually setting static thresholds. Which feature should they use?

A) CloudWatch Composite Alarms
B) CloudWatch Anomaly Detection
C) CloudWatch Metric Math
D) CloudWatch Contributor Insights

**Answer: B**
CloudWatch Anomaly Detection uses machine learning to analyze metric history and create a model of expected values. It generates an anomaly detection band, and alarms can be set to trigger when metrics fall outside the expected range.

---

## 2. CloudTrail

### Funcao
- Registra **todas as chamadas de API** feitas na conta AWS
- Governanca, compliance, auditoria operacional e de risco

### Tipos de Eventos

| Tipo | Descricao | Exemplos |
|------|-----------|---------|
| **Management Events** | Operacoes de gerenciamento | CreateBucket, RunInstances, CreateUser |
| **Data Events** | Operacoes em recursos | GetObject, PutObject, Invoke Lambda |
| **Insights Events** | Atividade incomum detectada | Burst de API calls, erros incomuns |

### Configuracao
- **Trail** - configuracao que entrega eventos para S3 (e opcionalmente CloudWatch Logs)
- **Multi-region trail** - captura eventos de todas as regioes (recomendado)
- **Organization trail** - captura eventos de todas as contas da organizacao
- **Log file integrity validation** - detecta se logs foram alterados (hash digest)

### Retencao
- **Event History** - 90 dias gratis (somente management events)
- **Trail para S3** - retencao ilimitada
- **CloudTrail Lake** - data lake gerenciado para consultas SQL

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS CloudTrail Overview](https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html)
- [CloudTrail Concepts](https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-concepts.html)
- [Management Events vs Data Events](https://docs.aws.amazon.com/awscloudtrail/latest/userguide/logging-management-events-with-cloudtrail.html)
- [CloudTrail Log File Integrity](https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-log-file-validation-intro.html)
- [CloudTrail Lake](https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-lake.html)

### Practice Questions - CloudTrail

**Question 1:**
A security team needs to investigate who deleted an S3 bucket last week. Which service should they use?

A) AWS Config
B) Amazon CloudWatch Logs
C) AWS CloudTrail
D) Amazon GuardDuty

**Answer: C**
CloudTrail records all API calls including who performed them and when. The DeleteBucket API call would be logged as a management event in CloudTrail, showing who deleted the bucket and when.

---

**Question 2:**
A company needs to verify that CloudTrail log files have not been tampered with after delivery to S3. Which feature should they enable?

A) S3 Object Lock
B) CloudTrail Log File Integrity Validation
C) S3 Versioning
D) KMS encryption of log files

**Answer: B**
CloudTrail Log File Integrity Validation creates a hash digest file for each log delivery. This allows you to verify that log files have not been modified, deleted, or forged after delivery.

---

**Question 3:**
A company wants to log all S3 object-level operations (GetObject, PutObject, DeleteObject) across their organization. Which CloudTrail configuration is required?

A) Management events trail with organization trail enabled
B) Data events trail with S3 object-level logging enabled
C) CloudTrail Insights with S3 analysis
D) Default Event History with extended retention

**Answer: B**
S3 object-level operations are Data Events in CloudTrail (not Management Events). You must explicitly enable Data Events for S3 in your trail configuration, as they are not logged by default.

---

**Question 4:**
A company wants to detect unusual spikes in API call volume, such as a sudden burst of RunInstances calls. Which CloudTrail feature provides this automatically?

A) CloudTrail Event History analysis
B) CloudTrail Insights
C) CloudWatch Logs with metric filters
D) GuardDuty API monitoring

**Answer: B**
CloudTrail Insights automatically analyzes management event patterns and detects unusual API activity, such as spikes in call volume or error rates, generating Insights events for investigation.

---

**Question 5:**
A company has a multi-region, multi-account AWS environment. They need all CloudTrail logs centralized in a single S3 bucket in the security account. Which combination should they use?

A) Individual trails in each account pointing to the central bucket
B) Organization trail with a centralized S3 bucket in the management account
C) CloudTrail Lake with cross-account federation
D) CloudWatch Logs with cross-account subscriptions

**Answer: B**
An Organization trail automatically captures events from all accounts in the AWS Organization and delivers them to a centralized S3 bucket. This is the simplest approach for centralized logging in multi-account environments.

---

**Question 6:**
A company needs to run SQL queries on CloudTrail events for forensic analysis spanning the last 6 months. They want a managed solution without setting up Athena. Which should they use?

A) CloudTrail Event History
B) CloudTrail Lake
C) CloudWatch Logs Insights
D) S3 Select on CloudTrail log files

**Answer: B**
CloudTrail Lake is a managed data lake that allows SQL-based queries on CloudTrail events with configurable retention. It eliminates the need to set up Athena, S3, and Glue for querying CloudTrail data.

---

**Question 7:**
A developer notices that CloudTrail Event History only shows the last 90 days of events and only management events. How can they retain events longer and include data events?

A) Increase the Event History retention period
B) Create a trail that delivers events to S3, enabling data events
C) Enable CloudTrail Insights for extended retention
D) Use CloudWatch Logs for longer retention

**Answer: B**
Event History has a fixed 90-day retention for management events only. Creating a trail delivers events to S3 for indefinite retention and allows enabling data events logging, which Event History does not include.

---

**Question 8:**
A company uses CloudTrail and wants to receive near-real-time alerts when specific API calls are made (e.g., someone calls DeleteTrail). Which integration should they use?

A) CloudTrail -> S3 -> Lambda (S3 event notification)
B) CloudTrail -> CloudWatch Logs -> Metric Filter -> CloudWatch Alarm
C) CloudTrail -> SNS direct notification
D) CloudTrail Event History polling

**Answer: B**
Configuring CloudTrail to deliver events to CloudWatch Logs, then creating a Metric Filter to match specific API calls (e.g., DeleteTrail), and setting a CloudWatch Alarm provides near-real-time alerting for critical API calls.

---

**Question 9:**
A security team wants to ensure that CloudTrail cannot be disabled by anyone except the security admin. Which control should they implement?

A) S3 bucket policy preventing trail deletion
B) SCP (Service Control Policy) denying cloudtrail:StopLogging and cloudtrail:DeleteTrail except for the security admin role
C) CloudTrail resource policy
D) IAM policy denying trail modifications

**Answer: B**
An SCP applied at the organization level can deny StopLogging and DeleteTrail actions for all principals except a specific security admin role. SCPs provide the strongest protection as they override IAM policies.

---

**Question 10:**
A company is using CloudTrail with an S3 bucket for log storage. They want to ensure the logs are encrypted and accessible only to the security team. Which combination provides the BEST security?

A) SSE-S3 encryption with IAM policies
B) SSE-KMS encryption with a CMK, S3 bucket policy restricting access, and enable log file integrity validation
C) SSE-C encryption with security team managing keys
D) S3 default encryption with public access blocked

**Answer: B**
SSE-KMS with a CMK provides encryption with auditable key usage. S3 bucket policy restricts who can access the logs. Log file integrity validation ensures logs haven't been tampered with. This combination provides defense in depth.

---

## 3. AWS Config (Configuration History and Change Management)

### Funcao
- Registra **configuracao atual e historico** de recursos AWS
- Avalia conformidade contra regras

### Componentes
- **Configuration Recorder** - grava snapshots de configuracao
- **Configuration Items** - registro de estado de um recurso em um ponto no tempo
- **Config Rules** - avalia conformidade
  - **Managed Rules** - 150+ regras pre-definidas
  - **Custom Rules** - Lambda functions ou Guard (linguagem declarativa)
- **Conformance Packs** - colecao de regras (ex: PCI-DSS, HIPAA)
- **Remediation** - acoes automaticas via SSM Automation Documents
  - Auto remediation (automatico quando non-compliant)
  - Manual remediation (aprovacao necessaria)

### Aggregator
- Visualizacao multi-conta e multi-regiao
- Util para organizacoes grandes
- Pode ser autorizado via AWS Organizations

### Config vs CloudTrail
- **CloudTrail** = QUEM fez O QUE e QUANDO (audit trail de API calls)
- **Config** = COMO o recurso ESTAVA configurado e SE mudou (configuration history)

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Config Overview](https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html)
- [Configuration Items](https://docs.aws.amazon.com/config/latest/developerguide/config-item-table.html)
- [Config Rules](https://docs.aws.amazon.com/config/latest/developerguide/evaluate-config.html)
- [Config vs CloudTrail](https://docs.aws.amazon.com/config/latest/developerguide/config-concepts.html)
- [Advanced Queries](https://docs.aws.amazon.com/config/latest/developerguide/querying-AWS-resources.html)

### Practice Questions - AWS Config

**Question 1:**
A company needs to ensure that all EC2 security groups do not have SSH (port 22) open to 0.0.0.0/0. If a security group is non-compliant, it should be automatically remediated. Which combination of services should they use?

A) CloudTrail + Lambda
B) AWS Config rule + SSM Automation remediation
C) GuardDuty + EventBridge + Lambda
D) Trusted Advisor + SNS

**Answer: B**
AWS Config can evaluate security groups against a managed rule (restricted-ssh). When non-compliant, it triggers automatic remediation via SSM Automation to remove the offending rule.

---

**Question 2:**
A company needs to answer the question: "What did the security group configuration look like last Tuesday at 3 PM?" Which service provides this capability?

A) CloudTrail
B) AWS Config Configuration Timeline
C) VPC Flow Logs
D) CloudWatch Logs

**Answer: B**
AWS Config maintains a Configuration Timeline with Configuration Items that capture resource state at specific points in time. This allows you to see the exact configuration of any recorded resource at any historical point.

---

**Question 3:**
A company wants to understand the difference between CloudTrail and Config for security investigations. Which statement is correct?

A) Both services provide the same information in different formats
B) CloudTrail shows WHO made changes and WHEN; Config shows WHAT the resource looked like before and after the change
C) Config shows who made API calls; CloudTrail shows configuration history
D) CloudTrail is for monitoring; Config is for logging

**Answer: B**
CloudTrail records API calls (who, what action, when). Config records configuration state and changes (how resources were configured, what changed). Together they provide a complete audit trail.

---

**Question 4:**
A company creates a custom Config rule using Guard (declarative language) instead of Lambda. What is the advantage of this approach?

A) Guard rules are faster to evaluate
B) Guard rules do not require managing Lambda function code, reducing operational overhead
C) Guard rules support more resource types than Lambda
D) Guard rules can remediate non-compliance automatically

**Answer: B**
AWS Config Guard rules use a declarative policy-as-code language that eliminates the need to write and maintain Lambda function code. This reduces operational overhead while providing the same evaluation capability.

---

**Question 5:**
A security engineer needs to find all S3 buckets across the organization that do not have server-side encryption enabled. They need this information quickly without writing custom queries. Which approach is BEST?

A) Use CloudTrail to search for PutBucketEncryption calls
B) Use AWS Config advanced queries with the resource type filter
C) Check each bucket manually in the S3 console
D) Use Trusted Advisor security checks

**Answer: B**
AWS Config advanced queries allow SQL-like queries across all recorded resources. You can quickly query for S3 buckets without specific encryption configurations across all accounts and Regions.

---

**Question 6:**
A company uses AWS Config and notices that changes made through the console are detected, but changes made through the CLI are not. What is the MOST likely cause?

A) Config only monitors console actions
B) The Configuration Recorder is not recording the affected resource types
C) CLI changes are not supported by Config
D) CloudTrail is not enabled to capture CLI events

**Answer: B**
AWS Config records configuration changes regardless of how they are made (console, CLI, SDK, API). If changes are not detected, the Configuration Recorder likely isn't configured to record those resource types.

---

**Question 7:**
A company wants to enforce that all RDS instances must have Multi-AZ enabled. If someone creates a single-AZ RDS instance, it should be automatically converted to Multi-AZ. Which Config feature supports this?

A) Config rule with manual remediation only
B) Config rule with auto-remediation using SSM Automation
C) Config proactive evaluation
D) Config Conformance Pack

**Answer: B**
Auto-remediation in Config automatically triggers SSM Automation to fix non-compliant resources. An SSM Automation document can modify the RDS instance to enable Multi-AZ when Config detects non-compliance.

---

**Question 8:**
A company has 100 AWS accounts and needs to see Config compliance status across all accounts on a single page. Which feature should they use?

A) Security Hub dashboard
B) AWS Config Aggregator
C) CloudWatch cross-account dashboard
D) AWS Organizations console

**Answer: B**
AWS Config Aggregator collects compliance data from multiple accounts and Regions into a single aggregator account, providing a centralized view of compliance status across the organization.

---

**Question 9:**
A company receives a Config notification that a resource has become non-compliant. They want to understand the specific configuration change that caused the non-compliance. Which Config feature provides this detail?

A) Config rule evaluation result
B) Configuration Item showing the before and after configuration
C) Config remediation log
D) CloudTrail event for the change

**Answer: B**
Configuration Items capture the complete configuration of a resource at a point in time. By comparing the Configuration Item before and after the change, you can identify the exact configuration change that caused non-compliance.

---

**Question 10:**
A company wants to ensure that Config itself cannot be turned off in any account within their AWS Organization. Which control mechanism should they use?

A) IAM policy denying Config stop actions
B) SCP denying config:StopConfigurationRecorder and config:DeleteConfigurationRecorder
C) Config rule monitoring Config status
D) CloudWatch alarm on Config status changes

**Answer: B**
An SCP applied at the organization level can deny StopConfigurationRecorder and DeleteConfigurationRecorder actions, preventing anyone (including account administrators) from disabling Config in member accounts.

---

## 4. Systems Manager

### Session Manager
- Acesso shell a EC2 **sem SSH, sem bastion host, sem portas abertas**
- Logging de sessoes para S3/CloudWatch
- Controle de acesso via IAM
- Requer SSM Agent (pre-instalado na maioria das AMIs)

### Run Command
- Executa comandos remotamente em instancias EC2 (ou on-premises)
- Sem necessidade de SSH
- Controle via IAM, resultados em S3/CloudWatch

### Patch Manager
- Automatiza patching de OS e aplicacoes
- **Patch Baselines** - define quais patches aplicar
- **Maintenance Windows** - agenda para patching
- Suporta EC2 e servidores on-premises

### Parameter Store
- Armazenamento hierarquico de configuracoes e segredos
- **Standard** - gratuito, ate 10.000 parametros, 4 KB
- **Advanced** - pago, ate 100.000 parametros, 8 KB, policies de expiracao
- Tipos: String, StringList, **SecureString** (criptografado com KMS)
- Suporta versionamento e hierarquia (ex: /prod/db/password)

### Automation
- Documentos (runbooks) para automatizar tarefas operacionais
- Ex: criar AMI, reiniciar instancias, remediar Config findings
- Pode ser executado manualmente, agendado ou via EventBridge

### State Manager
- Mantem instancias em estado desejado (ex: antivirus instalado, portas fechadas)
- Usa Associations (documentos SSM aplicados a instancias)

### Inventory
- Coleta metadados de instancias (software instalado, configuracoes de rede, etc.)
- Centraliza informacoes de inventario

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Systems Manager Overview](https://docs.aws.amazon.com/systems-manager/latest/userguide/what-is-systems-manager.html)
- [Session Manager](https://docs.aws.amazon.com/systems-manager/latest/userguide/session-manager.html)
- [Run Command](https://docs.aws.amazon.com/systems-manager/latest/userguide/execute-remote-commands.html)
- [Patch Manager](https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-patch.html)
- [SSM Parameter Store](https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-parameter-store.html)
- [SSM Automation](https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-automation.html)

### Practice Questions - Systems Manager

**Question 1:**
A company needs to securely connect to EC2 instances in a private subnet for administration. They want to avoid managing bastion hosts and opening SSH ports. Which solution should they use?

A) AWS Client VPN
B) EC2 Instance Connect
C) Systems Manager Session Manager
D) SSH with key pairs through a NAT Gateway

**Answer: C**
SSM Session Manager provides secure shell access to EC2 instances without SSH, bastion hosts, or open inbound ports. It uses IAM for access control and logs sessions for auditing.

---

**Question 2:**
A DevOps team needs to automate patching of 500 EC2 instances running different operating systems. Patches should be applied during maintenance windows with proper approval. Which SSM feature should they use?

A) SSM Run Command
B) SSM Patch Manager with Maintenance Windows
C) SSM State Manager
D) SSM Automation

**Answer: B**
SSM Patch Manager automates OS patching with configurable patch baselines (what to patch) and Maintenance Windows (when to patch). It supports multiple operating systems and large fleets.

---

**Question 3:**
A company wants to store application configuration values that change between environments (dev, staging, prod) and some values contain sensitive information like database passwords. Which SSM feature should they use?

A) SSM Run Command
B) SSM Parameter Store with SecureString type
C) SSM Automation
D) SSM Inventory

**Answer: B**
SSM Parameter Store supports hierarchical storage (e.g., /prod/db/password, /dev/db/password) with SecureString type that encrypts sensitive values using KMS. It's ideal for environment-specific configuration management.

---

**Question 4:**
An EC2 instance in a private subnet cannot be reached by SSM Session Manager. The instance has the SSM Agent installed and an IAM instance profile with the AmazonSSMManagedInstanceCore policy. What is the MOST likely cause?

A) The security group is blocking inbound SSH traffic
B) The instance does not have a route to the SSM endpoints (missing VPC endpoint or NAT Gateway)
C) The SSM Agent is not the latest version
D) Session Manager requires port 22 to be open

**Answer: B**
SSM requires network connectivity to the SSM service endpoints. In a private subnet without internet access (no NAT Gateway), VPC endpoints for SSM (ssm, ssmmessages, ec2messages) must be configured.

---

**Question 5:**
A company needs to run a shell script on 200 EC2 instances simultaneously to collect diagnostic information. They want results stored in S3. Which SSM feature is MOST appropriate?

A) SSM Session Manager (connect to each instance)
B) SSM Run Command
C) SSM Automation
D) SSM State Manager

**Answer: B**
SSM Run Command allows executing commands (scripts, shell commands) on multiple instances simultaneously without SSH. Results can be directed to S3 or CloudWatch Logs.

---

**Question 6:**
A company wants to ensure that all EC2 instances always have a specific antivirus agent installed and running. If the agent is removed or stopped, it should be automatically reinstalled. Which SSM feature should they use?

A) SSM Run Command (scheduled)
B) SSM State Manager with associations
C) SSM Patch Manager
D) SSM Inventory

**Answer: B**
SSM State Manager maintains instances in a desired state using associations. An association defines a document (script) and schedule. If an instance drifts from the desired state (e.g., agent removed), State Manager re-applies the configuration.

---

**Question 7:**
A company needs to create a golden AMI from a running EC2 instance, including stopping the instance, creating the AMI, and restarting it. They want this process automated and repeatable. Which SSM feature should they use?

A) SSM Run Command
B) SSM Automation with a runbook
C) SSM State Manager
D) SSM Patch Manager

**Answer: B**
SSM Automation runbooks define multi-step workflows (stop instance, create AMI, start instance) that can be executed on demand or scheduled. AWS provides pre-built runbooks like AWS-CreateImage.

---

**Question 8:**
A company manages both AWS EC2 instances and on-premises servers. They want a single inventory of all installed software across both environments. Which SSM feature provides this?

A) SSM Run Command with custom scripts
B) SSM Inventory
C) AWS Config
D) SSM Parameter Store

**Answer: B**
SSM Inventory collects metadata about managed instances (both EC2 and on-premises with SSM Agent) including installed applications, OS details, network configuration, and more. It provides a centralized view across hybrid environments.

---

**Question 9:**
A company is using Session Manager for EC2 access. The security team wants to log all commands executed during sessions for compliance auditing. Where can Session Manager logs be stored? (Select TWO.)

A) AWS CloudTrail
B) Amazon S3
C) Amazon CloudWatch Logs
D) Amazon DynamoDB
E) AWS Config

**Answer: B, C**
Session Manager can log session data (including commands executed) to both S3 and CloudWatch Logs. This provides compliance auditing capability for all interactive sessions.

---

**Question 10:**
A company wants to run an SSM Automation document every time AWS Config detects a non-compliant resource. Which integration enables this?

A) Config auto-remediation with SSM Automation
B) EventBridge rule triggered by Config compliance change
C) CloudWatch alarm on Config metrics
D) Both A and B are valid approaches

**Answer: D**
AWS Config natively supports auto-remediation using SSM Automation documents. Additionally, Config compliance changes generate EventBridge events, which can trigger SSM Automation. Both approaches are valid.

---

## 5. Trusted Advisor

### Categorias

| Categoria | Exemplos de Verificacoes |
|-----------|------------------------|
| **Cost Optimization** | Instancias ociosas, EBS nao anexados, RIs subutilizados |
| **Performance** | EC2 com alta utilizacao, CloudFront config |
| **Security** | Portas abertas, MFA no root, S3 bucket permissions |
| **Fault Tolerance** | Multi-AZ em RDS, ASG em multiplas AZs |
| **Service Limits** | Verificacao de limites de servico (quotas) |

### Niveis de Suporte

| Plano | Checks Disponiveis |
|-------|-------------------|
| **Basic/Developer** | 7 checks core (S3, SG, IAM, EBS, RDS, Service Limits, MFA) |
| **Business/Enterprise** | Todos os checks + API access + CloudWatch integration |

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Trusted Advisor Overview](https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html)
- [Trusted Advisor Check Reference](https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor-check-reference.html)
- [Trusted Advisor and CloudWatch](https://docs.aws.amazon.com/awssupport/latest/user/cloudwatch-ta.html)
- [AWS Support Plans](https://aws.amazon.com/premiumsupport/plans/)

### Practice Questions - Trusted Advisor

**Question 1:**
A company wants to receive recommendations for cost savings, including identifying idle EC2 instances and underutilized EBS volumes. They have a Business Support plan. Which service provides this?

A) AWS Cost Explorer
B) AWS Budgets
C) AWS Trusted Advisor
D) AWS Compute Optimizer

**Answer: C**
Trusted Advisor provides recommendations across five categories including Cost Optimization. With Business/Enterprise Support, all checks are available including idle EC2 instances and underutilized EBS volumes.

---

**Question 2:**
A startup with a Basic Support plan wants to use Trusted Advisor. Which checks are available to them?

A) All Trusted Advisor checks
B) Only cost optimization checks
C) Core checks including S3 bucket permissions, security groups, IAM use, MFA on root, EBS snapshots, RDS snapshots, and service limits
D) No checks are available on Basic Support

**Answer: C**
Basic and Developer Support plans include 7 core Trusted Advisor checks covering fundamental security and service limit areas. Full checks require Business or Enterprise Support.

---

**Question 3:**
A company with Enterprise Support wants to automatically refresh Trusted Advisor checks and receive alerts when new recommendations appear. Which integration should they set up?

A) Trusted Advisor -> S3 for reports
B) Trusted Advisor -> CloudWatch metrics and alarms
C) Trusted Advisor -> EventBridge for custom automation
D) Both B and C are valid

**Answer: D**
With Business/Enterprise Support, Trusted Advisor integrates with CloudWatch (metrics and alarms for check status) and EventBridge (for event-driven automation). Both can be used for monitoring and alerting.

---

**Question 4:**
A company's Trusted Advisor dashboard shows a red flag for "Security Groups - Unrestricted Access" and a yellow flag for "Amazon EBS Snapshots." What do these colors indicate?

A) Red = investigation recommended, Yellow = action recommended
B) Red = action recommended (error/risk), Yellow = investigation recommended (warning)
C) Red = critical, Yellow = informational
D) Red = non-compliant, Yellow = compliant with issues

**Answer: B**
Trusted Advisor uses a traffic light system: Red (action recommended - immediate attention needed), Yellow (investigation recommended - potential issue), and Green (no issues detected).

---

**Question 5:**
A company is approaching the limit for the number of VPCs in a Region. Which Trusted Advisor check category would flag this?

A) Cost Optimization
B) Performance
C) Security
D) Service Limits

**Answer: D**
The Service Limits category checks whether you are approaching AWS service quotas (limits), including VPCs per Region, Elastic IPs, and other resource limits. This helps avoid provisioning failures.

---

**Question 6:**
A company wants to programmatically retrieve Trusted Advisor check results to include in their custom reporting dashboard. Which is required?

A) Basic Support plan and AWS CLI
B) Business or Enterprise Support plan with AWS Support API access
C) Developer Support plan with SDK access
D) Any support plan with CloudWatch API

**Answer: B**
Programmatic access to Trusted Advisor via the AWS Support API requires Business or Enterprise Support. Basic and Developer plans only provide console access to the 7 core checks.

---

**Question 7:**
A solutions architect needs to identify EC2 instances that are consistently underutilized (low CPU and network). Trusted Advisor flags them as potential cost savings. Which Trusted Advisor category provides this?

A) Performance
B) Cost Optimization
C) Fault Tolerance
D) Security

**Answer: B**
The Cost Optimization category includes checks for underutilized EC2 instances (low CPU, network utilization) and recommends right-sizing or termination to reduce costs.

---

**Question 8:**
A company wants both Trusted Advisor recommendations AND detailed right-sizing recommendations for EC2 instances. Which combination of services should they use?

A) Trusted Advisor only
B) Trusted Advisor for broad recommendations, AWS Compute Optimizer for detailed EC2/Lambda right-sizing
C) AWS Cost Explorer only
D) Compute Optimizer only

**Answer: B**
Trusted Advisor provides broad recommendations across five categories. AWS Compute Optimizer provides more detailed, ML-based right-sizing recommendations specifically for EC2, Lambda, EBS, and ECS. Used together, they provide comprehensive optimization.

---

**Question 9:**
A company enabled Trusted Advisor and sees that their root account does not have MFA enabled. Which Trusted Advisor check category flagged this?

A) Cost Optimization
B) Fault Tolerance
C) Security
D) Service Limits

**Answer: C**
The Security category includes checks for MFA on root account, open security group ports, S3 bucket permissions, and IAM configuration. Root account MFA is one of the 7 core checks available to all support plans.

---

**Question 10:**
A company with Business Support wants to automate the response to Trusted Advisor findings. When Trusted Advisor detects an unattached EBS volume, they want to automatically delete it after 7 days. Which architecture should they use?

A) Trusted Advisor -> SNS -> Lambda
B) Trusted Advisor -> EventBridge -> Step Functions (wait 7 days) -> Lambda (delete volume)
C) Trusted Advisor -> CloudWatch Alarm -> Auto Scaling action
D) Manual review of Trusted Advisor dashboard weekly

**Answer: B**
EventBridge can capture Trusted Advisor check status changes. Step Functions can implement the 7-day wait period, then invoke Lambda to delete the unattached volume. This provides a fully automated workflow with a grace period.

---

## 6. EventBridge

### Conceitos
- Servico de **event bus** serverless
- Evolucao do CloudWatch Events

### Event Buses
- **Default Event Bus** - eventos de servicos AWS
- **Custom Event Bus** - eventos da sua aplicacao
- **Partner Event Bus** - eventos de SaaS parceiros (Datadog, PagerDuty, etc.)

### Componentes
- **Rules** - matcham eventos com padroes (event patterns) ou agendamento (cron/rate)
- **Targets** - destino dos eventos (Lambda, SQS, SNS, Step Functions, ECS, etc.)
- **Schema Registry** - descobre e armazena schemas de eventos
- **Pipes** - point-to-point integration com filtragem e transformacao

### Event Pattern (exemplo)
```json
{
  "source": ["aws.ec2"],
  "detail-type": ["EC2 Instance State-change Notification"],
  "detail": {
    "state": ["terminated"]
  }
}
```

### Scheduling
- **Cron expressions** - `cron(0 12 * * ? *)` (meio-dia UTC diariamente)
- **Rate expressions** - `rate(5 minutes)`

### Casos de Uso
- Reagir a mudancas de estado de recursos (EC2 terminated -> notificar)
- Automatizar respostas a findings de seguranca (GuardDuty -> Lambda)
- Agendar tarefas (backup, cleanup)
- Integrar com servicos SaaS

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon EventBridge Overview](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html)
- [EventBridge Event Buses](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-event-bus.html)
- [EventBridge Rules](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rules.html)
- [EventBridge Event Patterns](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-event-patterns.html)
- [EventBridge Pipes](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-pipes.html)
- [EventBridge Scheduler](https://docs.aws.amazon.com/scheduler/latest/UserGuide/what-is-scheduler.html)

### Practice Questions - EventBridge

**Question 1:**
An application team wants to automatically trigger a Lambda function whenever an EC2 instance changes state to "terminated." Which service should they use?

A) CloudWatch Alarms
B) CloudTrail with SNS
C) Amazon EventBridge
D) AWS Config

**Answer: C**
EventBridge (formerly CloudWatch Events) can match EC2 instance state change events with rules and trigger targets like Lambda. This is the standard pattern for event-driven automation.

---

**Question 2:**
A company uses a SaaS monitoring tool (Datadog) and wants to receive events from Datadog in their AWS environment to trigger automated workflows. Which EventBridge feature supports this?

A) Default Event Bus
B) Custom Event Bus
C) Partner Event Bus
D) EventBridge Pipes

**Answer: C**
Partner Event Buses receive events from SaaS partners like Datadog, PagerDuty, Zendesk, and others. This allows integrating third-party events into AWS event-driven architectures.

---

**Question 3:**
A company needs to run a cleanup Lambda function every day at midnight UTC. Which EventBridge feature should they use?

A) Event pattern rule
B) Scheduled rule with cron expression
C) EventBridge Pipes
D) EventBridge Schema Registry

**Answer: B**
EventBridge scheduled rules support cron expressions (e.g., `cron(0 0 * * ? *)` for midnight UTC daily) and rate expressions. This is the standard way to schedule periodic tasks in AWS.

---

**Question 4:**
A company's application publishes custom events for order processing (order_created, order_shipped, order_delivered). They want other microservices to react to these events. Which EventBridge feature should they use?

A) Default Event Bus
B) Custom Event Bus with event pattern rules
C) Partner Event Bus
D) SNS topics

**Answer: B**
Custom Event Buses are designed for application-generated events. Microservices can publish events to a custom bus, and EventBridge rules can route events to appropriate targets based on event patterns.

---

**Question 5:**
A company has an EventBridge rule that matches GuardDuty findings with HIGH severity and triggers a Lambda function for remediation. The rule is not matching any events. What should they verify?

A) GuardDuty findings are sent to CloudWatch, not EventBridge
B) The event pattern matches the correct structure of GuardDuty finding events on the default event bus
C) GuardDuty requires a custom event bus
D) EventBridge cannot receive GuardDuty events

**Answer: B**
GuardDuty sends findings to the default EventBridge bus. The event pattern must match the exact structure of GuardDuty events (source: "aws.guardduty", detail-type: "GuardDuty Finding", with severity in the detail). A mismatch in the pattern structure is a common issue.

---

**Question 6:**
A company wants to send events from one AWS account's event bus to another account's event bus. How should they configure this?

A) EventBridge does not support cross-account event routing
B) Configure a resource policy on the target event bus to allow the source account, and create a rule in the source account with the target event bus as the target
C) Use SNS for cross-account event delivery instead
D) Replicate the event bus across accounts using CloudFormation

**Answer: B**
EventBridge supports cross-account event delivery. The target account's event bus needs a resource policy allowing PutEvents from the source account. The source account creates a rule targeting the cross-account event bus.

---

**Question 7:**
A company needs point-to-point integration between an SQS queue (source) and a Step Functions workflow (target), with filtering and transformation. Which EventBridge feature is MOST appropriate?

A) EventBridge Rules
B) EventBridge Pipes
C) EventBridge Scheduler
D) Custom Event Bus

**Answer: B**
EventBridge Pipes provide point-to-point integration between a source and target with optional filtering, enrichment, and transformation. Pipes support SQS, Kinesis, DynamoDB Streams, and Kafka as sources.

---

**Question 8:**
A development team wants to discover the structure of events flowing through their EventBridge bus to write correct event pattern rules. Which feature helps them?

A) CloudTrail event logging
B) EventBridge Schema Registry
C) EventBridge Archive and Replay
D) CloudWatch Logs

**Answer: B**
EventBridge Schema Registry automatically discovers and stores event schemas, showing the structure and content types of events. Developers can browse schemas to understand event formats and generate code bindings.

---

**Question 9:**
A company wants to replay past events for testing and debugging purposes. They need to capture all events from the last 30 days and replay specific events to a new target. Which EventBridge feature supports this?

A) EventBridge Pipes
B) EventBridge Archive and Replay
C) EventBridge Schema Registry
D) CloudTrail event playback

**Answer: B**
EventBridge Archive captures events based on rules and stores them. You can replay archived events to the same or different event bus, which is useful for testing, debugging, and disaster recovery.

---

**Question 10:**
A company is migrating from CloudWatch Events to EventBridge. What is the relationship between these services?

A) They are completely separate services
B) EventBridge is the evolution of CloudWatch Events; existing CloudWatch Events rules automatically appear in EventBridge
C) CloudWatch Events must be manually migrated to EventBridge
D) EventBridge replaces CloudWatch Events and old rules stop working

**Answer: B**
EventBridge is built on and extends CloudWatch Events. Existing CloudWatch Events rules appear in the EventBridge console. EventBridge adds features like custom event buses, partner integrations, schema registry, and pipes.

---

## 7. AWS X-Ray

### Funcao
- **Distributed tracing** para debugging e analise de performance
- Visualiza fluxo de requests entre servicos

### Conceitos
- **Segments** - dados sobre trabalho feito por um servico
- **Subsegments** - detalhamento de chamadas externas (DB, HTTP)
- **Traces** - colecao de segments para um unico request
- **Service Map** - visualizacao grafica da arquitetura e latencia
- **Annotations** - key-value pairs indexados (para filtrar traces)
- **Metadata** - dados adicionais nao indexados

### Sampling Rules
- Controla quantos requests sao rastreados
- **Reservoir** - requests fixos por segundo
- **Rate** - porcentagem de requests adicionais

### Integracoes
- Lambda, ECS, EC2, Elastic Beanstalk, API Gateway, ALB
- Requer X-Ray SDK na aplicacao ou X-Ray daemon

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS X-Ray Overview](https://docs.aws.amazon.com/xray/latest/devguide/aws-xray.html)
- [X-Ray Concepts](https://docs.aws.amazon.com/xray/latest/devguide/xray-concepts.html)
- [X-Ray Sampling Rules](https://docs.aws.amazon.com/xray/latest/devguide/xray-console-sampling.html)
- [X-Ray SDK](https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk.html)
- [X-Ray Service Map](https://docs.aws.amazon.com/xray/latest/devguide/xray-console-servicemap.html)

### Practice Questions - AWS X-Ray

**Question 1:**
A company uses microservices architecture and is experiencing high latency in their API responses. They need to identify which downstream service is causing the bottleneck. Which service should they use?

A) CloudWatch Metrics
B) CloudWatch Logs Insights
C) AWS X-Ray
D) AWS CloudTrail

**Answer: C**
AWS X-Ray provides distributed tracing across microservices, showing a service map with latency data for each component. This makes it easy to identify which service is causing the bottleneck.

---

**Question 2:**
A developer wants to add custom data to X-Ray traces so they can filter and search traces by customer ID. Which X-Ray feature should they use?

A) Metadata
B) Annotations
C) Subsegments
D) Sampling rules

**Answer: B**
Annotations are key-value pairs that are indexed and searchable. They allow filtering traces by custom criteria (like customer ID). Metadata is not indexed and cannot be used for filtering.

---

**Question 3:**
A company runs a serverless application using API Gateway and Lambda. They want to enable X-Ray tracing. What do they need to do?

A) Install the X-Ray daemon on each Lambda function
B) Enable active tracing on API Gateway and Lambda function configuration
C) Deploy X-Ray as a separate Lambda layer only
D) X-Ray does not support serverless applications

**Answer: B**
For API Gateway, enable X-Ray tracing in the stage settings. For Lambda, enable active tracing in the function configuration. Lambda automatically runs the X-Ray daemon, so no manual installation is needed.

---

**Question 4:**
A company is concerned about the cost of X-Ray tracing in production, where they process millions of requests per day. How can they control the volume of traces collected?

A) Disable X-Ray during peak hours
B) Configure X-Ray sampling rules to trace a percentage of requests
C) X-Ray automatically samples all requests at no cost
D) Use CloudWatch instead of X-Ray for production

**Answer: B**
X-Ray sampling rules control the percentage of requests traced. The default rule traces the first request each second (reservoir) plus 5% of additional requests (rate). Custom rules can be configured to adjust this.

---

**Question 5:**
A developer is analyzing an X-Ray service map and notices that one downstream DynamoDB call has high latency. They want to see the detailed timing breakdown of that specific call. Which X-Ray concept provides this detail?

A) Segments
B) Subsegments
C) Annotations
D) Traces

**Answer: B**
Subsegments provide detailed timing and information about downstream calls (DynamoDB, HTTP, SQL). They show the exact latency and any errors for individual external service calls within a segment.

---

**Question 6:**
A company has microservices running on ECS (Fargate). How should they configure X-Ray for these services?

A) Install the X-Ray daemon as a sidecar container in each task definition
B) Enable X-Ray in the ECS cluster settings
C) X-Ray is not supported with Fargate
D) Install the X-Ray daemon on the underlying EC2 instances

**Answer: A**
For ECS on Fargate, the X-Ray daemon runs as a sidecar container in the task definition. Since Fargate is serverless, you cannot install the daemon on the host. The application container sends trace data to the sidecar daemon.

---

**Question 7:**
A company wants to understand the end-to-end request flow through their architecture: API Gateway -> Lambda -> DynamoDB -> SNS. Which X-Ray feature provides this visualization?

A) X-Ray Trace Timeline
B) X-Ray Service Map
C) X-Ray Analytics
D) X-Ray Groups

**Answer: B**
The X-Ray Service Map provides a visual representation of the request flow through services, showing connections, latency, error rates, and request counts between each service in the architecture.

---

**Question 8:**
A company is using X-Ray and wants to create a view that shows only traces with errors from a specific microservice. Which X-Ray features should they use together?

A) Sampling rules and metadata
B) Groups with filter expressions
C) Service map filtering
D) Annotations only

**Answer: B**
X-Ray Groups allow you to define filter expressions to create collections of traces matching specific criteria (e.g., service name and error status). Groups can also be used with CloudWatch alarms for alerting on error patterns.

---

**Question 9:**
A company is tracing requests through their application and notices that trace data is incomplete - some services appear in the service map but show no trace data. What is the MOST likely cause?

A) X-Ray has reached its trace limit
B) The missing services do not have the X-Ray SDK integrated or the X-Ray daemon running
C) X-Ray sampling rules are filtering out those services
D) The services are in a different Region

**Answer: B**
Each service in the request path must have the X-Ray SDK integrated (to generate segments) and the X-Ray daemon running (to send data to the X-Ray API). Missing either component results in incomplete trace data.

---

**Question 10:**
A company wants to correlate X-Ray trace data with CloudWatch Logs for a specific Lambda function invocation. How can they connect these data sources?

A) X-Ray and CloudWatch Logs are not connected
B) Lambda automatically injects the X-Ray trace ID into CloudWatch Logs, allowing correlation
C) Use CloudWatch Contributor Insights
D) Export X-Ray traces to S3 and join with CloudWatch Logs exports

**Answer: B**
When X-Ray tracing is enabled for Lambda, the trace ID is automatically injected into CloudWatch Logs. This allows developers to correlate specific traces with their corresponding log entries for detailed debugging.

---
