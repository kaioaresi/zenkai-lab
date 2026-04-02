# Modulo 06 - Redes e Entrega de Conteudo

## 1. Amazon VPC (Virtual Private Cloud)

### Conceitos Fundamentais
- Rede virtual isolada logicamente dentro da AWS
- Abrange todas as AZs de uma regiao
- **CIDR Block** - range de IPs da VPC (ex: 10.0.0.0/16)
  - Min: /28 (16 IPs), Max: /16 (65.536 IPs)
  - AWS reserva 5 IPs por subnet (primeiro 4 + ultimo)

### Subnets
- **Public Subnet** - possui rota para Internet Gateway
- **Private Subnet** - sem rota direta para internet
- Uma subnet existe em uma unica AZ

### Componentes de Rede

| Componente | Funcao |
|-----------|--------|
| **Internet Gateway (IGW)** | Permite acesso a internet (1 por VPC) |
| **NAT Gateway** | Permite que instancias em subnets privadas acessem internet (outbound only) |
| **NAT Instance** | Mesmo que NAT Gateway mas em EC2 (legado, voce gerencia) |
| **Route Tables** | Define para onde o trafego e direcionado |
| **Elastic IP** | IP publico estatico |

### NAT Gateway vs NAT Instance

| Aspecto | NAT Gateway | NAT Instance |
|---------|-------------|--------------|
| Gerenciamento | AWS gerencia | Voce gerencia |
| Disponibilidade | Alta (dentro de 1 AZ) | Depende de voce |
| Bandwidth | Ate 100 Gbps | Depende do tipo EC2 |
| Security Groups | Nao suporta | Suporta |
| Bastion Host | Nao | Pode ser usado como |

**Dica:** Para alta disponibilidade, crie NAT Gateway em cada AZ.

### VPC Flow Logs
- Captura informacoes de trafego IP na VPC
- Niveis: VPC, Subnet ou ENI (Elastic Network Interface)
- Pode ser enviado para CloudWatch Logs, S3 ou Kinesis Data Firehose
- Nao captura conteudo dos pacotes (apenas metadados)
- Nao captura trafego DNS para Route 53, DHCP, metadata (169.254.169.254)

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon VPC User Guide](https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html)
- [VPC Subnets](https://docs.aws.amazon.com/vpc/latest/userguide/configure-subnets.html)
- [Internet Gateways](https://docs.aws.amazon.com/vpc/latest/userguide/VPC_Internet_Gateway.html)
- [NAT Gateways](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-nat-gateway.html)
- [VPC Flow Logs](https://docs.aws.amazon.com/vpc/latest/userguide/flow-logs.html)
- [VPC FAQ](https://aws.amazon.com/vpc/faqs/)

### Practice Questions - VPC

**Question 1:**
A company has a web application in a private subnet that needs to download software updates from the internet. The application should NOT be directly accessible from the internet. What should the architect configure?

A) Attach an Internet Gateway to the private subnet
B) Deploy a NAT Gateway in a public subnet and add a route in the private subnet's route table
C) Use a VPC endpoint for internet access
D) Move the application to a public subnet with a restrictive security group

**Answer: B**
A NAT Gateway in a public subnet allows instances in private subnets to initiate outbound internet connections (for updates) while preventing inbound connections from the internet.

---

**Question 2:**
A VPC needs to be designed with the MAXIMUM number of available IP addresses. Which CIDR block should be used?

A) 10.0.0.0/28
B) 10.0.0.0/24
C) 10.0.0.0/16
D) 10.0.0.0/8

**Answer: C**
The maximum CIDR block size for a VPC is /16, which provides 65,536 IP addresses. /8 is not allowed in VPC. /28 is the minimum (16 IPs) and /24 gives 256 IPs.

---

**Question 3:**
A solutions architect created a subnet with CIDR 10.0.1.0/24 (256 IPs). How many IP addresses are actually available for EC2 instances?

A) 256
B) 254
C) 251
D) 250

**Answer: C**
AWS reserves 5 IP addresses per subnet: the first 4 (network, VPC router, DNS, future use) and the last (broadcast). So 256 - 5 = 251 available IPs.

---

**Question 4:**
A company needs NAT Gateway high availability across all Availability Zones in a region with 3 AZs. What is the recommended architecture?

A) One NAT Gateway in a single public subnet
B) One NAT Gateway in each public subnet (one per AZ)
C) One NAT Instance shared across all AZs
D) An Internet Gateway in each AZ

**Answer: B**
For HA, deploy a NAT Gateway in each AZ's public subnet with route table entries in each AZ's private subnet pointing to the local NAT Gateway. This ensures AZ-independent outbound access.

---

**Question 5:**
A security team needs to analyze network traffic patterns in a VPC to investigate a potential data exfiltration incident. Which feature provides this information?

A) AWS CloudTrail
B) VPC Flow Logs
C) AWS GuardDuty
D) Security Group logs

**Answer: B**
VPC Flow Logs capture IP traffic information (source/destination IPs, ports, protocols, bytes, action) at the VPC, subnet, or ENI level, enabling network traffic analysis for security investigations.

---

**Question 6:**
Which of the following traffic is NOT captured by VPC Flow Logs? (Select TWO)

A) Traffic to and from the internet through an Internet Gateway
B) DNS requests to Amazon Route 53 Resolver
C) Traffic between EC2 instances in the same subnet
D) DHCP traffic
E) Traffic denied by a Security Group

**Answer: B, D**
VPC Flow Logs do not capture DNS requests to Route 53, DHCP traffic, traffic to the instance metadata service (169.254.169.254), or traffic to the Amazon Time Sync Service.

---

**Question 7:**
An EC2 instance in a public subnet has a public IP address and a security group allowing inbound HTTP traffic. However, the instance cannot be reached from the internet. What could be the issue?

A) The NACL is blocking the traffic
B) The route table does not have a route to the Internet Gateway
C) The instance needs an Elastic IP instead of a public IP
D) VPC Flow Logs need to be enabled

**Answer: B**
A public subnet must have a route table entry pointing 0.0.0.0/0 to the Internet Gateway. Without this route, traffic cannot flow between the internet and the subnet regardless of security group settings.

---

**Question 8:**
A company wants to send VPC Flow Logs to S3 for long-term storage and to CloudWatch Logs for real-time monitoring. Is this possible?

A) No, Flow Logs can only be sent to one destination
B) Yes, by creating two separate Flow Log configurations
C) Yes, by enabling both destinations in a single Flow Log
D) No, Flow Logs can only be sent to S3

**Answer: B**
You can create multiple Flow Log configurations for the same resource, each publishing to different destinations (S3, CloudWatch Logs, or Kinesis Data Firehose).

---

**Question 9:**
What is the MAXIMUM number of Internet Gateways that can be attached to a single VPC?

