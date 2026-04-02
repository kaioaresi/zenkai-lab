# Modulo 07 - Seguranca

## 1. KMS and CloudHSM

### AWS KMS (Key Management Service)

#### Tipos de Chaves

| Tipo | Gerenciado por | Rotacao | Custo |
|------|---------------|---------|-------|
| **AWS Owned Keys** | AWS (transparente) | Varia | Gratuito |
| **AWS Managed Keys** | AWS (visivel no KMS) | Automatica (1 ano) | Gratuito (uso pago) |
| **Customer Managed Keys (CMK)** | Cliente | Configuravel (1 ano auto ou manual) | $1/mes + uso |

#### Envelope Encryption
- KMS criptografa **Data Keys** (envelope)
- Data Keys criptografam os dados reais
- Processo: `GenerateDataKey` -> usa plaintext key para criptografar dados -> armazena encrypted data key junto com dados
- Para descriptografar: KMS descriptografa a data key -> usa para descriptografar dados
- Evita enviar grandes volumes de dados para KMS

#### Key Policies
- Resource-based policies para CMKs
- **Default Key Policy** - permite que a conta root tenha acesso total
- **Custom Key Policy** - define usuarios/roles que podem usar a chave
- Sem Key Policy, ninguem pode acessar a chave (nem root)

#### Grants
- Delegacao temporaria de acesso a uma CMK
- Util para acesso programatico temporario
- Nao requer mudanca na Key Policy

#### KMS Multi-Region Keys
- Chaves replicadas em multiplas regioes
- Mesmo key ID e material em todas regioes
- Criptografa em uma regiao, descriptografa em outra
- Caso de uso: DynamoDB Global Tables encryption, Aurora Global Database

### AWS CloudHSM

#### Caracteristicas
- Hardware Security Module **dedicado** (single-tenant)
- **FIPS 140-2 Level 3** (KMS e Level 2)
- Voce gerencia as chaves (AWS nao tem acesso)
- Cluster de HSMs em multiplas AZs

#### KMS vs CloudHSM

| Aspecto | KMS | CloudHSM |
|---------|-----|----------|
| Tenancy | Multi-tenant | Single-tenant (dedicado) |
| Conformidade | FIPS 140-2 Level 2 | FIPS 140-2 Level 3 |
| Gerenciamento | AWS gerencia | Voce gerencia |
| Integracao | Nativa com servicos AWS | Via KMS custom key store |
| Custo | Pay-per-use | ~$1.60/hr por HSM |
| Caso de uso | Maioria dos casos | Compliance rigoroso, SSL offloading |

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS KMS Concepts](https://docs.aws.amazon.com/kms/latest/developerguide/concepts.html)
- [Envelope Encryption](https://docs.aws.amazon.com/kms/latest/developerguide/concepts.html#enveloping)
- [KMS Key Policies](https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html)
- [KMS Multi-Region Keys](https://docs.aws.amazon.com/kms/latest/developerguide/multi-region-keys-overview.html)
- [AWS CloudHSM User Guide](https://docs.aws.amazon.com/cloudhsm/latest/userguide/introduction.html)

### Practice Questions - KMS and CloudHSM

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
A company has a DynamoDB Global Table that is replicated across three AWS Regions. They need client-side encryption with the same encryption key material available in all three Regions. Which KMS feature should they use?

A) Import key material into separate KMS keys in each Region
B) Use KMS multi-Region keys
C) Use AWS managed keys in each Region
D) Use CloudHSM with cross-Region replication

**Answer: B**
KMS multi-Region keys share the same key ID and key material across Regions, allowing data encrypted in one Region to be decrypted in another. This is the recommended approach for DynamoDB Global Tables encryption.

---

**Question 4:**
A developer needs to encrypt a 5 GB file before uploading it to S3. Which KMS API operation should the application use?

A) Encrypt API call to send the entire file to KMS
B) GenerateDataKey to get a data key, then encrypt locally
C) GenerateRandom to create a random encryption key
D) ReEncrypt to change the encryption key

**Answer: B**
The GenerateDataKey API returns a plaintext data key and an encrypted copy. The application uses the plaintext key to encrypt the file locally (envelope encryption), then stores the encrypted data key alongside the encrypted file. KMS Encrypt API has a 4 KB size limit.

---

**Question 5:**
A solutions architect is designing encryption for an application. The company policy states that encryption keys must be stored in dedicated hardware, but the development team wants to use native AWS service integrations for encryption. Which approach satisfies both requirements?

A) Use AWS KMS with default key store
B) Use CloudHSM as a custom key store for AWS KMS
C) Use SSE-S3 for all encryption needs
D) Use client-side encryption with keys stored in Secrets Manager

**Answer: B**
KMS custom key stores backed by CloudHSM allow you to use the familiar KMS API and native AWS service integrations while storing key material in dedicated CloudHSM hardware, meeting both requirements.

---

**Question 6:**
A company has created a KMS customer managed key and wants to allow a specific IAM role in another AWS account to use this key for encryption. Which two actions are required? (Select TWO.)

A) Add a key policy granting access to the external account
B) Create an IAM policy in the external account allowing KMS actions
C) Create a KMS grant for the external account role
D) Share the key using AWS Resource Access Manager
E) Replicate the key to the other account

**Answer: A, B**
Cross-account KMS access requires both: (1) the key policy must grant access to the external account or specific principal, and (2) an IAM policy in the external account must allow the KMS actions on the key ARN. Both are required for the access to work.

---

**Question 7:**
An application calls KMS to encrypt small pieces of data (under 4 KB) hundreds of times per second. The team is concerned about KMS API throttling. What is the MOST cost-effective solution?

A) Request a KMS API quota increase
B) Use envelope encryption with data key caching
C) Migrate to CloudHSM for higher throughput
D) Use multiple KMS keys to distribute the load

**Answer: B**
Data key caching (available in the AWS Encryption SDK) reduces KMS API calls by reusing data keys for multiple encryption operations. This is more cost-effective than increasing quotas or migrating to CloudHSM.

---

**Question 8:**
A KMS customer managed key was accidentally scheduled for deletion with a 7-day waiting period. The key is actively used to encrypt EBS volumes. What happens to the encrypted data during the waiting period?

A) The data becomes immediately inaccessible
B) The data remains accessible until the key is actually deleted
C) The data is automatically re-encrypted with a new key
D) AWS automatically cancels the deletion if the key is in use

**Answer: B**
During the waiting period (7-30 days), the key is in "Pending Deletion" state but KMS disables the key, making it unusable. Existing encrypted data cannot be decrypted. Actually, the key is disabled during this period. The correct behavior is that the key becomes disabled and cannot be used for cryptographic operations during the waiting period.

---

