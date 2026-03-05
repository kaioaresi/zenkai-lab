# Modulo 07 - Seguranca

## 1. AWS KMS (Key Management Service)

### Tipos de Chaves

| Tipo | Gerenciado por | Rotacao | Custo |
|------|---------------|---------|-------|
| **AWS Owned Keys** | AWS (transparente) | Varia | Gratuito |
| **AWS Managed Keys** | AWS (visivel no KMS) | Automatica (1 ano) | Gratuito (uso pago) |
| **Customer Managed Keys (CMK)** | Cliente | Configuravel (1 ano auto ou manual) | $1/mes + uso |

### Envelope Encryption
- KMS criptografa **Data Keys** (envelope)
- Data Keys criptografam os dados reais
- Processo: `GenerateDataKey` -> usa plaintext key para criptografar dados -> armazena encrypted data key junto com dados
- Para descriptografar: KMS descriptografa a data key -> usa para descriptografar dados
- Evita enviar grandes volumes de dados para KMS

### Key Policies
- Resource-based policies para CMKs
- **Default Key Policy** - permite que a conta root tenha acesso total
- **Custom Key Policy** - define usuarios/roles que podem usar a chave
- Sem Key Policy, ninguem pode acessar a chave (nem root)

### Grants
- Delegacao temporaria de acesso a uma CMK
- Util para acesso programatico temporario
- Nao requer mudanca na Key Policy

### KMS Multi-Region Keys
- Chaves replicadas em multiplas regioes
- Mesmo key ID e material em todas regioes
- Criptografa em uma regiao, descriptografa em outra
- Caso de uso: DynamoDB Global Tables encryption, Aurora Global Database

---

## 2. AWS CloudHSM

### Caracteristicas
- Hardware Security Module **dedicado** (single-tenant)
- **FIPS 140-2 Level 3** (KMS e Level 2)
- Voce gerencia as chaves (AWS nao tem acesso)
- Cluster de HSMs em multiplas AZs

### KMS vs CloudHSM

| Aspecto | KMS | CloudHSM |
|---------|-----|----------|
| Tenancy | Multi-tenant | Single-tenant (dedicado) |
| Conformidade | FIPS 140-2 Level 2 | FIPS 140-2 Level 3 |
| Gerenciamento | AWS gerencia | Voce gerencia |
| Integracao | Nativa com servicos AWS | Via KMS custom key store |
| Custo | Pay-per-use | ~$1.60/hr por HSM |
| Caso de uso | Maioria dos casos | Compliance rigoroso, SSL offloading |

---

## 3. AWS Certificate Manager (ACM)

### Certificados Publicos
- Provisiona, gerencia e deploy de certificados SSL/TLS
- **Gratuito** para certificados publicos
- **Renovacao automatica** (certificados emitidos pelo ACM)

### Certificados Privados
- ACM Private CA (Certificate Authority)
- Para comunicacao interna (microservicos, IoT)
- Custo mensal

### Integracoes
- **ALB** - terminacao SSL
- **CloudFront** - HTTPS (certificado deve estar em us-east-1)
- **API Gateway** - custom domains
- **NLB** - TLS termination
- **Nao funciona com EC2** diretamente (precisa instalar manualmente)

---

## 4. AWS WAF (Web Application Firewall)

### Componentes
- **Web ACL** - conjunto de regras
- **Rules** - condicoes para inspecionar requests
- **Rule Groups** - colecao reutilizavel de regras

### Tipos de Regras
- **Rate-based rules** - limita requests por IP (proteção DDoS L7)
- **Regular rules** - match por IP, headers, body, URI, country, etc.
- **Managed Rule Groups** - regras pre-configuradas (AWS e marketplace)
  - Core Rule Set (CRS) - OWASP Top 10
  - SQL injection protection
  - Bot control

### Integracoes
- CloudFront, ALB, API Gateway, AppSync, Cognito User Pools

### Acoes
- **Allow** - permite o request
- **Block** - bloqueia o request
- **Count** - conta mas nao bloqueia (para testes)
- **CAPTCHA** - desafio CAPTCHA

---

## 5. AWS Shield

### Shield Standard
- **Gratuito** para todos os clientes AWS
- Protecao contra ataques DDoS mais comuns (Layer 3/4)
- Ativado automaticamente

### Shield Advanced
- **$3.000/mes** por organizacao
- Protecao avancada contra DDoS (Layer 3, 4 e 7)
- Disponivel para: CloudFront, Route 53, ALB, NLB, Elastic IP, Global Accelerator
- **DDoS Response Team (DRT)** - equipe AWS ajuda durante ataques
- **Cost protection** - reembolso de custos causados por scaling durante DDoS
- **WAF incluido** sem custo adicional
- Health-based detection

---

## 6. Amazon GuardDuty

### Caracteristicas
- Deteccao inteligente de ameacas usando ML
- **Sem agente** - analisa logs automaticamente
- Fontes de dados:
  - CloudTrail Events / Management Events
  - VPC Flow Logs
  - DNS Logs
  - EKS Audit Logs
  - RDS Login Activity
  - S3 Data Events
  - Lambda Network Activity

