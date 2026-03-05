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

### Modelos de Precificacao

| Modelo | Descricao | Desconto | Compromisso |
|--------|-----------|----------|-------------|
| **On-Demand** | Paga por hora/segundo, sem compromisso | 0% | Nenhum |
| **Reserved Instances** | 1 ou 3 anos, Standard ou Convertible | Ate 72% | Tipo de instancia/regiao |
| **Savings Plans** | Compromisso de gasto por hora ($/hr) | Ate 72% | Gasto por hora |
| **Spot Instances** | Capacidade nao utilizada da AWS | Ate 90% | Nenhum (pode ser interrompido) |
| **Dedicated Hosts** | Servidor fisico dedicado | Varia | Licenciamento BYOL |
| **Dedicated Instances** | Instancias em hardware dedicado | Varia | Isolamento de hardware |

**Spot Instances - pontos importantes:**
- Podem ser interrompidas com 2 minutos de aviso
- Ideais para workloads tolerantes a falhas (batch, data analysis, CI/CD)
- **Spot Fleet** = colecao de Spot + opcionalmente On-Demand
- **Spot Block** (descontinuado) - reservava por 1-6 horas

### Placement Groups

| Tipo | Comportamento | Caso de Uso |
|------|--------------|-------------|
| **Cluster** | Instancias na mesma rack/AZ | HPC, baixa latencia entre nos |
| **Spread** | Instancias em hardware distinto (max 7/AZ) | Alta disponibilidade critica |
| **Partition** | Instancias em particoes isoladas | Hadoop, Cassandra, Kafka |

---

## 2. AMIs e User Data

### AMIs (Amazon Machine Images)
- Template para lançar instancias (OS, software, configuracao)
- Tipos: **Public**, **AWS Marketplace**, **Custom (privada)**
- AMIs sao **regionais** - para usar em outra regiao, deve copiar
- Podem ser compartilhadas entre contas

### EC2 User Data
- Script executado **apenas uma vez** no primeiro boot da instancia
- Roda como **root**
- Usado para: instalar pacotes, baixar arquivos, iniciar servicos
- Limitado a 16 KB

### EC2 Instance Store vs EBS
- **Instance Store** - armazenamento efemero no hardware fisico (perdido ao parar/terminar)
- **EBS** - armazenamento persistente em rede (persiste apos parar)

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

---

## 4. Elastic Load Balancing (ELB)

### Application Load Balancer (ALB) - Layer 7
- Roteamento HTTP/HTTPS
- **Path-based routing** (`/api/*` -> target group A)
- **Host-based routing** (`api.example.com` -> target group B)
- **Query string/header routing**
- Suporta WebSocket e HTTP/2
- **Sticky Sessions** (affinity) via cookie
- Targets: EC2, ECS, Lambda, IP addresses
- Integra nativamente com **WAF**
- Suporta autenticacao (Cognito, OIDC)

### Network Load Balancer (NLB) - Layer 4
- TCP, UDP, TLS
- **Ultra-baixa latencia** (~100ms vs ~400ms do ALB)
- **IP estatico** por AZ (ou Elastic IP)
- Milhoes de requests por segundo
- Targets: EC2, IP addresses, ALB
- Preserva o IP de origem do cliente
- Ideal para: gaming, IoT, media streaming

### Gateway Load Balancer (GWLB) - Layer 3
- Deploy de appliances de rede de terceiros (firewalls, IDS/IPS)
- Opera na camada de rede (IP)
- Usa protocolo **GENEVE** na porta 6081
- Targets: EC2, IP addresses

### Conceitos Comuns
- **Cross-Zone Load Balancing** - distribui trafego igualmente entre todas AZs
  - ALB: habilitado por padrao (sem custo)
  - NLB/GWLB: desabilitado por padrao (custo por inter-AZ)
- **Connection Draining / Deregistration Delay** - tempo para completar requests in-flight (default 300s)
- **Health Checks** - verifica saude dos targets

---

## 5. AWS Lambda

### Caracteristicas
- Serverless - sem gerenciar servidores
- Paga por numero de requests + duracao (GB-second)
- Escala automaticamente (concorrente)

### Limites Importantes

| Limite | Valor |
|--------|-------|
| Timeout | Max 15 minutos |
| Memoria | 128 MB - 10 GB |
| Tamanho do pacote (zip) | 50 MB (compactado), 250 MB (descompactado) |
| Concorrencia por regiao | 1.000 (padrao, pode aumentar) |
| /tmp storage | 512 MB - 10 GB |