**Question 9:**
A company is encrypting data in an S3 bucket using SSE-KMS. They notice that users with s3:GetObject permission are unable to download objects. What is the MOST likely cause?

A) The S3 bucket policy is blocking access
B) The users lack kms:Decrypt permission on the KMS key
C) The objects are stored in Glacier and need to be restored
D) Server-side encryption prevents direct downloads

**Answer: B**
When using SSE-KMS, users need both S3 permissions (s3:GetObject) and KMS permissions (kms:Decrypt) on the KMS key used for encryption. Missing KMS permissions is a common issue with SSE-KMS encrypted objects.

---

**Question 10:**
A company needs to rotate their KMS customer managed key. They want automatic rotation without changing the key ID or updating application code. Which statement is correct?

A) KMS automatically rotates customer managed keys every year by default
B) Enable automatic key rotation; KMS generates new key material annually while keeping the same key ID
C) You must manually create a new key and update all references
D) Automatic rotation is only available for AWS managed keys

**Answer: B**
When you enable automatic key rotation for a customer managed key, KMS generates new cryptographic material every year. The key ID remains the same, and KMS keeps all previous versions of the key material so existing ciphertext can still be decrypted. Automatic rotation is not enabled by default.

---

## 2. ACM (Certificate Manager)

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

### 📖 Leitura Recomendada - Documentacao Oficial

- [ACM Overview](https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html)
- [ACM Certificate Characteristics](https://docs.aws.amazon.com/acm/latest/userguide/acm-certificate.html)
- [ACM Services Integrated with ACM](https://docs.aws.amazon.com/acm/latest/userguide/acm-services.html)
- [ACM Private CA](https://docs.aws.amazon.com/privateca/latest/userguide/PcaWelcome.html)

### Practice Questions - ACM

**Question 1:**
A web application deployed on CloudFront needs SSL/TLS encryption. The solutions architect needs to provision a free SSL certificate. Where must the certificate be created?

A) In the same region as the origin server
B) In us-east-1 (N. Virginia)
C) In any region - ACM certificates are global
D) Certificates must be purchased from a third party

**Answer: B**
ACM certificates for CloudFront must be created in us-east-1 (N. Virginia). ACM certificates are regional, not global, so this is a specific CloudFront requirement.

---

**Question 2:**
A company wants to use HTTPS for their application running on EC2 instances behind an Application Load Balancer. They want the simplest approach with automatic certificate renewal. Which solution should they choose?

A) Install SSL certificates directly on EC2 instances using ACM
B) Provision an ACM certificate and associate it with the ALB for SSL termination
C) Use a third-party certificate installed on EC2 instances
D) Use CloudFront with ACM certificate in front of EC2 instances

**Answer: B**
ACM integrates natively with ALB for SSL termination. ACM certificates cannot be installed directly on EC2 instances. Using ALB for SSL termination is simpler than CloudFront when the application only needs HTTPS.

---

**Question 3:**
A company needs to secure internal communication between microservices running in a VPC. They need a private certificate authority. Which service should they use?

A) AWS Certificate Manager with public certificates
B) ACM Private Certificate Authority (Private CA)
C) Self-signed certificates stored in Secrets Manager
D) AWS CloudHSM for certificate management

**Answer: B**
ACM Private CA allows you to create a private certificate authority for issuing certificates for internal communication. It provides managed certificate lifecycle for private PKI.

---

**Question 4:**
A solutions architect is setting up a custom domain for an API Gateway REST API. The API is deployed in eu-west-1. Where should the ACM certificate be created?

A) In us-east-1 only
B) In eu-west-1 (same region as the API)
C) In us-east-1 for edge-optimized, or eu-west-1 for regional endpoint
D) ACM certificates are global, region does not matter

**Answer: C**
For edge-optimized API Gateway endpoints, the ACM certificate must be in us-east-1. For regional API Gateway endpoints, the certificate must be in the same region as the API. The certificate region depends on the endpoint type.

---

**Question 5:**
A company has an ACM certificate that was imported (not issued by ACM) and is about to expire. What should the operations team do?

A) Nothing - ACM will automatically renew it
B) Manually re-import the renewed certificate into ACM
C) Delete and recreate the certificate in ACM
D) Use ACM to request a new public certificate to replace it

**Answer: B**
ACM only automatically renews certificates that it issued. Imported certificates must be manually re-imported before expiration. The team can also consider replacing the imported certificate with one issued by ACM for automatic renewal.

---

**Question 6:**
A solutions architect needs to deploy an HTTPS application. The architecture uses an NLB with TCP listeners and EC2 instances in a private subnet. How should they implement TLS?

A) Use ACM with NLB TLS listener for SSL termination
B) Install certificates on EC2 instances only
C) ACM cannot be used with NLB
D) Use CloudFront in front of NLB for TLS

**Answer: A**
NLB supports TLS listeners that integrate with ACM for SSL termination. This offloads the TLS decryption from EC2 instances and provides automatic certificate renewal through ACM.

---

**Question 7:**
A company is migrating to AWS and has 50 internal applications that need certificates for mTLS (mutual TLS) authentication. They need to issue and manage certificates at scale with automated renewal. Which is the MOST appropriate solution?

A) ACM public certificates for all applications
B) ACM Private CA with automated certificate issuance
C) Self-signed certificates managed through SSM Parameter Store
D) Third-party CA with manual certificate deployment

**Answer: B**
ACM Private CA supports mTLS certificate issuance at scale with API-driven automation. It can manage the full certificate lifecycle including renewal for internal/private certificates.

---

**Question 8:**
An ACM-issued public certificate is in "Pending Validation" status. The company uses Route 53 for DNS. What is the FASTEST way to validate the certificate?

A) Email validation to the domain admin
B) DNS validation by adding a CNAME record in Route 53
C) Wait for ACM to automatically validate
D) Upload proof of domain ownership to ACM

**Answer: B**
DNS validation with Route 53 is the fastest because ACM can automatically create the required CNAME record in Route 53. DNS validation is also preferred because it supports automatic renewal, unlike email validation.

---

**Question 9:**
A company runs a multi-region active-active application with ALBs in us-east-1 and eu-west-1. They need SSL certificates for both ALBs using the same domain name. How should they configure ACM?

A) Create one ACM certificate in us-east-1 and use it in both regions
B) Create separate ACM certificates in each region for the same domain
C) Use a wildcard certificate from a third-party CA
D) Create one ACM certificate and replicate it using AWS KMS

**Answer: B**
ACM certificates are regional resources. You must create a separate certificate in each region where it will be used. Both certificates can be for the same domain name and will be independently managed and renewed by ACM.

---

**Question 10:**
A company is using CloudFront to distribute content. They want to enforce HTTPS between viewers and CloudFront, AND between CloudFront and a custom origin (EC2 instances). Which combination is needed?