A) 1
B) 2
C) 3
D) Unlimited

**Answer: A**
Only one Internet Gateway can be attached to a VPC at a time. This is a hard limit.

---

**Question 10:**
A company is migrating to AWS and needs to design a VPC that supports future growth. They currently need 500 IP addresses but expect to need 2,000 within 2 years. What is the BEST approach?

A) Create a VPC with /24 CIDR and resize later
B) Create a VPC with /16 CIDR to accommodate future growth
C) Create a VPC with /24 CIDR and add secondary CIDR blocks when needed
D) Create multiple VPCs as the company grows

**Answer: C**
VPCs support adding secondary CIDR blocks, allowing you to start with an appropriately sized CIDR and expand later without over-provisioning. This is more efficient than starting with /16 unnecessarily.

---

## 2. Security Groups vs NACLs

| Aspecto | Security Groups | NACLs |
|---------|----------------|-------|
| Nivel | Instancia (ENI) | Subnet |
| Tipo | **Stateful** | **Stateless** |
| Regras | Apenas ALLOW | ALLOW e DENY |
| Avaliacao | Todas as regras avaliadas | Regras avaliadas em ordem numerica |
| Default | Nega tudo inbound, permite tudo outbound | Permite tudo inbound e outbound |
| Retorno | Trafego de retorno automaticamente permitido | Precisa de regra explicita para retorno |

**Stateful (SG):** Se o trafego de entrada e permitido, o de saida e automaticamente permitido.
**Stateless (NACL):** Cada direcao precisa de regra explicita (incluindo ephemeral ports para trafego de retorno).

### Melhores Praticas
- Use Security Groups como primeira camada de defesa
- Use NACLs para bloquear IPs especificos ou ranges (deny rules)
- NACLs sao processadas em ordem numerica - a primeira regra que faz match e aplicada
- Security Groups podem referenciar outros Security Groups (ideal para arquiteturas em camadas)

### 📖 Leitura Recomendada - Documentacao Oficial

- [Security Groups](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html)
- [Network ACLs](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html)
- [Compare Security Groups and NACLs](https://docs.aws.amazon.com/vpc/latest/userguide/VPC_Security.html)

### Practice Questions - Security Groups vs NACLs

**Question 1:**
A solutions architect needs to block a specific IP address from accessing resources in a VPC. Security groups are already in place. What is the MOST appropriate additional layer of defense?

A) Modify the security group to deny the IP
B) Add a deny rule in the Network ACL for the IP
C) Use AWS WAF to block the IP
D) Update the route table to blackhole the IP

**Answer: B**
NACLs support deny rules, unlike security groups which only support allow rules. Adding a deny rule in the NACL for the specific IP is the most direct solution at the VPC level.

---

**Question 2:**
A VPC has two subnets: Subnet A and Subnet B. An EC2 instance in Subnet A can receive inbound traffic on port 443, but the response traffic is being blocked. The Security Group allows port 443 inbound. What is the MOST likely cause?

A) The Security Group is missing an outbound rule for port 443
B) The NACL for Subnet A is missing an outbound rule for ephemeral ports
C) The route table is misconfigured
D) The Internet Gateway is not attached

**Answer: B**
NACLs are stateless, so both inbound AND outbound rules are needed. Response traffic uses ephemeral ports (1024-65535), so the NACL needs an outbound rule allowing these ports. Security Groups are stateful and automatically allow response traffic.

---

**Question 3:**
A three-tier application has web servers, application servers, and database servers, each in separate subnets. How should security groups be configured so the database servers ONLY accept traffic from the application servers?

A) Allow the application subnet CIDR in the database security group
B) Reference the application server security group in the database security group's inbound rules
C) Use NACLs to restrict database access
D) Use IAM policies to control network access

**Answer: B**
Referencing security groups in rules is the best practice for multi-tier architectures. This dynamically allows traffic from any instance associated with the referenced security group, regardless of IP changes.

---

**Question 4:**
A default NACL is attached to a new subnet. What traffic does it allow by default?

A) No traffic (all denied)
B) All inbound and outbound traffic
C) All outbound traffic only
D) All inbound traffic only

**Answer: B**
The default NACL allows all inbound and outbound traffic. Custom NACLs, when first created, deny all traffic by default.

---

**Question 5:**
A NACL has the following inbound rules: Rule 100 ALLOW 10.0.0.0/8, Rule 200 DENY 10.0.1.5/32, Rule * DENY all. Will traffic from 10.0.1.5 be allowed?

A) No, because the DENY rule for 10.0.1.5 blocks it
B) Yes, because Rule 100 matches first and allows the traffic
C) No, because the default rule denies all
D) Yes, because ALLOW takes priority over DENY

**Answer: B**
NACLs process rules in order from lowest number to highest. Rule 100 (ALLOW 10.0.0.0/8) matches traffic from 10.0.1.5 first and allows it. Rule 200 is never reached.

---

**Question 6:**
Which statement about Security Groups is TRUE?

A) Security Groups support both ALLOW and DENY rules
B) A Security Group can be applied to instances in multiple VPCs
C) Changes to Security Group rules take effect immediately
D) Security Groups are evaluated in numerical order

**Answer: C**
Security Group rule changes are applied immediately to all associated instances. SGs only support ALLOW rules, are VPC-specific, and evaluate all rules together (not in order).

---

**Question 7:**
An application uses an ALB in a public subnet forwarding traffic to EC2 instances in a private subnet. What inbound rule should the EC2 instances' security group have?

A) Allow all traffic from 0.0.0.0/0
B) Allow traffic from the ALB's public IP address
C) Allow traffic from the ALB's security group
D) Allow traffic from the public subnet CIDR

**Answer: C**
The best practice is to reference the ALB's security group in the EC2 security group's inbound rules. This is more secure and dynamic than using IP addresses or CIDR blocks.

---

**Question 8:**
A Security Group has no inbound rules. What inbound traffic is allowed?

A) All traffic from the same VPC
B) All traffic from instances with the same security group
C) Only return traffic for outbound connections
D) No inbound traffic at all

**Answer: C**
Security Groups are stateful — even with no inbound rules, return traffic for outbound connections initiated by the instance is automatically allowed. No new inbound connections would be accepted.

---

**Question 9:**
A company needs to implement defense-in-depth for their VPC. Which combination provides BOTH instance-level and subnet-level protection?

A) Two different Security Groups per instance
B) Security Groups at instance level and NACLs at subnet level
C) NACLs at both instance and subnet level
D) WAF and Shield

**Answer: B**
Security Groups operate at the instance (ENI) level and NACLs at the subnet level. Using both provides defense-in-depth with two independent layers of network security.

---

**Question 10:**
A compliance requirement states that all outbound traffic from a subnet must be explicitly allowed. What should the architect configure?