### Findings
- Tipos: Reconnaissance, Instance compromise, Account compromise, S3 compromise
- Severidade: Low, Medium, High
- Integra com EventBridge para automacao (ex: Lambda para remediar)
- Pode ser habilitado para toda organizacao via AWS Organizations

---

## 7. Amazon Inspector

### Caracteristicas
- Avaliacao automatica de vulnerabilidades
- **Sem agente** (usa SSM Agent para EC2)
- Alvos:
  - **EC2** - vulnerabilidades de OS e software
  - **ECR Images** - vulnerabilidades em container images
  - **Lambda Functions** - vulnerabilidades no codigo e dependencias

### Resultados
- Findings com severidade e recomendacoes
- Integra com Security Hub
- Scanning continuo (nao apenas pontual)

---

## 8. Amazon Macie

### Caracteristicas
- Descobre e protege **dados sensiveis** no S3 usando ML
- Identifica: PII (CPF, cartao de credito, emails), credentials, API keys
- Gera findings para dados sensiveis descobertos
- Integra com EventBridge para automacao
- Pode analisar objetos criptografados (SSE-S3, SSE-KMS)

---

## 9. Secrets Manager vs SSM Parameter Store

| Aspecto | Secrets Manager | SSM Parameter Store |
|---------|----------------|-------------------|
| **Rotacao** | Automatica (Lambda integrado) | Manual (voce implementa) |
| **Custo** | $0.40/secret/mes + API calls | Gratuito (standard) / $0.05 (advanced) |
| **Tamanho max** | 64 KB | 4 KB (standard) / 8 KB (advanced) |
| **Cross-account** | Sim (resource policy) | Nao nativo |
| **Tipo de dado** | Senhas, API keys, DB credentials | Configs, parametros, senhas |
| **Integracao RDS** | Nativa (rotacao de senhas DB) | Manual |
| **Criptografia** | Sempre criptografado (KMS) | Opcional (SecureString com KMS) |
| **Versionamento** | Sim | Sim |

**Regra para o exame:**
- Precisa de **rotacao automatica de senhas** -> Secrets Manager
- Precisa apenas de **configuracao/parametros** -> Parameter Store
- Precisa de **credenciais de banco de dados com rotacao** -> Secrets Manager

---

## 10. AWS Config

### Funcao
- Registra e avalia **configuracoes de recursos AWS**
- Historico de mudancas de configuracao
- **Nao previne mudancas** - detecta e pode remediar

### Componentes
- **Configuration Recorder** - grava estado dos recursos
- **Configuration Items** - snapshot de configuracao de um recurso
- **Rules** - avalia conformidade dos recursos
  - **Managed Rules** - pre-definidas pela AWS (150+)
  - **Custom Rules** - definidas via Lambda
- **Conformance Packs** - colecao de regras para compliance frameworks
- **Remediation Actions** - correcao automatica via SSM Automation
- **Aggregator** - visualizacao multi-conta e multi-regiao

### Exemplos de Regras
- EBS volumes devem ser criptografados
- Security Groups nao devem ter porta 22 aberta para 0.0.0.0/0
- S3 buckets devem ter versioning habilitado
- RDS deve ter Multi-AZ habilitado

---

## 11. AWS Security Hub

- **Visao centralizada** de seguranca em todas as contas
- Agrega findings de: GuardDuty, Inspector, Macie, Firewall Manager, Config, etc.
- **Compliance standards:** CIS AWS Foundations, PCI DSS, NIST 800-53
- Automated security checks
- Integra com EventBridge para automacao
- Requer AWS Config habilitado

---

## 12. AWS Firewall Manager

- Gerenciamento **centralizado** de regras de seguranca em toda organizacao
- Gerencia: WAF rules, Shield Advanced, Security Groups, Network Firewall, Route 53 Resolver DNS Firewall
- Requer AWS Organizations
- Aplica policies automaticamente a novas contas/recursos

---

## 13. Amazon Detective

- **Investigacao** de findings de seguranca
- Analisa: VPC Flow Logs, CloudTrail, GuardDuty findings, EKS audit logs
- Cria **grafos de comportamento** para visualizar relacoes
- Identifica causa raiz de atividades suspeitas
- Complementa GuardDuty (GuardDuty detecta, Detective investiga)

---

## Pontos-Chave para o Exame

- **KMS** = multi-tenant, FIPS 140-2 L2; **CloudHSM** = dedicated, FIPS 140-2 L3
- **Envelope Encryption** = KMS criptografa a data key, data key criptografa os dados
- **ACM** e gratuito para certificados publicos; certificado CloudFront deve estar em us-east-1
- **WAF** = Layer 7 (HTTP); **Shield** = Layer 3/4 (DDoS); Shield Advanced = Layer 3/4/7
- **GuardDuty** = deteccao de ameacas; **Inspector** = vulnerabilidades; **Macie** = dados sensiveis
- **Secrets Manager** = rotacao automatica; **Parameter Store** = configuracoes simples
- **Config** = compliance de configuracao (detecta); **Remediation** = corrige via SSM
- **Security Hub** = visao centralizada; **Firewall Manager** = gerenciamento centralizado de regras
- **Detective** = investigacao (complementa GuardDuty)