### Lambda@Edge e CloudFront Functions
- **Lambda@Edge** - executa em Edge Locations, ate 5s (viewer) / 30s (origin)
- **CloudFront Functions** - mais leve, ate 1ms, manipulacao de headers/URL

### Lambda em VPC
- Por padrao, Lambda roda fora da VPC
- Pode ser configurada para rodar dentro da VPC (acesso a RDS, ElastiCache)
- Precisa de **NAT Gateway** para acessar internet quando em VPC
- Usa ENIs (Elastic Network Interfaces) na subnet

### Integracao com outros servicos
- **Triggers:** S3, DynamoDB Streams, Kinesis, SQS, SNS, API Gateway, EventBridge, ALB
- **Destinations:** SQS, SNS, Lambda, EventBridge (para async invocations)

---

## 6. ECS, EKS e Fargate

### Amazon ECS (Elastic Container Service)
- Orquestracao de containers Docker
- **Task Definition** - blueprint do container (imagem, CPU, memoria, portas)
- **Service** - mantem numero desejado de tasks rodando
- **Launch Types:**
  - **EC2 Launch Type** - voce gerencia as instancias EC2
  - **Fargate Launch Type** - serverless (AWS gerencia a infraestrutura)

### Amazon EKS (Elastic Kubernetes Service)
- Kubernetes gerenciado pela AWS
- Suporta EC2 e Fargate como worker nodes
- Compativel com ferramentas Kubernetes existentes
- Ideal quando ja tem expertise em Kubernetes

### AWS Fargate
- Motor de computacao serverless para containers
- Funciona com ECS e EKS
- Sem necessidade de provisionar/gerenciar EC2
- Paga por vCPU e memoria usados pelo container

### Comparacao

| Aspecto | ECS + EC2 | ECS + Fargate | EKS |
|---------|-----------|---------------|-----|
| Gerenciamento | Voce gerencia EC2 | Serverless | Control plane gerenciado |
| Portabilidade | AWS-specific | AWS-specific | Multi-cloud/hybrid |
| Custo | Menor (gerencia EC2) | Paga por task | Mais caro |

---

## 7. Elastic Beanstalk

### Caracteristicas
- PaaS - deploy automatico de aplicacoes
- Suporta: Java, .NET, PHP, Node.js, Python, Ruby, Go, Docker
- Gerencia automaticamente: EC2, ASG, ELB, RDS, CloudWatch

### Tipos de Ambiente
- **Web Server Environment** - processa requests HTTP
- **Worker Environment** - processa tarefas de background (SQS)

### Deployment Policies

| Politica | Downtime | Velocidade | Rollback |
|----------|----------|-----------|----------|
| **All at once** | Sim | Rapido | Re-deploy |
| **Rolling** | Nao | Medio | Re-deploy |
| **Rolling with additional batch** | Nao | Medio | Re-deploy |
| **Immutable** | Nao | Lento | Terminar novas |
| **Traffic splitting** | Nao | Lento | Redirecionar trafego |
| **Blue/Green** | Nao | Medio | Swap URL |

---

## Pontos-Chave para o Exame

- **Spot Instances** = mais barato, mas pode ser interrompido (workloads tolerantes a falhas)
- **Reserved Instances** = compromisso de 1-3 anos, melhor para workloads estaveis
- **ALB** = Layer 7, path/host routing; **NLB** = Layer 4, IP estatico, ultra-rapido
- **Lambda timeout max** = 15 minutos; se precisa mais -> use ECS/EC2
- **Fargate** = serverless containers; **ECS com EC2** = mais controle, menor custo
- **ASG Target Tracking** = forma mais simples de auto scaling
- **Placement Group Cluster** = baixa latencia; **Spread** = alta disponibilidade
- Lambda em VPC precisa de **NAT Gateway** para internet

---

## Practice Questions

**Question 1:**
A company runs a batch processing job that can be interrupted and restarted without data loss. The job typically takes 3-4 hours to complete. Which EC2 purchasing option provides the MOST cost-effective solution?

A) On-Demand Instances
B) Reserved Instances
C) Spot Instances
D) Dedicated Hosts

**Answer: C**
Spot Instances offer up to 90% discount and are ideal for fault-tolerant, interruptible workloads like batch processing. The 2-minute interruption notice is sufficient for the application to checkpoint and restart.