A) Remove the default outbound rule from the Security Group
B) Create a custom NACL with specific outbound rules (replacing the default NACL)
C) Enable VPC Flow Logs
D) Use AWS Network Firewall

**Answer: B**
Custom NACLs deny all traffic by default. By replacing the default NACL (which allows all) with a custom one, the architect can explicitly control outbound traffic at the subnet level.

---

## 3. Conectividade VPC

### VPC Peering
- Conexao privada entre 2 VPCs (mesma conta ou contas diferentes, mesma ou outra regiao)
- **Nao transitivo** (A<->B e B<->C nao significa A<->C)
- CIDRs nao podem se sobrepor
- Requer atualizacao de route tables em ambas VPCs

### AWS Transit Gateway
- Hub central para conectar multiplas VPCs e redes on-premises
- **Transitivo** - todas as redes conectadas podem se comunicar
- Suporta milhares de VPCs
- Suporta **Transit Gateway Peering** (cross-region)
- Suporta multicast
- Funciona com Direct Connect e VPN
- Usa **route tables** para controlar roteamento entre attachments

### VPC Endpoints (AWS PrivateLink)

| Tipo | Protocolo | Servicos | Custo |
|------|-----------|----------|-------|
| **Gateway Endpoint** | Rota na route table | S3, DynamoDB | Gratuito |
| **Interface Endpoint** | ENI com IP privado | Maioria dos servicos AWS | Por hora + dados |

- **Gateway Endpoint** - adiciona rota na route table (apenas S3 e DynamoDB)
- **Interface Endpoint** - cria ENI na subnet (usa PrivateLink)
- Permite acessar servicos AWS **sem atravessar a internet**

### AWS PrivateLink
- Expoe servicos de uma VPC para outra sem VPC Peering
- Usa NLB (provider) + Interface Endpoint (consumer)
- Mais seguro e escalavel que VPC Peering para servicos
- Ideal para SaaS providers exporem servicos a clientes

### 📖 Leitura Recomendada - Documentacao Oficial

- [VPC Peering](https://docs.aws.amazon.com/vpc/latest/peering/what-is-vpc-peering.html)
- [AWS Transit Gateway](https://docs.aws.amazon.com/vpc/latest/tgw/what-is-transit-gateway.html)
- [VPC Endpoints](https://docs.aws.amazon.com/vpc/latest/privatelink/vpc-endpoints.html)
- [AWS PrivateLink](https://docs.aws.amazon.com/vpc/latest/privatelink/what-is-privatelink.html)
- [Transit Gateway FAQ](https://aws.amazon.com/transit-gateway/faqs/)

### Practice Questions - VPC Connectivity

**Question 1:**
A company has 15 VPCs across 3 AWS regions that need to communicate with each other and with on-premises data centers. Which solution provides the SIMPLEST network architecture?

A) VPC Peering between all VPCs
B) AWS Transit Gateway with Transit Gateway Peering across regions
C) AWS PrivateLink between all VPCs
D) Site-to-Site VPN between each VPC pair

**Answer: B**
Transit Gateway acts as a central hub for connecting multiple VPCs and on-premises networks. Transit Gateway Peering enables cross-region connectivity. VPC Peering would require 105 connections (n*(n-1)/2).

---

**Question 2:**
Three VPCs are configured: VPC-A peers with VPC-B, and VPC-B peers with VPC-C. Can instances in VPC-A communicate with instances in VPC-C through VPC-B?

A) Yes, VPC Peering is transitive
B) No, VPC Peering is not transitive — a direct peering between VPC-A and VPC-C is needed
C) Yes, if route tables are properly configured in VPC-B
D) Yes, if security groups allow the traffic

**Answer: B**
VPC Peering is NOT transitive. Even though A peers with B and B peers with C, A cannot reach C through B. A direct peering connection or Transit Gateway is needed.

---

**Question 3:**
An application in a private subnet needs to access DynamoDB without traffic going through the internet. Which is the MOST cost-effective solution?

A) NAT Gateway
B) VPC Interface Endpoint
C) VPC Gateway Endpoint
D) AWS PrivateLink

**Answer: C**
VPC Gateway Endpoints for DynamoDB (and S3) are free. Interface Endpoints charge per hour and per GB of data processed. Since DynamoDB supports Gateway Endpoints, this is the most cost-effective option.

---

**Question 4:**
A company wants to expose a service running in their VPC to hundreds of customer VPCs without creating VPC peering connections. The service runs behind a Network Load Balancer. What is the BEST approach?

A) VPC Peering with each customer VPC
B) AWS Transit Gateway shared across accounts
C) AWS PrivateLink (VPC Endpoint Service)
D) Public-facing NLB with IP whitelisting

**Answer: C**
AWS PrivateLink allows exposing a service (behind an NLB) to other VPCs through Interface Endpoints without VPC Peering. It's scalable, secure, and doesn't require CIDR management.

---

**Question 5:**
A company accesses S3 frequently from EC2 instances in a private subnet. They currently use a NAT Gateway and are concerned about data transfer costs. What should they implement to reduce costs?

A) VPC Interface Endpoint for S3
B) VPC Gateway Endpoint for S3
C) S3 Transfer Acceleration
D) AWS Direct Connect

**Answer: B**
VPC Gateway Endpoints for S3 are free and eliminate NAT Gateway data processing charges. Since S3 supports Gateway Endpoints, this is the most cost-effective approach.

---

**Question 6:**
An AWS Transit Gateway is connecting 5 VPCs. The architect wants to prevent VPC-A from communicating with VPC-B while allowing all other VPC combinations. How should this be implemented?

A) Remove the Transit Gateway attachment for VPC-A
B) Configure Transit Gateway route tables with blackhole routes
C) Use separate Transit Gateway route tables for VPC-A and VPC-B
D) Use NACLs to block traffic between VPC-A and VPC-B

**Answer: C**
Transit Gateway route tables allow fine-grained control over routing between attached VPCs. By associating VPC-A and VPC-B with different route tables that don't propagate routes to each other, communication between them is prevented.

---

**Question 7:**
Which VPC endpoint type should be used to access Amazon SQS from a private subnet?

A) Gateway Endpoint
B) Interface Endpoint
C) Either Gateway or Interface Endpoint
D) VPC Peering

**Answer: B**
Gateway Endpoints are only available for S3 and DynamoDB. All other AWS services (including SQS) require Interface Endpoints (powered by AWS PrivateLink).

---

**Question 8:**
A Transit Gateway is deployed in us-east-1 connecting 10 VPCs. The company opens a new region (eu-west-1) with 5 VPCs that also need to connect. What should they do?

A) Create a new Transit Gateway in eu-west-1 and use Transit Gateway Peering
B) Extend the us-east-1 Transit Gateway to eu-west-1
C) Use VPC Peering between regions
D) Use AWS PrivateLink across regions

