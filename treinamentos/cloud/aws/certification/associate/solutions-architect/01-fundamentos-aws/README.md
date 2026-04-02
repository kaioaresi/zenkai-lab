# Modulo 01 - Fundamentos AWS

## 1. Conceitos de Cloud Computing

### Definicao
Cloud Computing e a entrega sob demanda de recursos de TI pela internet com precificacao pay-as-you-go. Em vez de comprar, possuir e manter data centers e servidores fisicos, voce pode acessar servicos de tecnologia como poder computacional, armazenamento e bancos de dados conforme a necessidade, atraves de um provedor de nuvem como a AWS.

### Modelos de Servico

| Modelo | Voce gerencia | AWS gerencia | Exemplos |
|--------|--------------|--------------|----------|
| **IaaS** | OS, apps, dados, middleware, runtime | Hardware, rede, virtualizacao | EC2, VPC, EBS |
| **PaaS** | Apps e dados | Tudo abaixo (OS, runtime, middleware, infra) | Elastic Beanstalk, RDS, App Runner |
| **SaaS** | Apenas dados/config | Tudo | WorkMail, Chime, Amazon Connect |

**Dica para o exame:** A principal diferenca entre os modelos esta no nivel de controle vs conveniencia. IaaS da mais controle, SaaS da mais conveniencia. PaaS fica no meio.

### Modelos de Implantacao

- **Public Cloud** - Recursos 100% na nuvem (AWS, Azure, GCP). Toda a infraestrutura esta no provedor de nuvem.
- **Private Cloud** - Infraestrutura dedicada on-premises com tecnologias de nuvem (OpenStack, VMware, AWS Outposts). Tambem chamada de "on-premises cloud" ou "cloud privada".
- **Hybrid Cloud** - Combinacao de on-premises + nuvem publica, com orquestracao entre os dois ambientes. Exemplo: dados sensiveis on-premises e burst de capacidade na AWS.
- **Multi-Cloud** - Uso de multiplos provedores de nuvem simultaneamente (ex: AWS + Azure).

### Vantagens da Cloud (6 vantagens da AWS)
1. **Troca de CAPEX por OPEX** - Sem investimento inicial em hardware; pague apenas pelo que consumir
2. **Beneficio de economia de escala massiva** - Custos menores porque a AWS agrega uso de centenas de milhares de clientes
3. **Parar de adivinhar capacidade** - Escale para cima ou para baixo conforme a demanda real
4. **Aumentar velocidade e agilidade** - Novos recursos de TI estao a um clique de distancia, reduzindo o tempo de semanas para minutos
5. **Parar de gastar dinheiro mantendo data centers** - Foque no que diferencia seu negocio, nao na infraestrutura
6. **Alcance global em minutos** - Implante sua aplicacao em multiplas regioes ao redor do mundo com poucos cliques

### 📖 Leitura Recomendada - Documentacao Oficial

- [What is Cloud Computing?](https://aws.amazon.com/what-is-cloud-computing/)
- [Types of Cloud Computing](https://aws.amazon.com/types-of-cloud-computing/)
- [Six Advantages of Cloud Computing](https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html)
- [AWS Cloud Value Framework](https://aws.amazon.com/executive-insights/content/realizing-business-value-with-aws/)

### Practice Questions - Cloud Computing Concepts

**Question 1:**
A company is running a legacy application on physical servers in its own data center. The CTO wants to move to the cloud but is concerned about the large upfront cost of purchasing reserved capacity. Which advantage of cloud computing BEST addresses this concern?

A) Increase speed and agility
B) Stop guessing capacity
C) Trade fixed expense for variable expense
D) Benefit from massive economies of scale

**Answer: C**
Trading CAPEX (fixed expense/capital expenditure) for OPEX (variable expense/operational expenditure) means the company pays only for what it consumes instead of making large upfront investments. This directly addresses the concern about upfront costs.

---

**Question 2:**
A startup wants to deploy a web application. The development team wants full control over the operating system and runtime environment but does not want to manage the underlying hardware. Which cloud service model should they use?

A) SaaS
B) PaaS
C) IaaS
D) FaaS

**Answer: C**
IaaS (Infrastructure as a Service) provides virtualized computing resources over the internet. The customer manages the OS, applications, and data, while the cloud provider manages the hardware, networking, and virtualization. EC2 is a prime example.

---

**Question 3:**
A solutions architect is explaining cloud deployment models to a client. The client has strict regulatory requirements that some data must remain on-premises, but they want to use AWS for compute-intensive batch processing during peak periods. Which deployment model is MOST appropriate?