A) ACM certificate on CloudFront only; HTTP to origin
B) ACM certificate on CloudFront; self-signed certificate on origin with Origin Protocol Policy set to HTTPS Only
C) ACM certificate on CloudFront; ACM certificate on EC2 instances
D) No certificate needed; CloudFront encrypts automatically

**Answer: B**
CloudFront requires an ACM certificate (us-east-1) for viewer-facing HTTPS. For origin HTTPS, the origin needs a valid SSL certificate (can be self-signed or third-party since ACM cannot install on EC2). Set Origin Protocol Policy to "HTTPS Only" in CloudFront.

---

## 3. WAF and Shield

### AWS WAF (Web Application Firewall)

#### Componentes
- **Web ACL** - conjunto de regras
- **Rules** - condicoes para inspecionar requests
- **Rule Groups** - colecao reutilizavel de regras

#### Tipos de Regras
- **Rate-based rules** - limita requests por IP (protecao DDoS L7)
- **Regular rules** - match por IP, headers, body, URI, country, etc.
- **Managed Rule Groups** - regras pre-configuradas (AWS e marketplace)
  - Core Rule Set (CRS) - OWASP Top 10
  - SQL injection protection
  - Bot control

#### Integracoes
- CloudFront, ALB, API Gateway, AppSync, Cognito User Pools

#### Acoes
- **Allow** - permite o request
- **Block** - bloqueia o request
- **Count** - conta mas nao bloqueia (para testes)
- **CAPTCHA** - desafio CAPTCHA

### AWS Shield

#### Shield Standard
- **Gratuito** para todos os clientes AWS
- Protecao contra ataques DDoS mais comuns (Layer 3/4)
- Ativado automaticamente

#### Shield Advanced
- **$3.000/mes** por organizacao
- Protecao avancada contra DDoS (Layer 3, 4 e 7)
- Disponivel para: CloudFront, Route 53, ALB, NLB, Elastic IP, Global Accelerator
- **DDoS Response Team (DRT)** - equipe AWS ajuda durante ataques
- **Cost protection** - reembolso de custos causados por scaling durante DDoS
- **WAF incluido** sem custo adicional
- Health-based detection

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS WAF Overview](https://docs.aws.amazon.com/waf/latest/developerguide/what-is-aws-waf.html)
- [AWS WAF Rules](https://docs.aws.amazon.com/waf/latest/developerguide/waf-rules.html)
- [AWS WAF Managed Rule Groups](https://docs.aws.amazon.com/waf/latest/developerguide/aws-managed-rule-groups.html)
- [AWS Shield Overview](https://docs.aws.amazon.com/waf/latest/developerguide/shield-chapter.html)
- [AWS Shield Advanced](https://docs.aws.amazon.com/waf/latest/developerguide/ddos-advanced.html)

### Practice Questions - WAF and Shield

**Question 1:**
A company wants to protect their web application running behind an ALB from SQL injection and cross-site scripting attacks. Which service should they use?

A) AWS Shield Standard
B) AWS Shield Advanced
C) AWS WAF
D) AWS Network Firewall

**Answer: C**
AWS WAF operates at Layer 7 and can inspect HTTP requests for SQL injection and XSS attacks. WAF integrates directly with ALB. Shield protects against DDoS attacks, not application-layer attacks like SQL injection.

---

**Question 2:**
A company's web application is experiencing a DDoS attack at the network layer (Layer 3/4). They want automatic protection without additional cost. Which service provides this?

A) AWS WAF
B) AWS Shield Standard
C) AWS Shield Advanced
D) AWS Network Firewall

**Answer: B**
AWS Shield Standard is automatically enabled for all AWS customers at no additional cost and provides protection against the most common Layer 3/4 DDoS attacks.

---

**Question 3:**
A gaming company experiences frequent volumetric DDoS attacks on their application behind an ALB. They need 24/7 access to the AWS DDoS Response Team (DRT) and cost protection for scaling events caused by attacks. Which solution should they implement?

A) AWS WAF with rate-based rules
B) AWS Shield Standard with CloudFront
C) AWS Shield Advanced
D) AWS Network Firewall with GuardDuty

**Answer: C**
Shield Advanced provides access to the DDoS Response Team (DRT), cost protection for DDoS-related scaling costs, and advanced Layer 3/4/7 protections. These features are exclusive to Shield Advanced ($3,000/month).

---

**Question 4:**
A company wants to block requests from specific countries and also limit the rate of requests from any single IP address to prevent abuse. Which WAF rule combination should they use?

A) Two regular rules: one for geo-match and one for IP set
B) One rate-based rule with a geo-match condition
C) A geo-match rule to block countries and a separate rate-based rule for IP limiting
D) A managed rule group that includes both geo-blocking and rate limiting

**Answer: C**
WAF supports geo-match rules to block or allow traffic from specific countries and rate-based rules to limit requests per IP. These can be combined in a single Web ACL with proper rule priority ordering.

---

**Question 5:**
A company is deploying AWS WAF for the first time and wants to test new rules without impacting production traffic. What is the recommended approach?

A) Deploy rules in a staging environment only
B) Set rule actions to Count mode to monitor matches without blocking
C) Use Shield Standard to test rules
D) Deploy rules with Block action and monitor CloudWatch metrics

**Answer: B**
WAF Count action allows rules to match and count requests without blocking them. This is the recommended approach for testing new rules in production, allowing teams to review matched requests before changing to Block action.

---

**Question 6:**
A company needs to protect their application from OWASP Top 10 vulnerabilities quickly, without writing custom rules. Which WAF feature should they use?

A) Custom regular rules with regex patterns
B) AWS Managed Rule Groups - Core Rule Set (CRS)
C) Rate-based rules
D) IP reputation lists

**Answer: B**
AWS Managed Rule Groups include the Core Rule Set (CRS) that provides protection against OWASP Top 10 vulnerabilities out of the box, including SQL injection, XSS, and other common attack vectors, without requiring custom rule creation.

---

**Question 7:**
A company uses both CloudFront and an ALB for their application. They want WAF protection at both layers. How should they configure this?

A) Create one Web ACL and associate it with both CloudFront and ALB
B) Create separate Web ACLs - one for CloudFront (global) and one for ALB (regional)
C) WAF on CloudFront automatically protects the ALB
D) WAF can only be associated with one resource type

**Answer: B**
WAF Web ACLs for CloudFront must be created in the us-east-1 (global) scope, while Web ACLs for ALB must be in the same Region as the ALB. You need separate Web ACLs for each resource type and scope.

---