**Answer: A**
Transit Gateways are regional. To connect across regions, create a Transit Gateway in each region and use Transit Gateway Peering to link them.

---

**Question 9:**
An Interface Endpoint has been created for an AWS service. How does the application connect to the service through the endpoint?

A) The endpoint modifies the route table automatically
B) The endpoint creates an ENI with a private IP in the subnet — use the endpoint DNS name
C) The application must use the endpoint ARN
D) The endpoint creates a NAT translation

**Answer: B**
Interface Endpoints create an ENI in the specified subnet with a private IP address. Applications use the endpoint-specific DNS name (or enable private DNS to use the default service endpoint) to route traffic through the endpoint.

---

**Question 10:**
A company has 50 VPCs that need to access a shared services VPC containing monitoring, logging, and security tools. Which architecture MINIMIZES management overhead?

A) VPC Peering from each VPC to the shared services VPC (50 peering connections)
B) Transit Gateway with all VPCs attached
C) PrivateLink from the shared services VPC to each consumer VPC
D) VPN connections from each VPC

**Answer: B**
Transit Gateway provides a hub-and-spoke model where all 50 VPCs plus the shared services VPC attach to a single Transit Gateway. This requires managing only 51 attachments instead of 50 peering connections with individual route management.

---

## 4. Amazon Route 53

### Conceitos
- Servico de DNS gerenciado e altamente disponivel (100% SLA)
- **Hosted Zones** - container para registros DNS de um dominio
  - Public Hosted Zone - resolve na internet
  - Private Hosted Zone - resolve dentro de VPCs

### Alias Records
- Extensao da AWS para DNS (nao existe no padrao DNS)
- Aponta para recursos AWS (ALB, CloudFront, S3 website, API Gateway, etc.)
- **Gratuito** para queries (vs CNAME que cobra)
- Funciona no **apex domain** (exemplo.com) - CNAME nao funciona no apex
- **NAO pode apontar para EC2** (apenas para recursos AWS com DNS name)

### Routing Policies

| Policy | Descricao | Caso de Uso |
|--------|-----------|-------------|
| **Simple** | Um unico recurso | Site simples |
| **Weighted** | Distribui trafego por peso (%) | A/B testing, migracao gradual |
| **Latency** | Roteia para regiao com menor latencia | Apps globais |
| **Failover** | Primary/Secondary com health check | DR ativo-passivo |
| **Geolocation** | Baseado na localizacao do usuario | Conteudo regionalizado, restricoes legais |
| **Geoproximity** | Baseado na proximidade geografica com bias | Shift trafego entre regioes |
| **Multi-Value** | Ate 8 IPs com health check | Simples load balancing DNS |
| **IP-based** | Baseado no IP do cliente | Otimizacao por ISP/rede |

### Health Checks
- Monitora endpoints (HTTP, HTTPS, TCP)
- Pode monitorar outros health checks (calculated)
- Pode monitorar CloudWatch Alarms
- Intervalo: 30s (padrao) ou 10s (custo adicional)

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon Route 53 Developer Guide](https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/Welcome.html)
- [Routing Policies](https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html)
- [Alias Records](https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/resource-record-sets-choosing-alias-non-alias.html)
- [Health Checks](https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html)
- [Route 53 FAQ](https://aws.amazon.com/route53/faqs/)

### Practice Questions - Route 53

**Question 1:**
A company is using Route 53 and wants to gradually migrate traffic from an old application (90%) to a new application (10%) to test the new version. Which routing policy should they use?

A) Simple routing
B) Failover routing
C) Weighted routing
D) Latency routing

**Answer: C**
Weighted routing allows distributing traffic based on assigned weights (e.g., 90% to old, 10% to new). This is ideal for gradual traffic migration and A/B testing.

---

**Question 2:**
A company needs to configure DNS for their root domain (example.com) to point to an Application Load Balancer. Which Route 53 record type should they use?

A) CNAME record
B) A record with Alias
C) A record without Alias
D) MX record

**Answer: B**
CNAME records cannot be used for the zone apex (root domain). Alias records can point to AWS resources like ALB at the zone apex, and they're free for AWS resource queries.

---

**Question 3:**
A global application is deployed in us-east-1 and eu-west-1. Users should be routed to the region that provides them the LOWEST latency. Which routing policy should be used?

A) Geolocation routing
B) Geoproximity routing
C) Latency routing
D) Weighted routing

**Answer: C**
Latency routing directs users to the AWS region with the lowest network latency. Geolocation routes based on user location (country/continent), which doesn't necessarily correlate to lowest latency.

---

**Question 4:**
A company needs to serve different content to users in Europe vs. users in the United States due to regulatory requirements. Which routing policy is MOST appropriate?

A) Latency routing
B) Weighted routing
C) Geolocation routing
D) Multi-Value routing

**Answer: C**
Geolocation routing directs traffic based on the geographic location of the user (continent, country, or state). This is ideal for regulatory compliance where specific regions must receive different content.

---

**Question 5:**
An application uses Route 53 Failover routing with a primary endpoint in us-east-1 and a secondary in eu-west-1. What triggers failover to the secondary?

A) Higher latency on the primary
B) The primary endpoint's health check fails
C) DNS TTL expires
D) Manual intervention by an administrator

**Answer: B**
Route 53 Failover routing uses health checks to determine endpoint availability. When the primary endpoint's health check fails, Route 53 automatically routes traffic to the secondary endpoint.

---

**Question 6:**
Which Route 53 record type is an AWS extension that CANNOT be created for an EC2 instance's public IP?

A) A record
B) CNAME record
C) Alias record
D) AAAA record

**Answer: C**
Alias records can only point to certain AWS resources (ALB, CloudFront, S3 website, API Gateway, etc.) but NOT directly to EC2 instances. For EC2, use a standard A record.

---

**Question 7:**
A Route 53 health check is monitoring an HTTP endpoint. The health check threshold is set to 3 with a 30-second interval. How long does it take to detect an unhealthy endpoint?

A) 30 seconds
B) 60 seconds
C) 90 seconds
D) 3 minutes

**Answer: C**
With a 30-second interval and threshold of 3 failed checks, detection takes approximately 90 seconds (3 x 30 seconds). Multiple health checkers evaluate independently.

---

**Question 8:**
A company has users in Asia and wants to shift more traffic to a new data center in Singapore without changing the routing policy from Geoproximity. How can they attract more traffic to Singapore?

A) Increase the bias value for the Singapore endpoint
B) Change the TTL
C) Switch to Latency routing
D) Add more health checks

**Answer: A**
Geoproximity routing supports bias values. Increasing the bias for an endpoint expands its geographic coverage, attracting traffic from a wider area without changing the routing policy.

---

