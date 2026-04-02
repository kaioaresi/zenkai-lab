# Modulo 11 - Otimizacao de Custos

## 1. Modelos de Precificacao AWS

### Principios
- **Pay-as-you-go** - pague pelo que usar, sem compromisso
- **Save when you reserve** - descontos por compromisso de uso
- **Pay less by using more** - descontos por volume
- **Pay less as AWS grows** - AWS repassa reducoes de custo

### AWS Free Tier

| Tipo | Descricao | Exemplos |
|------|-----------|---------|
| **Always Free** | Sempre gratuito | Lambda (1M requests/mes), DynamoDB (25 GB) |
| **12 Months Free** | Gratuito por 12 meses apos criar conta | EC2 t2.micro (750h/mes), S3 (5 GB), RDS (750h/mes) |
| **Trials** | Periodo de teste limitado | Inspector (90 dias), GuardDuty (30 dias) |

### Fatores de Custo Principais
- **Computacao** - tempo de uso (por hora/segundo)
- **Armazenamento** - volume de dados armazenados (por GB/mes)
- **Transferencia de dados** - dados saindo da AWS (outbound) - **inbound e gratuito**
- **Requests** - numero de chamadas de API

### Regra de Data Transfer
- **Inbound** (internet -> AWS) = **gratuito**
- **Outbound** (AWS -> internet) = **pago**
- **Entre AZs** = pago (pequeno)
- **Entre regioes** = pago (maior)
- **Dentro da mesma AZ** usando IP privado = **gratuito**

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Pricing](https://aws.amazon.com/pricing/)
- [AWS Free Tier](https://aws.amazon.com/free/)
- [EC2 Pricing](https://aws.amazon.com/ec2/pricing/)
- [Data Transfer Pricing](https://aws.amazon.com/ec2/pricing/on-demand/#Data_Transfer)

### Practice Questions - AWS Pricing Models

**Question 1:**
A company is designing a multi-tier application on AWS. The web tier in a public subnet communicates with the application tier in a private subnet within the same Availability Zone. Both tiers use private IP addresses. Which statement about data transfer costs is correct?

A) Data transfer between the tiers is charged at standard cross-AZ rates
B) Data transfer between the tiers is free because they use private IP addresses within the same AZ
C) Data transfer between the tiers is free only if they are in the same VPC
D) Data transfer is charged for both inbound and outbound traffic between the tiers

**Answer: B**
Data transfer within the same Availability Zone using private IP addresses is free. Cross-AZ data transfer incurs charges regardless of whether private IPs are used.

---

**Question 2:**
A solutions architect needs to estimate costs for an application that receives 500 GB/day of data from the internet and sends 200 GB/day back to the internet. Which statement about data transfer pricing is correct?

A) Both inbound and outbound data transfer will incur charges
B) Only the 500 GB inbound data transfer will incur charges
C) Only the 200 GB outbound data transfer will incur charges
D) Neither inbound nor outbound data transfer will incur charges because of the AWS Free Tier

**Answer: C**
Inbound data transfer from the internet to AWS is always free. Outbound data transfer from AWS to the internet is charged per GB after the first 100 GB/month (free tier).

---

**Question 3:**
A company runs EC2 instances in us-east-1 and needs to replicate data to S3 buckets in eu-west-1 for disaster recovery. Which data transfer costs apply?

A) No charges because S3 replication is included in the S3 storage price
B) Data transfer charges for cross-region data transfer from us-east-1 to eu-west-1
C) Only S3 PUT request charges, no data transfer charges
D) Data transfer is free between AWS services in any region

**Answer: B**
Cross-region data transfer between AWS services incurs data transfer charges. S3 Cross-Region Replication transfers data between regions and the data transfer out from the source region is charged.

---

**Question 4:**
A startup is evaluating AWS Free Tier offerings. They need a relational database that will run for 2 years. Which statement about the Free Tier for RDS is correct?

A) RDS db.t2.micro is always free with 20 GB storage
B) RDS db.t2.micro is free for the first 12 months with 750 hours/month and 20 GB storage
C) RDS is not included in the AWS Free Tier
D) RDS is free for all instance types for the first 12 months

**Answer: B**
Amazon RDS db.t2.micro is part of the 12-month Free Tier offering, providing 750 hours/month of Single-AZ usage and 20 GB of General Purpose SSD storage. After 12 months, standard pricing applies.

---

**Question 5:**
A company deploys EC2 instances across three Availability Zones for high availability. Application servers in AZ-A frequently communicate with database servers in AZ-B using private IP addresses. How can the architect reduce data transfer costs?

A) Use public IP addresses instead of private IP addresses
B) Place the application and database servers in the same Availability Zone
C) Use a NAT Gateway for inter-AZ communication
D) Enable VPC peering between the Availability Zones

**Answer: B**
Cross-AZ data transfer incurs charges even when using private IP addresses. Placing communicating resources in the same AZ eliminates these costs. However, this trades off availability, so it should be used where the cost savings justify the reduced redundancy.

---

**Question 6:**
A company wants to understand which AWS pricing principle allows them to benefit from economies of scale without negotiating contracts?

A) Pay-as-you-go
B) Save when you reserve
C) Pay less by using more
D) Pay less as AWS grows

**Answer: D**
"Pay less as AWS grows" means that as AWS achieves greater economies of scale, it passes savings back to customers through periodic price reductions, without customers needing to negotiate.

---

**Question 7:**
An application hosted on EC2 in a private subnet accesses an external third-party API over the internet through a NAT Gateway. The application sends 1 TB of data per month to the API. Which costs are incurred? (Select TWO)

A) NAT Gateway hourly charge
B) NAT Gateway data processing charge per GB
C) Inbound data transfer charge from the internet
D) VPC endpoint charge
E) Cross-region data transfer charge