---

## Practice Questions

**Question 1:**
A company needs to encrypt data at rest in S3 and must have full control over the encryption keys, including the ability to rotate keys annually and audit key usage in CloudTrail. Which encryption method should they use?

A) SSE-S3
B) SSE-KMS with AWS managed key
C) SSE-KMS with customer managed key (CMK)
D) SSE-C

**Answer: C**
SSE-KMS with a customer managed key provides full control over key management, configurable rotation, and CloudTrail audit logging of key usage. AWS managed keys rotate automatically but don't provide the same level of control.

---

**Question 2:**
A financial institution requires hardware security modules that meet FIPS 140-2 Level 3 compliance. AWS must NOT have access to the encryption keys. Which service should they use?

A) AWS KMS
B) AWS CloudHSM
C) AWS Secrets Manager
D) AWS Certificate Manager

**Answer: B**
CloudHSM provides dedicated, single-tenant HSMs that meet FIPS 140-2 Level 3. AWS does not have access to the keys stored in CloudHSM. KMS only meets Level 2 and is multi-tenant.

---

**Question 3:**
A company wants to protect their web application running behind an ALB from SQL injection and cross-site scripting attacks. Which service should they use?

A) AWS Shield Standard
B) AWS Shield Advanced
C) AWS WAF
D) AWS Network Firewall

**Answer: C**
AWS WAF operates at Layer 7 and can inspect HTTP requests for SQL injection and XSS attacks. WAF integrates directly with ALB. Shield protects against DDoS attacks, not application-layer attacks like SQL injection.

---

**Question 4:**
A company stores database credentials in their application code and wants to implement automatic rotation of these credentials every 30 days. Which AWS service should they use?

A) AWS Systems Manager Parameter Store
B) AWS Secrets Manager
C) AWS KMS
D) AWS Config

**Answer: B**
Secrets Manager provides native automatic rotation of database credentials (integrates with RDS, Redshift, DocumentDB). Parameter Store requires custom Lambda functions for rotation.

---

**Question 5:**
A security team needs to automatically detect when an S3 bucket contains personally identifiable information (PII) such as credit card numbers or social security numbers. Which service should they use?

A) Amazon GuardDuty
B) Amazon Inspector
C) Amazon Macie
D) AWS Config

**Answer: C**
Amazon Macie uses machine learning to discover and classify sensitive data in S3, including PII like credit card numbers and social security numbers.

---

**Question 6:**
A company wants to ensure that all EBS volumes in their AWS account are encrypted. They need to be notified when a non-encrypted volume is created and have it automatically remediated. Which service provides this capability?

A) Amazon GuardDuty
B) AWS Config with remediation actions
C) Amazon Inspector
D) AWS CloudTrail

**Answer: B**
AWS Config can evaluate resources against rules (e.g., EBS volumes must be encrypted) and trigger automatic remediation actions via SSM Automation when non-compliant resources are detected.

---

**Question 7:**
A company uses multiple AWS accounts under AWS Organizations. They want to centrally manage WAF rules across all accounts and automatically apply rules to new accounts. Which service should they use?

A) AWS Security Hub
B) AWS Firewall Manager
C) AWS Config
D) AWS Organizations SCPs

**Answer: B**
AWS Firewall Manager provides centralized management of WAF rules, Shield Advanced, and security groups across all accounts in an AWS Organization, automatically applying policies to new accounts and resources.

---

**Question 8:**
GuardDuty has detected a suspicious finding indicating that an EC2 instance may be compromised. The security team needs to investigate the root cause by analyzing the instance's network activity, API calls, and relationships with other resources. Which service should they use?

A) AWS CloudTrail
B) Amazon Inspector
C) Amazon Detective
D) AWS Security Hub

**Answer: C**
Amazon Detective is specifically designed for security investigation. It creates behavior graphs from VPC Flow Logs, CloudTrail, and GuardDuty findings to help identify root causes of suspicious activity.

---

**Question 9:**
A web application deployed on CloudFront needs SSL/TLS encryption. The solutions architect needs to provision a free SSL certificate. Where must the certificate be created?

A) In the same region as the origin server
B) In us-east-1 (N. Virginia)
C) In any region - ACM certificates are global
D) Certificates must be purchased from a third party

**Answer: B**
ACM certificates for CloudFront must be created in us-east-1 (N. Virginia). ACM certificates are regional, not global, so this is a specific CloudFront requirement.

---

**Question 10:**
A company wants a centralized dashboard that shows the security posture across all their AWS accounts, aggregating findings from GuardDuty, Inspector, and Macie, and checking compliance with CIS AWS Foundations. Which service should they use?

A) Amazon Detective
B) AWS Config Aggregator
C) AWS Security Hub
D) AWS Firewall Manager

**Answer: C**
AWS Security Hub provides a centralized view of security across accounts, aggregating findings from GuardDuty, Inspector, Macie, and other services. It also runs automated compliance checks against standards like CIS and PCI DSS.