---

**Question 2:**
A solutions architect needs to design a system that routes HTTP requests to different microservices based on the URL path. Which load balancer type should be used?

A) Classic Load Balancer
B) Network Load Balancer
C) Application Load Balancer
D) Gateway Load Balancer

**Answer: C**
ALB operates at Layer 7 and supports path-based routing, allowing requests to be routed to different target groups based on the URL path (e.g., /api/* to one service, /web/* to another).

---

**Question 3:**
An application requires a static IP address for whitelisting by a partner company's firewall, while also handling millions of requests per second with ultra-low latency. Which load balancer should be used?

A) Application Load Balancer
B) Network Load Balancer
C) Gateway Load Balancer
D) Classic Load Balancer

**Answer: B**
NLB provides a static IP per AZ (or Elastic IP), handles millions of requests per second, and offers ultra-low latency (~100ms). It's ideal when clients need to whitelist specific IPs.

---

**Question 4:**
A Lambda function needs to access an Amazon RDS database in a private subnet. After configuring the Lambda to run in the VPC, the function can no longer access external APIs on the internet. What should the architect do?

A) Attach an Internet Gateway to the Lambda function
B) Deploy a NAT Gateway in a public subnet and update the route table
C) Enable VPC peering with the internet
D) Use a VPC endpoint for the external API

**Answer: B**
Lambda functions in a VPC lose internet access by default. A NAT Gateway in a public subnet with proper route table configuration allows the Lambda function to access the internet while remaining in the private subnet.

---

**Question 5:**
A company wants to deploy a containerized application without managing the underlying infrastructure. The team has no Kubernetes experience. Which solution is MOST appropriate?

A) Amazon EKS with EC2 nodes
B) Amazon ECS with Fargate
C) Amazon EC2 with Docker installed
D) Amazon EKS with Fargate

**Answer: B**
ECS with Fargate is serverless (no infrastructure management) and is the simpler container orchestration option when the team has no Kubernetes experience. EKS would add unnecessary complexity.

---

**Question 6:**
An Auto Scaling group needs to handle predictable traffic patterns that increase every day at 8 AM and decrease at 6 PM. Which scaling policy is MOST appropriate?

A) Target Tracking scaling
B) Step Scaling
C) Scheduled Scaling
D) Simple Scaling

**Answer: C**
Scheduled Scaling allows you to define scaling actions at specific times. For predictable, time-based patterns, this is the most appropriate choice as it proactively scales before the traffic arrives.

---

**Question 7:**
A company needs to run a high-performance computing (HPC) application that requires low-latency network communication between nodes. Which placement group strategy should be used?

A) Spread
B) Partition
C) Cluster
D) Default (no placement group)

**Answer: C**
Cluster placement groups place instances close together in the same rack within a single AZ, providing the lowest network latency and highest throughput between instances, which is essential for HPC workloads.

---

**Question 8:**
A Lambda function processes images uploaded to S3. The processing takes approximately 20 minutes per image. How should the architect redesign this solution?

A) Increase the Lambda timeout to 20 minutes
B) Use Lambda with provisioned concurrency
C) Process the images using an ECS Fargate task triggered by S3 events
D) Use Lambda@Edge for faster processing

**Answer: C**
Lambda has a maximum timeout of 15 minutes, so it cannot handle 20-minute processing. ECS Fargate tasks can run for as long as needed and can be triggered by S3 events via EventBridge.

---

**Question 9:**
A company wants to deploy a new version of their Elastic Beanstalk application with zero downtime and the ability to quickly roll back if issues are detected. Which deployment policy should they use?

A) All at once
B) Rolling
C) Immutable
D) In-place

**Answer: C**
Immutable deployment creates a completely new set of instances with the new version. If issues are detected, rollback is fast — simply terminate the new instances. It ensures zero downtime during deployment.

---

**Question 10:**
An application uses an Auto Scaling group behind an ALB. During scale-in events, users report that their active sessions are being dropped. What should the architect configure to resolve this?

A) Enable Cross-Zone Load Balancing
B) Increase the health check interval
C) Enable Connection Draining (Deregistration Delay) on the target group
D) Enable Sticky Sessions on the target group

**Answer: C**
Connection Draining (Deregistration Delay) allows in-flight requests to complete before instances are deregistered from the target group during scale-in events, preventing active sessions from being dropped.