**Answer: A, B**
NAT Gateways incur both an hourly charge and a per-GB data processing charge for all data that passes through them. Additionally, standard outbound data transfer charges apply, but inbound data transfer from the internet is free.

---

**Question 8:**
A company uses AWS Lambda with 1 million invocations per month and 128 MB memory allocated per function. Which Free Tier benefit applies?

A) Lambda Free Tier is only available for the first 12 months
B) Lambda provides 1 million free requests and 400,000 GB-seconds of compute per month, always free
C) Lambda provides 1 million free requests per month for the first 12 months only
D) Lambda is not included in any Free Tier offering

**Answer: B**
AWS Lambda's Free Tier is an "Always Free" offering that includes 1 million free requests and 400,000 GB-seconds of compute time per month, indefinitely.

---

**Question 9:**
A company has EC2 instances in us-east-1 that need to access DynamoDB tables in the same region. Currently, the traffic goes through a NAT Gateway. What is the MOST cost-effective way to reduce data transfer costs?

A) Use a VPC Interface Endpoint for DynamoDB
B) Use a VPC Gateway Endpoint for DynamoDB
C) Move the instances to a public subnet
D) Use AWS PrivateLink for DynamoDB

**Answer: B**
VPC Gateway Endpoints for DynamoDB (and S3) are free and route traffic directly through the AWS network, eliminating NAT Gateway data processing charges. Interface Endpoints incur hourly and per-GB charges.

---

**Question 10:**
A solutions architect is designing an architecture where an application in us-east-1 serves content globally. Users are distributed across North America, Europe, and Asia. Which approach MINIMIZES data transfer costs for serving static content?

A) Deploy EC2 instances in each region and use Route 53 latency-based routing
B) Use Amazon CloudFront with an S3 origin in us-east-1
C) Use S3 Cross-Region Replication to buckets in each region
D) Use AWS Global Accelerator with an ALB in us-east-1

**Answer: B**
CloudFront data transfer pricing is lower than direct S3 or EC2 data transfer to the internet. CloudFront caches content at edge locations globally, reducing origin fetches and providing lower per-GB pricing for data transfer out.

---

## 2. Reserved Instances e Savings Plans

### Reserved Instances - Tipos

| Tipo | Flexibilidade | Desconto |
|------|--------------|----------|
| **Standard RI** | Instancia fixa (tipo, familia, OS, tenancy) | Ate 72% |
| **Convertible RI** | Pode trocar tipo de instancia | Ate 66% |

### Opcoes de Pagamento

| Pagamento | Desconto |
|-----------|----------|
| **All Upfront** | Maior desconto |
| **Partial Upfront** | Desconto medio |
| **No Upfront** | Menor desconto |

### Termos
- **1 ano** - menor compromisso, menor desconto
- **3 anos** - maior compromisso, maior desconto

### Escopo
- **Regional RI** - desconto aplicado em qualquer AZ da regiao, qualquer tamanho (flexibility)
- **Zonal RI** - desconto aplicado apenas na AZ especifica, reserva capacidade

### Servicos com RI
- EC2, RDS, ElastiCache, Redshift, OpenSearch, DynamoDB (Reserved Capacity)

### Savings Plans - Tipos

| Tipo | Descricao | Flexibilidade | Desconto |
|------|-----------|--------------|----------|
| **Compute Savings Plans** | Compromisso de $/hr em computacao | Qualquer familia/regiao/OS/tenancy, EC2+Fargate+Lambda | Ate 66% |
| **EC2 Instance Savings Plans** | Compromisso em familia de instancias em uma regiao | Familia fixa, regiao fixa, flexivel em AZ/tamanho/OS | Ate 72% |
| **SageMaker Savings Plans** | Compromisso em SageMaker | Flexivel em tipo/regiao | Ate 64% |

### Savings Plans vs Reserved Instances
- **Savings Plans** = mais flexivel e simples (compromisso em $/hr)
- **RI** = compromisso em tipo de instancia especifica
- **Compute Savings Plans** = mais flexivel que qualquer RI (inclui Fargate e Lambda)
- **EC2 Instance Savings Plans** = desconto similar a Standard RI mas mais simples

### 📖 Leitura Recomendada - Documentacao Oficial

- [EC2 Reserved Instances](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-reserved-instances.html)
- [Savings Plans](https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html)
- [Savings Plans FAQ](https://aws.amazon.com/savingsplans/faq/)
- [Reserved Instance Marketplace](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ri-market-general.html)

### Practice Questions - Reserved Instances and Savings Plans

**Question 1:**
A company runs a steady-state production workload on EC2 that will operate continuously for the next 3 years. They want the MAXIMUM cost savings. Which purchasing option should they choose?

A) On-Demand Instances
B) 3-year Standard Reserved Instances with All Upfront payment
C) Spot Instances
D) 1-year Convertible Reserved Instances with No Upfront payment

**Answer: B**
3-year Standard RI with All Upfront payment provides the maximum discount (up to 72%). The workload is steady-state and continuous, making it ideal for the longest term with the highest upfront payment.

---

**Question 2:**
A company uses a mix of EC2, Fargate, and Lambda for their workloads. They want a single savings commitment that covers all three compute services. Which option should they choose?

A) EC2 Instance Savings Plans
B) Compute Savings Plans
C) Standard Reserved Instances
D) Convertible Reserved Instances

**Answer: B**
Compute Savings Plans provide discounts across EC2, Fargate, and Lambda, regardless of instance family, region, OS, or tenancy. This is the most flexible option for diverse compute workloads.

---

**Question 3:**
A company has Reserved Instances that are only 40% utilized. What should they do to optimize costs?

