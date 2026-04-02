# Modulo 02 - IAM (Identity and Access Management)

## 1. Usuarios, Grupos, Roles e Policies

### IAM - Visao Geral
- IAM e um servico **global** (nao e regional) - usuarios, grupos, roles e policies sao criados globalmente
- Controla **autenticacao** (quem pode acessar) e **autorizacao** (o que pode fazer)
- Segue o principio de **menor privilegio** (least privilege) - conceder apenas as permissoes necessarias
- Sem custo adicional - IAM e gratuito

### Usuarios (Users)
- Representam uma pessoa ou servico que interage com a AWS
- Possuem credenciais permanentes (senha para console, access keys para CLI/API)
- **Melhor pratica:** nao usar root account para tarefas diarias; criar usuarios IAM individuais
- Root account deve ter MFA habilitado e access keys deletadas
- Cada usuario pode ter no maximo 2 access keys ativas simultaneamente
- Access keys sao compostas por Access Key ID + Secret Access Key

### Grupos (Groups)
- Colecao de usuarios IAM
- Facilitam gerenciamento de permissoes para multiplos usuarios
- Um usuario pode pertencer a multiplos grupos (max 10)
- Grupos **nao podem ser aninhados** (grupo dentro de grupo)
- **Nao existe "grupo padrao"** que inclui todos os usuarios automaticamente
- Grupos nao podem ser usados como principal em resource-based policies

### Roles (Funcoes)
- Identidade IAM com permissoes, mas **sem credenciais permanentes**
- Usa credenciais temporarias via STS (Security Token Service)
- Casos de uso:
  - **EC2 Instance Role (Instance Profile)** - permite que EC2 acesse servicos AWS sem armazenar access keys
  - **Cross-account access** - permite acesso entre contas AWS (trust policy define quem pode assumir)
  - **Service roles** - permite que servicos AWS executem acoes em seu nome
  - **Federation** - usuarios externos assumem roles para obter acesso temporario
- Uma role tem duas policies: **Trust Policy** (quem pode assumir) e **Permission Policy** (o que pode fazer)

### Policies (Politicas)
- Documentos JSON que definem permissoes
- Tipos:
  - **AWS Managed Policies** - criadas e mantidas pela AWS (ex: AmazonS3ReadOnlyAccess)
  - **Customer Managed Policies** - criadas pelo cliente (recomendado para maior controle)
  - **Inline Policies** - anexadas diretamente a um unico usuario/grupo/role (1:1 relationship)
- **Melhor pratica:** usar Customer Managed Policies em vez de Inline Policies para reutilizacao

### MFA (Multi-Factor Authentication)
- Adiciona camada extra de seguranca alem da senha
- Tipos suportados:
  - **Virtual MFA device** - Google Authenticator, Authy (app no celular)
  - **U2F Security Key** - YubiKey (dispositivo fisico USB)
  - **Hardware MFA device** - token fisico que gera codigo (Gemalto)
- **Obrigatorio** para root account como melhor pratica
- Pode ser exigido via policy condition: `aws:MultiFactorAuthPresent`

### 📖 Leitura Recomendada - Documentacao Oficial

- [What is IAM?](https://docs.aws.amazon.com/IAM/latest/UserGuide/introduction.html)
- [IAM Users](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_users.html)
- [IAM Groups](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_groups.html)
- [IAM Roles](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles.html)
- [IAM Policies](https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies.html)
- [IAM Best Practices](https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html)
- [Enabling MFA in AWS](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_mfa.html)

### Practice Questions - Users, Groups, Roles, and Policies

**Question 1:**
An application running on an EC2 instance needs to access objects in an S3 bucket. What is the MOST secure way to grant this access?

A) Store AWS access keys in the application configuration file
B) Attach an IAM role with the appropriate S3 permissions to the EC2 instance
C) Create an IAM user with S3 permissions and store the credentials in environment variables
D) Make the S3 bucket public

**Answer: B**
IAM roles for EC2 instances (instance profiles) provide temporary credentials that are automatically rotated by STS. This is the most secure approach as no long-term credentials need to be stored on the instance.

---

**Question 2:**
A company has 50 developers who all need the same set of permissions to access S3 and DynamoDB. What is the MOST efficient way to manage their permissions?

A) Attach the same inline policy to each developer's IAM user
B) Create an IAM group, add all developers to the group, and attach a managed policy to the group
C) Create an IAM role and have each developer assume the role when needed
D) Attach AWS managed policies directly to each user

**Answer: B**
Creating an IAM group with the required managed policy and adding developers to it is the most efficient approach. This follows the best practice of managing permissions through groups rather than attaching policies to individual users.

---

**Question 3:**
Which of the following statements about IAM groups are correct? (Select TWO)

A) IAM groups can be nested inside other groups
B) An IAM user can belong to a maximum of 10 groups
C) There is a default group that automatically includes all IAM users
D) Groups can be referenced as a principal in S3 bucket policies
E) Groups are used to organize users and simplify permission management

**Answer: B, E**
IAM groups cannot be nested, there is no default "all users" group, and groups cannot be used as principals in resource-based policies. A user can belong to a maximum of 10 groups, and groups simplify permission management by allowing you to assign permissions to multiple users at once.

---

**Question 4:**
A solutions architect needs to grant temporary access to a third-party auditor to review resources in the company's AWS account. The auditor has their own AWS account. What is the BEST approach?

A) Create an IAM user with a password for the auditor
B) Create a cross-account IAM role that the auditor's account can assume
C) Share the root account credentials temporarily
D) Create an access key and send it to the auditor via encrypted email

**Answer: B**
Creating a cross-account IAM role allows the third-party auditor to assume the role from their own AWS account using temporary credentials (STS). No permanent credentials are shared, and access can be easily revoked by modifying or deleting the role.

---

**Question 5:**
Which of the following are best practices for the AWS root account? (Select TWO)

