# Module 12 - End-of-Module Exam Simulation (SAA-C03)

## Cumulative Practice Exam - Modules 01 to 12

**Time Allowed:** 130 minutes
**Number of Questions:** 65
**Passing Score:** 720 out of 1000
**Question Format:** Multiple choice and multiple response

**Coverage:** This exam covers all topics from Modules 01 through 12. This is the final module exam before the comprehensive final simulation.

**Instructions:**
- Read each question carefully before selecting your answer
- Some questions ask you to select TWO or THREE correct answers
- There is no penalty for guessing — answer every question
- After completing, check your answers against the Answer Key at the end
- Aim to complete within 130 minutes to simulate real conditions

---

## Questions

**Question 1:**
A company is planning to migrate 200 on-premises servers to AWS. They need to discover server dependencies, group servers into applications, and track migration progress. Which AWS service provides this centralized migration tracking?

A) AWS Application Discovery Service
B) AWS Migration Hub
C) AWS Server Migration Service
D) AWS CloudFormation

---

**Question 2:**
A company runs a large Oracle data warehouse on-premises. They want to migrate to AWS and reduce licensing costs. The schema needs significant changes to work with the target database engine. Which combination of services should they use? (Select TWO)

A) AWS Database Migration Service (DMS) for data migration
B) AWS Schema Conversion Tool (SCT) for schema conversion
C) AWS DataSync for database migration
D) AWS Snowball for database transfer
E) AWS Transfer Family for database migration

---

**Question 3:**
A company wants to migrate their on-premises VMware virtual machines to AWS with minimal downtime. They need continuous replication until cutover. Which service should they use?

A) AWS DataSync
B) AWS Application Migration Service (MGN)
C) VM Import/Export
D) AWS Snowball

---

**Question 4:**
A solutions architect needs to design a VPC with high availability. The application requires instances in private subnets to access the internet for updates. Which architecture ensures NAT high availability?

A) A single NAT Gateway in one AZ
B) A NAT Gateway in each AZ with route tables directing traffic to the local NAT Gateway
C) A NAT instance in a private subnet
D) An Internet Gateway attached to private subnets

---

**Question 5:**
A company wants to migrate a self-managed PostgreSQL database to Amazon Aurora PostgreSQL with near-zero downtime. The database is 500 GB and actively receiving writes. Which migration approach minimizes downtime?

A) Use pg_dump/pg_restore during a maintenance window
B) Use AWS DMS with full load and change data capture (CDC)
C) Create a manual backup and restore to Aurora
D) Use AWS Snowball to transfer the database

---

**Question 6:**
A company operates a file transfer system using SFTP for external partners. They want to migrate this to AWS while keeping the same SFTP endpoint. Which service should they use?

A) Amazon S3 with pre-signed URLs
B) AWS Transfer Family
C) AWS DataSync
D) Amazon FSx for Windows File Server

---

**Question 7:**
A solutions architect is designing a multi-tier application on AWS. The web tier needs to scale horizontally based on demand. Which combination of services provides automatic scaling with health checks? (Select TWO)

A) Auto Scaling group with launch template
B) Application Load Balancer with health checks
C) Amazon CloudFront
D) AWS Direct Connect
E) Amazon Route 53

---

**Question 8:**
A company has 50 TB of data in an on-premises NFS file server that needs to be migrated to Amazon S3. The company has a 1 Gbps internet connection. They want the fastest migration method. Which approach should they use?

A) Use AWS DataSync over the internet connection
B) Use the AWS CLI S3 sync command
C) Order an AWS Snowball Edge device
D) Set up S3 Transfer Acceleration

---

**Question 9:**
A company is evaluating the 7 Rs of cloud migration for their application portfolio. An application is tightly coupled to mainframe hardware and cannot be modified. The company decides it is not worth migrating. Which migration strategy applies?

A) Rehost
B) Retire
C) Retain
D) Repurchase

---

**Question 10:**
A company uses Amazon SQS to decouple an order processing system. Orders must be processed in the exact order they are received, and duplicate processing must be prevented. Which SQS configuration meets these requirements?

A) Standard queue with message deduplication
B) FIFO queue with content-based deduplication
C) Standard queue with visibility timeout
D) FIFO queue with delay queues