A) Convert them to Spot Instances
B) Sell unused Standard RIs on the EC2 Reserved Instance Marketplace
C) Terminate the RIs immediately
D) Increase the instance size to use more capacity

**Answer: B**
Unused Standard Reserved Instances can be sold on the Reserved Instance Marketplace to recoup costs. You cannot "terminate" or "convert" RIs to other purchasing options. Convertible RIs cannot be sold on the marketplace.

---

**Question 4:**
A company runs an application on m5.xlarge instances in us-east-1. They expect to change instance types frequently as the application evolves but want to commit for 3 years to save costs. Which option provides the BEST flexibility with savings?

A) Standard Reserved Instances
B) Convertible Reserved Instances
C) EC2 Instance Savings Plans
D) On-Demand Instances

**Answer: B**
Convertible RIs allow exchanging the instance type, family, OS, and tenancy during the term, which suits workloads where instance types may change. EC2 Instance Savings Plans are locked to a family, and Standard RIs cannot be exchanged.

---

**Question 5:**
A company wants to commit to a specific instance family (c5) in us-west-2 for 1 year but needs flexibility to change instance sizes (c5.large to c5.2xlarge) and operating systems. Which option provides the BEST savings?

A) Compute Savings Plans
B) EC2 Instance Savings Plans
C) Zonal Standard Reserved Instances
D) Regional Standard Reserved Instances

**Answer: B**
EC2 Instance Savings Plans provide up to 72% discount for a commitment to a specific instance family in a specific region, with flexibility in instance size, OS, and tenancy. This provides a higher discount than Compute Savings Plans for this specific scenario.

---

**Question 6:**
A company purchased a 3-year Standard RI for a c5.xlarge in us-east-1a but now needs to run the workload in us-east-1b. What should they do?

A) Modify the RI to change the Availability Zone
B) Sell the RI and buy a new one in us-east-1b
C) Convert the RI to a Regional RI scope
D) Nothing - Regional RIs automatically apply across all AZs

**Answer: A**
Standard RIs can be modified to change the Availability Zone within the same region, switch between Zonal and Regional scope, and change the instance size within the same family (for Linux/default tenancy). The modification does not change the term or payment.

---

**Question 7:**
A startup is uncertain about their future compute needs. They currently use EC2 but plan to adopt containers on Fargate within 6 months. They want to save money with a 1-year commitment. Which option is MOST appropriate?

A) EC2 Instance Savings Plans
B) Standard Reserved Instances
C) Compute Savings Plans
D) Convertible Reserved Instances

**Answer: C**
Compute Savings Plans cover EC2, Fargate, and Lambda across any region, instance family, or OS. Since the company plans to migrate to Fargate, Compute Savings Plans ensure the commitment continues to apply after the transition.

---

**Question 8:**
Which of the following is a key difference between Regional and Zonal Reserved Instances?

A) Regional RIs provide a larger discount than Zonal RIs
B) Zonal RIs provide capacity reservation in a specific AZ; Regional RIs do not
C) Regional RIs can only be applied to a single instance type
D) Zonal RIs can be applied across all AZs in a region

**Answer: B**
Zonal RIs reserve capacity in a specific Availability Zone, guaranteeing that the instance can be launched. Regional RIs provide instance size flexibility and apply across all AZs but do not reserve capacity.

---

**Question 9:**
A company has 100 m5.large instances running 24/7 in production and 50 m5.large instances running only during business hours (10 hours/day). Which combination provides the MOST cost-effective solution?

A) 150 Standard Reserved Instances
B) 100 Standard Reserved Instances for production + Spot Instances for business hours
C) 100 Standard Reserved Instances for production + On-Demand for business hours
D) Compute Savings Plans covering $X/hr equivalent to 100 instances + On-Demand for business hours

**Answer: D**
Savings Plans covering the 100 24/7 instances (the baseline) plus On-Demand for the additional 50 business-hours instances is optimal. RIs for the 50 part-time instances would be wasted during off-hours. Spot is unsuitable for workloads that must run on schedule.

---

**Question 10:**
A company wants to compare savings options for their RDS Oracle database running continuously. Which purchasing option is available for RDS?

A) Compute Savings Plans
B) EC2 Instance Savings Plans
C) RDS Reserved Instances
D) Spot Instances for RDS

**Answer: C**
RDS supports Reserved Instances (not Savings Plans or Spot). RDS RIs provide discounts of up to 69% compared to On-Demand pricing and are available in 1-year or 3-year terms with All Upfront, Partial Upfront, or No Upfront payment options.

---

## 3. Spot Instances

### Caracteristicas
- Capacidade **nao utilizada** da AWS com ate **90% de desconto**
- Pode ser **interrompida** com 2 minutos de aviso
- Preco varia com oferta/demanda

### Spot Fleet
- Colecao de Spot Instances + opcionalmente On-Demand
- Estrategias de alocacao:
  - **lowestPrice** - instancias mais baratas (bom para custo)
  - **diversified** - distribui entre pools (bom para disponibilidade)
  - **capacityOptimized** - pool com maior capacidade disponivel (menor chance de interrupcao)
  - **priceCapacityOptimized** - melhor balanco entre preco e capacidade (recomendado)

### Spot + ASG
- ASG suporta mixed instances (On-Demand + Spot)
- Define porcentagem de cada tipo
- Base capacity em On-Demand, burst em Spot

### Quando usar Spot
- Batch processing, data analysis, image rendering
- CI/CD, testing
- Workloads tolerantes a falhas
- **NAO usar para:** bancos de dados, aplicacoes criticas, stateful workloads

### 📖 Leitura Recomendada - Documentacao Oficial

- [EC2 Spot Instances](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-spot-instances.html)
- [Spot Fleet](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-fleet.html)
- [EC2 Auto Scaling Mixed Instances Policy](https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-mixed-instances-groups.html)
- [Spot Instance Best Practices](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-best-practices.html)