**Question 8:**
After enabling AWS Shield Advanced, a company's ALB experienced a DDoS attack that caused Auto Scaling to add 20 additional EC2 instances. What financial protection does Shield Advanced provide?

A) AWS will refund the Shield Advanced subscription cost
B) AWS provides cost protection credits for the scaling costs caused by the DDoS attack
C) AWS automatically scales down after the attack at no charge
D) Shield Advanced prevents scaling entirely during attacks

**Answer: B**
Shield Advanced includes DDoS cost protection, which provides credits for charges that result from DDoS-related scaling of protected resources (EC2, ALB, CloudFront, Route 53, etc.), preventing unexpected cost increases during attacks.

---

**Question 9:**
A company wants to implement bot management for their e-commerce website behind CloudFront. They need to differentiate between legitimate bots (search engines) and malicious bots. Which solution is MOST appropriate?

A) WAF rate-based rules to block high-frequency requests
B) WAF Bot Control managed rule group
C) Shield Advanced with DRT engagement
D) Custom Lambda@Edge function to analyze User-Agent headers

**Answer: B**
AWS WAF Bot Control managed rule group provides intelligent bot management that categorizes bots (verified bots like search engines vs. malicious bots) and applies appropriate actions. It offers more sophisticated detection than simple rate-based rules.

---

**Question 10:**
A company has AWS Shield Advanced enabled and detects an ongoing application-layer (Layer 7) DDoS attack on their ALB. The Shield Advanced automatic mitigations are not fully effective. What should they do NEXT?

A) Enable AWS WAF on the ALB
B) Contact the AWS DDoS Response Team (DRT) for assistance
C) Switch to CloudFront for DDoS protection
D) Increase the ALB capacity manually

**Answer: B**
Shield Advanced subscribers have 24/7 access to the DDoS Response Team (DRT), which can help create custom WAF rules to mitigate application-layer attacks. The DRT has expertise in crafting targeted mitigations for ongoing attacks.

---

## 4. GuardDuty, Inspector, Macie

### Amazon GuardDuty

#### Caracteristicas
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

#### Findings
- Tipos: Reconnaissance, Instance compromise, Account compromise, S3 compromise
- Severidade: Low, Medium, High
- Integra com EventBridge para automacao (ex: Lambda para remediar)
- Pode ser habilitado para toda organizacao via AWS Organizations

### Amazon Inspector

#### Caracteristicas
- Avaliacao automatica de vulnerabilidades
- **Sem agente** (usa SSM Agent para EC2)
- Alvos:
  - **EC2** - vulnerabilidades de OS e software
  - **ECR Images** - vulnerabilidades em container images
  - **Lambda Functions** - vulnerabilidades no codigo e dependencias

#### Resultados
- Findings com severidade e recomendacoes
- Integra com Security Hub
- Scanning continuo (nao apenas pontual)

### Amazon Macie

#### Caracteristicas
- Descobre e protege **dados sensiveis** no S3 usando ML
- Identifica: PII (CPF, cartao de credito, emails), credentials, API keys
- Gera findings para dados sensiveis descobertos
- Integra com EventBridge para automacao
- Pode analisar objetos criptografados (SSE-S3, SSE-KMS)

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon GuardDuty Overview](https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html)
- [GuardDuty Finding Types](https://docs.aws.amazon.com/guardduty/latest/ug/guardduty_finding-types-active.html)
- [Amazon Inspector Overview](https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html)
- [Amazon Macie Overview](https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html)
- [Macie Sensitive Data Discovery](https://docs.aws.amazon.com/macie/latest/user/discovery-jobs.html)

### Practice Questions - GuardDuty, Inspector, Macie

**Question 1:**
A security team needs to automatically detect when an S3 bucket contains personally identifiable information (PII) such as credit card numbers or social security numbers. Which service should they use?

A) Amazon GuardDuty
B) Amazon Inspector
C) Amazon Macie
D) AWS Config

**Answer: C**
Amazon Macie uses machine learning to discover and classify sensitive data in S3, including PII like credit card numbers and social security numbers.

---

**Question 2:**
A company wants to detect potential cryptocurrency mining activity on their EC2 instances without installing any additional software. Which service should they enable?

A) Amazon Inspector
B) Amazon Macie
C) Amazon GuardDuty
D) AWS CloudTrail

**Answer: C**
GuardDuty can detect cryptocurrency mining by analyzing VPC Flow Logs and DNS logs for suspicious patterns. It is agentless and analyzes existing AWS data sources without requiring software installation on instances.

---

**Question 3:**
A company runs containerized applications on Amazon ECS with images stored in Amazon ECR. They need continuous vulnerability scanning of their container images. Which service should they use?

A) Amazon GuardDuty
B) Amazon Inspector
C) Amazon Macie
D) AWS Config

**Answer: B**
Amazon Inspector provides automated vulnerability scanning for ECR container images, EC2 instances, and Lambda functions. It supports continuous scanning that automatically re-evaluates when new CVEs are published or when images are pushed.

---

**Question 4:**
GuardDuty has generated a high-severity finding indicating that an EC2 instance is communicating with a known command-and-control server. The security team wants to automatically isolate the instance. Which solution should they implement?

A) Use AWS Config to change the security group
B) Use EventBridge to trigger a Lambda function that modifies the instance's security group
C) Use Inspector to quarantine the instance
D) Use CloudTrail to block the API calls

**Answer: B**
GuardDuty findings can be sent to EventBridge, which triggers a Lambda function to automatically remediate the issue (e.g., replacing the security group with a quarantine SG that blocks all traffic). This is a standard security automation pattern.

---

**Question 5:**
A company wants to enable GuardDuty across all 50 accounts in their AWS Organization. What is the MOST efficient way to do this?

A) Enable GuardDuty individually in each account
B) Use a delegated administrator account to enable GuardDuty for the organization
C) Use AWS Config to enforce GuardDuty enablement
D) Create a CloudFormation StackSet to enable GuardDuty

**Answer: B**
GuardDuty integrates with AWS Organizations, allowing a delegated administrator account to enable and manage GuardDuty across all member accounts centrally. This is the most efficient approach for large organizations.

---

**Question 6:**
A company stores customer data in S3 buckets across multiple accounts. They need to discover which buckets contain sensitive data and identify buckets that are publicly accessible. Which combination of services should they use?

A) GuardDuty for sensitive data, Config for public access
B) Macie for sensitive data, Macie for bucket inventory and public access assessment
C) Inspector for sensitive data, Trusted Advisor for public access
D) Config for sensitive data, Security Hub for public access

**Answer: B**
Macie provides both sensitive data discovery and S3 bucket inventory that includes security assessments like public accessibility, encryption status, and shared access. Macie is the comprehensive solution for S3 data security.

---