A) Public Cloud
B) Private Cloud
C) Multi-Cloud
D) Hybrid Cloud

**Answer: D**
Hybrid Cloud combines on-premises infrastructure with public cloud resources. This allows the company to keep sensitive data on-premises while leveraging AWS for burst capacity during peak processing periods.

---

**Question 4:**
Which of the following are advantages of cloud computing according to AWS? (Select TWO)

A) Trade variable expense for fixed expense
B) Benefit from massive economies of scale
C) Guarantee 100% uptime for all services
D) Go global in minutes
E) Eliminate all security responsibilities

**Answer: B, D**
"Benefit from massive economies of scale" and "Go global in minutes" are two of the six advantages of cloud computing. Cloud computing does NOT trade variable for fixed (it's the opposite), does NOT guarantee 100% uptime, and does NOT eliminate all security responsibilities (shared responsibility model).

---

**Question 5:**
A company uses Amazon RDS for its database. In this scenario, which cloud service model is being used?

A) IaaS
B) PaaS
C) SaaS
D) On-premises

**Answer: B**
Amazon RDS is a PaaS (Platform as a Service) offering. AWS manages the underlying infrastructure, operating system, and database engine patching. The customer manages the data, user accounts, and database configuration.

---

**Question 6:**
A retail company experiences unpredictable traffic spikes during holiday seasons. Currently, they maintain enough server capacity for peak periods, resulting in idle resources most of the year. Which advantage of cloud computing would MOST help reduce wasted spending?

A) Benefit from massive economies of scale
B) Trade fixed expense for variable expense
C) Stop guessing capacity
D) Go global in minutes

**Answer: C**
"Stop guessing capacity" directly addresses the problem of maintaining idle resources. With cloud computing, the company can scale up during peak periods and scale down during off-peak periods, eliminating the need to provision for worst-case scenarios.

---

**Question 7:**
An organization wants to use Amazon Elastic Beanstalk to deploy its Java web application. The developers want to focus solely on writing code without managing servers. Which cloud service model does Elastic Beanstalk represent?

A) IaaS
B) PaaS
C) SaaS
D) DaaS

**Answer: B**
Elastic Beanstalk is a PaaS offering. Developers upload their code and Beanstalk handles deployment, capacity provisioning, load balancing, and application health monitoring. The underlying infrastructure is fully managed by AWS.

---

**Question 8:**
A global financial services company must use two different cloud providers to avoid vendor lock-in and meet compliance requirements from different regulators. Which deployment model describes this approach?

A) Hybrid Cloud
B) Private Cloud
C) Multi-Cloud
D) Public Cloud

**Answer: C**
Multi-Cloud refers to using multiple cloud providers simultaneously. This is distinct from Hybrid Cloud (on-premises + public cloud). The company is using two public cloud providers to meet compliance and avoid vendor lock-in.

---

**Question 9:**
Which statement about cloud computing pricing models is correct?

A) Cloud computing requires minimum 1-year contracts for all services
B) Cloud computing uses a pay-as-you-go model where you pay only for resources consumed
C) Cloud computing is always cheaper than on-premises for every workload
D) Cloud computing eliminates all operational expenses

**Answer: B**
Cloud computing uses a pay-as-you-go (PAYG) pricing model. You pay only for the resources you consume, with no upfront commitment required for most services. It is not always cheaper than on-premises for every workload, and it does not eliminate all operational expenses.

---

**Question 10:**
A company currently operates its own data center using VMware. They want to maintain the same VMware-based management while getting benefits of cloud infrastructure. Which deployment approach BEST fits this scenario?

A) Full migration to Public Cloud using EC2
B) Multi-Cloud deployment
C) Hybrid Cloud using AWS Outposts or VMware Cloud on AWS
D) Continue with Private Cloud only

**Answer: C**
A Hybrid Cloud approach using services like AWS Outposts or VMware Cloud on AWS allows the company to maintain VMware-based management while extending to AWS cloud infrastructure. This provides a bridge between on-premises VMware environments and AWS.

---

## 2. Modelo de Responsabilidade Compartilhada

### Regra geral: "Security OF the cloud" vs "Security IN the cloud"

**AWS e responsavel por (Security OF the cloud):**
- Hardware fisico e infraestrutura global
- Rede, data centers, regioes, AZs
- Software de virtualizacao (hypervisor)
- Servicos gerenciados (patches do RDS, etc.)
- Seguranca fisica dos data centers (vigilancia, controle de acesso, destruicao de discos)