### Practice Questions - Spot Instances

**Question 1:**
A development team runs CI/CD pipelines that process build jobs. The jobs can be restarted if interrupted. Builds are bursty - heavy during business hours, minimal at night. Which is the MOST cost-effective EC2 strategy?

A) On-Demand Instances
B) Reserved Instances
C) Spot Instances with Auto Scaling
D) Dedicated Hosts

**Answer: C**
CI/CD builds are fault-tolerant (can be restarted), bursty, and don't run continuously - making them ideal for Spot Instances with up to 90% discount. Auto Scaling handles the variable demand.

---

**Question 2:**
A company is running a large batch processing workload on Spot Instances. They want to minimize the chance of interruption while still getting cost savings. Which Spot Fleet allocation strategy should they use?

A) lowestPrice
B) diversified
C) capacityOptimized
D) priceCapacityOptimized

**Answer: D**
The priceCapacityOptimized strategy (recommended by AWS) selects Spot Instance pools with the highest capacity availability and then chooses the lowest price among those pools. This provides the best balance between cost savings and interruption risk.

---

**Question 3:**
A company wants to run a mixed workload with a base of 10 always-running instances and the ability to burst to 50 instances during peak hours. The burst instances can tolerate interruptions. Which setup is MOST cost-effective?

A) 50 On-Demand Instances with Auto Scaling
B) 50 Spot Instances with Auto Scaling
C) 10 On-Demand Instances (base) + Auto Scaling Group with mixed instances policy using Spot for additional capacity
D) 50 Reserved Instances

**Answer: C**
Using On-Demand (or RIs) for the base 10 instances ensures availability, while Spot Instances in a mixed instances Auto Scaling Group provide cost-effective burst capacity. The burst workload is tolerant to interruptions, making Spot ideal.

---

**Question 4:**
A Spot Instance is interrupted by AWS. The instance was running for 45 minutes of the current hour. How is the customer billed?

A) The customer is billed for the full hour
B) The customer is not billed for the partial hour since AWS interrupted the instance
C) The customer is billed for 45 minutes at the Spot price
D) The customer is billed at the On-Demand rate for 45 minutes

**Answer: B**
When AWS interrupts a Spot Instance, the customer is not charged for the partial hour. However, if the customer stops or terminates the Spot Instance, they are charged for the seconds used.

---

**Question 5:**
A company processes video transcoding jobs. Each job takes 10-30 minutes and can be retried. They need to process 10,000 jobs per day at the lowest cost. Which architecture is MOST cost-effective?

A) EC2 On-Demand instances in an Auto Scaling Group behind an SQS queue
B) EC2 Spot Instances in an Auto Scaling Group processing from an SQS queue
C) AWS Lambda functions triggered by SQS messages
D) EC2 Reserved Instances in a fixed-size fleet

**Answer: B**
Spot Instances with SQS provide the most cost-effective solution. SQS ensures no jobs are lost if a Spot Instance is interrupted (messages return to the queue). The 10-30 minute job duration is suitable for Spot, and the massive parallelism keeps costs low.

---

**Question 6:**
A company runs a Spark cluster on EC2 for big data analytics. The cluster has driver nodes and worker nodes. Which is the BEST cost optimization strategy?

A) Use Spot Instances for all nodes
B) Use On-Demand for driver nodes and Spot for worker nodes
C) Use Reserved Instances for all nodes
D) Use Spot Instances for driver nodes and On-Demand for worker nodes

**Answer: B**
Driver nodes manage the cluster and losing them would terminate the entire job, so they should run on On-Demand (or RIs). Worker nodes are replaceable and the framework can redistribute work, making them ideal for Spot Instances.

---

**Question 7:**
A Spot Fleet request is configured with a target capacity of 20 instances using the diversified allocation strategy across 4 instance pools. One pool loses all 5 instances due to capacity reclamation. What happens?

A) The Spot Fleet terminates all remaining instances
B) The Spot Fleet launches 5 replacement instances distributed across the remaining 3 pools
C) The Spot Fleet requests 5 new instances in the same pool
D) The Spot Fleet reduces target capacity to 15

**Answer: B**
The diversified strategy distributes instances across all pools. When instances in one pool are reclaimed, the Spot Fleet attempts to maintain target capacity by launching replacement instances in the remaining pools with available capacity.

---

**Question 8:**
A company needs to run a real-time financial trading application that processes market data. The application requires consistent low-latency performance and cannot tolerate any interruptions. Which EC2 purchasing option should they use?

A) Spot Instances with the capacityOptimized strategy
B) On-Demand Instances
C) Spot Instances with a very high maximum price
D) Spot Block (defined duration)

**Answer: B**
Real-time financial trading applications are latency-sensitive and cannot tolerate interruptions, making On-Demand the correct choice. Spot Instances can always be interrupted regardless of the maximum price set. Spot Blocks have been discontinued.

---

**Question 9:**
An Auto Scaling Group uses a mixed instances policy with 20% On-Demand base and 80% Spot. The ASG currently has 10 instances. During a scaling event, the ASG needs to add 5 more instances but Spot capacity is unavailable. What happens?

A) The ASG fails to scale and sends an error notification
B) The ASG launches On-Demand instances to fulfill the capacity requirement
C) The ASG waits until Spot capacity becomes available
D) The ASG reduces the desired capacity

**Answer: B**
When Spot capacity is unavailable, the ASG will fall back to launching On-Demand instances to fulfill the desired capacity. This ensures application availability while still taking advantage of Spot savings when capacity is available.

---

**Question 10:**
A company runs a stateless web application behind an Application Load Balancer. The application has a steady baseline of 10 instances with peaks up to 40 instances. Which is the MOST cost-effective architecture?