---

**Question 11:**
A company wants to discover all servers and their dependencies in their on-premises data center before migration. They need an agentless approach. Which service provides agentless discovery?

A) AWS Application Discovery Service with agentless collector
B) AWS Migration Hub
C) AWS CloudFormation
D) AWS Config

---

**Question 12:**
A healthcare company stores patient records in S3. Regulations require that data cannot be deleted or overwritten for 7 years. Which S3 feature enforces this?

A) S3 Versioning
B) S3 Object Lock in Compliance mode
C) S3 Lifecycle policies
D) S3 Bucket policies

---

**Question 13:**
A company is migrating their on-premises application to AWS using the Rehost strategy. The application runs on physical servers. Which AWS service automates the lift-and-shift migration with minimal changes?

A) AWS Elastic Beanstalk
B) AWS Application Migration Service (MGN)
C) AWS CloudFormation
D) Amazon Lightsail

---

**Question 14:**
A solutions architect needs to design a solution for storing and querying semi-structured JSON documents. The application requires flexible schemas and horizontal scaling. Which database is MOST appropriate?

A) Amazon RDS MySQL
B) Amazon DynamoDB
C) Amazon Redshift
D) Amazon Neptune

---

**Question 15:**
A company runs a commercial off-the-shelf (COTS) CRM application on-premises. They want to move to a cloud-based SaaS version of the same CRM. Which migration strategy is this?

A) Rehost
B) Replatform
C) Refactor
D) Repurchase

---

**Question 16:**
A company needs to transfer 100 TB of historical data from on-premises to S3, and then continuously sync new data going forward. Network bandwidth is limited to 100 Mbps. Which approach is MOST efficient?

A) Use AWS DataSync for both initial and ongoing transfers
B) Use AWS Snowball for initial bulk transfer, then AWS DataSync for ongoing sync
C) Use S3 Transfer Acceleration for everything
D) Use AWS Direct Connect for the initial transfer

---

**Question 17:**
A company needs to encrypt data at rest in DynamoDB. They want the encryption to be transparent and require no application changes. Which approach should they use?

A) Client-side encryption before writing to DynamoDB
B) DynamoDB encryption at rest with AWS owned keys (default)
C) Server-side encryption with customer managed KMS keys
D) Application-level AES-256 encryption

---

**Question 18:**
A company is using AWS DMS to migrate a MySQL database to Aurora MySQL. They need the source database to remain operational during migration. Which DMS task type should they use?

A) Full load only
B) Full load with CDC (change data capture)
C) CDC only
D) Schema conversion only

---

**Question 19:**
A company runs an application that processes images uploaded by users. The processing takes between 1 to 10 minutes per image. Traffic is variable, with spikes during holidays. Which architecture is MOST scalable and cost-effective?

A) EC2 On-Demand instances with manual scaling
B) S3 event notification to SQS, with Lambda consumers
C) S3 event notification to SQS, with EC2 Auto Scaling group consuming from the queue
D) A single large EC2 instance processing images sequentially

---

**Question 20:**
A company wants to set up a hybrid DNS solution where on-premises resources can resolve AWS private hosted zone records and vice versa. Which service enables this?

A) Amazon Route 53 public hosted zones
B) Amazon Route 53 Resolver with inbound and outbound endpoints
C) AWS Direct Connect
D) AWS Site-to-Site VPN

---

**Question 21:**
A company is migrating databases from Oracle to Amazon Aurora PostgreSQL. They need to convert stored procedures, triggers, and functions. Which tool automates the schema conversion?

A) AWS Database Migration Service
B) AWS Schema Conversion Tool (SCT)
C) AWS Glue
D) Amazon Athena

---

**Question 22:**
A company stores sensitive documents in S3. They need to ensure that objects are automatically encrypted when uploaded, even if the uploader forgets to specify encryption. Which approach enforces this?

A) Enable default encryption on the S3 bucket
B) Add a bucket policy that denies PutObject requests without encryption headers
C) Use CloudFront to enforce encryption
D) Enable S3 Transfer Acceleration

---

**Question 23:**
A company is migrating a three-tier application to AWS. The application tier is being refactored to use microservices. They want to use containers with automatic scaling and no infrastructure management. Which service should they use?

