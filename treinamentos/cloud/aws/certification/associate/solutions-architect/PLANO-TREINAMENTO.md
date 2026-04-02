# AWS Solutions Architect Associate (SAA-C03) - Plano de Treinamento Completo

## Sobre o Exame

- **Codigo:** [SAA-C03](https://aws.amazon.com/certification/certified-solutions-architect-associate/)
- **Guia Oficial:** [Exam Guide PDF](https://d1.awsstatic.com/training-and-certification/docs-sa-assoc/AWS-Certified-Solutions-Architect-Associate_Exam-Guide_C03.pdf)
- **Sample Questions:** [Sample Questions PDF](https://d1.awsstatic.com/training-and-certification/docs-sa-assoc/AWS-Certified-Solutions-Architect-Associate_Sample-Questions.pdf)
- **Duracao:** 130 minutos
- **Formato:** 65 questoes (multipla escolha e multipla resposta) - 50 pontuadas + 15 nao pontuadas
- **Nota minima:** 720/1000
- **Custo:** USD 150
- **Validade:** 3 anos ([FAQ](https://aws.amazon.com/certification/faqs/))

## Dominios do Exame

| Dominio | Peso |
|---------|------|
| 1. Design de Arquiteturas Seguras | 30% |
| 2. Design de Arquiteturas Resilientes | 26% |
| 3. Design de Arquiteturas de Alta Performance | 24% |
| 4. Design de Arquiteturas com Otimizacao de Custos | 20% |

---

## Metodologia do Treinamento

### Dinamica de Estudo por Modulo

Cada modulo segue uma estrutura projetada para maximizar a retencao e simular a experiencia real do exame:

```
┌─────────────────────────────────────────────────┐
│  MODULO X - [Tema]                              │
│                                                 │
│  📚 Topico 1 - Teoria (PT-BR)                  │
│  📖 Leitura Recomendada - Docs Oficiais AWS     │
│  ✏️  10 Practice Questions (EN) - Topico 1      │
│                                                 │
│  📚 Topico 2 - Teoria (PT-BR)                  │
│  📖 Leitura Recomendada - Docs Oficiais AWS     │
│  ✏️  10 Practice Questions (EN) - Topico 2      │
│                                                 │
│  ... (repete para cada topico) ...              │
│                                                 │
│  ─────────────────────────────────────────────  │
│  📝 SIMULADO DO MODULO (simulado-modulo-XX.md)  │
│  → 65 questoes em ingles                        │
│  → Cumulativo (inclui modulos anteriores)       │
│  → Formato identico ao exame real               │
│  → 130 minutos, nota minima 720/1000            │
└─────────────────────────────────────────────────┘
```

### Por que essa dinamica?

1. **Teoria focada no exame** - Conteudo direto ao ponto, cobrindo o que cai na prova
2. **Perguntas imediatas por topico** - Fixa o conhecimento antes de avancar (10 questoes por topico)
3. **Leitura de docs oficiais** - Cria o habito de consultar a documentacao AWS (essencial para o dia a dia)
4. **Simulado cumulativo** - Ao final de cada modulo, 65 questoes no formato real cobrindo TODOS os modulos anteriores
5. **Tudo em ingles** - Questoes e simulados em ingles para simular a prova real

### Regras de Ouro

- **NAO avance para o proximo topico** sem completar as 10 questoes do topico atual
- **NAO avance para o proximo modulo** sem fazer o simulado do modulo atual
- **LEIA a documentacao oficial** indicada em cada topico - crie esse habito
- **REVISE os erros** - entenda POR QUE cada alternativa esta certa ou errada
- **ANOTE os topicos fracos** - volte e estude novamente antes do simulado final

---

## Estrutura do Treinamento

### Modulo 01 - Fundamentos AWS
- Conceitos de Cloud Computing
- [Modelo de Responsabilidade Compartilhada](https://aws.amazon.com/compliance/shared-responsibility-model/)
- [AWS Global Infrastructure](https://aws.amazon.com/about-aws/global-infrastructure/regions_az/) (Regioes, AZs, Local Zones, Wavelength Zones, Edge Locations)
- [AWS Well-Architected Framework](https://docs.aws.amazon.com/wellarchitected/latest/framework/the-pillars-of-the-framework.html) - 6 Pilares
- **Simulado:** 65 questoes (Modulo 01)

### Modulo 02 - [IAM](https://docs.aws.amazon.com/iam/) (Identity and Access Management)
- Usuarios, Grupos, Roles e Policies
- IAM Policies em profundidade
- [AWS Organizations](https://docs.aws.amazon.com/organizations/latest/userguide/orgs_introduction.html) e SCPs
- Identity Federation e [AWS IAM Identity Center](https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html)
- [AWS Directory Service](https://docs.aws.amazon.com/directoryservice/latest/admin-guide/what_is.html)
- **Simulado:** 65 questoes (Modulos 01-02)

### Modulo 03 - Computacao
- [EC2](https://aws.amazon.com/ec2/instance-types/) (tipos de instancia, pricing models, placement groups)
- AMIs e User Data
- [Auto Scaling Groups](https://docs.aws.amazon.com/autoscaling/ec2/userguide/auto-scaling-groups.html)
- [Elastic Load Balancing](https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/how-elastic-load-balancing-works.html) (ALB, NLB, GWLB)
- [Lambda](https://docs.aws.amazon.com/lambda/latest/dg/welcome.html)
- [ECS](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/Welcome.html), [EKS](https://docs.aws.amazon.com/eks/latest/userguide/what-is-eks.html) e [Fargate](https://aws.amazon.com/fargate/)
- [Elastic Beanstalk](https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/Welcome.html)
- **Simulado:** 65 questoes (Modulos 01-03)

### Modulo 04 - Armazenamento
- [S3](https://aws.amazon.com/s3/storage-classes/) (classes de armazenamento, lifecycle, versioning, replication, encryption)
- [EBS](https://docs.aws.amazon.com/ebs/latest/userguide/what-is-ebs.html) (tipos de volume, snapshots)
- [EFS](https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html) e [FSx](https://docs.aws.amazon.com/fsx/)
- [Storage Gateway](https://docs.aws.amazon.com/storagegateway/)
- [Snow Family](https://aws.amazon.com/snow/)
- [AWS Backup](https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html)
- **Simulado:** 65 questoes (Modulos 01-04)

### Modulo 05 - Banco de Dados
- [RDS](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html) (Multi-AZ, Read Replicas, [Aurora](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_AuroraOverview.html))
- [DynamoDB](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html) (partitions, GSI, LSI, DAX, Streams)
- [ElastiCache](https://aws.amazon.com/elasticache/) (Valkey, Redis OSS, Memcached)
- [Redshift](https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html)
- [DocumentDB](https://docs.aws.amazon.com/documentdb/latest/developerguide/what-is.html), [Neptune](https://docs.aws.amazon.com/neptune/latest/userguide/intro.html), [Timestream](https://docs.aws.amazon.com/timestream/latest/developerguide/what-is-timestream.html)
- **Simulado:** 65 questoes (Modulos 01-05)

### Modulo 06 - Redes e Entrega de Conteudo
- [VPC](https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html) em profundidade (subnets, route tables, internet/NAT gateways)
- Security Groups vs NACLs
- VPC Peering, Transit Gateway, PrivateLink
- [Route 53](https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/Welcome.html) (routing policies)
- [CloudFront](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html)
- [API Gateway](https://docs.aws.amazon.com/apigateway/latest/developerguide/welcome.html)
- [Direct Connect](https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html) e VPN
- [Global Accelerator](https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html) e [Network Firewall](https://docs.aws.amazon.com/network-firewall/latest/developerguide/what-is-aws-network-firewall.html)
- **Simulado:** 65 questoes (Modulos 01-06)

### Modulo 07 - Seguranca
- [KMS](https://docs.aws.amazon.com/kms/latest/developerguide/overview.html) e [CloudHSM](https://docs.aws.amazon.com/cloudhsm/latest/userguide/introduction.html)
- [ACM](https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html) (Certificate Manager)
- [WAF](https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html) e [Shield](https://docs.aws.amazon.com/waf/latest/developerguide/shield-chapter.html)
- [GuardDuty](https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html), [Inspector](https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html), [Macie](https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html)
- [Secrets Manager](https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html) vs [SSM Parameter Store](https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-parameter-store.html)
- [AWS Config](https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html), [Security Hub](https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html), [Firewall Manager](https://docs.aws.amazon.com/waf/latest/developerguide/fms-chapter.html)
- [Amazon Detective](https://docs.aws.amazon.com/detective/latest/userguide/what-is-detective.html)
- **Simulado:** 65 questoes (Modulos 01-07)

### Modulo 08 - Monitoramento e Gerenciamento
- [CloudWatch](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html) (metricas, logs, alarmes, dashboards)
- [CloudTrail](https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html)
- [AWS Config](https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html) (historico de configuracao e change management)
- [Systems Manager](https://docs.aws.amazon.com/systems-manager/latest/userguide/what-is-systems-manager.html)
- [Trusted Advisor](https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html)
- [EventBridge](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html)
- [AWS X-Ray](https://docs.aws.amazon.com/xray/latest/devguide/aws-xray.html)
- **Simulado:** 65 questoes (Modulos 01-08)

### Modulo 09 - Integracao e Mensageria
- [SQS](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html) (Standard vs FIFO)
- [SNS](https://docs.aws.amazon.com/sns/latest/dg/welcome.html)
- [Kinesis Data Streams](https://docs.aws.amazon.com/streams/latest/dev/introduction.html)
- [Amazon Data Firehose](https://docs.aws.amazon.com/firehose/latest/dev/what-is-this-service.html)
- [Step Functions](https://docs.aws.amazon.com/step-functions/latest/dg/welcome.html)
- [Amazon MQ](https://docs.aws.amazon.com/amazon-mq/latest/developer-guide/welcome.html), [AppSync](https://docs.aws.amazon.com/appsync/latest/devguide/what-is-appsync.html), [MSK](https://docs.aws.amazon.com/msk/latest/developerguide/what-is-msk.html)
- **Simulado:** 65 questoes (Modulos 01-09)

### Modulo 10 - Arquiteturas Resilientes
- Estrategias de Disaster Recovery (Backup & Restore, Pilot Light, Warm Standby, Multi-Site Active/Active)
- Multi-AZ vs Multi-Region
- Arquiteturas de alta disponibilidade
- [AWS Backup](https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html) e estrategias de backup
- [AWS FIS](https://docs.aws.amazon.com/fis/latest/userguide/what-is.html) e [Elastic Disaster Recovery](https://docs.aws.amazon.com/drs/)
- **Simulado:** 65 questoes (Modulos 01-10)

### Modulo 11 - Otimizacao de Custos
- Modelos de precificacao AWS
- Reserved Instances e [Savings Plans](https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html)
- Spot Instances
- [Cost Explorer](https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html) e [AWS Budgets](https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html)
- [AWS Compute Optimizer](https://docs.aws.amazon.com/compute-optimizer/latest/ug/what-is-compute-optimizer.html) e Right-sizing
- **Simulado:** 65 questoes (Modulos 01-11)

### Modulo 12 - Migracao e Transferencia
- [Estrategias de migracao (7 Rs)](https://docs.aws.amazon.com/prescriptive-guidance/latest/large-migration-guide/migration-strategies.html)
- [AWS Migration Hub](https://docs.aws.amazon.com/migrationhub/latest/ug/whatishub.html)
- [DMS](https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html) e [SCT](https://docs.aws.amazon.com/SchemaConversionTool/latest/userguide/CHAP_Welcome.html)
- [DataSync](https://docs.aws.amazon.com/datasync/latest/userguide/what-is-datasync.html) e [Transfer Family](https://docs.aws.amazon.com/transfer/latest/userguide/what-is-aws-transfer-family.html)
- [Application Discovery Service](https://docs.aws.amazon.com/application-discovery/latest/userguide/what-is-appdiscovery.html) e [MGN](https://docs.aws.amazon.com/mgn/latest/ug/what-is-application-migration-service.html)
- **Simulado:** 65 questoes (Modulos 01-12)

### Modulo 13 - Simulado Final
- 65 questoes no formato oficial do exame
- Cobertura completa de todos os dominios
- Gabarito comentado

---

## Como Estudar

1. **Siga a ordem dos modulos** - cada modulo constroi sobre o anterior
2. **Estude topico por topico** - leia a teoria, consulte a doc oficial, responda as 10 questoes
3. **NAO pule as questoes por topico** - elas fixam o conhecimento antes de avancar
4. **Leia a documentacao oficial** - cada topico indica os links relevantes, crie esse habito
5. **Faca o simulado ao final de cada modulo** - simule condicoes reais (130 min, sem consulta)
6. **Revise os erros** - entenda POR QUE cada alternativa esta certa ou errada
7. **Faca o simulado final** - so quando tiver completado todos os modulos
8. **Revise os topicos fracos** - volte aos modulos onde errou mais

## Dicas para a Prova

- Leia a pergunta inteira antes de olhar as alternativas
- Elimine as alternativas claramente erradas
- Preste atencao em palavras-chave: "most cost-effective", "lowest latency", "most secure", "least operational overhead"
- Quando duas respostas parecem corretas, escolha a que melhor atende ao requisito principal
- Gerencie seu tempo: ~2 minutos por questao
- Marque questoes dificeis para revisao e siga em frente
- A prova e em ingles - por isso todas as questoes deste treinamento tambem sao

## Recursos Adicionais Recomendados

- [AWS Documentation](https://docs.aws.amazon.com/) - Referencia oficial para todos os servicos
- [AWS Well-Architected Labs](https://www.wellarchitectedlabs.com/) - Labs praticos
- [AWS Architecture Center](https://aws.amazon.com/architecture/) - Arquiteturas de referencia
- [AWS FAQ Pages](https://aws.amazon.com/faqs/) - Perguntas frequentes por servico (otimo para revisao)
- [AWS Skill Builder](https://skillbuilder.aws/) - Cursos oficiais gratuitos e pagos
- [Exam Readiness Course](https://explore.skillbuilder.aws/learn/course/external/view/elearning/14760/exam-prep-standard-course-aws-certified-solutions-architect-associate-saa-c03) - Curso oficial de preparacao