A) 40 On-Demand Instances
B) 10 Reserved Instances + 30 On-Demand Instances
C) 10 Reserved Instances + Auto Scaling Group with Spot Instances for peak capacity
D) 40 Spot Instances

**Answer: C**
Reserved Instances for the steady baseline of 10 provide the best discount for always-on capacity. Spot Instances via Auto Scaling handle peak demand cost-effectively. The stateless nature of the web application makes it suitable for Spot (instances behind an ALB can be replaced easily).

---

## 4. Cost Explorer e AWS Budgets

### Cost Explorer - Funcionalidades
- Visualizacao de custos e uso ao longo do tempo
- **Forecasting** - previsao de gastos futuros (ate 12 meses)
- Filtros: servico, conta, tag, regiao, tipo de instancia
- Agrupamento por dimensao (servico, tipo de uso, etc.)

### Cost Explorer - Recomendacoes
- **Reserved Instance Recommendations** - sugere RIs baseado no uso
- **Savings Plans Recommendations** - sugere Savings Plans otimos
- **Right-sizing Recommendations** - sugere redimensionamento de EC2 (requer CloudWatch Agent)

### AWS Budgets - Tipos de Budget

| Tipo | Monitora |
|------|----------|
| **Cost Budget** | Gasto total vs limite |
| **Usage Budget** | Uso de recurso vs limite |
| **Reservation Budget** | Utilizacao de RIs |
| **Savings Plans Budget** | Utilizacao de Savings Plans |

### AWS Budgets - Alertas
- Ate 5 alertas por budget
- Baseados em: valor real (actual) ou previsto (forecasted)
- Acoes automaticas: aplicar IAM policy, aplicar SCP, parar EC2

### Budget Actions
- Resposta automatica quando threshold e atingido
- Acoes: aplicar IAM policy restritiva, desanexar policy, parar EC2
- Requer aprovacao (manual) ou pode ser automatico

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Cost Explorer](https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html)
- [AWS Budgets](https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html)
- [Budget Actions](https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-controls.html)
- [Cost Explorer Right-Sizing Recommendations](https://docs.aws.amazon.com/cost-management/latest/userguide/ce-rightsizing.html)

### Practice Questions - Cost Explorer and AWS Budgets

**Question 1:**
A company wants to receive an alert when their monthly AWS spending exceeds $10,000 and automatically restrict the ability to launch new EC2 instances. Which service should they use?

A) AWS Cost Explorer with email notifications
B) AWS Budgets with Budget Actions
C) AWS CloudWatch Billing Alarm
D) AWS Trusted Advisor with SNS notification

**Answer: B**
AWS Budgets can set cost thresholds with alerts and trigger Budget Actions (like applying restrictive IAM policies or SCPs) when the threshold is exceeded. CloudWatch Billing Alarms can only send notifications, not take automated actions.

---

**Question 2:**
A financial team wants to forecast their AWS spending for the next 6 months based on historical usage trends. Which service should they use?

A) AWS Budgets
B) AWS Cost Explorer
C) AWS Trusted Advisor
D) AWS Billing Dashboard

**Answer: B**
AWS Cost Explorer provides cost forecasting capabilities for up to 12 months into the future based on historical usage data. Budgets can set forecasted alerts but don't provide the same visualization and analysis capabilities.

---

**Question 3:**
A company has multiple AWS accounts in an organization. The CFO wants a monthly email when any individual account's spending exceeds its allocated budget. How should the architect configure this?

A) Create a single AWS Budget for the management account
B) Create individual AWS Budgets for each account with SNS email notifications
C) Use AWS Cost Explorer to set up alerts per account
D) Use CloudWatch Billing Alarms in each account

**Answer: B**
AWS Budgets can be created per account with up to 5 alerts each, including email notifications via SNS. This provides granular per-account budget tracking and alerting as required.

---

**Question 4:**
A company wants to identify which Reserved Instances to purchase based on their historical EC2 usage over the past 7 days. Which tool provides this recommendation?

A) AWS Compute Optimizer
B) AWS Cost Explorer RI Recommendations
C) AWS Trusted Advisor
D) AWS Budgets Reservation Budget

**Answer: B**
AWS Cost Explorer provides RI purchase recommendations based on historical usage. It analyzes past usage (7, 30, or 60 days) and recommends the optimal RI purchases to maximize savings.

---

**Question 5:**
A DevOps team needs to know when their EC2 Savings Plans utilization drops below 80%. Which tool should they configure?

A) AWS Cost Explorer with custom reports
B) AWS Budgets with a Savings Plans Utilization Budget
C) AWS CloudWatch with custom metrics
D) AWS Trusted Advisor Savings Plans check

**Answer: B**
AWS Budgets supports Savings Plans Utilization budgets that alert when utilization falls below a specified threshold. This ensures the company is maximizing the value of their Savings Plans commitment.

---

**Question 6:**
A company wants to analyze their spending trends grouped by AWS service and region, and filter by specific cost allocation tags. Which tool should they use?

A) AWS Billing Dashboard
B) AWS Budgets
C) AWS Cost Explorer
D) AWS Cost and Usage Report

**Answer: C**
AWS Cost Explorer provides interactive visualization of costs and usage over time with filtering by service, region, account, tags, and other dimensions. It supports grouping and drill-down analysis for spending trends.

---

**Question 7:**
A company has set up a cost budget of $50,000/month. They want to automatically apply an SCP to prevent launching new resources when 90% of the budget is reached, but want a human to approve the action first. How should they configure this?

A) AWS Budget with a Budget Action configured for manual approval
B) AWS Budget with a CloudWatch alarm triggering a Lambda function
C) AWS Budget with a Budget Action configured for automatic execution
D) AWS Cost Explorer with an SNS notification