A) Amazon EC2 with Docker
B) Amazon ECS on Fargate
C) Amazon EKS on EC2
D) AWS Elastic Beanstalk

---

**Question 24:**
A company has 500 TB of cold data in an on-premises tape library. They want to migrate this data to S3 Glacier Deep Archive. Their internet connection is only 200 Mbps. Which is the MOST practical migration method?

A) AWS DataSync over the internet
B) AWS Snowball Edge devices (multiple shipments)
C) S3 multipart upload via the CLI
D) AWS Direct Connect with 10 Gbps

---

**Question 25:**
A solutions architect is designing an event-driven architecture. When a new user signs up, multiple downstream services must be notified: email service, analytics service, and CRM service. Which messaging pattern should they use?

A) Amazon SQS with one queue
B) Amazon SNS topic with SQS subscriptions for each service
C) Direct API calls from the signup service to each downstream service
D) Amazon Kinesis Data Streams

---

**Question 26:**
A company wants to migrate an on-premises application to AWS. The application uses a Windows file share (SMB). They want a managed file system on AWS. Which service should they use?

A) Amazon EFS
B) Amazon FSx for Windows File Server
C) Amazon S3
D) AWS Storage Gateway

---

**Question 27:**
A company needs to enable cross-Region replication for an RDS MySQL database for disaster recovery. What is the recommended approach?

A) Create a cross-Region read replica
B) Use AWS DMS for continuous replication
C) Take manual snapshots and copy them to the DR Region
D) Use S3 cross-Region replication for database backups

---

**Question 28:**
A company has multiple VPCs that need to communicate with each other and with an on-premises network. They want a centralized hub for network connectivity. Which service provides this?

A) VPC Peering
B) AWS Transit Gateway
C) AWS Direct Connect
D) VPN CloudHub

---

**Question 29:**
A company is evaluating their application portfolio for migration. One application has not been used in 6 months and has no business value. Which migration strategy should they apply?

A) Rehost
B) Retain
C) Retire
D) Refactor

---

**Question 30:**
A company needs to monitor all changes to their AWS infrastructure and receive alerts when non-compliant changes are detected. Which services should they use? (Select TWO)

A) AWS Config with Config Rules
B) Amazon CloudWatch Logs
C) AWS CloudTrail
D) Amazon SNS for notifications
E) Amazon Inspector

---

**Question 31:**
A solutions architect is designing an application that stores user profile images. The images are accessed frequently for the first 7 days, occasionally for the next 90 days, and rarely after that. Which S3 lifecycle configuration is MOST cost-effective?

A) S3 Standard only
B) S3 Standard → S3 Standard-IA after 7 days → S3 Glacier Flexible Retrieval after 90 days
C) S3 Intelligent-Tiering for all objects
D) S3 One Zone-IA for all objects

---

**Question 32:**
A company uses AWS DMS to perform an ongoing replication from an on-premises SQL Server to Amazon RDS PostgreSQL. Which feature of DMS handles the differences in data types between the source and target?

A) Table mapping
B) Data type transformation rules
C) Task settings
D) Endpoint configuration

---

**Question 33:**
A company needs to implement a web application firewall to protect against SQL injection and cross-site scripting attacks. Which service should they use?

A) AWS Shield
B) AWS WAF
C) Amazon GuardDuty
D) Security Groups

---

**Question 34:**
A company is migrating their on-premises SFTP-based file exchange system. Partners upload files via SFTP, and the files need to be processed by a Lambda function. Which architecture achieves this on AWS?

A) EC2 instance running an SFTP server with S3 sync
B) AWS Transfer Family for SFTP with S3 backend, S3 event notification to Lambda
C) Amazon API Gateway with file upload endpoint
D) AWS DataSync with NFS endpoint

---

**Question 35:**
A company runs a stateless web application that experiences predictable traffic patterns — high during business hours and low at night. Which Auto Scaling strategy is MOST appropriate?

A) Manual scaling
B) Scheduled scaling combined with target tracking
C) Step scaling only
D) No scaling — use large enough instances

---