**Question 9:**
A company wants to use Route 53 for DNS resolution within a VPC but doesn't want the records to be accessible from the public internet. What should they create?

A) Public Hosted Zone with restrictive IAM policies
B) Private Hosted Zone associated with the VPC
C) CNAME records with private IP addresses
D) Route 53 Resolver with forwarding rules

**Answer: B**
Private Hosted Zones are only accessible from associated VPCs, keeping DNS records private and inaccessible from the public internet.

---

**Question 10:**
A Multi-Value routing policy is configured with 10 endpoints, each with a health check. 3 endpoints fail their health checks. How many IP addresses will Route 53 return in DNS responses?

A) 10
B) 7
C) Up to 8 healthy endpoints
D) 3

**Answer: C**
Multi-Value routing returns up to 8 healthy records in response to DNS queries. With 7 healthy endpoints (10 - 3 failed), all 7 would be returned. The maximum is 8 per query.

---

## 5. Amazon CloudFront

### Conceitos
- CDN global com 400+ Edge Locations
- Cacheia conteudo proximo aos usuarios

### Componentes
- **Distribution** - configuracao do CloudFront
- **Origins** - S3 bucket, ALB, EC2, custom HTTP server
- **Behaviors** - regras de cache por path pattern
- **Cache Policy** - controla TTL e headers incluidos na cache key

### Origin Access Control (OAC)
- Substitui Origin Access Identity (OAI) - legado
- Restringe acesso ao S3 para apenas CloudFront
- Suporta SSE-KMS, todos os metodos HTTP

### CloudFront Functions vs Lambda@Edge

| Aspecto | CloudFront Functions | Lambda@Edge |
|---------|---------------------|-------------|
| Runtime | JavaScript | Node.js, Python |
| Execucao | Edge Locations | Regional Edge Caches |
| Duracao | < 1ms | Ate 5s (viewer) / 30s (origin) |
| Escala | Milhoes req/s | Milhares req/s |
| Caso de Uso | Manipulacao de headers, URL rewrite | Auth, A/B testing, origin selection |

### Outros Recursos
- **Field-Level Encryption** - criptografa campos especificos no edge
- **Geo Restriction** - whitelist/blacklist de paises
- **Signed URLs / Signed Cookies** - acesso restrito a conteudo premium
  - Signed URL = 1 arquivo; Signed Cookie = multiplos arquivos
- **Price Classes** - controla quais edge locations sao usadas (All, 200, 100) para otimizar custos

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon CloudFront Developer Guide](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html)
- [Origin Access Control](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/private-content-restricting-access-to-s3.html)
- [CloudFront Functions](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/cloudfront-functions.html)
- [Lambda@Edge](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/lambda-at-the-edge.html)
- [CloudFront FAQ](https://aws.amazon.com/cloudfront/faqs/)

### Practice Questions - CloudFront

**Question 1:**
A company wants to serve a static website from S3 through CloudFront and ensure that users cannot bypass CloudFront to access S3 directly. Which feature should they configure?

A) S3 Bucket Policy with IP restriction
B) Origin Access Control (OAC)
C) S3 Block Public Access
D) CloudFront Signed URLs

**Answer: B**
Origin Access Control (OAC) restricts S3 bucket access to only CloudFront, preventing direct access to S3. It's the recommended approach (replacing the older OAI).

---

**Question 2:**
A streaming service needs to restrict access to premium video content so only paying subscribers can access it. Each subscriber should have access to multiple videos. Which CloudFront feature is MOST appropriate?

A) CloudFront Signed URLs
B) CloudFront Signed Cookies
C) CloudFront Geo Restriction
D) Origin Access Control

**Answer: B**
Signed Cookies are ideal when providing access to multiple restricted files (videos). Signed URLs are better for single files. Signed Cookies avoid the need to change URLs for each resource.

---

**Question 3:**
An application needs to normalize request headers and rewrite URLs at the CloudFront edge with minimal latency for millions of requests per second. Which feature should be used?

A) Lambda@Edge at viewer request
B) CloudFront Functions
C) Origin request Lambda@Edge
D) AWS WAF rules

**Answer: B**
CloudFront Functions run at edge locations with sub-millisecond execution time and can handle millions of requests per second. They're ideal for lightweight operations like header manipulation and URL rewrites.

---

**Question 4:**
A CloudFront distribution uses an ALB as origin. The architect needs to implement custom authentication logic that validates JWT tokens and decides which origin to route to. Which feature should they use?

A) CloudFront Functions
B) Lambda@Edge at origin request
C) WAF with custom rules
D) API Gateway as origin

**Answer: B**
Lambda@Edge at origin request can execute complex logic (JWT validation, origin selection) with access to the full request body and longer execution time (up to 30s). CloudFront Functions can't make network calls or select origins.

---

**Question 5:**
A company wants to use CloudFront but is concerned about costs. They don't need to serve content from all edge locations worldwide — only North America and Europe. What should they configure?

A) Remove edge locations from the distribution
B) Use CloudFront Price Class 100
C) Create a separate distribution per region
D) Use S3 Transfer Acceleration instead

**Answer: B**
Price Class 100 limits CloudFront to use only edge locations in North America and Europe, reducing costs while still serving those regions effectively.

---

**Question 6:**
A CloudFront distribution serves content that changes every 5 minutes. However, some users see stale content. The TTL is set to 24 hours. What should the architect do?

A) Invalidate the cache manually every 5 minutes
B) Reduce the default TTL in the cache policy to 300 seconds
C) Disable caching completely
D) Use versioned file names (e.g., style-v2.css) and set appropriate Cache-Control headers

**Answer: D**
Using versioned file names is the CloudFront best practice for frequently changing content. It provides immediate updates without cache invalidation costs and allows different caching strategies per version.

---

**Question 7:**
A company distributes software updates via CloudFront. They want to restrict downloads to users in the United States and Canada only. Which feature should they use?

A) CloudFront Signed URLs
B) Lambda@Edge with IP geolocation
C) CloudFront Geo Restriction (whitelist US and CA)
D) Route 53 Geolocation routing

**Answer: C**
CloudFront Geo Restriction (geographic restrictions) can whitelist or blacklist specific countries, preventing access from users outside the allowed countries at the CloudFront level.

---

**Question 8:**
A CloudFront distribution has an S3 origin with SSE-KMS encryption. What is required to allow CloudFront to read these encrypted objects?

A) Nothing — CloudFront handles SSE-KMS automatically
B) Configure OAC and grant CloudFront access to the KMS key
C) Disable encryption on the S3 bucket
D) Use SSE-S3 instead

**Answer: B**
When using SSE-KMS with CloudFront and OAC, the KMS key policy must grant CloudFront permission to decrypt the objects. OAC supports SSE-KMS (unlike the older OAI).

---