**Answer: A**
AWS Budget Actions can be configured to require manual approval before execution. When the 90% threshold is reached, the action is proposed and awaits approval before applying the SCP, giving the team control over the response.

---

**Question 8:**
A solutions architect needs to provide the finance team with a dashboard showing month-over-month cost changes for each AWS service. The dashboard should highlight services with cost increases greater than 20%. Which approach is MOST efficient?

A) Create a custom CloudWatch dashboard with billing metrics
B) Use AWS Cost Explorer with month-over-month comparison views
C) Export CUR data to QuickSight and build custom visualizations
D) Use AWS Budgets to create per-service budgets

**Answer: B**
AWS Cost Explorer provides built-in month-over-month comparison views grouped by service. It highlights cost changes and allows filtering and drill-down, making it the most efficient solution without requiring custom dashboard development.

---

**Question 9:**
A company discovers unexpected charges from a service they didn't know they were using. Which Cost Explorer feature helps them investigate the root cause?

A) Cost forecasting
B) Savings Plans recommendations
C) Filtering and grouping by service, linked account, and usage type
D) Right-sizing recommendations

**Answer: C**
Cost Explorer's filtering and grouping capabilities allow drilling down into costs by service, linked account, usage type, region, and tags to identify unexpected charges and their sources.

---

**Question 10:**
A company has 200 Reserved Instances and wants to monitor whether they are being fully utilized. If RI utilization drops below 70%, they want an automated alert. Which is the BEST approach?

A) Create a CloudWatch alarm monitoring RI utilization metrics
B) Create an AWS Budget with a Reservation Utilization budget type and set a 70% threshold
C) Use Cost Explorer to manually review RI utilization weekly
D) Use AWS Trusted Advisor to check RI utilization

**Answer: B**
AWS Budgets supports Reservation Utilization budgets that alert when RI utilization falls below a defined threshold (70% in this case). This provides automated monitoring without manual intervention.

---

## 5. AWS Cost and Usage Report (CUR)

### Caracteristicas
- **Relatorio mais detalhado** de custos e uso
- Granularidade: por hora, dia ou mes
- Entregue em S3 bucket
- Inclui: recurso individual, tags, pricing, uso

### Integracoes
- **Athena** - query SQL diretamente no S3
- **QuickSight** - dashboards e visualizacoes
- **Redshift** - data warehouse para analise
- **Billing Conductor** - personalizacao de billing para organizacoes

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Cost and Usage Reports](https://docs.aws.amazon.com/cur/latest/userguide/what-is-cur.html)
- [Querying CUR with Athena](https://docs.aws.amazon.com/cur/latest/userguide/cur-query-athena.html)
- [AWS Billing Conductor](https://docs.aws.amazon.com/billingconductor/latest/userguide/what-is-billingconductor.html)

### Practice Questions - AWS Cost and Usage Report

**Question 1:**
A company needs to analyze their detailed billing data, including per-resource costs and tags, using SQL queries. Which combination should they use?

A) AWS Cost Explorer with filtering
B) AWS Cost and Usage Report (CUR) with Amazon Athena
C) AWS Budgets with custom reports
D) AWS Trusted Advisor with Cost Optimization checks

**Answer: B**
CUR provides the most detailed billing data (per-resource, per-hour, with tags). Delivered to S3, it can be queried directly using Athena with SQL for custom analysis.

---

**Question 2:**
A multi-account organization needs to create custom billing dashboards showing cost breakdowns by department using cost allocation tags. The dashboards need to be interactive and shareable. Which solution is MOST appropriate?

A) AWS Cost Explorer with saved reports
B) CUR delivered to S3 + Amazon QuickSight dashboards
C) CloudWatch Billing metrics + CloudWatch Dashboards
D) AWS Budgets with per-department budgets

**Answer: B**
CUR provides the most granular billing data including cost allocation tags. Combined with QuickSight, it enables interactive, shareable dashboards with custom visualizations by department, service, or any tag dimension.

---

**Question 3:**
A company wants hourly-granularity billing data for their EC2 instances to identify usage patterns and optimize scheduling. Which service provides this level of detail?

A) AWS Cost Explorer (limited to daily granularity)
B) AWS Cost and Usage Report configured with hourly granularity
C) CloudWatch EC2 metrics
D) AWS Budgets usage reports

**Answer: B**
CUR can be configured to provide hourly granularity billing data, showing per-resource costs at the hourly level. This enables detailed analysis of usage patterns for scheduling optimization.

---

**Question 4:**
A company is using AWS Organizations with 50 member accounts. They want to generate customized billing reports for internal chargebacks, showing each team only their own costs. Which AWS service helps customize billing for this use case?

A) AWS Cost Explorer per-account reports
B) AWS Billing Conductor with custom pricing rules
C) CUR with account-level filtering
D) AWS Budgets with linked account budgets

**Answer: B**
AWS Billing Conductor allows organizations to create custom billing groups with custom pricing rules, enabling customized internal chargeback reports for different teams or departments.

---

**Question 5:**
A data engineering team wants to build an automated pipeline that processes billing data daily and stores aggregated results in a data warehouse for long-term analysis and complex queries. Which architecture is MOST appropriate?

A) CUR -> S3 -> AWS Glue -> Redshift
B) Cost Explorer API -> Lambda -> DynamoDB
C) CUR -> S3 -> Athena only
D) AWS Budgets reports -> S3

**Answer: A**
CUR delivered to S3, processed by AWS Glue for ETL, and loaded into Redshift provides a robust data warehouse solution for long-term analysis and complex analytical queries on billing data.

---

**Question 6:**
A company needs to identify which specific EC2 instances are the most expensive across all their accounts. Which data source provides instance-level billing detail?