A) Use the root account for daily administrative tasks
B) Enable Multi-Factor Authentication (MFA)
C) Create access keys for programmatic access
D) Delete the root account access keys if they exist
E) Share root credentials with the security team lead

**Answer: B, D**
Best practices for the root account include enabling MFA and deleting any existing access keys. The root account should never be used for daily tasks, access keys should not be created for it, and credentials should never be shared.

---

**Question 6:**
A developer is trying to understand the difference between an IAM role's trust policy and its permission policy. Which statement is correct?

A) The trust policy defines what actions the role can perform; the permission policy defines who can assume the role
B) The trust policy defines who can assume the role; the permission policy defines what actions the role can perform
C) Both the trust policy and permission policy define what actions the role can perform
D) The trust policy only applies to cross-account access, not to AWS services

**Answer: B**
An IAM role has two key policies: the trust policy specifies which principals (users, accounts, services) can assume the role, and the permission policy defines what AWS actions and resources the role can access once assumed.

---

**Question 7:**
A company wants to enforce MFA for all IAM users when accessing the AWS Management Console. What is the recommended approach?

A) Enable MFA on the root account only
B) Use an IAM policy condition with `aws:MultiFactorAuthPresent` to deny access without MFA
C) Configure MFA in the VPC settings
D) Use AWS Config to automatically enable MFA on all accounts

**Answer: B**
Using an IAM policy with the `aws:MultiFactorAuthPresent` condition key allows you to deny actions unless MFA is present. This can be applied through IAM policies or SCPs to enforce MFA usage across the organization.

---

**Question 8:**
An IAM user has an AWS managed policy and a customer managed policy attached. The managed policy allows `s3:GetObject` on all S3 resources. The customer managed policy allows `s3:PutObject` on a specific bucket. What are the user's effective S3 permissions?

A) Only s3:GetObject on all resources
B) Only s3:PutObject on the specific bucket
C) Both s3:GetObject on all resources AND s3:PutObject on the specific bucket
D) No S3 permissions because the policies conflict

**Answer: C**
When multiple identity-based policies are attached to a user, the permissions are the UNION (combination) of all policies. There is no conflict because one allows GetObject and the other allows PutObject — both permissions are effective.

---

**Question 9:**
A solutions architect is designing a workflow where an AWS Lambda function needs to write to an Amazon DynamoDB table. How should permissions be configured?

A) Create an IAM user and embed the access keys in the Lambda function code
B) Create an IAM role with DynamoDB write permissions and assign it as the Lambda execution role
C) Make the DynamoDB table publicly writable
D) Use the Lambda function's built-in permissions to access DynamoDB

**Answer: B**
Lambda functions use an IAM execution role to access AWS services. The role should have only the necessary DynamoDB write permissions (least privilege). Lambda automatically uses STS to obtain temporary credentials from the execution role.

---

**Question 10:**
Which statement about IAM policies is INCORRECT?

A) AWS managed policies are created and maintained by AWS
B) Customer managed policies can be attached to multiple users, groups, and roles
C) Inline policies are automatically shared across all IAM identities in the account
D) IAM policies are written in JSON format

**Answer: C**
Inline policies are embedded directly in a single IAM identity (user, group, or role) and have a strict one-to-one relationship. They are NOT shared across identities. This is what distinguishes them from managed policies, which can be attached to multiple identities.

---

## 2. IAM Policies em Profundidade