**Cliente e responsavel por (Security IN the cloud):**
- Dados do cliente e criptografia
- Configuracao de rede (Security Groups, NACLs)
- Gerenciamento de identidade e acesso (IAM)
- Patches do OS (em EC2)
- Firewall e configuracao de rede
- Aplicacoes e codigo
- Configuracao de logging e monitoramento

### Responsabilidade varia por servico

| Servico | Cliente gerencia | AWS gerencia |
|---------|-----------------|--------------|
| **EC2** | OS, patches, firewall, dados, aplicacoes | Hardware, hypervisor, rede fisica |
| **RDS** | Dados, usuarios, security groups, criptografia config | OS, patches do engine, infraestrutura |
| **S3** | Dados, permissoes (bucket policies, ACLs), criptografia | Infraestrutura, durabilidade, disponibilidade |
| **Lambda** | Codigo, configuracao, IAM, triggers | Tudo mais (runtime, OS, scaling, patching) |
| **DynamoDB** | Dados, permissoes IAM, criptografia config | Tudo da infraestrutura, OS, replicacao |

**Regra pratica:** Quanto mais gerenciado o servico, menos responsabilidade para o cliente. EC2 (IaaS) = mais responsabilidade do cliente. Lambda (serverless) = menos responsabilidade do cliente.

### Controles Compartilhados
Algumas responsabilidades sao compartilhadas entre AWS e cliente:
- **Patch Management** - AWS faz patch da infraestrutura, cliente faz patch do guest OS e aplicacoes
- **Configuration Management** - AWS configura infraestrutura, cliente configura seus workloads e aplicacoes
- **Awareness & Training** - Ambas as partes devem treinar seus funcionarios

### 📖 Leitura Recomendada - Documentacao Oficial

- [Shared Responsibility Model](https://aws.amazon.com/compliance/shared-responsibility-model/)
- [AWS Security Best Practices](https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/welcome.html)
- [AWS Compliance Programs](https://aws.amazon.com/compliance/programs/)

### Practice Questions - Shared Responsibility Model

**Question 1:**
A company is running a production database on Amazon RDS for MySQL. According to the AWS Shared Responsibility Model, which of the following is the customer's responsibility?

A) Patching the underlying operating system of the RDS instance
B) Managing the database user accounts and their permissions
C) Replacing failed hardware in the data center hosting the RDS instance
D) Patching the MySQL database engine

**Answer: B**
For managed services like RDS, AWS handles OS patching, engine patching, and hardware management. The customer is responsible for managing database user accounts, data, security group configurations, and encryption settings.

---

**Question 2:**
A solutions architect is deploying a web application on Amazon EC2 instances. According to the Shared Responsibility Model, which of the following are the CUSTOMER's responsibility? (Select TWO)

A) Ensuring the physical security of the data center
B) Installing security patches on the guest operating system
C) Managing the hypervisor software
D) Configuring security group and NACL rules
E) Maintaining the network infrastructure connecting AZs

**Answer: B, D**
For EC2 (IaaS), the customer is responsible for guest OS patching and network configuration (security groups/NACLs). AWS handles physical security, hypervisor management, and the underlying network infrastructure.

---

**Question 3:**
A company is using AWS Lambda to process events from an S3 bucket. Under the Shared Responsibility Model, which of the following is AWS responsible for?

A) Writing the Lambda function code
B) Configuring the S3 event trigger
C) Managing the runtime operating system and patching it
D) Setting the IAM execution role for the Lambda function

**Answer: C**
For serverless services like Lambda, AWS manages the runtime environment, operating system, and all patching. The customer is responsible for the function code, IAM roles, and event trigger configuration.

---

**Question 4:**
A security auditor asks: "Who is responsible for encrypting data stored in Amazon S3?" What is the correct answer according to the Shared Responsibility Model?

A) AWS is solely responsible for all encryption
B) The customer is responsible for enabling and configuring encryption
C) Encryption is optional and neither party is responsible
D) AWS automatically encrypts all data without customer involvement

**Answer: B**
Data encryption in S3 is the customer's responsibility. While AWS provides the encryption mechanisms (SSE-S3, SSE-KMS, SSE-C, client-side encryption) and now enables SSE-S3 by default for new objects, the customer is responsible for choosing and configuring the appropriate encryption strategy for their data.

---

**Question 5:**
Which of the following is a shared control between AWS and the customer?