A) AWS Cost Explorer grouped by instance type
B) AWS Cost and Usage Report with resource IDs enabled
C) CloudWatch billing metrics
D) AWS Trusted Advisor cost optimization checks

**Answer: B**
CUR with resource IDs enabled provides the most granular billing data, showing costs for each individual resource (specific EC2 instance ID, EBS volume ID, etc.) across all accounts.

---

**Question 7:**
Which of the following is NOT a valid integration for AWS Cost and Usage Report data?

A) Amazon Athena for SQL queries
B) Amazon QuickSight for dashboards
C) Amazon Redshift for data warehouse analysis
D) Amazon DynamoDB for real-time billing queries

**Answer: D**
CUR integrates natively with Athena (SQL queries on S3), QuickSight (dashboards), and Redshift (data warehouse). DynamoDB is not a standard CUR integration target, as CUR is delivered as CSV/Parquet files to S3.

---

**Question 8:**
A company delivers CUR to S3 and queries it with Athena. They notice query performance is poor due to the large size of the CUR files. What should they do to improve query performance?

A) Increase the Athena query timeout
B) Configure CUR to use Parquet format with compression
C) Move CUR data from S3 to EBS
D) Use S3 Select instead of Athena

**Answer: B**
CUR supports Parquet format with compression, which significantly improves Athena query performance through columnar storage and reduced data scanning. Parquet format is recommended for Athena integration.

---

**Question 9:**
A company needs to track costs by project across multiple AWS accounts. Different teams use different accounts but work on shared projects. Which approach enables accurate project-level cost tracking in CUR?

A) Create separate AWS accounts per project
B) Use cost allocation tags to tag resources by project and enable them in CUR
C) Use AWS Organizations OUs to group accounts by project
D) Use AWS Budgets with project-based budgets

**Answer: B**
Cost allocation tags (both AWS-generated and user-defined) can be applied to resources across accounts and enabled in CUR. This allows project-level cost analysis regardless of which account the resources reside in.

---

**Question 10:**
A company wants to compare their actual hourly EC2 costs against their Reserved Instance coverage to identify periods where On-Demand usage spikes. Which approach provides this analysis?

A) AWS Cost Explorer RI utilization report
B) CUR with hourly granularity analyzed via Athena, joining reservation and usage data
C) AWS Budgets reservation budget
D) CloudWatch EC2 billing metrics

**Answer: B**
CUR with hourly granularity contains both reservation and usage line items. By querying this data with Athena, you can analyze hourly On-Demand vs. Reserved usage patterns to identify when On-Demand spikes occur.

---

## 6. AWS Compute Optimizer e Right-Sizing

### AWS Compute Optimizer - Funcao
- Analisa metricas de utilizacao e recomenda **right-sizing**
- Usa ML para identificar recursos over-provisioned ou under-provisioned

### Recursos Analisados
- **EC2 Instances** - recomenda tipo de instancia otimo
- **EC2 Auto Scaling Groups** - recomenda configuracao
- **EBS Volumes** - recomenda tipo e tamanho de volume
- **Lambda Functions** - recomenda configuracao de memoria
- **ECS on Fargate** - recomenda CPU e memoria

### Requisitos
- Metricas CloudWatch de pelo menos 14 dias (idealmente 30 dias)
- Opt-in necessario

### EC2 Right-Sizing
- Usar **Compute Optimizer** e **Cost Explorer** para identificar instancias subutilizadas
- Considerar **Graviton instances** (ARM) - ate 40% melhor preco-performance
- Usar tipos de instancia corretos para o workload

### S3 Optimization
- **S3 Intelligent-Tiering** - automatiza movimentacao entre tiers
- **Lifecycle Policies** - mover para IA/Glacier baseado em idade
- **S3 Analytics** - analisa padroes de acesso para recomendar storage class
- **S3 Storage Lens** - visibilidade de uso e atividade

### Data Transfer Optimization
- **VPC Endpoints** - evitar NAT Gateway charges para servicos AWS
- **CloudFront** - reduz custos de data transfer (pricing de CDN e menor)
- **S3 Transfer Acceleration** - apenas para uploads que precisam de velocidade
- **Direct Connect** - data transfer pricing menor que internet

### NAT Gateway Costs
- Custo por hora + custo por GB processado
- **Otimizacao:** usar VPC Gateway Endpoints para S3/DynamoDB (gratuito)
- Colocar recursos que se comunicam na **mesma AZ** quando possivel

### Outros Savings
- **Elastic IPs** - cobrados quando **nao associados** a instancia rodando
- **EBS Snapshots** - deletar snapshots antigos e nao utilizados
- **Stopped EC2** - paga pelo EBS volume mesmo com instancia parada
- **Lambda** - otimizar memoria e duracao (paga por GB-second)

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Compute Optimizer](https://docs.aws.amazon.com/compute-optimizer/latest/ug/what-is-compute-optimizer.html)
- [EC2 Right-Sizing Recommendations](https://docs.aws.amazon.com/cost-management/latest/userguide/ce-rightsizing.html)
- [S3 Intelligent-Tiering](https://docs.aws.amazon.com/AmazonS3/latest/userguide/intelligent-tiering.html)
- [S3 Storage Lens](https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage_lens.html)
- [VPC Endpoints](https://docs.aws.amazon.com/vpc/latest/privatelink/vpc-endpoints.html)

### Practice Questions - Compute Optimizer and Right-Sizing

**Question 1:**
A company wants to identify over-provisioned EC2 instances and receive recommendations for the optimal instance type based on actual utilization. Which service should they use?

A) AWS Cost Explorer
B) AWS Compute Optimizer
C) AWS Trusted Advisor
D) AWS Budgets

