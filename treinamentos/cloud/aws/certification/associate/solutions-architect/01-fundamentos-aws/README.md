# Modulo 01 - Fundamentos AWS

## 1. Conceitos de Cloud Computing

### Definicao
Cloud Computing e a entrega sob demanda de recursos de TI pela internet com precificacao pay-as-you-go.

### Modelos de Servico

| Modelo | Voce gerencia | AWS gerencia | Exemplos |
|--------|--------------|--------------|----------|
| **IaaS** | OS, apps, dados | Hardware, rede, virtualizacao | EC2, VPC |
| **PaaS** | Apps e dados | Tudo abaixo | Elastic Beanstalk, RDS |
| **SaaS** | Apenas dados/config | Tudo | WorkMail, Chime |

### Modelos de Implantacao

- **Public Cloud** - Recursos 100% na nuvem (AWS, Azure, GCP)
- **Private Cloud** - Infraestrutura dedicada on-premises (OpenStack, VMware)
- **Hybrid Cloud** - Combinacao de on-premises + nuvem publica
- **Multi-Cloud** - Uso de multiplos provedores de nuvem

### Vantagens da Cloud (6 vantagens da AWS)
1. Troca de CAPEX por OPEX
2. Beneficio de economia de escala massiva
3. Parar de adivinhar capacidade
4. Aumentar velocidade e agilidade
5. Parar de gastar dinheiro mantendo data centers
6. Alcance global em minutos

---

## 2. Modelo de Responsabilidade Compartilhada

### Regra geral: "Security OF the cloud" vs "Security IN the cloud"

**AWS e responsavel por (Security OF the cloud):**
- Hardware fisico e infraestrutura global
- Rede, data centers, regioes, AZs
- Software de virtualizacao (hypervisor)
- Servicos gerenciados (patches do RDS, etc.)

**Cliente e responsavel por (Security IN the cloud):**
- Dados do cliente e criptografia
- Configuracao de rede (Security Groups, NACLs)
- Gerenciamento de identidade e acesso (IAM)
- Patches do OS (em EC2)
- Firewall e configuracao de rede
- Aplicacoes e codigo

### Responsabilidade varia por servico

| Servico | Cliente gerencia | AWS gerencia |
|---------|-----------------|--------------|
| EC2 | OS, patches, firewall, dados | Hardware, hypervisor |
| RDS | Dados, usuarios, security groups | OS, patches, engine |
| S3 | Dados, permissoes, criptografia | Infraestrutura, durabilidade |
| Lambda | Codigo, configuracao, IAM | Tudo mais (runtime, OS, scaling) |

---

## 3. AWS Global Infrastructure

### Regioes (Regions)
- Area geografica com 2 ou mais AZs (maioria tem 3+)
- Completamente isoladas entre si
- Criterios para escolha: **compliance**, **latencia**, **servicos disponiveis**, **custo**
- Exemplos: us-east-1 (N. Virginia), sa-east-1 (Sao Paulo)

### Zonas de Disponibilidade (Availability Zones - AZs)
- 1 ou mais data centers com energia, rede e conectividade redundantes
- Separadas fisicamente (dezenas de km) dentro de uma regiao
- Conectadas por rede de alta velocidade e baixa latencia
- Projetar para **Multi-AZ** = alta disponibilidade

### Local Zones
- Extensao de uma regiao para areas metropolitanas
- Colocam computacao, armazenamento e banco de dados mais perto dos usuarios finais
- Ideal para aplicacoes que precisam de latencia de milissegundos de um digito

### Wavelength Zones
- Infraestrutura AWS embutida em redes 5G de operadoras de telecomunicacoes
- Latencia ultra-baixa para dispositivos moveis e IoT

### Edge Locations
- Pontos de presenca (PoPs) para CloudFront e Route 53
- 400+ edge locations globalmente
- Usadas para cache de conteudo (CDN) e resolucao DNS
- Lambda@Edge e CloudFront Functions rodam aqui

### Resumo hierarquico
```
AWS Global Infrastructure
├── Regions (30+)
│   ├── Availability Zones (3+ por regiao)
│   │   └── Data Centers
│   └── Local Zones
├── Wavelength Zones (dentro de redes 5G)
└── Edge Locations (400+)
```