**Question 36:**
A company wants to use Savings Plans for their compute costs. They run workloads across multiple Regions and frequently change instance types. Their Lambda and Fargate usage is also significant. Which Savings Plan type maximizes flexibility?

A) EC2 Instance Savings Plans
B) Compute Savings Plans
C) SageMaker Savings Plans
D) Standard Reserved Instances

---

**Question 37:**
A company is migrating a heterogeneous database from Oracle to Amazon DynamoDB. Which approach should they follow?

A) Use AWS DMS directly from Oracle to DynamoDB
B) Use AWS SCT to convert the schema, then use AWS DMS for data migration
C) Export Oracle data to CSV, then use the DynamoDB import feature
D) Manually recreate all tables in DynamoDB and write custom migration scripts

---

**Question 38:**
A company has deployed an application using Amazon ECS on Fargate. The application needs to access secrets such as database credentials. Which is the MOST secure approach?

A) Hardcode credentials in the container image
B) Pass credentials as environment variables in the task definition
C) Store credentials in AWS Secrets Manager and reference them in the task definition
D) Store credentials in an S3 bucket and download them at container startup

---

**Question 39:**
A company runs a production application with an RDS Multi-AZ database. They need to perform a schema migration that requires database downtime. Which approach minimizes downtime?

A) Perform the migration directly on the production database during a maintenance window
B) Create a read replica and promote it after performing the migration on the replica
C) Use a blue/green deployment with RDS to apply changes to the green environment first
D) Take a snapshot, restore to a new instance, migrate, and switch DNS

---

**Question 40:**
A company is using AWS Application Discovery Service. They want to collect detailed information about running processes and network connections on their servers. Which discovery method should they use?

A) Agentless discovery using the Discovery Connector
B) Agent-based discovery using the Discovery Agent
C) AWS Migration Hub import
D) Manual inventory using spreadsheets

---

**Question 41:**
A company wants to implement a caching strategy for their DynamoDB table that stores product catalog data. The data is read-heavy with predictable access patterns. Which caching solution is purpose-built for DynamoDB?

A) Amazon ElastiCache Redis
B) Amazon ElastiCache Memcached
C) DynamoDB Accelerator (DAX)
D) Amazon CloudFront

---

**Question 42:**
A company is building a data pipeline. Raw data arrives in S3, needs to be transformed, and loaded into a data warehouse. Which service provides serverless ETL capabilities?

A) AWS Glue
B) Amazon EMR
C) AWS Batch
D) AWS Lambda

---

**Question 43:**
A company has a 10 Gbps AWS Direct Connect connection. They want to ensure that if the Direct Connect fails, connectivity is maintained. Which backup option is MOST cost-effective?

A) A second 10 Gbps Direct Connect connection
B) AWS Site-to-Site VPN over the internet
C) AWS Global Accelerator
D) Amazon CloudFront

---

**Question 44:**
A company is migrating a legacy application that uses a commercial message queue. They want to migrate to AWS with minimal application changes. The application uses JMS and AMQP protocols. Which service should they use?

A) Amazon SQS
B) Amazon SNS
C) Amazon MQ
D) Amazon Kinesis

---

**Question 45:**
A company needs to migrate 2 PB of data from their on-premises data center to S3. Their network bandwidth is 10 Gbps. Which migration method is MOST time-efficient?

A) AWS DataSync over Direct Connect
B) Multiple AWS Snowball Edge devices in parallel
C) S3 multipart upload
D) AWS Snowmobile

---

**Question 46:**
A solutions architect needs to restrict EC2 instances in a VPC to only communicate with specific AWS services without using the internet. Which solution should they implement? (Select TWO)

A) VPC Gateway Endpoints for S3 and DynamoDB
B) VPC Interface Endpoints (PrivateLink) for other AWS services
C) NAT Gateway for all AWS service traffic
D) Internet Gateway with security group restrictions
E) VPC Peering to AWS service VPCs

---

**Question 47:**
A company is migrating their application to AWS. The development team wants to use the Replatform strategy for their MySQL database. Which target service represents replatforming?

A) Amazon EC2 with MySQL installed
B) Amazon Aurora MySQL
C) Amazon DynamoDB
D) Amazon Redshift

---