**Answer: B**
AWS Compute Optimizer uses ML to analyze CloudWatch metrics and recommend optimal instance types. While Cost Explorer also provides right-sizing recommendations, Compute Optimizer is the dedicated service with more detailed analysis including specific instance type recommendations.

---

**Question 2:**
A company wants to automatically optimize their S3 storage costs for objects with unknown access patterns. Some objects are accessed frequently initially, then rarely after 30 days. Which approach requires the LEAST operational effort?

A) Create S3 Lifecycle Policies to transition objects to S3 Standard-IA after 30 days
B) Use S3 Intelligent-Tiering
C) Manually move objects to Glacier after 30 days
D) Use S3 Analytics and create custom Lifecycle Policies based on recommendations

**Answer: B**
S3 Intelligent-Tiering automatically moves objects between access tiers based on actual usage patterns with zero operational effort. No retrieval fees apply, and it handles the transition automatically without needing to define lifecycle rules.

---

**Question 3:**
A company discovers that their EC2 instances in private subnets are generating high NAT Gateway data processing charges when accessing S3. How can they reduce these costs?

A) Move the EC2 instances to public subnets
B) Create an S3 VPC Gateway Endpoint
C) Use S3 Transfer Acceleration
D) Enable S3 Requester Pays

**Answer: B**
S3 VPC Gateway Endpoints are free and route S3 traffic directly through the AWS network without going through the NAT Gateway. This eliminates NAT Gateway data processing charges for S3 traffic.

---

**Question 4:**
A company has several EC2 instances that were stopped 3 months ago but never terminated. A solutions architect notices ongoing charges related to these instances. What is the MOST likely source of these charges?

A) EC2 instance running charges
B) Elastic IP addresses and EBS volumes attached to the stopped instances
C) CloudWatch monitoring charges
D) Security group maintenance charges

**Answer: B**
Stopped EC2 instances do not incur compute charges, but EBS volumes attached to them continue to be charged. Additionally, Elastic IP addresses that are not associated with a running instance are charged. These are the most likely sources of ongoing costs.

---

**Question 5:**
A company runs Lambda functions with 1024 MB memory allocation. AWS Compute Optimizer recommends reducing memory to 256 MB. The functions currently execute in 2 seconds. What is the potential impact of following this recommendation?

A) The functions will cost 75% less with no performance impact
B) The functions may take longer to execute because Lambda allocates CPU proportionally to memory
C) The functions will fail because 256 MB is insufficient
D) There is no impact because Lambda pricing is based only on invocations

**Answer: B**
Lambda allocates CPU power proportionally to memory. Reducing memory from 1024 MB to 256 MB also reduces available CPU by 75%, which may increase execution time. The overall cost impact should be evaluated considering both memory and duration charges (GB-seconds).

---

**Question 6:**
A company uses Compute Optimizer and discovers that their EBS gp2 volumes are significantly under-utilized in IOPS. Which recommendation would MOST likely reduce costs?

A) Convert gp2 to io2 volumes
B) Convert gp2 to gp3 volumes with lower provisioned IOPS
C) Convert gp2 to st1 volumes
D) Increase the gp2 volume size for better IOPS

**Answer: B**
gp3 volumes allow you to independently configure IOPS and throughput at a lower base price than gp2. For under-utilized IOPS scenarios, gp3 with appropriately configured (lower) IOPS reduces costs while maintaining required performance.

---

**Question 7:**
A company serves static content from S3 to users worldwide. They are paying significant data transfer charges. Which change would MOST reduce data transfer costs?

A) Enable S3 Transfer Acceleration
B) Move the S3 bucket to a region closer to users
C) Use Amazon CloudFront as a CDN in front of S3
D) Enable S3 Requester Pays

**Answer: C**
CloudFront's data transfer pricing is significantly lower than direct S3 data transfer to the internet. CloudFront also caches content at edge locations, reducing the number of requests to the S3 origin, further reducing costs.

---

**Question 8:**
A company has a fleet of m5.2xlarge EC2 instances. Compute Optimizer recommends switching to m6g.2xlarge (Graviton). What is the primary benefit of this change?

A) Graviton instances provide better network performance only
B) Graviton instances offer up to 40% better price-performance ratio
C) Graviton instances are free under the AWS Free Tier
D) Graviton instances support Windows workloads natively

**Answer: B**
AWS Graviton processors (ARM-based) offer up to 40% better price-performance compared to equivalent x86 instances. This makes them an excellent choice for cost optimization when the application supports ARM architecture.

---

**Question 9:**
A company wants to analyze S3 access patterns across all their buckets in multiple accounts to identify optimization opportunities. Which S3 feature provides organization-wide visibility?

A) S3 Analytics
B) S3 Intelligent-Tiering
C) S3 Storage Lens
D) S3 Inventory

**Answer: C**
S3 Storage Lens provides organization-wide visibility into object storage usage and activity trends across multiple accounts and regions. It generates metrics and recommendations for optimization opportunities.

---

**Question 10:**
A company uses Direct Connect for connectivity to AWS. They also access S3 through a NAT Gateway. To reduce costs, the architect proposes using a VPC Gateway Endpoint for S3. Which statement is correct about this change?

A) VPC Gateway Endpoints cannot be used with Direct Connect
B) Traffic to S3 will still go through the NAT Gateway even with a Gateway Endpoint
C) The VPC Gateway Endpoint routes S3 traffic directly, eliminating NAT Gateway processing charges for S3
D) VPC Gateway Endpoints incur hourly charges similar to NAT Gateways

**Answer: C**
VPC Gateway Endpoints route traffic to S3 (and DynamoDB) directly through the AWS network, bypassing the NAT Gateway. Gateway Endpoints are free (no hourly or data processing charges), reducing costs significantly.