---

## 4. AWS Well-Architected Framework - 6 Pilares

### Pilar 1: Excelencia Operacional
**Foco:** Executar e monitorar sistemas para entregar valor de negocio e melhorar continuamente processos e procedimentos.

Principios-chave:
- Realizar operacoes como codigo (IaC)
- Fazer mudancas frequentes, pequenas e reversiveis
- Refinar procedimentos operacionais com frequencia
- Antecipar falhas
- Aprender com todas as falhas operacionais

Servicos: **CloudFormation**, **CodePipeline**, **CloudWatch**, **Systems Manager**

### Pilar 2: Seguranca
**Foco:** Proteger informacoes, sistemas e ativos enquanto entrega valor de negocio atraves de avaliacoes de risco e estrategias de mitigacao.

Principios-chave:
- Implementar uma base de identidade forte
- Habilitar rastreabilidade
- Aplicar seguranca em todas as camadas
- Automatizar melhores praticas de seguranca
- Proteger dados em transito e em repouso
- Manter pessoas longe dos dados
- Preparar-se para eventos de seguranca

Servicos: **IAM**, **KMS**, **WAF**, **Shield**, **CloudTrail**, **GuardDuty**

### Pilar 3: Confiabilidade (Reliability)
**Foco:** Garantir que um workload execute sua funcao pretendida corretamente e consistentemente quando esperado.

Principios-chave:
- Recuperacao automatica de falhas
- Testar procedimentos de recuperacao
- Escalar horizontalmente para aumentar disponibilidade agregada
- Parar de adivinhar capacidade
- Gerenciar mudancas por automacao

Servicos: **Auto Scaling**, **CloudWatch**, **Route 53**, **S3**, **RDS Multi-AZ**

### Pilar 4: Eficiencia de Performance
**Foco:** Usar recursos de computacao de forma eficiente para atender requisitos do sistema e manter essa eficiencia conforme a demanda muda e tecnologias evoluem.

Principios-chave:
- Democratizar tecnologias avancadas
- Tornar-se global em minutos
- Usar arquiteturas serverless
- Experimentar com mais frequencia
- Considerar afinidade mecanica (mechanical sympathy)

Servicos: **Lambda**, **EC2 Auto Scaling**, **ElastiCache**, **CloudFront**, **Global Accelerator**

### Pilar 5: Otimizacao de Custos
**Foco:** Executar sistemas para entregar valor de negocio ao menor preco.

Principios-chave:
- Implementar gerenciamento financeiro na nuvem
- Adotar modelo de consumo
- Medir eficiencia geral
- Parar de gastar dinheiro em trabalho pesado indiferenciado
- Analisar e atribuir despesas

Servicos: **Cost Explorer**, **Budgets**, **Reserved Instances**, **Savings Plans**, **Spot Instances**

### Pilar 6: Sustentabilidade
**Foco:** Minimizar os impactos ambientais da execucao de workloads na nuvem.

Principios-chave:
- Entender seu impacto
- Estabelecer metas de sustentabilidade
- Maximizar utilizacao
- Antecipar e adotar novas ofertas de hardware e software mais eficientes
- Usar servicos gerenciados
- Reduzir o impacto downstream de seus workloads na nuvem

Servicos: **EC2 Auto Scaling**, **Lambda (serverless)**, **Graviton instances**, **S3 Intelligent-Tiering**

---

## Pontos-Chave para o Exame

- Saber diferenciar IaaS/PaaS/SaaS e dar exemplos AWS
- Entender exatamente o que e responsabilidade do cliente vs AWS para cada tipo de servico
- Saber os criterios para escolha de regiao (compliance > latencia > servicos > custo)
- Diferenciar AZ, Local Zone, Wavelength Zone e Edge Location
- Conhecer os 6 pilares do Well-Architected e seus principios-chave
- Multi-AZ = alta disponibilidade; Multi-Region = disaster recovery

---

## Practice Questions

