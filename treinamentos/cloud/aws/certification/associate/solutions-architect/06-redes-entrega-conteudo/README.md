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
- Pode ser enviado para CloudWatch Logs ou S3
- Nao captura conteudo dos pacotes (apenas metadados)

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
**Stateless (NACL):** Cada direcao precisa de regra explicita.

### Melhores Praticas
- Use Security Groups como primeira camada de defesa
- Use NACLs para bloquear IPs especificos ou ranges
- NACLs sao uteis para bloquear trafego malicioso (deny rules)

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

---

## 4. Amazon Route 53

### Conceitos
- Servico de DNS gerenciado e altamente disponivel
- **Hosted Zones** - container para registros DNS de um dominio
  - Public Hosted Zone - resolve na internet
  - Private Hosted Zone - resolve dentro de VPCs

### Alias Records
- Extensao da AWS para DNS (nao existe no padrao DNS)
- Aponta para recursos AWS (ALB, CloudFront, S3 website, etc.)
- **Gratuito** para queries (vs CNAME que cobra)
- Funciona no **apex domain** (exemplo.com) - CNAME nao funciona no apex

### Routing Policies

| Policy | Descricao | Caso de Uso |
|--------|-----------|-------------|
| **Simple** | Um unico recurso | Site simples |
| **Weighted** | Distribui trafego por peso (%) | A/B testing, migracao gradual |
| **Latency** | Roteia para regiao com menor latencia | Apps globais |
| **Failover** | Primary/Secondary com health check | DR ativo-passivo |
| **Geolocation** | Baseado na localizacao do usuario | Conteudo regionalizado |
| **Geoproximity** | Baseado na proximidade geografica com bias | Shift trafego entre regioes |
| **Multi-Value** | Ate 8 IPs com health check | Simples load balancing DNS |
| **IP-based** | Baseado no IP do cliente | Otimizacao por ISP/rede |

### Health Checks
- Monitora endpoints (HTTP, HTTPS, TCP)
- Pode monitorar outros health checks (calculated)
- Pode monitorar CloudWatch Alarms
- Intervalo: 30s (padrao) ou 10s (custo adicional)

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

---

## 8. AWS Global Accelerator

### Caracteristicas
- Usa a rede global da AWS (backbone) em vez da internet publica
- Fornece **2 IPs Anycast estaticos**
- Roteia trafego para o endpoint mais proximo/saudavel

### Global Accelerator vs CloudFront

| Aspecto | Global Accelerator | CloudFront |
|---------|-------------------|------------|
| Tipo | Network layer (L4) | Content delivery (L7) |
| Protocolo | TCP, UDP | HTTP, HTTPS |
| Caching | Nao | Sim |
| IPs estaticos | Sim (Anycast) | Nao |
| Caso de uso | Gaming, IoT, VoIP | Web content, APIs, streaming |

---

## 9. AWS Network Firewall

### Caracteristicas
- Firewall gerenciado para VPC
- Inspecao de trafego em nivel de rede (Layer 3-7)
- **Stateful** e **Stateless** rules
- Integra com **Firewall Manager** para gerenciamento multi-conta
- Deploy via Gateway Load Balancer endpoints

### Casos de Uso
- Filtragem de trafego de entrada/saida da VPC
- Inspecao de trafego entre VPCs (Transit Gateway)
- Protecao contra ameacas (IDS/IPS)
- Filtragem por dominio (domain name filtering)

---

## Pontos-Chave para o Exame

- **NAT Gateway** = outbound internet para subnets privadas; criar 1 por AZ para HA
- **Security Groups** = stateful, instance level; **NACLs** = stateless, subnet level
- **VPC Peering** = nao transitivo; **Transit Gateway** = transitivo (hub)
- **Gateway Endpoint** = S3 e DynamoDB (gratuito); **Interface Endpoint** = outros servicos
- **Route 53 Alias** = gratuito, funciona no apex; **CNAME** = pago, nao funciona no apex
- **CloudFront OAC** > OAI (novo padrao para restringir S3)
- **Direct Connect** = privado, semanas para provisionar; **VPN** = rapido, pela internet
- **Global Accelerator** = IPs estaticos Anycast, sem caching; **CloudFront** = CDN com cache

---

## Practice Questions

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
A solutions architect needs to block a specific IP address from accessing resources in a VPC. Security groups are already in place. What is the MOST appropriate additional layer of defense?

A) Modify the security group to deny the IP
B) Add a deny rule in the Network ACL for the IP
C) Use AWS WAF to block the IP
D) Update the route table to blackhole the IP