A) Physical security of data centers
B) Patch management
C) Customer data encryption
D) Disposal of disk drives

**Answer: B**
Patch management is a shared control. AWS is responsible for patching the underlying infrastructure and managed services, while the customer is responsible for patching the guest OS and applications. Physical security and disk disposal are solely AWS responsibilities.

---

**Question 6:**
A company deploys a containerized application using Amazon ECS on EC2 launch type. Which of the following is the customer responsible for?

A) Managing the underlying physical servers
B) Patching the EC2 instance operating system
C) Maintaining the ECS control plane
D) Securing the AWS global network infrastructure

**Answer: B**
When using ECS with EC2 launch type, the customer is responsible for the EC2 instances, including OS patching, security group configuration, and instance management. AWS manages the ECS control plane and physical infrastructure. Note: With Fargate launch type, AWS would handle the OS patching.

---

**Question 7:**
An organization is concerned about the physical destruction of storage devices that contained their sensitive data. According to the Shared Responsibility Model, who is responsible for media disposal?

A) The customer must physically destroy the storage devices
B) AWS is responsible for secure decommissioning and disposal of storage devices
C) A third-party auditor is responsible
D) Both the customer and AWS share this responsibility equally

**Answer: B**
AWS is responsible for the secure decommissioning and destruction of storage media. AWS follows industry standards for media sanitization and provides compliance reports (SOC, ISO) to verify these practices.

---

**Question 8:**
A startup is using Amazon DynamoDB for their application data. Which of the following is the startup's responsibility under the Shared Responsibility Model?

A) Managing the DynamoDB cluster infrastructure
B) Replicating data across Availability Zones
C) Controlling access to DynamoDB tables using IAM policies
D) Patching the underlying operating system running DynamoDB

**Answer: C**
DynamoDB is a fully managed (serverless) service. AWS handles all infrastructure management, replication, and OS patching. The customer is responsible for data management, access control through IAM policies, and encryption configuration.

---

**Question 9:**
Which of the following BEST describes AWS's responsibility under the Shared Responsibility Model?

A) Configuring customer VPC security groups
B) Managing IAM user permissions and policies
C) Securing the global infrastructure including hardware, software, networking, and facilities
D) Encrypting customer data at rest in S3

**Answer: C**
AWS is responsible for securing the global infrastructure that runs all services offered in the AWS Cloud, including hardware, software, networking, and facilities. All other options listed are customer responsibilities.

---

**Question 10:**
A company uses both Amazon EC2 and AWS Lambda in their architecture. How does the Shared Responsibility Model differ between these two services?

A) The customer has the same responsibilities for both services
B) The customer has more responsibility with Lambda because it runs custom code
C) The customer has more responsibility with EC2 because they must manage the operating system
D) AWS has no responsibility for either service beyond providing hardware

**Answer: C**
With EC2 (IaaS), the customer is responsible for the OS, patching, security configuration, and networking. With Lambda (serverless), AWS manages the runtime, OS, and scaling. The customer's responsibility with Lambda is limited to function code, IAM, and configuration.

---

## 3. AWS Global Infrastructure

### Regioes (Regions)
- Area geografica com 2 ou mais AZs (maioria tem 3+)
- Completamente isoladas entre si para tolerancia a falhas
- Criterios para escolha de regiao (ordem de prioridade no exame):
  1. **Compliance/Regulatorio** - requisitos legais de localizacao de dados
  2. **Latencia** - proximidade com os usuarios finais
  3. **Servicos disponiveis** - nem todos os servicos estao em todas as regioes
  4. **Custo** - precos variam entre regioes (us-east-1 costuma ser mais barato)
- Exemplos: us-east-1 (N. Virginia), sa-east-1 (Sao Paulo), eu-west-1 (Ireland)

### Zonas de Disponibilidade (Availability Zones - AZs)
- 1 ou mais data centers com energia, rede e conectividade redundantes
- Separadas fisicamente (dezenas de km) dentro de uma regiao
- Conectadas por rede de alta velocidade e baixa latencia (fibra dedicada)
- Projetar para **Multi-AZ** = alta disponibilidade
- Os nomes das AZs sao mapeados aleatoriamente para cada conta (us-east-1a de uma conta pode ser um data center diferente de us-east-1a de outra conta)

### Local Zones
- Extensao de uma regiao para areas metropolitanas
- Colocam computacao, armazenamento e banco de dados mais perto dos usuarios finais
- Ideal para aplicacoes que precisam de latencia de milissegundos de um digito
- Exemplos de uso: renderizacao de video em tempo real, gaming, machine learning inference
- Gerenciadas como extensao da regiao "pai"