**Question 7:**
A security team receives GuardDuty findings about unusual API activity from an IAM user, including calls from an IP address in a country where the company has no operations. Which GuardDuty finding type is this MOST likely classified as?

A) Recon:IAMUser/MaliciousIPCaller
B) UnauthorizedAccess:IAMUser/ConsoleLoginSuccess.B
C) Discovery:IAMUser/AnomalousBehavior
D) CredentialAccess:IAMUser/AnomalousBehavior

**Answer: B**
This scenario describes a potential credential compromise where an IAM user's credentials are used from an unusual geographic location. GuardDuty classifies unusual console logins from suspicious locations as UnauthorizedAccess findings.

---

**Question 8:**
A company wants vulnerability assessment for their Lambda functions, including checking for known vulnerabilities in third-party dependencies. Which service provides this capability?

A) Amazon GuardDuty Lambda Protection
B) Amazon Inspector
C) AWS CloudTrail
D) Amazon CodeGuru

**Answer: B**
Amazon Inspector can scan Lambda functions for known software vulnerabilities in code dependencies and packages. It supports continuous scanning and generates findings when new CVEs affect function dependencies.

---

**Question 9:**
A company has enabled Macie and needs to run a one-time scan of a specific S3 bucket to check for sensitive data before a compliance audit. Which Macie feature should they use?

A) Macie automatic sensitive data discovery
B) Create a Macie sensitive data discovery job for the specific bucket
C) Enable Macie S3 bucket monitoring
D) Use Macie findings from the default scan

**Answer: B**
Macie sensitive data discovery jobs allow you to target specific S3 buckets or prefixes for on-demand scanning. This is appropriate for targeted compliance scans versus the always-on automatic discovery feature.

---

**Question 10:**
A company uses GuardDuty and notices findings about DNS queries to cryptocurrency-related domains from an EC2 instance. The instance is used for legitimate blockchain development. How should they handle these expected findings?

A) Disable GuardDuty for that instance
B) Create a suppression rule to auto-archive these specific finding types for that instance
C) Delete the findings manually
D) Modify the VPC DNS settings to exclude those domains

**Answer: B**
GuardDuty suppression rules allow you to auto-archive findings that match specific criteria (finding type, resource, etc.) while keeping GuardDuty fully active. This is the correct way to handle known/expected findings without losing visibility.

---

## 5. Secrets Manager vs SSM Parameter Store

### Comparacao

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

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Secrets Manager Overview](https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html)
- [Secrets Manager Rotation](https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html)
- [SSM Parameter Store](https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-parameter-store.html)
- [Parameter Store vs Secrets Manager](https://docs.aws.amazon.com/systems-manager/latest/userguide/integration-ps-secretsmanager.html)

### Practice Questions - Secrets Manager vs SSM Parameter Store

**Question 1:**
A company stores database credentials in their application code and wants to implement automatic rotation of these credentials every 30 days. Which AWS service should they use?

A) AWS Systems Manager Parameter Store
B) AWS Secrets Manager
C) AWS KMS
D) AWS Config

**Answer: B**
Secrets Manager provides native automatic rotation of database credentials (integrates with RDS, Redshift, DocumentDB). Parameter Store requires custom Lambda functions for rotation.

---

**Question 2:**
A development team needs to store application configuration values (feature flags, endpoint URLs) that differ between environments. The values are not sensitive. Which is the MOST cost-effective solution?

A) AWS Secrets Manager
B) SSM Parameter Store (Standard tier)
C) S3 with server-side encryption
D) DynamoDB table

**Answer: B**
SSM Parameter Store Standard tier is free for up to 10,000 parameters and supports hierarchical storage (e.g., /dev/app/feature-flag, /prod/app/feature-flag). For non-sensitive configuration, it is the most cost-effective option.

---

**Question 3:**
A company uses RDS MySQL and needs database credentials to be automatically rotated every 60 days. The application retrieves credentials at runtime. Which service and feature should they use?

A) SSM Parameter Store with a custom Lambda rotation function
B) Secrets Manager with built-in RDS rotation support
C) KMS with automatic key rotation
D) IAM database authentication

**Answer: B**
Secrets Manager has built-in integration with RDS for automatic credential rotation. It manages the Lambda function that rotates the credentials and updates the secret, supporting configurable rotation intervals.

---

**Question 4:**
A company needs to share a secret (API key) with a partner's AWS account. Which service supports cross-account secret sharing natively?

A) SSM Parameter Store with resource policies
B) AWS Secrets Manager with resource-based policies
C) AWS KMS with key policies
D) S3 with cross-account access

**Answer: B**
Secrets Manager supports resource-based policies that allow cross-account access to secrets. SSM Parameter Store does not natively support cross-account sharing via resource policies.

---

**Question 5:**
An application needs to reference secrets stored in Secrets Manager through SSM Parameter Store's path hierarchy. Is this possible, and how?

A) No, the two services are completely independent
B) Yes, use the /aws/reference/secretsmanager/ prefix in Parameter Store
C) Yes, replicate secrets to Parameter Store using Lambda
D) Yes, use AWS Config to synchronize between services

**Answer: B**
SSM Parameter Store supports referencing Secrets Manager secrets using the `/aws/reference/secretsmanager/secret-name` path. This allows applications to use Parameter Store API while secrets are managed in Secrets Manager.

---

**Question 6:**
A startup is building a new application and needs to store 50 configuration parameters, including 5 database passwords. They want to minimize costs. Which approach is recommended?

A) Store everything in Secrets Manager
B) Store everything in Parameter Store Advanced tier
C) Store passwords in Secrets Manager, configuration in Parameter Store Standard tier
D) Store everything in encrypted S3 files

**Answer: C**
Using Secrets Manager for database passwords provides automatic rotation and strong encryption. Non-sensitive configurations go in Parameter Store Standard tier (free). This combination optimizes cost while providing proper security for credentials.

---

**Question 7:**
A company has an application that reads a database password from Secrets Manager. During a rotation event, the application temporarily cannot connect to the database. What is the MOST likely cause?

A) Secrets Manager deleted the old secret version
B) The application is caching the old credentials and not retrieving the new secret
C) KMS cannot decrypt the new secret
D) The rotation Lambda function failed

**Answer: B**
During rotation, Secrets Manager updates the secret with new credentials. If the application caches the old credentials instead of fetching the latest version from Secrets Manager, it will fail to connect. Applications should handle credential refresh and retry logic.

---

**Question 8:**
A company needs to store a configuration value larger than 4 KB in SSM Parameter Store. What should they do?

A) Split the value across multiple standard parameters
B) Use Parameter Store Advanced tier which supports up to 8 KB
C) Store the value in Secrets Manager which supports up to 64 KB
D) Store the value in S3 and reference the S3 URI in Parameter Store