**Answer: B**
NACLs support deny rules, unlike security groups which only support allow rules. Adding a deny rule in the NACL for the specific IP is the most direct solution at the VPC level.

---

**Question 3:**
A company has 15 VPCs across 3 AWS regions that need to communicate with each other and with on-premises data centers. Which solution provides the SIMPLEST network architecture?

A) VPC Peering between all VPCs
B) AWS Transit Gateway with Transit Gateway Peering across regions
C) AWS PrivateLink between all VPCs
D) Site-to-Site VPN between each VPC pair

**Answer: B**
Transit Gateway acts as a central hub for connecting multiple VPCs and on-premises networks. Transit Gateway Peering enables cross-region connectivity. VPC Peering would require 105 connections (n*(n-1)/2).

---

**Question 4:**
A company wants to serve a static website from S3 through CloudFront and ensure that users cannot bypass CloudFront to access S3 directly. Which feature should they configure?

A) S3 Bucket Policy with IP restriction
B) Origin Access Control (OAC)
C) S3 Block Public Access
D) CloudFront Signed URLs

**Answer: B**
Origin Access Control (OAC) restricts S3 bucket access to only CloudFront, preventing direct access to S3. It's the recommended approach (replacing the older OAI).

---

**Question 5:**
A global application needs to route users to the nearest healthy endpoint with the lowest latency. The application uses non-HTTP protocols (TCP). Which service should be used?

A) Amazon CloudFront
B) Route 53 with Latency routing
C) AWS Global Accelerator
D) Application Load Balancer

**Answer: C**
Global Accelerator routes TCP/UDP traffic to the nearest healthy endpoint using the AWS global network. CloudFront only handles HTTP/HTTPS. Route 53 latency routing works but doesn't provide the same network-level optimization.

---

**Question 6:**
A company needs a dedicated, private network connection from their on-premises data center to AWS with consistent network performance. The connection must be established within 2 weeks. What should they do?

A) Set up AWS Direct Connect
B) Set up AWS Site-to-Site VPN
C) Set up AWS Site-to-Site VPN now, and AWS Direct Connect as long-term solution
D) Use AWS DataSync over the internet

**Answer: C**
Direct Connect takes weeks to months to provision, so it cannot meet the 2-week requirement alone. The best approach is to set up a VPN immediately (minutes to configure) and Direct Connect as the long-term solution.

---

**Question 7:**
An application in a private subnet needs to access DynamoDB without traffic going through the internet. Which is the MOST cost-effective solution?

A) NAT Gateway
B) VPC Interface Endpoint
C) VPC Gateway Endpoint
D) AWS PrivateLink

**Answer: C**
VPC Gateway Endpoints for DynamoDB (and S3) are free. Interface Endpoints charge per hour and per GB of data processed. Since DynamoDB supports Gateway Endpoints, this is the most cost-effective option.

---

**Question 8:**
A company is using Route 53 and wants to gradually migrate traffic from an old application (90%) to a new application (10%) to test the new version. Which routing policy should they use?

A) Simple routing
B) Failover routing
C) Weighted routing
D) Latency routing

**Answer: C**
Weighted routing allows distributing traffic based on assigned weights (e.g., 90% to old, 10% to new). This is ideal for gradual traffic migration and A/B testing.

---

**Question 9:**
A VPC has two subnets: Subnet A (10.0.1.0/24) and Subnet B (10.0.2.0/24). An EC2 instance in Subnet A can receive inbound traffic on port 443, but the response traffic is being blocked. Security Groups allow port 443 inbound. What is the likely cause?

A) The Security Group is missing an outbound rule for port 443
B) The NACL for Subnet A is missing an outbound rule for ephemeral ports
C) The route table is misconfigured
D) The Internet Gateway is not attached

**Answer: B**
NACLs are stateless, so both inbound AND outbound rules are needed. The response traffic uses ephemeral ports (1024-65535), so the NACL needs an outbound rule allowing these ports. Security Groups are stateful, so they automatically allow response traffic.

---

**Question 10:**
A company wants to expose a service running in their VPC to hundreds of customer VPCs without creating VPC peering connections. The service runs behind a Network Load Balancer. What is the BEST approach?

A) VPC Peering with each customer VPC
B) AWS Transit Gateway shared across accounts
C) AWS PrivateLink (VPC Endpoint Service)
D) Public-facing NLB with IP whitelisting

**Answer: C**
AWS PrivateLink allows exposing a service (behind an NLB) to other VPCs through Interface Endpoints without VPC Peering. It's scalable, secure, and doesn't require CIDR management. This is the standard pattern for SaaS-style service exposure.