**Question 48:**
A company runs a global application and needs to reduce latency for users in Asia. The application backend runs in us-east-1. Which service improves performance for non-cacheable dynamic content?

A) Amazon CloudFront
B) AWS Global Accelerator
C) Amazon Route 53 latency-based routing
D) S3 Transfer Acceleration

---

**Question 49:**
A company uses AWS Backup to protect their production resources. They want to ensure that backups cannot be deleted before the retention period expires, even by administrators. Which feature provides this?

A) AWS Backup vault access policy
B) AWS Backup vault lock
C) S3 Object Lock
D) IAM policies denying delete actions

---

**Question 50:**
A company needs to run fault injection experiments to test how their application handles the failure of an Amazon RDS instance. Which service enables this?

A) AWS Config
B) AWS Fault Injection Service (FIS)
C) Amazon Inspector
D) AWS Trusted Advisor

---

**Question 51:**
A company is migrating a web application. The frontend is being kept as-is (Rehost), but the backend is being redesigned to use Lambda and API Gateway (Refactor). This combination of strategies for different components is an example of what?

A) An invalid migration approach
B) A phased migration using different strategies for different components
C) The Replatform strategy
D) The Repurchase strategy

---

**Question 52:**
A company uses Amazon Aurora for their production database. They want to clone the production database for testing without impacting production performance or incurring full copy costs. Which feature should they use?

A) Aurora read replica
B) Aurora clone
C) Aurora snapshot restore
D) AWS DMS replication

---

**Question 53:**
A company needs to ensure that all data stored in EBS volumes, RDS databases, and S3 buckets is encrypted at rest. Which approach provides centralized key management?

A) Use service-specific encryption with separate keys
B) Use AWS KMS with customer managed keys for all services
C) Use third-party encryption software
D) Encrypt data at the application level

---

**Question 54:**
A company is migrating their on-premises Hadoop cluster to AWS. They want a managed service that supports Apache Spark, Hive, and Presto. Which service should they use?

A) AWS Glue
B) Amazon EMR
C) Amazon Athena
D) Amazon Redshift

---

**Question 55:**
A company's application requires reading data from an SQS queue and writing results to DynamoDB. The Lambda function processing messages occasionally fails. What should the architect configure to handle failed messages? (Select TWO)

A) Increase Lambda timeout
B) Configure a dead-letter queue on the SQS queue
C) Set the maxReceiveCount on the SQS redrive policy
D) Disable the Lambda trigger
E) Increase DynamoDB write capacity

---

**Question 56:**
A company is planning a migration using AWS Migration Hub. They want to automatically discover on-premises server inventory including CPU, memory, and disk utilization. Which tool integrates with Migration Hub for this purpose?

A) AWS CloudFormation
B) AWS Application Discovery Service
C) AWS Config
D) Amazon Inspector

---

**Question 57:**
A company runs an e-commerce application. During peak sales events, they need to scale their Aurora database read capacity rapidly. Which Aurora feature supports this?

A) Aurora Multi-AZ
B) Aurora Auto Scaling for read replicas
C) Aurora Serverless v2
D) Aurora Global Database

---

**Question 58:**
A company wants to set up continuous data replication between an on-premises NFS storage system and Amazon EFS. Which service provides this capability?

A) AWS Storage Gateway
B) AWS DataSync
C) AWS Transfer Family
D) AWS Snowball Edge

---

**Question 59:**
A solutions architect is designing an architecture that needs to process streaming data in real-time and store the results in S3. The solution must handle variable throughput without manual scaling. Which service should they use for data ingestion?

A) Amazon Kinesis Data Streams
B) Amazon Data Firehose
C) Amazon SQS
D) Amazon MQ

---

**Question 60:**
A company is evaluating the costs of their DR strategy. They currently run a Warm Standby with an RTO of 10 minutes. The business has agreed to relax the RTO to 2 hours to reduce costs. Which DR strategy should they switch to?

A) Multi-Site Active/Active
B) Pilot Light
C) Backup & Restore
D) Keep Warm Standby but reduce instance sizes

---

**Question 61:**
A company is migrating applications using the 7 Rs framework. They have a legacy application built on a deprecated framework. They want to rebuild it using cloud-native services. Which migration strategy applies?