### Wavelength Zones
- Infraestrutura AWS embutida em redes 5G de operadoras de telecomunicacoes
- Latencia ultra-baixa para dispositivos moveis e IoT conectados a redes 5G
- Casos de uso: streaming de video interativo, jogos em nuvem via 5G, AR/VR movel

### Edge Locations
- Pontos de presenca (PoPs) para CloudFront e Route 53
- 400+ edge locations globalmente
- Usadas para cache de conteudo (CDN) e resolucao DNS
- Lambda@Edge e CloudFront Functions rodam aqui
- Regional Edge Caches ficam entre o servidor de origem e as Edge Locations para conteudo menos acessado

### AWS Outposts
- Hardware AWS instalado no data center do cliente
- Permite rodar servicos AWS on-premises
- Oferece a mesma infraestrutura, APIs e ferramentas da AWS
- Ideal para workloads que precisam ficar on-premises por requisitos de latencia ou residencia de dados

### Resumo hierarquico
```
AWS Global Infrastructure
├── Regions (30+)
│   ├── Availability Zones (3+ por regiao)
│   │   └── Data Centers
│   └── Local Zones
├── Wavelength Zones (dentro de redes 5G)
├── Edge Locations (400+)
│   └── Regional Edge Caches
└── Outposts (on-premises)
```

### Conceitos importantes para o exame
- **Multi-AZ** = Alta Disponibilidade (HA) dentro de uma regiao
- **Multi-Region** = Disaster Recovery (DR) e/ou baixa latencia global
- **Edge Locations** != AZs (sao infraestruturas completamente diferentes)

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Global Infrastructure](https://aws.amazon.com/about-aws/global-infrastructure/)
- [Regions and Availability Zones](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html)
- [AWS Local Zones](https://aws.amazon.com/about-aws/global-infrastructure/localzones/)
- [AWS Wavelength](https://aws.amazon.com/wavelength/)
- [Amazon CloudFront Infrastructure - Edge Locations](https://aws.amazon.com/cloudfront/features/)
- [AWS Outposts](https://aws.amazon.com/outposts/)

### Practice Questions - AWS Global Infrastructure

**Question 1:**
A company needs to deploy an application that must comply with data sovereignty regulations requiring all data to remain within a specific country. Which AWS concept should the solutions architect consider FIRST?

A) Availability Zones
B) Edge Locations
C) AWS Regions
D) Local Zones

**Answer: C**
AWS Regions are geographically isolated areas. By selecting a Region within the required country, you ensure data sovereignty compliance. Compliance/regulatory requirements should always be the FIRST consideration when choosing a Region.

---

**Question 2:**
A solutions architect is designing a highly available web application. The application must continue to operate even if an entire data center fails. What is the MINIMUM architecture that meets this requirement?

A) Deploy the application in a single AZ with multiple EC2 instances
B) Deploy the application across at least two AZs within a Region
C) Deploy the application across two AWS Regions
D) Deploy the application on multiple Edge Locations

**Answer: B**
Deploying across at least two AZs within a Region ensures that the application remains available even if one AZ (which contains one or more data centers) fails. Multi-Region would provide disaster recovery but is not the minimum requirement for surviving a data center failure.

---

**Question 3:**
A gaming company needs to provide ultra-low latency experiences for players using 5G mobile devices. Which AWS infrastructure component should the solutions architect use?

A) Local Zones
B) Edge Locations
C) Wavelength Zones
D) Availability Zones

**Answer: C**
Wavelength Zones are embedded within telecommunications providers' 5G networks, providing single-digit millisecond latency for applications accessed from 5G devices. Local Zones provide low latency but are not specifically integrated with 5G carrier networks.

---

**Question 4:**
A media company needs to deliver video content to viewers worldwide with the lowest possible latency. Which AWS infrastructure is specifically designed for content delivery?

A) AWS Regions
B) Availability Zones
C) Edge Locations with Amazon CloudFront
D) Local Zones

**Answer: C**
Edge Locations are part of the Amazon CloudFront CDN network, with 400+ points of presence globally. They are specifically designed to cache and deliver content close to end users, minimizing latency for content delivery.

---

**Question 5:**
A company operates in us-east-1 and wants to extend compute capacity to a metropolitan area where they have many users who need single-digit millisecond latency. They do NOT need 5G integration. Which AWS infrastructure should they use?