### Estrutura JSON de uma Policy

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "AllowS3Read",
      "Effect": "Allow",
      "Action": ["s3:GetObject", "s3:ListBucket"],
      "Resource": [
        "arn:aws:s3:::my-bucket",
        "arn:aws:s3:::my-bucket/*"
      ],
      "Condition": {
        "IpAddress": {
          "aws:SourceIp": "203.0.113.0/24"
        }
      }
    }
  ]
}
```

### Elementos da Policy
- **Version** - sempre "2012-10-17" (versao atual da linguagem de policies)
- **Statement** - array de declaracoes de permissao (pode ter multiplos statements)
- **Sid** - identificador opcional (Statement ID) para documentacao
- **Effect** - `Allow` ou `Deny` (obrigatorio)
- **Action** - acoes da API (ex: `s3:GetObject`, `ec2:RunInstances`). Suporta wildcards (`s3:*`)
- **Resource** - ARN dos recursos afetados. `"*"` significa todos os recursos
- **Condition** - condicoes opcionais para quando a policy se aplica
  - `IpAddress` / `NotIpAddress` - restringir por IP de origem
  - `StringEquals` / `StringNotEquals` - comparacao exata de strings
  - `ArnLike` / `ArnEquals` - comparacao de ARNs
  - `DateGreaterThan` / `DateLessThan` - restricoes temporais
  - `Bool` - condicoes booleanas (ex: `aws:SecureTransport`, `aws:MultiFactorAuthPresent`)
- **Principal** - usado em resource-based policies para especificar quem tem acesso (nao usado em identity-based policies)
- **NotAction** - especifica todas as acoes EXCETO as listadas (inverso de Action)
- **NotResource** - especifica todos os recursos EXCETO os listados

### Logica de Avaliacao de Policies
1. Por padrao, tudo e **negado implicitamente** (implicit deny)
2. Um `Allow` explicito concede acesso
3. Um `Deny` explicito **SEMPRE** sobrescreve qualquer Allow
4. **Ordem de precedencia:** Deny explicito > Allow explicito > Deny implicito

### Avaliacao com multiplas policies
Quando multiplas policies se aplicam (identity-based, resource-based, SCPs, permission boundaries):
- **Identity-based policies** + **Resource-based policies** = UNIAO (permissao de qualquer uma e suficiente, EXCETO para cross-account)
- **Identity-based policies** + **Permission Boundaries** = INTERSECAO (precisa estar em ambas)
- **Identity-based policies** + **SCPs** = INTERSECAO (precisa estar em ambas)
- **Cross-account access** = INTERSECAO (ambas as contas devem permitir)

### Policy Types por Escopo

| Tipo | Escopo | Comportamento | Exemplo |
|------|--------|--------------|---------|
| **SCP** | Conta/OU | Limita permissoes maximas da conta | Restringir regioes permitidas |
| **Permission Boundary** | Usuario/Role | Limita permissoes maximas do usuario/role | Delegar criacao de usuarios com limites |
| **Identity-based** | Usuario/Grupo/Role | Concede permissoes | Permitir S3 read-only |
| **Resource-based** | Recurso (S3, SQS, KMS) | Concede acesso ao recurso especifico | Bucket policy permitindo outra conta |
| **Session Policy** | Sessao STS | Limita permissoes da sessao temporaria | Restringir assume-role temporario |
| **ACL** | Recurso (S3, VPC) | Controle de acesso legado | S3 ACLs (nao recomendado) |

### Regra importante para o exame
- A permissao efetiva e a **intersecao** entre identity-based policies, permission boundaries e SCPs, COM a uniao de resource-based policies (para same-account)
- **Deny explicito em QUALQUER policy** sempre resulta em negacao

### IAM Access Analyzer
- Analisa policies para identificar recursos compartilhados externamente
- Valida policies contra boas praticas
- Gera policies baseadas em atividade de acesso (CloudTrail)

### 📖 Leitura Recomendada - Documentacao Oficial

- [IAM JSON Policy Reference](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies.html)
- [IAM Policy Evaluation Logic](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html)
- [IAM Policy Elements](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_elements.html)
- [Condition Keys](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_condition-keys.html)
- [Permission Boundaries](https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_boundaries.html)
- [IAM Access Analyzer](https://docs.aws.amazon.com/IAM/latest/UserGuide/what-is-access-analyzer.html)

### Practice Questions - IAM Policies in Depth

**Question 1:**
An IAM user has an identity-based policy that allows `s3:*` on all resources. The user also has a permission boundary that only allows `s3:GetObject` and `s3:ListBucket`. What are the user's effective S3 permissions?

A) Full S3 access (s3:*)
B) Only s3:GetObject and s3:ListBucket
C) No access to S3
D) The permission boundary is ignored because identity-based policies take precedence

**Answer: B**
The effective permission is the INTERSECTION of the identity-based policy and the permission boundary. Even though the identity-based policy allows all S3 actions, the permission boundary limits the maximum permissions to s3:GetObject and s3:ListBucket only.

---

**Question 2:**
An IAM policy has the following statement. What does it do?

```json
{
  "Effect": "Deny",
  "Action": "s3:*",
  "Resource": "*",
  "Condition": {
    "Bool": {"aws:SecureTransport": "false"}
  }
}
```

A) Allows all S3 actions over HTTPS
B) Denies all S3 actions when the request is NOT made over HTTPS (SSL/TLS)
C) Denies all S3 actions regardless of the transport protocol
D) Allows S3 actions only from specific IP addresses

**Answer: B**
This policy denies all S3 actions when `aws:SecureTransport` is false, meaning when the request is NOT made over HTTPS/SSL/TLS. This is a common pattern to enforce encrypted connections to S3.

---

**Question 3:**
A company has an S3 bucket with a resource-based policy (bucket policy) that allows Account B to read objects. An IAM user in Account B has NO identity-based policy allowing S3 access. Can the user read objects from the bucket?

A) Yes, because the resource-based policy alone is sufficient for cross-account access
B) No, because cross-account access requires BOTH the resource-based policy AND an identity-based policy
C) Yes, because S3 bucket policies override IAM policies
D) No, because resource-based policies cannot grant cross-account access

**Answer: B**
For cross-account access, the effective permission is the INTERSECTION of what both accounts allow. Account A's bucket policy allows access, but Account B's IAM user also needs an identity-based policy granting the S3 action. Both sides must explicitly allow the access. (Note: There is an exception if the bucket policy specifies the IAM user's ARN as the principal — in that case, the resource-based policy can be sufficient.)

---

**Question 4:**
Which IAM policy element is required in resource-based policies but NOT used in identity-based policies?

A) Effect
B) Action
C) Principal
D) Resource

**Answer: C**
The `Principal` element specifies WHO is allowed or denied access and is required in resource-based policies (like S3 bucket policies, SQS queue policies). In identity-based policies, the principal is implicitly the user/group/role the policy is attached to.

---

**Question 5:**
A solutions architect needs to write an IAM policy that allows all actions EXCEPT IAM and Organizations actions. Which policy element should they use?

A) Action with a Deny effect
B) NotAction with an Allow effect
C) Resource with a wildcard
D) Condition with StringNotEquals

**Answer: B**
`NotAction` with `Allow` effect allows all actions EXCEPT those listed. This is useful for granting broad access while excluding specific sensitive services like IAM and Organizations. Using `Deny` with `Action` would only deny those specific actions but not allow anything else.

---

**Question 6:**
An IAM user has the following two policy statements attached. What is the effective permission for `s3:DeleteObject`?

Statement 1: `{"Effect": "Allow", "Action": "s3:*", "Resource": "*"}`
Statement 2: `{"Effect": "Deny", "Action": "s3:DeleteObject", "Resource": "*"}`

A) Allowed, because the Allow statement covers all S3 actions
B) Denied, because an explicit Deny always overrides an explicit Allow
C) Allowed, because Statement 1 was evaluated first
D) Depends on the order the policies were attached

**Answer: B**
An explicit Deny ALWAYS takes precedence over any explicit Allow, regardless of the order or source of the policies. Even though Statement 1 allows all S3 actions, Statement 2 explicitly denies s3:DeleteObject, so that action is denied.

---

**Question 7:**
A company wants to allow a contractor to create IAM users but wants to ensure the contractor cannot create users with more permissions than they have. Which feature should they use?

A) Service Control Policies
B) Permission Boundaries
C) Resource-based policies
D) IAM Access Analyzer

**Answer: B**
Permission Boundaries are designed for this delegation use case. By setting a permission boundary on the IAM users the contractor creates, the company ensures that no created user can exceed the defined maximum permissions, even if the contractor attaches broader policies.

---

**Question 8:**
Which of the following condition keys can be used to enforce that API calls are made from a specific VPC endpoint? (Select TWO)

A) aws:SourceIp
B) aws:SourceVpce
C) aws:SourceVpc
D) aws:SecureTransport
E) aws:PrincipalTag

**Answer: B, C**
`aws:SourceVpce` restricts access to requests from a specific VPC endpoint ID, and `aws:SourceVpc` restricts to a specific VPC ID. `aws:SourceIp` is for IP-based restrictions (and does not work with VPC endpoints), `aws:SecureTransport` is for HTTPS, and `aws:PrincipalTag` is for tag-based access.

---

**Question 9:**
An S3 bucket in Account A has a bucket policy that allows all S3 actions for an IAM role in the SAME account (Account A). The IAM role has no identity-based policy attached. Can the role access the bucket?

A) No, because the role needs an identity-based policy to access S3
B) Yes, because for same-account access, either the resource-based policy OR the identity-based policy can grant access
C) No, because resource-based policies cannot reference IAM roles
D) Yes, but only if the role has a permission boundary allowing S3

**Answer: B**
For same-account access, the effective permission is the UNION of identity-based and resource-based policies. Either one granting access is sufficient. Since the bucket policy allows the role access, no identity-based policy is needed. This differs from cross-account access, which requires an intersection.

---

**Question 10:**
A security team wants to automatically identify IAM policies that grant public access to S3 buckets or overly permissive cross-account access. Which AWS service should they use?

A) AWS Config
B) Amazon GuardDuty
C) IAM Access Analyzer
D) AWS Trusted Advisor

**Answer: C**
IAM Access Analyzer analyzes resource-based policies to identify resources that are shared externally (public access or cross-account). It can automatically detect S3 buckets, IAM roles, KMS keys, Lambda functions, and SQS queues that have overly permissive policies.

---

## 3. AWS Organizations e SCPs

### AWS Organizations
- Gerenciamento centralizado de multiplas contas AWS
- **Management Account (Payer Account)** - conta principal que cria a organizacao
  - Paga todas as faturas (consolidated billing)
  - Nao pode ser restringida por SCPs
  - Deve ter acesso extremamente restrito
- **Member Accounts** - contas dentro da organizacao
  - Podem pertencer a apenas uma organizacao
  - Podem ser movidas entre OUs
- **Organizational Units (OUs)** - agrupamento logico de contas
  - Podem ser aninhadas (OU dentro de OU, ate 5 niveis)
  - Herdam SCPs das OUs pai

### Beneficios
- **Consolidated Billing** - fatura unica para todas as contas
- **Volume discounts** - descontos por uso agregado (ex: uso combinado de S3, EC2 Reserved Instances compartilhadas)
- **Gerenciamento centralizado** de policies e servicos
- **Account creation via API** - criar contas programaticamente
- **Tag policies** - padronizar tags entre contas

### Service Control Policies (SCPs)
- Definem as permissoes **maximas** para contas em uma OU ou conta individual
- **NAO concedem permissoes** - apenas restringem (funcionam como guardrails)
- **Nao afetam a Management Account** (somente member accounts)
- Aplicadas hierarquicamente (OU pai -> OU filho -> Conta)
- Afetam todos os usuarios e roles na conta (incluindo root da conta membro)
- Nao afetam service-linked roles
- Duas estrategias:
  - **Allowlist** - negar tudo por padrao, permitir apenas servicos especificos
  - **Denylist** (padrao) - permitir tudo por padrao, negar servicos especificos

### Exemplo de SCP (negar criacao de EC2 em regioes nao autorizadas):
```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyNonApprovedRegions",
      "Effect": "Deny",
      "Action": ["ec2:RunInstances"],
      "Resource": "*",
      "Condition": {
        "StringNotEquals": {
          "aws:RequestedRegion": ["us-east-1", "sa-east-1"]
        }
      }
    }
  ]
}
```

### AWS Control Tower
- Servico para configurar e governar um ambiente multi-conta seguro e bem-arquitetado
- Automatiza a configuracao do AWS Organizations
- Fornece **guardrails** (preventivos via SCPs e detectivos via AWS Config)
- Cria uma **Landing Zone** com contas de log e auditoria pre-configuradas
- Integra com IAM Identity Center para gerenciamento de acesso

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Organizations](https://docs.aws.amazon.com/organizations/latest/userguide/orgs_introduction.html)
- [Service Control Policies (SCPs)](https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html)
- [SCP Evaluation Logic](https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps_evaluation.html)
- [AWS Control Tower](https://docs.aws.amazon.com/controltower/latest/userguide/what-is-control-tower.html)
- [Best Practices for AWS Organizations](https://docs.aws.amazon.com/organizations/latest/userguide/orgs_best-practices.html)

### Practice Questions - AWS Organizations and SCPs

**Question 1:**
A company has multiple AWS accounts managed through AWS Organizations. The security team wants to ensure that no one in any member account can launch EC2 instances in regions outside of eu-west-1 and eu-central-1. What should they use?

A) IAM policies attached to all users in every account
B) Service Control Policies (SCPs) applied to the organizational unit
C) AWS Config rules to detect and remediate non-compliant instances
D) Permission boundaries on all IAM roles in every account

**Answer: B**
SCPs applied at the OU level restrict the maximum permissions for all accounts within that OU. They are the most efficient and centralized way to enforce region restrictions across all member accounts in an organization.

---

**Question 2:**
A company's management account administrator creates an SCP that denies access to Amazon Redshift and attaches it to the root OU. However, the management account's admin can still create Redshift clusters. Why?

A) The SCP has a syntax error
B) SCPs do not affect the management account
C) The SCP needs to be applied directly to the management account, not the root OU
D) Redshift is not supported by SCPs

**Answer: B**
SCPs never affect the management account (payer account), regardless of where they are attached in the organization hierarchy. This is a frequently tested concept. Only member accounts are restricted by SCPs.

---

**Question 3:**
An IAM user has an IAM policy that allows `s3:*` on all resources, but the account is in an organizational unit with an SCP that only allows `s3:GetObject` and `ec2:*`. What S3 actions can the user perform?

A) Full S3 access (s3:*)
B) Only s3:GetObject
C) No access to S3
D) The SCP is ignored because IAM policies take precedence

**Answer: B**
The effective permission is the intersection of IAM policies and SCPs. The IAM policy allows all S3 actions, but the SCP limits the maximum to s3:GetObject (and ec2:*). Therefore, only s3:GetObject is effective for S3.

---

**Question 4:**
Which of the following statements about AWS Organizations are correct? (Select TWO)

A) An AWS account can belong to multiple organizations simultaneously
B) SCPs can be applied to individual member accounts
C) The management account pays for all member accounts through consolidated billing
D) OUs can only be one level deep (no nesting)
E) SCPs grant permissions to member accounts

**Answer: B, C**
SCPs can be applied to both OUs and individual member accounts. Consolidated billing means the management account pays for all accounts. An account can only belong to ONE organization, OUs can be nested up to 5 levels, and SCPs restrict (not grant) permissions.

---

**Question 5:**
A company is using AWS Organizations with the default SCP strategy. They want to prevent member accounts from disabling CloudTrail logging. Which approach should they take?

A) Remove the FullAWSAccess SCP and create an allowlist that excludes CloudTrail actions
B) Create an SCP with an explicit Deny for CloudTrail disable/stop/delete actions and attach it to the root OU
C) Use IAM policies in each account to deny CloudTrail actions
D) Use AWS Config to monitor CloudTrail status

**Answer: B**
With the default denylist strategy, the FullAWSAccess SCP allows everything. Adding an explicit Deny SCP for CloudTrail disable/stop/delete actions is the most efficient approach. The explicit Deny in the SCP will override any Allow in IAM policies.

---

**Question 6:**
A solutions architect is designing a multi-account strategy using AWS Organizations. They need to set up automatic governance and security guardrails for new accounts. Which service should they use?

A) AWS Config with custom rules
B) AWS CloudFormation StackSets
C) AWS Control Tower
D) AWS Systems Manager

**Answer: C**
AWS Control Tower automates the setup of a well-architected multi-account environment with pre-configured guardrails (both preventive via SCPs and detective via AWS Config). It provides a Landing Zone with logging and audit accounts out of the box.

---

**Question 7:**
A company wants to share Reserved Instance pricing benefits across all accounts in their AWS Organization. Which Organizations feature enables this?

A) Service Control Policies
B) Consolidated Billing
C) Tag Policies
D) AWS Resource Access Manager

**Answer: B**
Consolidated Billing in AWS Organizations allows all accounts to share Reserved Instance and Savings Plan discounts. When one account has unused RI capacity, other accounts in the organization can benefit from the discounted pricing.

---

**Question 8:**
An SCP allows only `s3:*` and `ec2:*` actions. An IAM policy in a member account allows `s3:*`, `ec2:*`, and `rds:*`. What can the user access?

A) S3, EC2, and RDS
B) Only S3 and EC2
C) Only RDS
D) Nothing, because the policies conflict

**Answer: B**
SCPs define the maximum permissions boundary for member accounts. Even though the IAM policy allows RDS, the SCP does not include RDS actions, so the effective permissions are only S3 and EC2 (the intersection of both).

---

**Question 9:**
Which entity in AWS Organizations is NOT affected by Service Control Policies?

A) IAM users in member accounts
B) IAM roles in member accounts
C) The root user of member accounts
D) The management account

**Answer: D**
The management account is never affected by SCPs, regardless of where they are attached. All other principals in member accounts (including IAM users, roles, and even the root user of member accounts) are subject to SCPs.

---

**Question 10:**
A company is moving from a single AWS account to a multi-account strategy. They want to separate environments (dev, staging, prod) into different accounts while maintaining centralized billing. What is the recommended approach?

A) Use separate AWS accounts without any organization
B) Create an AWS Organization with OUs for each environment and use consolidated billing
C) Use a single account with separate VPCs for each environment
D) Use IAM groups to separate environment access within one account

**Answer: B**
The recommended approach is to create an AWS Organization with OUs for each environment (Dev OU, Staging OU, Prod OU). This provides environment isolation, centralized billing, and the ability to apply different SCPs per environment (e.g., stricter SCPs for Prod).

---

## 4. Identity Federation e AWS IAM Identity Center

### Identity Federation
Permite que usuarios externos (corporativos, social) acessem recursos AWS sem criar usuarios IAM individuais para cada pessoa.

#### Tipos de Federation:
- **SAML 2.0** - para integracao com Active Directory/ADFS corporativo
  - Permite SSO para AWS Management Console e CLI
  - Usa STS `AssumeRoleWithSAML`
- **Web Identity Federation** - login com provedores de identidade web (Google, Facebook, Amazon)
  - Usa STS `AssumeRoleWithWebIdentity`
  - **AWS recomenda usar Cognito em vez de chamar STS diretamente**
- **Custom Identity Broker** - quando o provedor de identidade nao e compativel com SAML 2.0
  - Aplicacao custom que autentica e chama STS `AssumeRole` ou `GetFederationToken`

### AWS IAM Identity Center (antigo AWS SSO)
- **Servico recomendado pela AWS** para gerenciar acesso centralizado em ambiente multi-conta
- Single Sign-On para multiplas contas AWS e aplicacoes de negocio (Salesforce, Box, Microsoft 365)
- Integra com:
  - Diretorio interno do Identity Center (built-in identity store)
  - AWS Managed Microsoft AD
  - AD externo via AD Connector
  - Qualquer provedor SAML 2.0 externo
  - Qualquer provedor OIDC externo
- **Permission Sets** - definem nivel de acesso para cada conta AWS
  - Funcionam como templates de permissoes
  - Podem usar AWS managed policies ou custom policies
  - Sao convertidos em IAM roles nas contas de destino
- Suporta **ABAC** (Attribute-Based Access Control) usando atributos do usuario

### Amazon Cognito
- **User Pools** - diretorio de usuarios para autenticacao (sign-up/sign-in)
  - Retorna JWT tokens (ID token, access token, refresh token)
  - Integra com API Gateway e ALB para autenticacao
  - Suporta MFA, verificacao de email/telefone
  - Suporta social identity providers (Google, Facebook, Apple)
  - Suporta SAML e OIDC identity providers
- **Identity Pools (Federated Identities)** - fornece credenciais AWS temporarias
  - Permite acesso direto a servicos AWS (S3, DynamoDB)
  - Suporta usuarios anonimos (guest/unauthenticated access)
  - Usa STS nos bastidores para gerar credenciais temporarias
  - Define IAM roles para usuarios autenticados e nao autenticados
- **Cognito User Pools + Identity Pools** = solucao completa de autenticacao e autorizacao para aplicacoes web e mobile

### STS (Security Token Service)
- Servico que fornece credenciais temporarias (access key ID, secret access key, session token)
- APIs principais:
  - `AssumeRole` - assumir uma role (cross-account, same-account)
  - `AssumeRoleWithSAML` - assumir role via SAML federation
  - `AssumeRoleWithWebIdentity` - assumir role via web identity (Cognito recomendado)
  - `GetSessionToken` - credenciais temporarias com MFA
  - `GetFederationToken` - credenciais para federated user
- Credenciais temporarias expiram (15 minutos a 12 horas, dependendo da API)

### 📖 Leitura Recomendada - Documentacao Oficial

- [IAM Identity Center](https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html)
- [Identity Federation](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_providers.html)
- [Amazon Cognito](https://docs.aws.amazon.com/cognito/latest/developerguide/what-is-amazon-cognito.html)
- [Cognito User Pools](https://docs.aws.amazon.com/cognito/latest/developerguide/cognito-user-identity-pools.html)
- [Cognito Identity Pools](https://docs.aws.amazon.com/cognito/latest/developerguide/cognito-identity.html)
- [AWS STS](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_temp.html)
- [SAML 2.0 Federation](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_providers_saml.html)

### Practice Questions - Identity Federation and IAM Identity Center

**Question 1:**
A company wants to allow employees to sign in to multiple AWS accounts and business applications using their existing corporate Active Directory credentials. Which service should they use?

A) Amazon Cognito User Pools
B) AWS IAM Identity Center
C) AWS Directory Service Simple AD
D) IAM federation with SAML 2.0 configured separately per account

**Answer: B**
AWS IAM Identity Center (formerly AWS SSO) provides centralized SSO access to multiple AWS accounts and business applications. It integrates directly with corporate Active Directory and is the AWS-recommended approach for multi-account SSO.

---

**Question 2:**
A mobile application needs to allow users to sign up and sign in, and then access AWS resources like DynamoDB directly from the app. Which combination of Cognito features should be used?

A) Only Cognito User Pools
B) Only Cognito Identity Pools
C) Cognito User Pools for authentication, then Cognito Identity Pools for AWS credentials
D) IAM users for each mobile app user

**Answer: C**
Cognito User Pools handle authentication (sign-up/sign-in) and return JWT tokens. Cognito Identity Pools exchange those tokens for temporary AWS credentials via STS, allowing direct access to AWS resources like DynamoDB. Both components together provide a complete auth solution.

---

**Question 3:**
A solutions architect is designing authentication for a web application. The application must support sign-in with Google, Facebook, and corporate SAML identity providers. Which service provides the SIMPLEST solution?

A) Custom identity broker application
B) IAM SAML 2.0 federation configured for each provider
C) Amazon Cognito User Pools
D) AWS IAM Identity Center

**Answer: C**
Cognito User Pools support social identity providers (Google, Facebook, Apple), SAML identity providers, and OIDC providers natively. This provides the simplest solution for supporting multiple identity providers in a web/mobile application.

---

**Question 4:**
A company has 5,000 employees using an on-premises Active Directory. They want to give employees access to the AWS Management Console without creating individual IAM users. The company already uses ADFS. Which approach is MOST appropriate?

A) Create 5,000 IAM users and sync them with Active Directory
B) Use SAML 2.0 federation with ADFS to allow employees to assume IAM roles
C) Use Amazon Cognito User Pools for employee sign-in
D) Migrate all users to IAM Identity Center's built-in directory

**Answer: B**
SAML 2.0 federation with existing ADFS allows employees to authenticate using their AD credentials and assume IAM roles for AWS Console access. No IAM users need to be created. This leverages existing infrastructure. (IAM Identity Center would also work but the question specifies they already have ADFS configured.)

---

**Question 5:**
What is the difference between Cognito User Pools and Cognito Identity Pools?

A) User Pools provide AWS credentials; Identity Pools handle authentication
B) User Pools handle authentication and return tokens; Identity Pools provide temporary AWS credentials for accessing AWS services
C) They are the same service with different names
D) User Pools are for web applications; Identity Pools are only for mobile applications

**Answer: B**
Cognito User Pools handle authentication (sign-up, sign-in) and return JWT tokens. Cognito Identity Pools (Federated Identities) exchange tokens for temporary AWS credentials, enabling direct access to AWS services like S3 and DynamoDB.

---

**Question 6:**
A web application needs to allow unauthenticated guest users to upload files to a specific S3 bucket with limited permissions. Which Cognito feature enables this?

A) Cognito User Pools with guest mode
B) Cognito Identity Pools with an unauthenticated IAM role
C) Cognito Sync for anonymous users
D) Direct S3 access with a public bucket policy

**Answer: B**
Cognito Identity Pools support unauthenticated (guest) access by defining a separate IAM role for unauthenticated users. This role can have limited permissions (e.g., PutObject on a specific S3 prefix), providing controlled guest access.

---

**Question 7:**
A solutions architect needs to implement SSO for 15 AWS accounts in an AWS Organization. Each team should only access their designated accounts. What is the MOST efficient solution?

A) Create IAM users in each account for each team member
B) Use IAM Identity Center with permission sets assigned to groups for specific accounts
C) Create cross-account roles in each account and manually configure trust relationships
D) Use a third-party SSO solution with individual SAML configurations per account

**Answer: B**
IAM Identity Center with permission sets is the most efficient solution. You create groups (e.g., DevTeam, OpsTeam), assign permission sets to each group for specific accounts, and users in those groups automatically get access to the designated accounts via SSO.

---

**Question 8:**
Which STS API call is used when a SAML 2.0 federated user needs to obtain temporary AWS credentials?

A) AssumeRole
B) AssumeRoleWithSAML
C) GetFederationToken
D) AssumeRoleWithWebIdentity

**Answer: B**
`AssumeRoleWithSAML` is the STS API specifically designed for SAML 2.0 federation. It accepts the SAML assertion from the identity provider and returns temporary AWS credentials. `AssumeRoleWithWebIdentity` is for web identity federation, and `AssumeRole` is for general role assumption.

---

**Question 9:**
A company uses IAM Identity Center integrated with AWS Managed Microsoft AD. An administrator creates a permission set with PowerUserAccess. Where is this permission set ultimately represented?

A) As an IAM group in each assigned account
B) As an IAM role in each assigned account
C) As an IAM user in each assigned account
D) As an SCP in the organization

**Answer: B**
Permission sets in IAM Identity Center are converted into IAM roles in the target accounts. When a user signs in through Identity Center and selects an account, they assume the IAM role that was created from the permission set.

---

**Question 10:**
A startup wants mobile app users to sign in with their Google accounts and then access specific S3 buckets. They want the simplest architecture. Which approach should the solutions architect recommend?

A) Implement a custom identity broker that validates Google tokens and calls STS
B) Use Cognito User Pools (with Google as a social IdP) and Cognito Identity Pools to obtain AWS credentials
C) Create individual IAM users for each Google user
D) Use IAM Identity Center with Google as an external identity provider

**Answer: B**
Cognito User Pools with Google as a social identity provider handles authentication. Cognito Identity Pools then exchanges the tokens for temporary AWS credentials with permissions scoped to specific S3 buckets. This is the simplest and AWS-recommended architecture for mobile apps.

---

## 5. AWS Directory Service

### Opcoes de Diretorio

| Servico | Descricao | Caso de Uso |
|---------|-----------|-------------|
| **AWS Managed Microsoft AD** | AD completo gerenciado pela AWS | Workloads Windows na AWS, trust com AD on-premises, aplicacoes que precisam de LDAP real |
| **AD Connector** | Proxy para redirecionar requests ao AD on-premises | Quando quer usar AD existente sem sincronizar dados para a nuvem |
| **Simple AD** | Diretorio compativel com AD (Samba 4) | Workloads pequenas/medias que precisam de funcionalidades basicas de AD sem AD on-premises |

### AWS Managed Microsoft AD
- AD **real** rodando na AWS (Microsoft Active Directory, nao apenas compativel)
- Suporta **trust relationships** com AD on-premises (two-way ou one-way forest trust)
- Multi-AZ (2+ Domain Controllers em AZs diferentes para alta disponibilidade)
- Suporta MFA com RADIUS
- Pode ser usado com IAM Identity Center, RDS for SQL Server, WorkSpaces, QuickSight
- AWS gerencia: patches, replicacao, snapshots automaticos
- Cliente gerencia: usuarios, grupos, GPOs, trusts
- Pode extender o schema do AD

### AD Connector
- **Nao armazena dados** na nuvem - apenas redireciona (proxy) para AD on-premises
- Requer **VPN ou Direct Connect** para conectividade com o AD on-premises
- Sem cache de credenciais (se a conexao cair, autenticacao falha)
- Dois tamanhos: Small (ate 500 usuarios) e Large (ate 5000 usuarios)
- Nao suporta trust relationships
- Suporta MFA via RADIUS integrado com AD on-premises

### Simple AD
- Baseado em **Samba 4** (compativel com protocolo AD, mas nao e Microsoft AD real)
- Mais barato, para cenarios simples
- Nao suporta trust relationships com Microsoft AD
- Nao suporta MFA
- Nao suporta Azure AD join
- Dois tamanhos: Small (ate 500 usuarios) e Large (ate 5000 usuarios)
- Fornece funcionalidades basicas: usuarios, grupos, policies de grupo, join de instancias ao dominio

### Quando usar cada um (regra rapida para o exame):
- **Precisa de trust com AD on-premises** -> AWS Managed Microsoft AD
- **Quer usar AD on-premises existente sem replicar dados** -> AD Connector
- **Precisa de AD basico sem AD on-premises** -> Simple AD
- **Precisa de LDAP real na nuvem** -> AWS Managed Microsoft AD

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Directory Service](https://docs.aws.amazon.com/directoryservice/latest/admin-guide/what_is.html)
- [AWS Managed Microsoft AD](https://docs.aws.amazon.com/directoryservice/latest/admin-guide/directory_microsoft_ad.html)
- [AD Connector](https://docs.aws.amazon.com/directoryservice/latest/admin-guide/directory_ad_connector.html)
- [Simple AD](https://docs.aws.amazon.com/directoryservice/latest/admin-guide/directory_simple_ad.html)
- [When to Choose Which Directory Service](https://docs.aws.amazon.com/directoryservice/latest/admin-guide/what_is.html#choosing)

### Practice Questions - AWS Directory Service

**Question 1:**
A company has an on-premises Microsoft Active Directory and wants to use it for authentication to AWS services without replicating any directory data to the cloud. They have an existing AWS Direct Connect connection. Which AWS Directory Service option should they choose?

A) AWS Managed Microsoft AD
B) Simple AD
C) AD Connector
D) Amazon Cognito User Pools

**Answer: C**
AD Connector is a proxy that redirects authentication requests to the on-premises Active Directory without caching or replicating any directory data in the cloud. It requires VPN or Direct Connect connectivity, which the company already has.

---

**Question 2:**
A company needs to run Windows-based workloads on AWS that require joining instances to a domain, using Group Policy Objects (GPOs), and establishing a trust relationship with their on-premises Active Directory. Which service should they use?

A) Simple AD
B) AD Connector
C) AWS Managed Microsoft AD
D) IAM Identity Center with built-in directory

**Answer: C**
AWS Managed Microsoft AD is a real Microsoft Active Directory running on AWS. It supports trust relationships with on-premises AD, GPOs, domain joining, and all standard AD features. Simple AD doesn't support trusts, and AD Connector is just a proxy.

---

**Question 3:**
A small startup with 200 employees needs basic Active Directory features like user management and domain joining for their EC2 instances. They have NO existing on-premises Active Directory. Which is the MOST cost-effective option?

A) AWS Managed Microsoft AD
B) AD Connector
C) Simple AD
D) Deploy Microsoft AD on EC2 instances

**Answer: C**
Simple AD is the most cost-effective option for basic AD needs without an on-premises AD. It supports user management, group management, and EC2 domain joining for small workloads. AD Connector requires an existing AD, and AWS Managed Microsoft AD is more expensive for this simple use case.

---

**Question 4:**
A company is using AD Connector to authenticate AWS console users against their on-premises Active Directory. During a network outage, the VPN connection goes down. What happens to AWS authentication?

A) Users can still authenticate because AD Connector caches credentials
B) Users cannot authenticate because AD Connector has no credential caching
C) Users are automatically switched to local IAM authentication
D) AD Connector queues authentication requests until the connection is restored

**Answer: B**
AD Connector does NOT cache credentials. It is a pure proxy that forwards all authentication requests to the on-premises AD. If the VPN/Direct Connect connection goes down, authentication will fail until connectivity is restored.

---

**Question 5:**
Which of the following features are supported by AWS Managed Microsoft AD but NOT by Simple AD? (Select TWO)

A) User and group management
B) Trust relationships with on-premises AD
C) Domain joining EC2 instances
D) Multi-Factor Authentication via RADIUS
E) Basic Group Policy support

**Answer: B, D**
Trust relationships and MFA via RADIUS are supported by AWS Managed Microsoft AD but NOT by Simple AD. Both services support user/group management, domain joining, and basic GPO support.

---

**Question 6:**
A company wants to use Amazon WorkSpaces (virtual desktops) and needs to authenticate users against their existing on-premises Active Directory. They also need to run applications that require real LDAP queries against the directory in AWS. Which architecture should they use?

A) AD Connector for WorkSpaces authentication
B) Simple AD for LDAP queries
C) AWS Managed Microsoft AD with a trust relationship to the on-premises AD
D) IAM Identity Center with built-in directory

**Answer: C**
AWS Managed Microsoft AD provides a real LDAP directory in AWS and can establish trust relationships with on-premises AD. This satisfies both requirements: authentication against existing AD (via trust) and LDAP queries from AWS applications. AD Connector alone wouldn't support local LDAP queries.

---

**Question 7:**
A solutions architect needs to integrate AWS IAM Identity Center with the company's Active Directory. The company wants the directory to be fully managed by AWS with no on-premises infrastructure dependency. Which option should they use?

A) AD Connector with a VPN connection
B) AWS Managed Microsoft AD as the identity source for IAM Identity Center
C) Simple AD connected to IAM Identity Center
D) Custom SAML federation with on-premises ADFS

**Answer: B**
AWS Managed Microsoft AD is the best choice as it is a fully managed real AD in AWS with no dependency on on-premises infrastructure. It integrates natively with IAM Identity Center. AD Connector would require on-premises AD, and Simple AD has limited features.

---

**Question 8:**
What is the PRIMARY difference between AWS Managed Microsoft AD and Simple AD?

A) Managed Microsoft AD is cloud-based while Simple AD is on-premises
B) Managed Microsoft AD runs real Microsoft Active Directory while Simple AD uses Samba 4 (AD-compatible)
C) Simple AD supports more users than Managed Microsoft AD
D) Managed Microsoft AD does not support domain joining

**Answer: B**
The primary difference is that AWS Managed Microsoft AD runs actual Microsoft Active Directory software, while Simple AD is built on Samba 4, which is AD-compatible but not real Microsoft AD. This means Managed Microsoft AD supports features like AD trusts, schema extensions, and RADIUS MFA that Simple AD does not.

---

**Question 9:**
A company is migrating 3,000 users to AWS. They need the directory service to support LDAP, Kerberos authentication, trust relationships with their on-premises AD, and integration with Amazon RDS for SQL Server. Which directory service meets ALL these requirements?

A) Simple AD
B) AD Connector
C) AWS Managed Microsoft AD
D) Amazon Cognito

**Answer: C**
Only AWS Managed Microsoft AD supports all four requirements: LDAP, Kerberos, trust relationships, and RDS for SQL Server integration. Simple AD lacks trust support. AD Connector is a proxy only. Cognito is for web/mobile app authentication, not enterprise directory services.

---

**Question 10:**
A company uses AWS Managed Microsoft AD and wants to ensure high availability for their domain controllers. How does AWS Managed Microsoft AD achieve this?

A) By deploying a single domain controller with automatic failover
B) By deploying domain controllers in at least two Availability Zones
C) By replicating to an on-premises AD automatically
D) By using Amazon Route 53 health checks to redirect traffic

**Answer: B**
AWS Managed Microsoft AD automatically deploys domain controllers in at least two Availability Zones within the selected Region. This provides high availability - if one AZ fails, the domain controllers in the other AZ continue to handle authentication requests.