**Answer: B**
SSM Parameter Store Advanced tier supports parameters up to 8 KB in size. If the value is between 4 KB and 8 KB, upgrading to Advanced tier is the simplest solution. For larger values (up to 64 KB), Secrets Manager or S3 are alternatives.

---

**Question 9:**
An application running on EC2 needs to retrieve configuration parameters organized hierarchically (e.g., /myapp/prod/db/host, /myapp/prod/db/port). Which API call retrieves all parameters under a specific path?

A) GetParameter with the root path
B) GetParametersByPath with the /myapp/prod/db/ path
C) DescribeParameters with a path filter
D) ListParameters with a hierarchy filter

**Answer: B**
The GetParametersByPath API retrieves all parameters within a path hierarchy. This is useful for applications that organize configuration in a tree structure and need to load all parameters for a specific environment or component.

---

**Question 10:**
A company uses Secrets Manager to store credentials for an RDS Aurora database in a primary Region. They have an Aurora read replica in a secondary Region for disaster recovery. How should they ensure credentials are available in the secondary Region?

A) Manually create the same secret in the secondary Region
B) Use Secrets Manager secret replication to replicate the secret to the secondary Region
C) Use KMS multi-Region keys to share the secret
D) Store credentials in SSM Parameter Store which is global

**Answer: B**
Secrets Manager supports multi-Region secret replication, which automatically keeps secrets synchronized across Regions. This is essential for DR scenarios where applications in the secondary Region need access to the same credentials.

---

## 6. AWS Config (Compliance and Security Rules)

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

### Exemplos de Regras de Seguranca
- EBS volumes devem ser criptografados
- Security Groups nao devem ter porta 22 aberta para 0.0.0.0/0
- S3 buckets devem ter versioning habilitado
- RDS deve ter Multi-AZ habilitado
- Root account deve ter MFA habilitado

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Config Overview](https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html)
- [AWS Config Managed Rules](https://docs.aws.amazon.com/config/latest/developerguide/managed-rules-by-aws-config.html)
- [AWS Config Remediation](https://docs.aws.amazon.com/config/latest/developerguide/remediation.html)
- [AWS Config Conformance Packs](https://docs.aws.amazon.com/config/latest/developerguide/conformance-packs.html)
- [AWS Config Aggregators](https://docs.aws.amazon.com/config/latest/developerguide/aggregate-data.html)

### Practice Questions - AWS Config

**Question 1:**
A company wants to ensure that all EBS volumes in their AWS account are encrypted. They need to be notified when a non-encrypted volume is created and have it automatically remediated. Which service provides this capability?

A) Amazon GuardDuty
B) AWS Config with remediation actions
C) Amazon Inspector
D) AWS CloudTrail

**Answer: B**
AWS Config can evaluate resources against rules (e.g., EBS volumes must be encrypted) and trigger automatic remediation actions via SSM Automation when non-compliant resources are detected.

---

**Question 2:**
A company needs to demonstrate PCI-DSS compliance for their AWS environment. They want a pre-packaged set of AWS Config rules that align with PCI-DSS requirements. Which Config feature should they use?

A) Custom Config rules
B) AWS Config Conformance Packs
C) AWS Config Aggregator
D) AWS Managed Rules individually selected

**Answer: B**
Conformance Packs are pre-packaged collections of Config rules and remediation actions that map to compliance frameworks like PCI-DSS, HIPAA, and NIST. They simplify compliance management by providing ready-made rule sets.

---

**Question 3:**
A large enterprise with 200 AWS accounts needs a centralized view of Config compliance across all accounts and all Regions. Which Config feature should they use?

A) Config rules in every account
B) AWS Config Aggregator
C) AWS Security Hub
D) AWS CloudTrail Organization trail

**Answer: B**
AWS Config Aggregator provides a centralized view of compliance data across multiple accounts and Regions. When used with AWS Organizations, it can automatically collect data from all member accounts.

---

**Question 4:**
A Config rule has flagged a security group as non-compliant because it allows SSH from 0.0.0.0/0. The company wants this to be automatically fixed. Which approach should they take?

A) Use a CloudWatch alarm to trigger a Lambda function
B) Configure auto-remediation in the Config rule using SSM Automation
C) Use GuardDuty to detect and remediate the security group
D) Create an EventBridge rule to modify the security group

**Answer: B**
AWS Config supports automatic remediation through SSM Automation Documents. When a resource is evaluated as non-compliant, Config can automatically trigger the remediation action to fix the issue (e.g., removing the SSH rule).

---

**Question 5:**
A company needs to track configuration changes to their S3 buckets over time to understand when and how bucket policies were modified. Which service provides this historical view?

A) AWS CloudTrail
B) AWS Config Configuration Timeline
C) Amazon S3 Server Access Logging
D) AWS Security Hub

**Answer: B**
AWS Config records Configuration Items that capture the state of resources at specific points in time. The Configuration Timeline shows the history of configuration changes, allowing you to see exactly when and how a resource's configuration changed.

---

**Question 6:**
A company has a custom compliance requirement that no EC2 instance should have more than 10 security groups attached. There is no AWS managed rule for this. How should they implement this check?

A) Use a CloudWatch alarm based on EC2 metrics
B) Create a custom AWS Config rule using a Lambda function
C) Use AWS Trusted Advisor
D) Implement the check using GuardDuty

**Answer: B**
AWS Config custom rules use Lambda functions to evaluate resource configurations against custom logic. When no managed rule exists for a specific requirement, custom rules provide the flexibility to implement any compliance check.

---

**Question 7:**
A security team wants AWS Config to evaluate resources only when configuration changes occur, not on a periodic schedule. Which evaluation mode should they configure?

A) Periodic evaluation
B) Detective evaluation
C) Change-triggered evaluation
D) Proactive evaluation

**Answer: C**
Config rules support change-triggered evaluation, which runs the rule only when the monitored resource type experiences a configuration change. This is more efficient than periodic evaluation when you want real-time compliance checking based on changes.

---

**Question 8:**
A company uses AWS Config with auto-remediation. A remediation action failed because the SSM Automation document required specific IAM permissions. What should the solutions architect verify?

A) The Config service role has the required permissions
B) The remediation action's IAM role has permissions to execute the SSM Automation document
C) The SSM Agent is installed on the target resource
D) AWS Config has write access to S3

**Answer: B**
Auto-remediation uses an IAM role to execute SSM Automation documents. This role must have the necessary permissions for the specific remediation action (e.g., ec2:RevokeSecurityGroupIngress for modifying security groups).

---

**Question 9:**
A company wants to prevent non-compliant resources from being created in the first place, rather than detecting them after creation. Which AWS Config feature supports this use case?