A) Rehost
B) Replatform
C) Refactor/Re-architect
D) Repurchase

---

**Question 62:**
A company uses AWS DataSync to transfer data from on-premises to S3. They need to ensure data integrity during transfer and want transfers to run on a schedule. Which DataSync features support these requirements? (Select TWO)

A) Automatic data integrity verification with checksums
B) Scheduled task execution
C) Real-time streaming
D) Automatic schema conversion
E) Database replication

---

**Question 63:**
A solutions architect needs to provide a group of developers temporary access to an S3 bucket for a project that ends in 90 days. Which approach follows the principle of least privilege?

A) Create IAM users with permanent S3 access
B) Create an IAM role with S3 access and a permissions boundary with an expiration condition
C) Share the root account credentials
D) Make the S3 bucket public for 90 days

---

**Question 64:**
A company is performing a large-scale migration of 1000+ servers to AWS. They need to track the migration status of each application, view dependencies, and generate migration reports. Which service provides this dashboard capability?

A) AWS CloudFormation
B) AWS Migration Hub
C) AWS Systems Manager
D) Amazon CloudWatch

---

**Question 65:**
A company has completed migrating their applications to AWS. They want to optimize their architecture by identifying resources that are over-provisioned and could be right-sized. Which combination of services provides actionable recommendations? (Select TWO)

A) AWS Compute Optimizer
B) AWS Cost Explorer with right-sizing recommendations
C) Amazon CloudWatch Logs
D) AWS CloudTrail
E) Amazon Inspector

---

## Answer Key

**Question 1 — B**
AWS Migration Hub provides a centralized location to track migration progress across multiple AWS migration tools. It aggregates data from discovery tools and migration services.

**Question 2 — A, B**
AWS SCT converts the Oracle schema to be compatible with the target engine, and AWS DMS migrates the actual data. Together they handle heterogeneous database migrations.

**Question 3 — B**
AWS Application Migration Service (MGN) provides continuous block-level replication of source servers to AWS, enabling non-disruptive testing and minimal-downtime cutover.

**Question 4 — B**
Deploying a NAT Gateway in each AZ ensures that if one AZ fails, instances in other AZs can still access the internet through their local NAT Gateway.

**Question 5 — B**
AWS DMS with full load and CDC performs an initial bulk migration followed by continuous replication of changes, minimizing downtime to just the cutover moment.

**Question 6 — B**
AWS Transfer Family provides fully managed SFTP, FTPS, and FTP services backed by S3 or EFS, allowing partners to continue using existing SFTP clients.

**Question 7 — A, B**
An Auto Scaling group with a launch template handles horizontal scaling, while an ALB distributes traffic and performs health checks to route traffic only to healthy instances.

**Question 8 — C**
With 50 TB of data and 1 Gbps bandwidth, a network transfer would take approximately 5 days. AWS Snowball Edge can be received, loaded, and returned faster for this data volume.

**Question 9 — C**
Retain means keeping the application on-premises as-is. The application cannot be modified and the company decides not to migrate it, but it still has value (unlike Retire).

**Question 10 — B**
SQS FIFO queues guarantee message ordering and provide exactly-once processing. Content-based deduplication uses a hash of the message body to prevent duplicates.

**Question 11 — A**
AWS Application Discovery Service with the agentless collector deploys a virtual appliance in the VMware environment to collect server information without installing agents on each server.

**Question 12 — B**
S3 Object Lock in Compliance mode prevents anyone, including the root user, from deleting or overwriting objects for the specified retention period.

**Question 13 — B**
AWS Application Migration Service (MGN) automates lift-and-shift migrations by continuously replicating source servers to AWS and enabling non-disruptive cutover.

**Question 14 — B**
DynamoDB is a fully managed NoSQL database that natively stores JSON documents, supports flexible schemas, and scales horizontally with consistent performance.

**Question 15 — D**
Repurchase involves moving from a self-managed application to a SaaS or marketplace solution — effectively "buying" a cloud-native replacement.

**Question 16 — B**
Snowball handles the initial 100 TB bulk transfer efficiently (network would take ~90 days at 100 Mbps), then DataSync provides automated, incremental ongoing synchronization.

