# Modulo 02 - IAM (Identity and Access Management)

## 1. Usuarios, Grupos, Roles e Policies

### Usuarios (Users)
- Representam uma pessoa ou servico que interage com a AWS
- Possuem credenciais permanentes (senha para console, access keys para CLI/API)
- **Melhor pratica:** nao usar root account para tarefas diarias; criar usuarios IAM individuais
- Root account deve ter MFA habilitado

### Grupos (Groups)
- Colecao de usuarios IAM
- Facilitam gerenciamento de permissoes para multiplos usuarios
- Um usuario pode pertencer a multiplos grupos (max 10)
- Grupos nao podem ser aninhados (grupo dentro de grupo)
- Nao existe "grupo padrao" que inclui todos os usuarios automaticamente

### Roles (Funcoes)
- Identidade IAM com permissoes, mas **sem credenciais permanentes**
- Usa credenciais temporarias (STS - Security Token Service)
- Casos de uso:
  - **EC2 Instance Role** - permite que EC2 acesse servicos AWS
  - **Cross-account access** - permite acesso entre contas AWS
  - **Service roles** - permite que servicos AWS executem acoes
  - **Federation** - usuarios externos assumem roles

### Policies (Politicas)
- Documentos JSON que definem permissoes
- Tipos:
  - **AWS Managed Policies** - criadas e mantidas pela AWS
  - **Customer Managed Policies** - criadas pelo cliente (recomendado)
  - **Inline Policies** - anexadas diretamente a um unico usuario/grupo/role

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
      "Resource": ["arn:aws:s3:::my-bucket/*"],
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
- **Version** - sempre "2012-10-17"
- **Statement** - array de declaracoes de permissao
- **Sid** - identificador opcional
- **Effect** - `Allow` ou `Deny`
- **Action** - acoes da API (ex: `s3:GetObject`)
- **Resource** - ARN dos recursos afetados
- **Condition** - condicoes opcionais (IP, tag, MFA, etc.)

### Logica de Avaliacao de Policies
1. Por padrao, tudo e **negado implicitamente** (implicit deny)
2. Um `Allow` explicito concede acesso
3. Um `Deny` explicito **SEMPRE** sobrescreve qualquer Allow
4. **Ordem:** Deny explicito > Allow explicito > Deny implicito

### Policy Types por Escopo

| Tipo | Escopo | Comportamento |
|------|--------|--------------|
| SCP | Conta/OU | Limita permissoes maximas da conta |
| Permission Boundary | Usuario/Role | Limita permissoes maximas do usuario/role |
| Identity-based | Usuario/Grupo/Role | Concede permissoes |
| Resource-based | Recurso (S3, SQS) | Concede acesso ao recurso |
| Session Policy | Sessao STS | Limita permissoes da sessao |

### Regra importante
- A permissao efetiva e a **intersecao** entre identity-based policies, resource-based policies, permission boundaries e SCPs

---

## 3. AWS Organizations e SCPs

### AWS Organizations
- Gerenciamento centralizado de multiplas contas AWS
- **Management Account (Payer Account)** - conta principal que cria a organizacao
- **Member Accounts** - contas dentro da organizacao
- **Organizational Units (OUs)** - agrupamento logico de contas

### Beneficios
- **Consolidated Billing** - fatura unica para todas as contas
- **Volume discounts** - descontos por uso agregado
- **Gerenciamento centralizado** de policies e servicos

### Service Control Policies (SCPs)
- Definem as permissoes **maximas** para contas em uma OU ou conta individual
- **NAO concedem permissoes** - apenas restringem
- Nao afetam a Management Account
- Aplicadas hierarquicamente (OU pai -> OU filho -> Conta)
- Afetam todos os usuarios e roles na conta (incluindo root da conta membro)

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

---

## 4. Identity Federation e AWS IAM Identity Center

### Identity Federation
Permite que usuarios externos (corporativos) acessem recursos AWS sem criar usuarios IAM.