A) Deploy in a different Region
B) Use AWS Local Zones
C) Use Wavelength Zones
D) Use Edge Locations

**Answer: B**
AWS Local Zones extend a Region's compute, storage, and database services to specific metropolitan areas for single-digit millisecond latency. They do not require 5G integration (that would be Wavelength Zones). Edge Locations are for CDN caching only.

---

**Question 6:**
Which of the following are valid criteria for choosing an AWS Region? (Select TWO)

A) The Region with the most Availability Zones always provides the best performance
B) Compliance requirements may mandate data storage in a specific Region
C) Service availability, as not all AWS services are available in every Region
D) Edge Location count within the Region
E) The number of customers already using that Region

**Answer: B, C**
Compliance requirements and service availability are two of the four key criteria for Region selection (along with latency and cost). The number of AZs, Edge Locations (which are separate from Regions), and existing customer count are not valid selection criteria.

---

**Question 7:**
A solutions architect needs to design a disaster recovery architecture for a critical application. The current deployment is in us-east-1. What should the architect implement for disaster recovery?

A) Deploy across multiple AZs within us-east-1
B) Deploy a backup in a separate AWS Region such as us-west-2
C) Use Edge Locations for failover
D) Use Local Zones as a disaster recovery target

**Answer: B**
Multi-Region deployment is the correct approach for disaster recovery. Multi-AZ provides high availability within a Region but does not protect against a full Region outage. Edge Locations and Local Zones are not designed for disaster recovery.

---

**Question 8:**
Which statement about AWS Availability Zones is correct?

A) Each AZ consists of exactly one data center
B) AZ names like us-east-1a map to the same physical data center for all AWS accounts
C) AZs within a Region are connected by high-speed, low-latency networking
D) AZs in different Regions can be connected directly

**Answer: C**
AZs within a Region are connected by high-speed, low-latency fiber networking. Each AZ consists of one or MORE data centers (not exactly one). AZ name mappings are randomized across accounts. AZs in different Regions are isolated from each other.

---

**Question 9:**
A company wants to run AWS services using AWS APIs in their own on-premises data center due to strict data residency requirements. Which AWS service enables this?

A) AWS Local Zones
B) AWS Wavelength
C) AWS Outposts
D) Amazon CloudFront

**Answer: C**
AWS Outposts brings AWS infrastructure and services to the customer's on-premises data center, allowing them to run AWS services locally while meeting data residency requirements. Local Zones are AWS-managed facilities in metropolitan areas, not in the customer's data center.

---

**Question 10:**
A solutions architect is choosing a Region for a new application. The application has no regulatory requirements for data location. The primary users are in Brazil. Which criteria should have the HIGHEST priority in Region selection?

A) Cost - choose the cheapest Region
B) Latency - choose the Region closest to users (sa-east-1)
C) Service availability - choose the Region with the most services
D) Compliance - choose any Region since there are no regulatory requirements

**Answer: B**
When there are no compliance/regulatory requirements (which would normally be the top priority), latency becomes the most important factor. Since the users are in Brazil, sa-east-1 (Sao Paulo) would provide the lowest latency. Cost is important but secondary to user experience.

---

## 4. AWS Well-Architected Framework - 6 Pilares

### Pilar 1: Excelencia Operacional (Operational Excellence)
**Foco:** Executar e monitorar sistemas para entregar valor de negocio e melhorar continuamente processos e procedimentos.

Principios-chave:
- Realizar operacoes como codigo (IaC)
- Fazer mudancas frequentes, pequenas e reversiveis
- Refinar procedimentos operacionais com frequencia
- Antecipar falhas (game days, chaos engineering)
- Aprender com todas as falhas operacionais

Servicos: **CloudFormation**, **CodePipeline**, **CodeDeploy**, **CloudWatch**, **Systems Manager**, **Config**

### Pilar 2: Seguranca (Security)
**Foco:** Proteger informacoes, sistemas e ativos enquanto entrega valor de negocio atraves de avaliacoes de risco e estrategias de mitigacao.

Principios-chave:
- Implementar uma base de identidade forte (principio de menor privilegio)
- Habilitar rastreabilidade (logging e auditoria)
- Aplicar seguranca em todas as camadas (defense in depth)
- Automatizar melhores praticas de seguranca
- Proteger dados em transito e em repouso
- Manter pessoas longe dos dados (reduzir acesso direto)
- Preparar-se para eventos de seguranca (incident response)