**Question 17 — B**
DynamoDB encryption at rest with AWS owned keys is enabled by default, is transparent to the application, and requires no code changes or key management.

**Question 18 — B**
Full load with CDC performs the initial data migration and then captures and applies ongoing changes from the source, keeping the target synchronized while the source remains operational.

**Question 19 — C**
SQS with EC2 Auto Scaling handles variable traffic by scaling instances based on queue depth. Lambda has a 15-minute timeout limit, so 10-minute processing fits but leaves little margin for retries.

**Question 20 — B**
Route 53 Resolver with inbound endpoints allows on-premises DNS to forward queries to Route 53, and outbound endpoints allow Route 53 to forward queries to on-premises DNS.

**Question 21 — B**
AWS Schema Conversion Tool analyzes the source database schema and automatically converts stored procedures, triggers, functions, and other database objects to the target engine format.

**Question 22 — A**
Enabling default encryption on the S3 bucket ensures all objects are automatically encrypted at rest, regardless of whether the uploader specifies encryption headers.

**Question 23 — B**
Amazon ECS on Fargate provides serverless container orchestration with automatic scaling and no infrastructure management, ideal for microservices architectures.

**Question 24 — B**
With 500 TB and only 200 Mbps bandwidth, network transfer would take approximately 230 days. Multiple Snowball Edge devices can be shipped in parallel, completing the migration in weeks.

**Question 25 — B**
SNS fan-out pattern with SQS subscriptions decouples the publisher from subscribers. Each service gets its own SQS queue subscribed to the SNS topic, ensuring independent, reliable processing.

**Question 26 — B**
Amazon FSx for Windows File Server provides fully managed Windows-native file storage with SMB protocol support, Active Directory integration, and DFS namespace compatibility.

**Question 27 — A**
Cross-Region read replicas provide asynchronous replication to another Region. During a disaster, the read replica can be promoted to a standalone database.

**Question 28 — B**
AWS Transit Gateway acts as a centralized hub that connects multiple VPCs, VPN connections, and Direct Connect gateways through a single gateway.

**Question 29 — C**
Retire applies to applications that are no longer needed. Since it has no business value and hasn't been used, it should be decommissioned.

**Question 30 — A, D**
AWS Config with Config Rules evaluates resource configurations for compliance. SNS sends notifications when non-compliant changes are detected.

**Question 31 — B**
This lifecycle configuration matches the access pattern: Standard for frequent access (7 days), Standard-IA for occasional access (7-90 days), and Glacier for rare access (90+ days).

**Question 32 — B**
DMS data type transformation rules handle the mapping of data types between heterogeneous database engines (e.g., SQL Server to PostgreSQL), converting incompatible types automatically.

**Question 33 — B**
AWS WAF protects web applications from common exploits including SQL injection and cross-site scripting by allowing you to create custom rules that filter malicious traffic.

**Question 34 — B**
AWS Transfer Family provides managed SFTP backed by S3. When files arrive in S3, event notifications can trigger Lambda for processing, maintaining the SFTP workflow partners expect.

**Question 35 — B**
Scheduled scaling handles the predictable traffic pattern (scale up at business hours start, scale down at end), while target tracking adjusts for variations within those periods.

**Question 36 — B**
Compute Savings Plans apply across EC2 (any family, Region, OS), Fargate, and Lambda, providing maximum flexibility for workloads that span multiple compute services and Regions.

**Question 37 — B**
For heterogeneous migrations (Oracle to DynamoDB), SCT converts the relational schema to a NoSQL design, and DMS handles the data migration. Direct DMS from Oracle to DynamoDB may lose schema context.

**Question 38 — C**
AWS Secrets Manager provides secure storage with automatic rotation. ECS/Fargate task definitions can reference Secrets Manager secrets directly, injecting them at runtime without exposing them.

**Question 39 — C**
RDS Blue/Green Deployments create a staging environment (green) that is a copy of production (blue). Schema changes are applied to green, tested, and then switched over with minimal downtime.

**Question 40 — B**
The Discovery Agent is installed on servers and collects detailed information about running processes, network connections, and system performance. The agentless collector provides less detailed data.