**Question 1:**
A company needs to deploy an application that must comply with data sovereignty regulations requiring all data to remain within a specific country. Which AWS concept should the solutions architect consider FIRST?

A) Availability Zones
B) Edge Locations
C) AWS Regions
D) Local Zones

**Answer: C**
AWS Regions are geographically isolated areas. By selecting a Region within the required country, you ensure data sovereignty compliance. This should be the first consideration before selecting AZs or other components within that Region.

---

**Question 2:**
Which of the following is the customer's responsibility according to the AWS Shared Responsibility Model? (Select TWO)

A) Physical security of data centers
B) Patching the guest operating system on EC2 instances
C) Managing the hypervisor layer
D) Configuring security group rules
E) Maintaining network infrastructure

**Answer: B, D**
The customer is responsible for patching the guest OS on EC2 instances and configuring security groups. AWS handles physical security, hypervisor management, and network infrastructure.

---

**Question 3:**
A company wants to serve static content to users across the globe with the lowest latency. Which AWS infrastructure component is specifically designed for this purpose?

A) Availability Zones
B) AWS Regions
C) Edge Locations
D) Wavelength Zones

**Answer: C**
Edge Locations are part of the CloudFront CDN network and are designed to cache and serve content close to end users, providing the lowest latency for static content delivery.

---

**Question 4:**
Which pillar of the AWS Well-Architected Framework focuses on the ability of a workload to recover from infrastructure or service disruptions and dynamically acquire computing resources to meet demand?

A) Operational Excellence
B) Performance Efficiency
C) Reliability
D) Security

**Answer: C**
The Reliability pillar focuses on the ability of a workload to perform its intended function correctly and consistently, including recovery from failures and meeting demand through dynamic resource acquisition.

---

**Question 5:**
A solutions architect is designing an application that requires single-digit millisecond latency for mobile users connected to a 5G network. Which AWS infrastructure should be used?

A) Local Zones
B) Edge Locations
C) Wavelength Zones
D) Availability Zones

**Answer: C**
Wavelength Zones are embedded within telecommunications providers' 5G networks, providing ultra-low latency for mobile and IoT applications connected to 5G.

---

**Question 6:**
According to the Shared Responsibility Model, which of the following is AWS responsible for when a customer uses Amazon RDS?

A) Managing database user accounts and permissions
B) Patching the database engine
C) Encrypting data at rest
D) Configuring security groups for the database

**Answer: B**
For managed services like RDS, AWS is responsible for patching the underlying OS and database engine. The customer manages user accounts, data encryption configuration, and security groups.

---

**Question 7:**
Which AWS Well-Architected pillar recommends using serverless architectures and experimenting more frequently?

A) Cost Optimization
B) Sustainability
C) Performance Efficiency
D) Operational Excellence

**Answer: C**
The Performance Efficiency pillar recommends using serverless architectures, experimenting frequently, and considering mechanical sympathy to use computing resources efficiently.

---

**Question 8:**
A company is evaluating whether to migrate to the cloud. They want to avoid large upfront capital investments in hardware. Which advantage of cloud computing addresses this concern?

A) Go global in minutes
B) Stop guessing capacity
C) Trade fixed expense for variable expense
D) Benefit from massive economies of scale

**Answer: C**
Trading CAPEX (fixed expense) for OPEX (variable expense) is one of the six advantages of cloud computing. Instead of investing heavily in data centers before knowing usage, you pay only for what you consume.

---

**Question 9:**
What is the MINIMUM number of Availability Zones that AWS recommends for deploying a highly available application?

A) 1
B) 2
C) 3
D) 4

**Answer: B**
AWS recommends deploying across at least 2 Availability Zones for high availability. While most regions have 3+ AZs, the minimum recommendation for HA is 2 AZs.

---

**Question 10:**
Which pillar of the AWS Well-Architected Framework was added most recently and focuses on minimizing the environmental impact of running workloads?

A) Cost Optimization
B) Reliability
C) Sustainability
D) Operational Excellence

**Answer: C**
Sustainability is the sixth and most recently added pillar of the Well-Architected Framework. It focuses on minimizing the environmental impacts of running cloud workloads through practices like maximizing utilization and adopting efficient hardware.