Servicos: **IAM**, **KMS**, **WAF**, **Shield**, **CloudTrail**, **GuardDuty**, **Security Hub**, **Macie**

### Pilar 3: Confiabilidade (Reliability)
**Foco:** Garantir que um workload execute sua funcao pretendida corretamente e consistentemente quando esperado. Inclui capacidade de recuperar-se de falhas e atender demanda.

Principios-chave:
- Recuperacao automatica de falhas
- Testar procedimentos de recuperacao
- Escalar horizontalmente para aumentar disponibilidade agregada
- Parar de adivinhar capacidade
- Gerenciar mudancas por automacao

Servicos: **Auto Scaling**, **CloudWatch**, **Route 53**, **S3**, **RDS Multi-AZ**, **Elastic Load Balancing**

### Pilar 4: Eficiencia de Performance (Performance Efficiency)
**Foco:** Usar recursos de computacao de forma eficiente para atender requisitos do sistema e manter essa eficiencia conforme a demanda muda e tecnologias evoluem.

Principios-chave:
- Democratizar tecnologias avancadas (usar servicos gerenciados)
- Tornar-se global em minutos
- Usar arquiteturas serverless
- Experimentar com mais frequencia
- Considerar afinidade mecanica (mechanical sympathy - usar a tecnologia certa para o problema)

Servicos: **Lambda**, **EC2 Auto Scaling**, **ElastiCache**, **CloudFront**, **Global Accelerator**

### Pilar 5: Otimizacao de Custos (Cost Optimization)
**Foco:** Executar sistemas para entregar valor de negocio ao menor preco possivel.

Principios-chave:
- Implementar gerenciamento financeiro na nuvem (Cloud Financial Management)
- Adotar modelo de consumo (pagar pelo que usa)
- Medir eficiencia geral
- Parar de gastar dinheiro em trabalho pesado indiferenciado (undifferentiated heavy lifting)
- Analisar e atribuir despesas

Servicos: **Cost Explorer**, **Budgets**, **Reserved Instances**, **Savings Plans**, **Spot Instances**, **Compute Optimizer**

### Pilar 6: Sustentabilidade (Sustainability)
**Foco:** Minimizar os impactos ambientais da execucao de workloads na nuvem. E o pilar mais recente do framework.

Principios-chave:
- Entender seu impacto
- Estabelecer metas de sustentabilidade
- Maximizar utilizacao
- Antecipar e adotar novas ofertas de hardware e software mais eficientes
- Usar servicos gerenciados
- Reduzir o impacto downstream de seus workloads na nuvem

Servicos: **EC2 Auto Scaling**, **Lambda (serverless)**, **Graviton instances**, **S3 Intelligent-Tiering**, **AWS Customer Carbon Footprint Tool**

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Well-Architected Framework](https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html)
- [Operational Excellence Pillar](https://docs.aws.amazon.com/wellarchitected/latest/operational-excellence-pillar/welcome.html)
- [Security Pillar](https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/welcome.html)
- [Reliability Pillar](https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/welcome.html)
- [Performance Efficiency Pillar](https://docs.aws.amazon.com/wellarchitected/latest/performance-efficiency-pillar/welcome.html)
- [Cost Optimization Pillar](https://docs.aws.amazon.com/wellarchitected/latest/cost-optimization-pillar/welcome.html)
- [Sustainability Pillar](https://docs.aws.amazon.com/wellarchitected/latest/sustainability-pillar/sustainability-pillar.html)
- [AWS Well-Architected Tool](https://aws.amazon.com/well-architected-tool/)

### Practice Questions - Well-Architected Framework

**Question 1:**
Which pillar of the AWS Well-Architected Framework focuses on the ability of a workload to recover from infrastructure or service disruptions and dynamically acquire computing resources to meet demand?

A) Operational Excellence
B) Performance Efficiency
C) Reliability
D) Security

**Answer: C**
The Reliability pillar focuses on the ability of a workload to perform its intended function correctly and consistently, including recovery from failures and meeting demand through dynamic resource acquisition.

---

**Question 2:**
A solutions architect is reviewing an application's architecture. The team performs manual deployments and has no runbooks for incident response. Which Well-Architected pillar should be the PRIMARY focus for improvement?

A) Security
B) Operational Excellence
C) Cost Optimization
D) Performance Efficiency

**Answer: B**
Operational Excellence focuses on running and monitoring systems, including performing operations as code (automated deployments), anticipating failures, and having documented procedures (runbooks). Manual deployments and lack of runbooks are operational excellence concerns.

---