**Question 9:**
What is the difference between CloudFront OAI (Origin Access Identity) and OAC (Origin Access Control)?

A) They are the same feature with different names
B) OAC supports SSE-KMS and all HTTP methods; OAI is legacy and has limitations
C) OAI is newer and replaces OAC
D) OAC only works with S3; OAI works with all origins

**Answer: B**
OAC is the newer, recommended approach that supports SSE-KMS encryption, all HTTP methods (PUT, DELETE, etc.), and has better security. OAI is legacy and has limitations.

---

**Question 10:**
A global e-commerce site uses CloudFront. During a major sale event, the origin (ALB) becomes overwhelmed with requests. How can CloudFront help reduce origin load?

A) CloudFront automatically scales the origin
B) Enable Origin Shield to add an additional caching layer that reduces origin requests
C) Increase the number of edge locations
D) Use Route 53 instead of CloudFront

**Answer: B**
Origin Shield is an additional caching layer in the CloudFront infrastructure that reduces the number of requests to the origin. It consolidates requests from multiple edge locations before reaching the origin.

---

## 6. Amazon API Gateway

### Tipos de API

| Tipo | Protocolo | Caso de Uso |
|------|-----------|-------------|
| **REST API** | HTTP | APIs completas com caching, throttling, API keys |
| **HTTP API** | HTTP | APIs simples, menor custo, menor latencia |
| **WebSocket API** | WebSocket | Comunicacao bidirecional em tempo real |

### Recursos
- **Stages** - ambientes (dev, staging, prod)
- **Throttling** - rate limiting (10.000 req/s por padrao por conta)
- **Caching** - cache de respostas (300s padrao, 0.5 a 237 GB)
- **Usage Plans + API Keys** - controle de uso por cliente
- **Integracoes:** Lambda, HTTP backends, AWS services
- **CORS** - Cross-Origin Resource Sharing
- **Request Validation** - validacao de parametros e body
- **Canary Deployment** - liberar nova versao para % do trafego

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon API Gateway Developer Guide](https://docs.aws.amazon.com/apigateway/latest/developerguide/welcome.html)
- [REST API vs HTTP API](https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-vs-rest.html)
- [API Gateway Throttling](https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-request-throttling.html)
- [API Gateway Caching](https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-caching.html)
- [API Gateway FAQ](https://aws.amazon.com/api-gateway/faqs/)

### Practice Questions - API Gateway

**Question 1:**
A company needs a serverless API with the LOWEST cost and latency. The API only needs basic routing and Lambda integration without features like API keys or usage plans. Which API type should they use?

A) REST API
B) HTTP API
C) WebSocket API
D) GraphQL API

**Answer: B**
HTTP APIs are up to 70% cheaper than REST APIs and have lower latency. They support basic routing and Lambda integration but lack advanced features like API caching, request validation, and usage plans.

---

**Question 2:**
An API Gateway REST API is receiving more requests than the backend Lambda function can handle. What is the DEFAULT account-level throttling limit for API Gateway?

A) 1,000 requests per second
B) 5,000 requests per second
C) 10,000 requests per second
D) Unlimited

**Answer: C**
The default account-level throttling limit for API Gateway is 10,000 requests per second with a burst of 5,000 concurrent requests. These can be increased via a service quota request.

---

**Question 3:**
A mobile application needs real-time bidirectional communication between the client and server for a chat feature. Which API Gateway type should be used?

A) REST API with polling
B) HTTP API with long polling
C) WebSocket API
D) REST API with Server-Sent Events

**Answer: C**
WebSocket API in API Gateway supports persistent, bidirectional connections ideal for real-time applications like chat, gaming, and notifications.

---

**Question 4:**
An API receives the same read requests frequently. To reduce Lambda invocations and improve response time, what API Gateway feature should be enabled?

A) Lambda provisioned concurrency
B) API Gateway caching
C) CloudFront distribution
D) DynamoDB DAX

**Answer: B**
API Gateway caching stores responses for a configurable TTL, reducing backend calls for repeated identical requests. This directly reduces Lambda invocations and improves response time.

---

**Question 5:**
A company wants to offer different API rate limits to free-tier and premium customers. Which API Gateway feature supports this?

A) Stage variables
B) Usage Plans with API Keys
C) Lambda authorizers
D) Canary deployments

**Answer: B**
Usage Plans define rate limits and quotas (per day/week/month), and API Keys associate customers with their plans. This enables tiered access (e.g., free = 100 req/day, premium = 10,000 req/day).

---

**Question 6:**
A company is deploying a new version of their API and wants to send 10% of traffic to the new version to test it before full rollout. Which API Gateway feature supports this?

A) Stage variables
B) Canary deployment
C) Weighted routing in Route 53
D) Blue/green deployment

**Answer: B**
API Gateway Canary deployments allow routing a configurable percentage of traffic to a new version while keeping the rest on the stable version, enabling gradual rollouts.

---

**Question 7:**
An architect needs to choose between API Gateway REST API and HTTP API. Which features are ONLY available in REST API? (Select TWO)

A) Lambda integration
B) API caching
C) Custom domain names
D) Request/response validation
E) IAM authorization

**Answer: B, D**
API caching and request/response validation are exclusive to REST APIs. Lambda integration, custom domain names, and IAM authorization are available in both REST and HTTP APIs.

---

**Question 8:**
A REST API handles sensitive data. The architect wants to ensure that API responses are not cached for POST requests but are cached for GET requests. How should they configure this?

A) Disable caching globally and use a CDN
B) Configure method-level cache settings — enable for GET, disable for POST
C) API Gateway automatically only caches GET requests
D) Use different stages for GET and POST

**Answer: B**
API Gateway allows configuring caching at the method level. You can enable caching for GET methods and disable it for POST methods within the same API stage.

---

**Question 9:**
An API Gateway is integrated with a Lambda function. During peak hours, some requests fail with 429 status codes. What does this indicate?

A) Lambda function errors
B) API Gateway throttling — request rate exceeded
C) Authentication failures
D) Lambda cold start timeouts

**Answer: B**
HTTP 429 (Too Many Requests) indicates that the request rate has exceeded the API Gateway throttling limit. This can be resolved by increasing throttle limits or implementing client-side retry with exponential backoff.

---

**Question 10:**
A company uses API Gateway with Lambda and wants to authorize API calls using JWT tokens from their existing identity provider. Which authorization mechanism should they use?

A) IAM authorization
B) API Keys
C) Lambda authorizer (token-based)
D) Cognito User Pools (only)

**Answer: C**
A Lambda authorizer (formerly custom authorizer) can validate JWT tokens from any identity provider and return an IAM policy. This provides maximum flexibility for custom authentication flows.

---

## 7. Direct Connect e VPN