A) Auto-remediation
B) Proactive evaluation (Config rules in proactive mode)
C) Change-triggered rules
D) Conformance packs

**Answer: B**
AWS Config proactive evaluation allows you to evaluate resource configurations before they are created, typically integrated into CI/CD pipelines via CloudFormation hooks. This prevents non-compliant resources from being provisioned.

---

**Question 10:**
A company is using AWS Config but notices that not all resource types are being recorded. What is the MOST likely cause?

A) The Config service is not enabled in all Regions
B) The Configuration Recorder is set to record only specific resource types instead of all resources
C) AWS Config does not support those resource types
D) The IAM role for Config lacks permissions to access those resources

**Answer: B**
The Configuration Recorder can be configured to record all supported resource types or only specific ones. If certain resources are not being tracked, the recorder may be configured to record only a subset of resource types.

---

## 7. Security Hub and Firewall Manager

### AWS Security Hub
- **Visao centralizada** de seguranca em todas as contas
- Agrega findings de: GuardDuty, Inspector, Macie, Firewall Manager, Config, etc.
- **Compliance standards:** CIS AWS Foundations, PCI DSS, NIST 800-53
- Automated security checks
- Integra com EventBridge para automacao
- Requer AWS Config habilitado

### AWS Firewall Manager
- Gerenciamento **centralizado** de regras de seguranca em toda organizacao
- Gerencia: WAF rules, Shield Advanced, Security Groups, Network Firewall, Route 53 Resolver DNS Firewall
- Requer AWS Organizations
- Aplica policies automaticamente a novas contas/recursos

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Security Hub Overview](https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html)
- [Security Hub Standards](https://docs.aws.amazon.com/securityhub/latest/userguide/securityhub-standards.html)
- [Security Hub Integrations](https://docs.aws.amazon.com/securityhub/latest/userguide/securityhub-findings-providers.html)
- [AWS Firewall Manager Overview](https://docs.aws.amazon.com/waf/latest/developerguide/fms-chapter.html)
- [Firewall Manager Prerequisites](https://docs.aws.amazon.com/waf/latest/developerguide/fms-prereq.html)

### Practice Questions - Security Hub and Firewall Manager

**Question 1:**
A company wants a centralized dashboard that shows the security posture across all their AWS accounts, aggregating findings from GuardDuty, Inspector, and Macie, and checking compliance with CIS AWS Foundations. Which service should they use?

A) Amazon Detective
B) AWS Config Aggregator
C) AWS Security Hub
D) AWS Firewall Manager

**Answer: C**
AWS Security Hub provides a centralized view of security across accounts, aggregating findings from GuardDuty, Inspector, Macie, and other services. It also runs automated compliance checks against standards like CIS and PCI DSS.

---

**Question 2:**
A company uses multiple AWS accounts under AWS Organizations. They want to centrally manage WAF rules across all accounts and automatically apply rules to new accounts. Which service should they use?

A) AWS Security Hub
B) AWS Firewall Manager
C) AWS Config
D) AWS Organizations SCPs

**Answer: B**
AWS Firewall Manager provides centralized management of WAF rules, Shield Advanced, and security groups across all accounts in an AWS Organization, automatically applying policies to new accounts and resources.

---

**Question 3:**
A company enables Security Hub but finds that many security checks are failing. Upon investigation, some checks require AWS Config to be enabled. What should they do?

A) Disable the failing security checks
B) Enable AWS Config with the required resource types in all accounts and Regions where Security Hub is active
C) Use GuardDuty instead of Security Hub
D) Enable CloudTrail to replace AWS Config

**Answer: B**
Security Hub requires AWS Config to be enabled for many of its automated security checks. AWS Config must be configured to record the resource types that Security Hub checks evaluate.

---

**Question 4:**
A company wants to ensure that all new accounts joining their AWS Organization automatically have WAF rules applied to their ALBs and CloudFront distributions. Which service provides this capability?

A) AWS Config with auto-remediation
B) AWS Security Hub with custom actions
C) AWS Firewall Manager with WAF policies
D) AWS Organizations SCPs

**Answer: C**
Firewall Manager automatically applies WAF policies to resources in new accounts when they join the organization. It continuously monitors for new resources and applies the configured policies.

---

**Question 5:**
A company needs to centrally manage security group rules across 100 accounts, ensuring that no security group allows SSH from 0.0.0.0/0. Which Firewall Manager policy type should they use?

A) WAF policy
B) Shield Advanced policy
C) Security group policy (audit and common)
D) Network Firewall policy

**Answer: C**
Firewall Manager security group policies can audit existing security groups for compliance (audit policy) and distribute common baseline security group rules across accounts (common policy). The audit policy can flag non-compliant rules like open SSH.

---

**Question 6:**
A Security Hub administrator sees findings from multiple sources with different severity formats. How does Security Hub normalize these findings?

A) Each provider uses its own severity format
B) Security Hub uses AWS Security Finding Format (ASFF) to normalize all findings
C) Findings are not normalized, only aggregated
D) Security Hub converts all findings to CloudWatch metrics

**Answer: B**
Security Hub uses the AWS Security Finding Format (ASFF) to normalize findings from all integrated services and third-party providers. This provides a consistent format for severity, resource details, and remediation guidance.

---

**Question 7:**
A company wants to automate the response to Security Hub findings. For example, when a critical finding is detected, they want to send a notification to the security team and create a Jira ticket. Which integration should they use?

A) Security Hub custom actions with EventBridge
B) Direct SNS integration from Security Hub
C) CloudWatch Alarms triggered by Security Hub metrics
D) Lambda functions polling Security Hub API

**Answer: A**
Security Hub custom actions send findings to EventBridge, which can trigger multiple targets (Lambda for Jira ticket creation, SNS for notifications). This is the standard pattern for Security Hub automation.

---

**Question 8:**
A company has Shield Advanced enabled through Firewall Manager. A new VPC with an ALB is created in a member account. What happens automatically?

A) Nothing - Shield Advanced must be manually enabled for new resources
B) Firewall Manager automatically enables Shield Advanced protection for the new ALB if it matches the policy scope
C) Shield Advanced is only applied to existing resources at policy creation time
D) The account admin must request Shield protection from the Firewall Manager admin

**Answer: B**
Firewall Manager continuously monitors for new resources that match policy scope and automatically applies protections (Shield Advanced, WAF, security groups) to new resources in member accounts.

---

**Question 9:**
A company has Security Hub enabled as a delegated administrator in an AWS Organization. They want to automatically enable Security Hub for all existing and new member accounts. How should they configure this?

A) Create a CloudFormation StackSet to enable Security Hub
B) Use the Security Hub auto-enable feature for organization accounts
C) Manually enable Security Hub in each account
D) Use AWS Config to enforce Security Hub enablement