**Question 3:**
Which Well-Architected pillar recommends the principle of "mechanical sympathy" - using the technology approach that best aligns with the workload requirements?

A) Cost Optimization
B) Sustainability
C) Performance Efficiency
D) Operational Excellence

**Answer: C**
The Performance Efficiency pillar includes the principle of mechanical sympathy, which means understanding how cloud services are consumed and using the technology approach that best aligns with your workload goals. For example, choosing the right database engine for your access patterns.

---

**Question 4:**
A company wants to reduce its cloud spending. They are currently running EC2 instances 24/7 for a development workload that is only used during business hours. Which Well-Architected pillar principle is MOST relevant?

A) Reliability - Stop guessing capacity
B) Cost Optimization - Adopt a consumption model
C) Sustainability - Maximize utilization
D) Performance Efficiency - Use serverless architectures

**Answer: B**
The Cost Optimization pillar's principle of "adopting a consumption model" means paying only for the computing resources you consume. Running dev instances 24/7 when only used during business hours wastes money. The company should shut down or scale down instances outside business hours.

---

**Question 5:**
Which of the following practices align with the Security pillar of the Well-Architected Framework? (Select TWO)

A) Granting full administrator access to all developers for agility
B) Enabling AWS CloudTrail for API logging across all regions
C) Storing encryption keys in application source code for easy access
D) Implementing the principle of least privilege for IAM policies
E) Disabling MFA to reduce login friction

**Answer: B, D**
Enabling CloudTrail (traceability) and implementing least privilege are key Security pillar practices. Granting full admin access, storing keys in code, and disabling MFA all violate security best practices.

---

**Question 6:**
A company is using AWS for the first time and wants to assess their architecture against best practices. Which AWS tool helps organizations review their workloads against the Well-Architected Framework?

A) AWS Trusted Advisor
B) AWS Well-Architected Tool
C) AWS Config
D) Amazon Inspector

**Answer: B**
The AWS Well-Architected Tool helps you review the state of your workloads and compares them to the latest AWS architectural best practices across all six pillars. Trusted Advisor provides checks but is not specifically designed for Well-Architected reviews.

---

**Question 7:**
Which pillar of the AWS Well-Architected Framework was added most recently and includes the principle of maximizing utilization to reduce environmental impact?

A) Cost Optimization
B) Reliability
C) Sustainability
D) Operational Excellence

**Answer: C**
Sustainability is the sixth and most recently added pillar (2021). It focuses on minimizing the environmental impacts of running cloud workloads. Maximizing utilization ensures resources are fully used rather than sitting idle, reducing the environmental footprint.

---

**Question 8:**
A solutions architect wants to implement the Reliability pillar's recommendation to "test recovery procedures." Which approach BEST implements this principle?

A) Document recovery procedures in a wiki and review them quarterly
B) Conduct regular game days that simulate failures in production-like environments
C) Rely on AWS managed services to handle all recovery automatically
D) Create manual runbooks for the operations team

**Answer: B**
Conducting game days (chaos engineering) that simulate failures in production-like environments is the best way to test recovery procedures. Simply documenting procedures or relying solely on managed services doesn't verify that your specific recovery processes actually work.

---

**Question 9:**
A startup wants to minimize undifferentiated heavy lifting and focus only on their core business logic. Which Well-Architected pillar principle does this align with, and what is the recommended approach?

A) Performance Efficiency - Use the largest EC2 instances available
B) Cost Optimization - Stop spending money on undifferentiated heavy lifting; use managed and serverless services
C) Operational Excellence - Perform operations as code
D) Security - Automate security best practices

**Answer: B**
"Stop spending money on undifferentiated heavy lifting" is a Cost Optimization principle. By using managed services (RDS, DynamoDB) and serverless (Lambda) instead of managing infrastructure, the startup can focus resources on their unique business value.

---

**Question 10:**
A company is designing an application and wants to apply the Well-Architected Framework. They need the application to handle unpredictable traffic patterns efficiently without over-provisioning. Which pillar principles are MOST relevant? (Select TWO)

A) Reliability - Stop guessing capacity
B) Security - Apply security at all layers
C) Performance Efficiency - Use serverless architectures
D) Cost Optimization - Analyze and attribute expenditure
E) Sustainability - Establish sustainability goals

**Answer: A, C**
"Stop guessing capacity" (Reliability) addresses dynamically scaling to meet demand. "Use serverless architectures" (Performance Efficiency) allows the application to automatically scale with traffic patterns without managing servers or over-provisioning.