### AWS Site-to-Site VPN
- Conexao criptografada (IPsec) pela **internet publica**
- Setup em minutos
- **Virtual Private Gateway (VGW)** no lado AWS
- **Customer Gateway (CGW)** no lado on-premises
- Suporta ate 1.25 Gbps por tunel
- Pode usar com Transit Gateway para multiplas VPCs

### AWS Client VPN
- VPN gerenciada para usuarios remotos acessarem AWS/on-premises
- Baseado em OpenVPN
- Autenticacao: AD, SAML, certificados

### AWS Direct Connect
- Conexao **dedicada e privada** entre on-premises e AWS
- **Nao atravessa a internet** (mais estavel, menor latencia)
- Velocidades: 1 Gbps, 10 Gbps (dedicated) ou 50 Mbps - 10 Gbps (hosted)
- Lead time: **semanas a meses** para provisionar
- **Nao e criptografado** por padrao

### Direct Connect + VPN
- VPN sobre Direct Connect
- Adiciona **criptografia IPsec** a conexao dedicada
- Melhor dos dois mundos: conexao privada + criptografia

### Direct Connect Gateway
- Conecta Direct Connect a **multiplas VPCs em diferentes regioes**

### Resiliencia
- **Single connection** = ponto unico de falha
- **High Resiliency** = 2 conexoes em locais DX diferentes
- **Maximum Resiliency** = 2 conexoes em cada local DX (4 total)

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Direct Connect User Guide](https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html)
- [AWS Site-to-Site VPN](https://docs.aws.amazon.com/vpn/latest/s2svpn/VPC_VPN.html)
- [AWS Client VPN](https://docs.aws.amazon.com/vpn/latest/clientvpn-admin/what-is.html)
- [Direct Connect Resiliency](https://docs.aws.amazon.com/directconnect/latest/UserGuide/resilency_failover.html)
- [Direct Connect FAQ](https://aws.amazon.com/directconnect/faqs/)

### Practice Questions - Direct Connect and VPN

**Question 1:**
A company needs a dedicated, private network connection from their on-premises data center to AWS with consistent network performance. The connection must be established within 2 weeks. What should they do?

A) Set up AWS Direct Connect
B) Set up AWS Site-to-Site VPN
C) Set up AWS Site-to-Site VPN now, and AWS Direct Connect as long-term solution
D) Use AWS DataSync over the internet

**Answer: C**
Direct Connect takes weeks to months to provision, so it cannot meet the 2-week requirement alone. The best approach is to set up a VPN immediately (minutes to configure) and Direct Connect as the long-term solution.

---

**Question 2:**
A company uses AWS Direct Connect for communication between on-premises and AWS. They need to ensure data in transit is encrypted. What should they implement?

A) Enable SSL on Direct Connect
B) Create a Site-to-Site VPN connection over Direct Connect
C) Enable CloudHSM for Direct Connect
D) Use KMS encryption

**Answer: B**
Direct Connect is not encrypted by default. To encrypt traffic, create a Site-to-Site VPN over the Direct Connect connection, adding IPsec encryption to the dedicated private connection.

---

**Question 3:**
A company has a Direct Connect connection in us-east-1 but needs to access VPCs in us-west-2 and eu-west-1 using the same connection. Which feature should they use?

A) VPC Peering
B) Direct Connect Gateway
C) Transit Gateway
D) AWS VPN

**Answer: B**
Direct Connect Gateway allows a single Direct Connect connection to access VPCs in multiple regions, eliminating the need for separate Direct Connect connections per region.

---

**Question 4:**
A company requires the MAXIMUM resiliency for their Direct Connect setup for a mission-critical application. What architecture should they implement?

A) One Direct Connect connection with VPN backup
B) Two Direct Connect connections at the same location
C) Two Direct Connect connections at two different Direct Connect locations
D) Two Direct Connect connections at two different locations, each with two connections (4 total)

**Answer: D**
Maximum resiliency requires 4 connections: 2 connections at each of 2 different Direct Connect locations. This protects against both connection failure and location failure.

---

**Question 5:**
A company has remote employees who need to securely access applications running in AWS VPC from their laptops. Which solution should they use?

A) Site-to-Site VPN
B) AWS Client VPN
C) Direct Connect
D) AWS PrivateLink

**Answer: B**
AWS Client VPN is designed for remote users (individuals) to securely connect to AWS resources from their devices. Site-to-Site VPN connects entire on-premises networks, not individual users.

---

**Question 6:**
What is the MAXIMUM throughput of a single AWS Site-to-Site VPN tunnel?

A) 500 Mbps
B) 1.25 Gbps
C) 5 Gbps
D) 10 Gbps

**Answer: B**
A single Site-to-Site VPN tunnel supports up to 1.25 Gbps. For higher throughput, multiple VPN connections can be used with ECMP (Equal Cost Multi-Path) routing via Transit Gateway.

---

**Question 7:**
A company wants to connect their on-premises network to 5 VPCs using Site-to-Site VPN without creating separate VPN connections for each VPC. What should they use?

A) Virtual Private Gateway per VPC
B) Transit Gateway with VPN attachment
C) Direct Connect Gateway
D) VPC Peering with VPN

**Answer: B**
Transit Gateway acts as a hub — a single VPN connection to Transit Gateway provides access to all attached VPCs. Without TGW, you'd need separate VPN connections per VPC (via individual VPGWs).

---

**Question 8:**
Which Direct Connect connection type requires the customer to work with a Direct Connect Partner rather than directly with AWS?

A) Dedicated connections (1 Gbps or 10 Gbps)
B) Hosted connections (50 Mbps to 10 Gbps)
C) Both types
D) Neither type

**Answer: B**
Hosted connections are provisioned through AWS Direct Connect Partners, who own the physical connection and allocate bandwidth to customers. Dedicated connections can be ordered directly from AWS.

---

**Question 9:**
A company currently uses Site-to-Site VPN and is deploying Direct Connect. During the migration period, they want to use both. What happens when both connections are active with routes to the same destination?

A) VPN takes priority over Direct Connect
B) Direct Connect takes priority over VPN
C) Traffic is load-balanced between both
D) The most recent route takes priority

**Answer: B**
When both Direct Connect and VPN routes exist for the same destination, AWS prioritizes Direct Connect (as it has a shorter AS path). VPN serves as automatic backup if Direct Connect fails.

---

**Question 10:**
A company needs to connect to AWS with a bandwidth requirement of 500 Mbps. They cannot wait weeks for provisioning. Which is the BEST approach?

A) Dedicated Direct Connect (1 Gbps)
B) Hosted Direct Connect (500 Mbps) through a partner
C) Two Site-to-Site VPN connections with ECMP
D) AWS DataSync

**Answer: C**
VPN connections can be set up in minutes. With Transit Gateway ECMP, multiple VPN connections can be aggregated. While each tunnel supports 1.25 Gbps, this provides immediate 500 Mbps capability without waiting for Direct Connect provisioning.