**Answer: B**
Security Hub supports auto-enable for AWS Organizations, which automatically enables Security Hub in all existing and new member accounts with the configured security standards.

---

**Question 10:**
Which combination of services would a company need to centrally manage WAF rules, aggregate security findings, and investigate security incidents across their organization? (Select the correct set.)

A) Firewall Manager, Security Hub, Amazon Detective
B) AWS Config, GuardDuty, CloudTrail
C) Security Hub, WAF, CloudWatch
D) Firewall Manager, Inspector, Macie

**Answer: A**
Firewall Manager centrally manages WAF rules across the organization, Security Hub aggregates security findings from multiple services, and Amazon Detective provides investigation capabilities for security incidents.

---

## 8. Amazon Detective

### Caracteristicas
- **Investigacao** de findings de seguranca
- Analisa: VPC Flow Logs, CloudTrail, GuardDuty findings, EKS audit logs
- Cria **grafos de comportamento** para visualizar relacoes
- Identifica causa raiz de atividades suspeitas
- Complementa GuardDuty (GuardDuty detecta, Detective investiga)

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon Detective Overview](https://docs.aws.amazon.com/detective/latest/userguide/what-is-detective.html)
- [Detective Data Sources](https://docs.aws.amazon.com/detective/latest/userguide/detective-source-data-about.html)
- [Detective Behavior Graphs](https://docs.aws.amazon.com/detective/latest/userguide/graph-data-structure-overview.html)
- [Investigating Findings with Detective](https://docs.aws.amazon.com/detective/latest/userguide/investigation-about.html)

### Practice Questions - Amazon Detective

**Question 1:**
GuardDuty has detected a suspicious finding indicating that an EC2 instance may be compromised. The security team needs to investigate the root cause by analyzing the instance's network activity, API calls, and relationships with other resources. Which service should they use?

A) AWS CloudTrail
B) Amazon Inspector
C) Amazon Detective
D) AWS Security Hub

**Answer: C**
Amazon Detective is specifically designed for security investigation. It creates behavior graphs from VPC Flow Logs, CloudTrail, and GuardDuty findings to help identify root causes of suspicious activity.

---

**Question 2:**
A security analyst wants to visualize the relationships between an IAM role, the API calls it made, and the IP addresses those calls originated from over the past 30 days. Which service provides this capability?

A) AWS CloudTrail Insights
B) Amazon Detective
C) AWS Config Timeline
D) Amazon GuardDuty

**Answer: B**
Amazon Detective builds behavior graphs that show relationships between entities (IAM principals, IP addresses, resources) and their activities over time, allowing analysts to visualize complex patterns.

---

**Question 3:**
A company uses both GuardDuty and Detective. How do these services complement each other?

A) GuardDuty investigates threats, Detective detects them
B) GuardDuty detects potential threats, Detective provides investigation and root cause analysis
C) Both services perform the same function with different interfaces
D) Detective replaces GuardDuty for advanced threat detection

**Answer: B**
GuardDuty is the detection service that identifies potential threats and generates findings. Detective is the investigation service that analyzes those findings and related data to determine root causes. They are complementary services.

---

**Question 4:**
A security team is using Amazon Detective and needs to investigate a spike in API calls from an IAM user. Which Detective feature helps them understand the baseline behavior and identify the anomaly?

A) GuardDuty finding details
B) Detective behavior graph with baseline comparison
C) CloudTrail Event History
D) Config Configuration Timeline

**Answer: B**
Detective behavior graphs establish baselines of normal behavior for entities and highlight deviations. When investigating a spike in API calls, Detective shows the typical volume compared to the anomalous period.

---

**Question 5:**
A company is considering enabling Amazon Detective. Which services must be enabled first as prerequisites?

A) AWS Config and CloudTrail
B) Amazon GuardDuty (must be enabled for at least 48 hours)
C) Security Hub and Inspector
D) CloudWatch and X-Ray

**Answer: B**
Amazon Detective requires Amazon GuardDuty to be enabled for at least 48 hours before Detective can be activated. Detective uses GuardDuty findings as one of its primary data sources.

---

**Question 6:**
During an investigation, a security analyst discovers through Detective that an EC2 instance communicated with a suspicious IP address. They want to understand all other resources in the account that also communicated with this IP. Which Detective feature helps?

A) GuardDuty IP threat intelligence
B) Detective entity profile for the IP address showing all associated resources
C) VPC Flow Logs manual analysis
D) CloudTrail log filtering

**Answer: B**
Detective entity profiles show all relationships and activities associated with an entity (IP address, IAM principal, resource). The IP address profile would show all resources that communicated with it.

---

**Question 7:**
A company wants to enable Detective across all accounts in their AWS Organization. What is the recommended approach?

A) Enable Detective individually in each account
B) Use a delegated administrator account to manage Detective for the organization
C) Use CloudFormation StackSets
D) Enable Detective through Security Hub

**Answer: B**
Detective integrates with AWS Organizations, allowing a delegated administrator to manage Detective across all member accounts, similar to GuardDuty and Security Hub organization management.

---

**Question 8:**
An incident responder is investigating a compromised IAM access key using Amazon Detective. Which data sources does Detective analyze for this investigation?

A) Only CloudTrail management events
B) CloudTrail logs, VPC Flow Logs, and GuardDuty findings
C) Only GuardDuty findings
D) CloudWatch metrics and logs

**Answer: B**
Detective ingests and correlates data from CloudTrail logs (API calls), VPC Flow Logs (network activity), and GuardDuty findings (detected threats) to provide comprehensive investigation capabilities.

---

**Question 9:**
A company wants a security investigation workflow where GuardDuty findings are automatically triaged and then investigated. Which integration path should they set up?

A) GuardDuty -> CloudWatch -> Detective
B) GuardDuty -> Security Hub -> Detective (pivot from finding to investigation)
C) GuardDuty -> S3 -> Athena for investigation
D) GuardDuty -> EventBridge -> Lambda for investigation

**Answer: B**
Security Hub aggregates GuardDuty findings and provides a direct "Investigate in Detective" action. This creates a seamless workflow from detection (GuardDuty) through triage (Security Hub) to investigation (Detective).

---

**Question 10:**
A security team notices that Detective shows a significant increase in network traffic from an EC2 instance at 3 AM. The instance normally has minimal traffic at that time. What type of Detective analysis is this an example of?

A) Threat intelligence matching
B) Behavioral anomaly detection using baseline comparisons
C) Configuration drift detection
D) Vulnerability assessment

**Answer: B**
Detective establishes behavioral baselines for resources and highlights anomalies. A traffic spike at an unusual time compared to the established baseline is a behavioral anomaly that warrants investigation.

---