#### Tipos de Federation:
- **SAML 2.0** - para integracao com Active Directory/ADFS corporativo
- **Web Identity Federation** - login com Google, Facebook, Amazon (via Cognito)
- **Custom Identity Broker** - quando SAML 2.0 nao e compativel

### AWS IAM Identity Center (antigo AWS SSO)
- **Servico recomendado** para gerenciar acesso centralizado
- Single Sign-On para multiplas contas AWS e aplicacoes de negocio
- Integra com:
  - Diretorio interno do Identity Center
  - AWS Managed Microsoft AD
  - AD externo via AD Connector
  - Qualquer provedor SAML 2.0
- Suporta **Permission Sets** - definem nivel de acesso para cada conta
- Atribuicao de acesso por usuario/grupo a contas/aplicacoes especificas

### Amazon Cognito
- **User Pools** - diretorio de usuarios para autenticacao (sign-up/sign-in)
  - Retorna JWT tokens
  - Integra com API Gateway e ALB
- **Identity Pools (Federated Identities)** - fornece credenciais AWS temporarias
  - Permite acesso direto a servicos AWS (S3, DynamoDB)
  - Suporta usuarios anonimos (guest access)
- Cognito User Pools + Identity Pools = solucao completa de autenticacao e autorizacao

---

## 5. AWS Directory Service

### Opcoes de Diretorio

| Servico | Descricao | Caso de Uso |
|---------|-----------|-------------|
| **AWS Managed Microsoft AD** | AD completo gerenciado pela AWS | Workloads Windows na AWS, trust com AD on-premises |
| **AD Connector** | Proxy para redirecionar requests ao AD on-premises | Quando quer usar AD existente sem sincronizar |
| **Simple AD** | Diretorio compativel com AD (Samba 4) | Workloads pequenas/medias sem AD on-premises |

### AWS Managed Microsoft AD
- AD real rodando na AWS (nao e compativel - e o real)
- Suporta **trust relationships** com AD on-premises (two-way ou one-way)
- Multi-AZ (2+ DCs em AZs diferentes)
- Suporta MFA com RADIUS
- Pode ser usado com IAM Identity Center

### AD Connector
- **Nao armazena dados** - apenas redireciona para AD on-premises
- Requer VPN ou Direct Connect para on-premises
- Sem cache de credenciais

### Simple AD
- Baseado em Samba 4
- Mais barato, para cenarios simples
- Nao suporta trust com Microsoft AD
- Nao suporta MFA

---

## Pontos-Chave para o Exame

- IAM e **global** (nao e regional)
- Sempre usar **least privilege** (minimo privilegio)
- **Deny explicito** sempre vence Allow explicito
- SCPs nao afetam a Management Account
- SCPs nao concedem permissoes, apenas limitam
- Para EC2 acessar outros servicos AWS -> usar **IAM Role** (nunca access keys)
- Cognito User Pools = autenticacao; Identity Pools = autorizacao (credenciais AWS)
- IAM Identity Center e a recomendacao para SSO multi-conta
- Permission Boundaries limitam as permissoes maximas de um usuario/role

---

## Practice Questions

**Question 1:**
A company has multiple AWS accounts managed through AWS Organizations. The security team wants to ensure that no one in any member account can launch EC2 instances in regions outside of eu-west-1 and eu-central-1. What should they use?

A) IAM policies attached to all users
B) Service Control Policies (SCPs) applied to the organizational unit
C) AWS Config rules to detect non-compliant instances
D) Permission boundaries on all IAM roles

**Answer: B**
SCPs applied at the OU level restrict the maximum permissions for all accounts within that OU. They are the most efficient way to enforce region restrictions across all accounts in an organization.

---

**Question 2:**
An application running on an EC2 instance needs to access objects in an S3 bucket. What is the MOST secure way to grant this access?

A) Store AWS access keys in the application configuration file
B) Attach an IAM role with the appropriate S3 permissions to the EC2 instance
C) Create an IAM user with S3 permissions and store the credentials in environment variables
D) Make the S3 bucket public

**Answer: B**
IAM roles for EC2 instances provide temporary credentials that are automatically rotated. This is the most secure approach as no long-term credentials need to be stored.