---

## 8. AWS Global Accelerator e Network Firewall

### AWS Global Accelerator
- Usa a rede global da AWS (backbone) em vez da internet publica
- Fornece **2 IPs Anycast estaticos**
- Roteia trafego para o endpoint mais proximo/saudavel
- Suporta TCP e UDP
- Health checks com failover automatico

### Global Accelerator vs CloudFront

| Aspecto | Global Accelerator | CloudFront |
|---------|-------------------|------------|
| Tipo | Network layer (L4) | Content delivery (L7) |
| Protocolo | TCP, UDP | HTTP, HTTPS |
| Caching | Nao | Sim |
| IPs estaticos | Sim (Anycast) | Nao |
| Caso de uso | Gaming, IoT, VoIP | Web content, APIs, streaming |

### AWS Network Firewall
- Firewall gerenciado para VPC
- Inspecao de trafego em nivel de rede (Layer 3-7)
- **Stateful** e **Stateless** rules
- Integra com **Firewall Manager** para gerenciamento multi-conta
- Deploy via Gateway Load Balancer endpoints

### Casos de Uso do Network Firewall
- Filtragem de trafego de entrada/saida da VPC
- Inspecao de trafego entre VPCs (Transit Gateway)
- Protecao contra ameacas (IDS/IPS)
- Filtragem por dominio (domain name filtering)

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Global Accelerator](https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html)
- [AWS Network Firewall](https://docs.aws.amazon.com/network-firewall/latest/developerguide/what-is-aws-network-firewall.html)
- [Global Accelerator FAQ](https://aws.amazon.com/global-accelerator/faqs/)

### Practice Questions - Global Accelerator and Network Firewall

**Question 1:**
A global application needs to route users to the nearest healthy endpoint with the lowest latency. The application uses non-HTTP protocols (TCP). Which service should be used?

A) Amazon CloudFront
B) Route 53 with Latency routing
C) AWS Global Accelerator
D) Application Load Balancer

**Answer: C**
Global Accelerator routes TCP/UDP traffic to the nearest healthy endpoint using the AWS global network. CloudFront only handles HTTP/HTTPS. Route 53 latency routing works but doesn't provide the same network-level optimization.

---

**Question 2:**
A gaming company needs 2 static IP addresses that can be whitelisted by corporate firewalls while routing player traffic to the nearest game server globally. Which service provides this?

A) Elastic IP addresses
B) CloudFront
C) AWS Global Accelerator
D) Route 53

**Answer: C**
Global Accelerator provides 2 static Anycast IP addresses that can be whitelisted. These IPs remain constant while traffic is routed to the nearest healthy endpoint through the AWS global network.

---

**Question 3:**
A company wants to inspect all inbound and outbound traffic for a VPC, including deep packet inspection for detecting malicious content. Which service should they deploy?

A) Security Groups
B) Network ACLs
C) AWS WAF
D) AWS Network Firewall

**Answer: D**
AWS Network Firewall provides deep packet inspection (Layer 3-7), stateful and stateless rules, and IDS/IPS capabilities. Security Groups and NACLs only inspect headers, and WAF only works at Layer 7 for HTTP/HTTPS.

---

**Question 4:**
A company uses Global Accelerator and CloudFront. For which use case should they choose Global Accelerator over CloudFront?

A) Serving static website content from S3
B) Streaming video on demand
C) A VoIP application requiring static IPs and UDP support
D) Caching API responses

**Answer: C**
Global Accelerator supports TCP and UDP, provides static IPs, and doesn't cache — ideal for VoIP. CloudFront is better for cacheable HTTP/HTTPS content like websites, video streaming, and API responses.

---

**Question 5:**
A company wants to centrally manage Network Firewall policies across all VPCs in multiple accounts using AWS Organizations. Which service should they use?

A) AWS Config
B) AWS Firewall Manager
C) AWS Security Hub
D) AWS CloudFormation

**Answer: B**
AWS Firewall Manager integrates with AWS Organizations to centrally manage Network Firewall policies, WAF rules, and security group policies across multiple accounts and VPCs.

---

**Question 6:**
A company is choosing between AWS Network Firewall and third-party firewall appliances deployed behind a Gateway Load Balancer. What is an advantage of using AWS Network Firewall?

A) More features than any third-party firewall
B) Fully managed service with automatic scaling — no infrastructure to manage
C) Lower cost than any alternative
D) Supports more protocols

**Answer: B**
AWS Network Firewall is fully managed — AWS handles scaling, patching, and availability. Third-party appliances behind GWLB require managing the EC2 instances running the firewall software.

---

**Question 7:**
An application uses Global Accelerator with endpoints in us-east-1 and eu-west-1. The us-east-1 endpoints become unhealthy. What happens to traffic originally routed to us-east-1?

A) Traffic is dropped until us-east-1 recovers
B) Traffic is automatically rerouted to eu-west-1 healthy endpoints
C) Users must manually switch to the EU endpoint
D) Global Accelerator returns an error to clients

**Answer: B**
Global Accelerator continuously monitors endpoint health and automatically routes traffic to the nearest healthy endpoint. If all us-east-1 endpoints fail, traffic is rerouted to eu-west-1.

---

**Question 8:**
An architect needs to block traffic to specific domains (e.g., known malicious domains) from instances in a VPC. Which Network Firewall rule type should they use?

A) Stateless rules with IP matching
B) Stateful rules with domain name filtering
C) Security Group rules
D) NACL rules with DNS resolution

**Answer: B**
Network Firewall stateful rules support domain name filtering, allowing or denying traffic based on the destination domain name. NACLs and Security Groups work with IPs only, not domains.

---

**Question 9:**
What is a key difference between CloudFront and Global Accelerator regarding how they improve performance?

A) CloudFront uses the AWS backbone; Global Accelerator uses the public internet
B) CloudFront caches content at edge locations; Global Accelerator routes traffic over the AWS backbone without caching
C) Both services cache content at edge locations
D) Global Accelerator only works with AWS services; CloudFront works with any origin

**Answer: B**
CloudFront improves performance by caching content at edge locations (reducing origin requests). Global Accelerator improves performance by routing traffic through the AWS global backbone network (reducing internet hops) without caching.

---

**Question 10:**
A company deploys AWS Network Firewall to inspect traffic between VPCs connected via Transit Gateway. Where should the Network Firewall be deployed?

A) In each VPC individually
B) In a centralized inspection VPC attached to the Transit Gateway
C) At the edge of the Transit Gateway
D) In the AWS management console only

**Answer: B**
The best practice is to deploy Network Firewall in a centralized inspection VPC. Transit Gateway routes traffic through this VPC for inspection before forwarding to the destination VPC.
