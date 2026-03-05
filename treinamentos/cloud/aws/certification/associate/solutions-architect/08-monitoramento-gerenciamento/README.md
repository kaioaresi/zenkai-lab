# Modulo 08 - Monitoramento e Gerenciamento

## 1. Amazon CloudWatch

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

---

## 2. AWS CloudTrail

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

---

## 3. AWS Config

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

---

## 4. AWS Systems Manager (SSM)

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

---

## 5. AWS Trusted Advisor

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

---

## 6. Amazon EventBridge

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

---

## Pontos-Chave para o Exame

- **CloudWatch** = metricas, logs, alarmes; Agent necessario para metricas de OS (memoria, disco)
- **CloudTrail** = auditoria de API calls; 90 dias gratis no Event History
- **Config** = conformidade de configuracao; remediation via SSM Automation
- **SSM Session Manager** = acesso a EC2 sem SSH/bastion; requer IAM + SSM Agent
- **Trusted Advisor** = recomendacoes (todos checks requerem Business/Enterprise Support)
- **EventBridge** = event-driven automation; substitui CloudWatch Events
- **X-Ray** = distributed tracing para microsservicos
- CloudTrail = QUEM/QUANDO; Config = COMO/CONFIGURACAO; CloudWatch = METRICAS/PERFORMANCE

---

## Practice Questions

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
A security team needs to investigate who deleted an S3 bucket last week. Which service should they use?

A) AWS Config
B) Amazon CloudWatch Logs
C) AWS CloudTrail
D) Amazon GuardDuty

**Answer: C**
CloudTrail records all API calls including who performed them and when. The DeleteBucket API call would be logged as a management event in CloudTrail, showing who deleted the bucket and when.

---

**Question 3:**
A company needs to ensure that all EC2 security groups do not have SSH (port 22) open to 0.0.0.0/0. If a security group is non-compliant, it should be automatically remediated. Which combination of services should they use?

A) CloudTrail + Lambda
B) AWS Config rule + SSM Automation remediation
C) GuardDuty + EventBridge + Lambda
D) Trusted Advisor + SNS

**Answer: B**
AWS Config can evaluate security groups against a managed rule (restricted-ssh). When non-compliant, it triggers automatic remediation via SSM Automation to remove the offending rule.

---

**Question 4:**
A company needs to securely connect to EC2 instances in a private subnet for administration. They want to avoid managing bastion hosts and opening SSH ports. Which solution should they use?

A) AWS Client VPN
B) EC2 Instance Connect
C) Systems Manager Session Manager
D) SSH with key pairs through a NAT Gateway

**Answer: C**
SSM Session Manager provides secure shell access to EC2 instances without SSH, bastion hosts, or open inbound ports. It uses IAM for access control and logs sessions for auditing.

---

**Question 5:**
An application team wants to automatically trigger a Lambda function whenever an EC2 instance changes state to "terminated." Which service should they use?

A) CloudWatch Alarms
B) CloudTrail with SNS
C) Amazon EventBridge
D) AWS Config

**Answer: C**
EventBridge (formerly CloudWatch Events) can match EC2 instance state change events with rules and trigger targets like Lambda. This is the standard pattern for event-driven automation.

---

**Question 6:**
A company uses microservices architecture and is experiencing high latency in their API responses. They need to identify which downstream service is causing the bottleneck. Which service should they use?

A) CloudWatch Metrics
B) CloudWatch Logs Insights
C) AWS X-Ray
D) AWS CloudTrail

**Answer: C**
AWS X-Ray provides distributed tracing across microservices, showing a service map with latency data for each component. This makes it easy to identify which service is causing the bottleneck.

---

**Question 7:**
A company wants to receive recommendations for cost savings, including identifying idle EC2 instances and underutilized EBS volumes. They have a Business Support plan. Which service provides this?

A) AWS Cost Explorer
B) AWS Budgets
C) AWS Trusted Advisor
D) AWS Compute Optimizer

**Answer: C**
Trusted Advisor provides recommendations across five categories including Cost Optimization. With Business/Enterprise Support, all checks are available including idle EC2 instances and underutilized EBS volumes.

---

**Question 8:**
A company needs to verify that CloudTrail log files have not been tampered with after delivery to S3. Which feature should they enable?

A) S3 Object Lock
B) CloudTrail Log File Integrity Validation
C) S3 Versioning
D) KMS encryption of log files

**Answer: B**
CloudTrail Log File Integrity Validation creates a hash digest file for each log delivery. This allows you to verify that log files have not been modified, deleted, or forged after delivery.

---

**Question 9:**
A DevOps team needs to automate patching of 500 EC2 instances running different operating systems. Patches should be applied during maintenance windows with proper approval. Which SSM feature should they use?

A) SSM Run Command
B) SSM Patch Manager with Maintenance Windows
C) SSM State Manager
D) SSM Automation

**Answer: B**
SSM Patch Manager automates OS patching with configurable patch baselines (what to patch) and Maintenance Windows (when to patch). It supports multiple operating systems and large fleets.

---

**Question 10:**
A company wants to store application configuration values that change between environments (dev, staging, prod) and some values contain sensitive information like database passwords. Which SSM feature should they use?

A) SSM Run Command
B) SSM Parameter Store with SecureString type
C) SSM Automation
D) SSM Inventory

**Answer: B**
SSM Parameter Store supports hierarchical storage (e.g., /prod/db/password, /dev/db/password) with SecureString type that encrypts sensitive values using KMS. It's ideal for environment-specific configuration management.
