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

---

## 2. Reserved Instances (RI)

### Tipos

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

---

## 3. Savings Plans

### Tipos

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

---

## 4. Spot Instances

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

---

## 5. AWS Cost Explorer

### Funcionalidades
- Visualizacao de custos e uso ao longo do tempo
- **Forecasting** - previsao de gastos futuros (ate 12 meses)
- Filtros: servico, conta, tag, regiao, tipo de instancia
- Agrupamento por dimensao (servico, tipo de uso, etc.)

### Recomendacoes
- **Reserved Instance Recommendations** - sugere RIs baseado no uso
- **Savings Plans Recommendations** - sugere Savings Plans otimos
- **Right-sizing Recommendations** - sugere redimensionamento de EC2 (requer CloudWatch Agent)

---

## 6. AWS Budgets

### Tipos de Budget

| Tipo | Monitora |
|------|----------|
| **Cost Budget** | Gasto total vs limite |
| **Usage Budget** | Uso de recurso vs limite |
| **Reservation Budget** | Utilizacao de RIs |
| **Savings Plans Budget** | Utilizacao de Savings Plans |

### Alertas
- Ate 5 alertas por budget
- Baseados em: valor real (actual) ou previsto (forecasted)
- Acoes automaticas: aplicar IAM policy, aplicar SCP, parar EC2

### Budget Actions
- Resposta automatica quando threshold e atingido
- Acoes: aplicar IAM policy restritiva, desanexar policy, parar EC2
- Requer aprovacao (manual) ou pode ser automatico

---

## 7. AWS Cost and Usage Report (CUR)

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

---

## 8. AWS Compute Optimizer

### Funcao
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

---

## 9. Right-Sizing e Estrategias de Otimizacao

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

---

## Pontos-Chave para o Exame

- **Spot Instances** = ate 90% desconto, pode ser interrompido; **RI** = ate 72%, compromisso
- **Compute Savings Plans** = mais flexivel (EC2, Fargate, Lambda); **EC2 Instance SP** = familia fixa
- **Standard RI** > desconto > **Convertible RI** (mas menos flexivel)
- **All Upfront** = maior desconto; **No Upfront** = menor desconto
- **Inbound data transfer** = gratuito; **Outbound** = pago
- **Gateway Endpoint** para S3/DynamoDB = gratuito (evita custo do NAT Gateway)
- **Compute Optimizer** = right-sizing com ML; **Cost Explorer** = visualizacao + recomendacoes
- **CUR** = relatorio mais detalhado de billing; integra com Athena/QuickSight
- **Budgets** = alertas e acoes automaticas quando custo excede limite

---

## Practice Questions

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
A company discovers that their EC2 instances in private subnets are generating high NAT Gateway data processing charges when accessing S3. How can they reduce these costs?

A) Move the EC2 instances to public subnets
B) Create an S3 VPC Gateway Endpoint
C) Use S3 Transfer Acceleration
D) Enable S3 Requester Pays

**Answer: B**
S3 VPC Gateway Endpoints are free and route S3 traffic directly through the AWS network without going through the NAT Gateway. This eliminates NAT Gateway data processing charges for S3 traffic.

---

**Question 4:**
A company wants to receive an alert when their monthly AWS spending exceeds $10,000 and automatically restrict the ability to launch new EC2 instances. Which service should they use?

A) AWS Cost Explorer with email notifications
B) AWS Budgets with Budget Actions
C) AWS CloudWatch Billing Alarm
D) AWS Trusted Advisor with SNS notification

**Answer: B**
AWS Budgets can set cost thresholds with alerts and trigger Budget Actions (like applying restrictive IAM policies or SCPs) when the threshold is exceeded. CloudWatch Billing Alarms can only send notifications, not take automated actions.

---

**Question 5:**
A company needs to analyze their detailed billing data, including per-resource costs and tags, using SQL queries. Which combination should they use?

A) AWS Cost Explorer with filtering
B) AWS Cost and Usage Report (CUR) with Amazon Athena
C) AWS Budgets with custom reports
D) AWS Trusted Advisor with Cost Optimization checks

**Answer: B**
CUR provides the most detailed billing data (per-resource, per-hour, with tags). Delivered to S3, it can be queried directly using Athena with SQL for custom analysis.

---

**Question 6:**
A development team runs CI/CD pipelines that process build jobs. The jobs can be restarted if interrupted. Builds are bursty - heavy during business hours, minimal at night. Which is the MOST cost-effective EC2 strategy?

A) On-Demand Instances
B) Reserved Instances
C) Spot Instances with Auto Scaling
D) Dedicated Hosts

**Answer: C**
CI/CD builds are fault-tolerant (can be restarted), bursty, and don't run continuously - making them ideal for Spot Instances with up to 90% discount. Auto Scaling handles the variable demand.

---

**Question 7:**
A company wants to identify over-provisioned EC2 instances and receive recommendations for the optimal instance type based on actual utilization. Which service should they use?

A) AWS Cost Explorer
B) AWS Compute Optimizer
C) AWS Trusted Advisor
D) AWS Budgets

**Answer: B**
AWS Compute Optimizer uses ML to analyze CloudWatch metrics and recommend optimal instance types. While Cost Explorer also provides right-sizing recommendations, Compute Optimizer is the dedicated service with more detailed analysis.

---

**Question 8:**
A company has Reserved Instances that are only 40% utilized. What should they do to optimize costs?

A) Convert them to Spot Instances
B) Sell unused RIs on the EC2 Reserved Instance Marketplace
C) Terminate the RIs
D) Increase the instance size

**Answer: B**
Unused Standard Reserved Instances can be sold on the Reserved Instance Marketplace to recoup costs. You cannot "terminate" or "convert" RIs to other types (unless they are Convertible RIs, which cannot be sold on the marketplace).

---

**Question 9:**
Which of the following data transfer scenarios is FREE of charge?

A) Data transfer from EC2 in us-east-1 to S3 in eu-west-1
B) Data transfer between two EC2 instances in different Availability Zones
C) Data transfer from the internet into an S3 bucket
D) Data transfer from EC2 to the internet

**Answer: C**
Inbound data transfer from the internet to AWS (including S3) is always free. All outbound transfers and cross-AZ/cross-region transfers incur charges.

---

**Question 10:**
A company wants to automatically optimize their S3 storage costs for objects with unknown access patterns. Some objects are accessed frequently initially, then rarely after 30 days. Which approach requires the LEAST operational effort?

A) Create S3 Lifecycle Policies to transition objects to S3 Standard-IA after 30 days
B) Use S3 Intelligent-Tiering
C) Manually move objects to Glacier after 30 days
D) Use S3 Analytics and create custom Lifecycle Policies based on recommendations

**Answer: B**
S3 Intelligent-Tiering automatically moves objects between access tiers based on actual usage patterns with zero operational effort. No retrieval fees apply, and it handles the transition automatically without needing to define lifecycle rules.