**Question 41 — C**
DynamoDB Accelerator (DAX) is a fully managed, in-memory cache purpose-built for DynamoDB. It provides microsecond read latency and is API-compatible with DynamoDB.

**Question 42 — A**
AWS Glue is a fully managed, serverless ETL service that can discover data schemas, transform data, and load it into target data stores including Redshift.

**Question 43 — B**
AWS Site-to-Site VPN provides encrypted connectivity over the internet at a fraction of the cost of a second Direct Connect connection, serving as a reliable backup path.

**Question 44 — C**
Amazon MQ is a managed message broker that supports JMS, AMQP, MQTT, STOMP, and other standard protocols, minimizing code changes when migrating from commercial message brokers.

**Question 45 — D**
For 2 PB of data, AWS Snowmobile is the most efficient option. It can transfer up to 100 PB per shipment and is designed for exabyte-scale migrations.

**Question 46 — A, B**
VPC Gateway Endpoints handle S3 and DynamoDB traffic privately, while Interface Endpoints (PrivateLink) provide private connectivity to other AWS services without using the internet.

**Question 47 — B**
Replatforming involves making targeted optimizations without changing the core architecture. Moving from self-managed MySQL to Aurora MySQL is a classic replatform — same engine family, managed service.

**Question 48 — B**
AWS Global Accelerator routes traffic through the AWS global network, reducing latency for non-cacheable dynamic content by optimizing the network path from users to the application endpoint.

**Question 49 — B**
AWS Backup vault lock applies a WORM (Write Once Read Many) policy to the backup vault, preventing anyone from deleting backups before the retention period expires.

**Question 50 — B**
AWS Fault Injection Service (FIS) supports RDS fault injection actions such as rebooting instances and triggering failovers for controlled resilience testing.

**Question 51 — B**
Different application components can use different migration strategies. A phased approach with Rehost for the frontend and Refactor for the backend is a valid and common pattern.

**Question 52 — B**
Aurora cloning creates a copy of the database using copy-on-write technology. It is nearly instantaneous, does not impact production performance, and only incurs costs for changed data.

**Question 53 — B**
AWS KMS with customer managed keys provides centralized key management across all AWS services, with unified key policies, rotation, and audit trails through CloudTrail.

**Question 54 — B**
Amazon EMR provides a managed Hadoop framework that supports Apache Spark, Hive, Presto, and other big data tools, making it the direct replacement for on-premises Hadoop clusters.

**Question 55 — B, C**
A dead-letter queue captures messages that fail processing, and the maxReceiveCount in the redrive policy defines how many times a message can be received before being sent to the DLQ.

**Question 56 — B**
AWS Application Discovery Service integrates with Migration Hub to provide automated server discovery, collecting CPU, memory, disk, and network utilization data for migration planning.

**Question 57 — B**
Aurora Auto Scaling automatically adds or removes read replicas based on CloudWatch metrics, enabling the database to handle traffic spikes during peak sales events.

**Question 58 — B**
AWS DataSync supports continuous scheduled data transfer between on-premises NFS storage and Amazon EFS, with automatic integrity verification.

**Question 59 — B**
Amazon Data Firehose (formerly Kinesis Data Firehose) can ingest streaming data and deliver it to S3 without manual scaling. It automatically handles throughput changes.

**Question 60 — B**
Pilot Light maintains only core data infrastructure running and can be scaled up to handle production traffic within 1-2 hours, meeting the relaxed 2-hour RTO at lower cost than Warm Standby.

**Question 61 — C**
Refactor/Re-architect involves fundamentally redesigning the application using cloud-native features. Rebuilding a legacy app with cloud-native services is a refactoring effort.

**Question 62 — A, B**
DataSync automatically verifies data integrity using checksums during transfer and supports scheduled task execution for recurring transfers.

**Question 63 — B**
An IAM role with a permissions boundary and expiration condition provides temporary, scoped access that automatically expires, following the principle of least privilege.

**Question 64 — B**
AWS Migration Hub provides a single dashboard to track migration status across all applications, view server dependencies, and generate migration progress reports.

**Question 65 — A, B**
AWS Compute Optimizer analyzes resource utilization using machine learning, and Cost Explorer provides right-sizing recommendations based on historical usage patterns.