---

**Question 3:**
An IAM user has an IAM policy that allows `s3:*` on all resources, but is also in an organizational unit with an SCP that only allows `s3:GetObject`. What is the effective permission?

A) Full S3 access (s3:*)
B) Only s3:GetObject
C) No access to S3
D) The SCP is ignored because IAM policies take precedence

**Answer: B**
The effective permission is the intersection of IAM policies and SCPs. Even though the IAM policy allows all S3 actions, the SCP limits the maximum permission to s3:GetObject only.

---

**Question 4:**
A company wants to allow employees to sign in to multiple AWS accounts and business applications using their existing corporate Active Directory credentials. Which service should they use?

A) Amazon Cognito
B) AWS IAM Identity Center (AWS SSO)
C) AWS Directory Service Simple AD
D) IAM federation with SAML 2.0 configured per account

**Answer: B**
AWS IAM Identity Center (formerly AWS SSO) provides centralized single sign-on access to multiple AWS accounts and business applications, integrating with corporate Active Directory.

---

**Question 5:**
A mobile application needs to allow users to sign up and sign in, and then access AWS resources like DynamoDB directly. Which combination of Cognito features should be used?

A) Only Cognito User Pools
B) Only Cognito Identity Pools
C) Cognito User Pools for authentication, then Cognito Identity Pools for AWS credentials
D) IAM users for each mobile app user

**Answer: C**
Cognito User Pools handle authentication (sign-up/sign-in) and return tokens. Cognito Identity Pools exchange those tokens for temporary AWS credentials, allowing direct access to AWS resources like DynamoDB.

---

**Question 6:**
Which statement about IAM policy evaluation is correct?

A) An explicit Allow always overrides an explicit Deny
B) If there is no explicit Allow or Deny, access is granted by default
C) An explicit Deny always overrides an explicit Allow
D) SCPs can grant permissions to member accounts

**Answer: C**
In IAM policy evaluation, an explicit Deny ALWAYS takes precedence over any explicit Allow. By default, everything is implicitly denied, and SCPs can only restrict (not grant) permissions.

---

**Question 7:**
A company has an on-premises Microsoft Active Directory and wants to use it for authentication to AWS services without replicating directory data to the cloud. Which AWS Directory Service option should they choose?

A) AWS Managed Microsoft AD
B) Simple AD
C) AD Connector
D) Amazon Cognito User Pools

**Answer: C**
AD Connector is a proxy that redirects authentication requests to the on-premises Active Directory without caching or replicating any directory data in the cloud. It requires VPN or Direct Connect connectivity.

---

**Question 8:**
An IAM user has a permission boundary that allows only S3 and EC2 actions. The user also has an identity-based policy that allows S3, EC2, and RDS actions. What can the user access?

A) S3, EC2, and RDS
B) Only S3 and EC2
C) Only RDS
D) No services

**Answer: B**
The effective permissions are the intersection of the identity-based policy and the permission boundary. Since the permission boundary only allows S3 and EC2, the RDS permission from the identity-based policy is not effective.

---

**Question 9:**
Which of the following is a best practice for the AWS root account? (Select TWO)

A) Use the root account for daily administrative tasks
B) Enable Multi-Factor Authentication (MFA)
C) Create access keys for programmatic access
D) Delete the root account access keys if they exist
E) Share root credentials with the security team

**Answer: B, D**
Best practices for the root account include enabling MFA and deleting any existing access keys. The root account should never be used for daily tasks, and credentials should never be shared.

---

**Question 10:**
A solutions architect needs to grant temporary access to a third-party auditor to review resources in the company's AWS account. The auditor has their own AWS account. What is the BEST approach?

A) Create an IAM user with a password for the auditor
B) Create a cross-account IAM role that the auditor's account can assume
C) Share the root account credentials temporarily
D) Create an access key and send it to the auditor via email

**Answer: B**
Creating a cross-account IAM role allows the third-party auditor to assume the role from their own AWS account using temporary credentials (STS). This is the most secure approach as no permanent credentials are shared.
