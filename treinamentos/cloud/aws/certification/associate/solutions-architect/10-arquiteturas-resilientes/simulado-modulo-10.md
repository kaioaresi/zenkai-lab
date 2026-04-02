# Module 10 - End-of-Module Exam Simulation (SAA-C03)

## Cumulative Practice Exam - Modules 01 to 10

**Time Allowed:** 130 minutes
**Number of Questions:** 65
**Passing Score:** 720 out of 1000
**Question Format:** Multiple choice and multiple response

**Coverage:** This exam covers all topics from Modules 01 through 10.

**Instructions:**
- Read each question carefully before selecting your answer
- Some questions ask you to select TWO or THREE correct answers
- There is no penalty for guessing — answer every question
- After completing, check your answers against the Answer Key at the end
- Aim to complete within 130 minutes to simulate real conditions

---

## Questions

**Question 1:**
A company operates a mission-critical application with an RTO of 15 minutes and an RPO of 1 hour. The application runs on EC2 instances with an RDS MySQL database. Which disaster recovery strategy meets these requirements at the LOWEST cost?

A) Multi-Site Active/Active with identical infrastructure in two Regions
B) Warm Standby with a scaled-down version of the production environment in a secondary Region
C) Backup & Restore with daily snapshots stored in a secondary Region
D) Pilot Light with core infrastructure provisioned and data replication in a secondary Region

---

**Question 2:**
A solutions architect needs to design a highly available web application that can tolerate the failure of an entire AWS Region. The application uses an ALB, Auto Scaling group, and Amazon Aurora. Which architecture change provides multi-Region resilience?

A) Deploy the application in multiple Availability Zones within the same Region
B) Create an Aurora Global Database with a read replica in a secondary Region and use Route 53 failover routing
C) Use an Aurora Multi-AZ deployment with cross-Region EBS snapshots
D) Deploy the application behind a Network Load Balancer with cross-Region targets

---

**Question 3:**
According to the AWS Shared Responsibility Model, which of the following is the customer's responsibility when using Amazon RDS? (Select TWO)

A) Patching the underlying operating system of the RDS instance
B) Configuring database security groups
C) Managing the physical security of the data center
D) Configuring database user access and permissions
E) Maintaining the storage subsystem

---

**Question 4:**
A company runs a stateless web application behind an Application Load Balancer with an Auto Scaling group spanning three Availability Zones. During a fault injection experiment using AWS Fault Injection Service (FIS), one AZ becomes unavailable. The application experiences downtime because the remaining instances cannot handle the traffic. What should the architect do to prevent this?

A) Increase the maximum capacity of the Auto Scaling group
B) Configure the Auto Scaling group minimum capacity so remaining AZs can handle full load
C) Add a fourth Availability Zone to the deployment
D) Switch from an ALB to a Network Load Balancer

---

**Question 5:**
A startup wants to deploy an application using a serverless architecture. They need a compute service that automatically scales and they only want to pay for actual usage. Which service should they use?

A) Amazon EC2 with Auto Scaling
B) AWS Lambda
C) Amazon ECS on EC2
D) AWS Elastic Beanstalk

---

**Question 6:**
A company needs to back up resources across multiple AWS accounts and Regions with a centralized backup policy. Which service provides this capability with the LEAST operational overhead?

A) Custom scripts using AWS CLI to create snapshots
B) AWS Backup with Organizations integration
C) Amazon Data Lifecycle Manager
D) Third-party backup solution from AWS Marketplace

---

**Question 7:**
An organization stores critical data in Amazon S3. They need to ensure data durability and availability even if an entire Region becomes unavailable. Which S3 feature should they use?

A) S3 Versioning
B) S3 Cross-Region Replication
C) S3 Transfer Acceleration
D) S3 Intelligent-Tiering

---

**Question 8:**
A solutions architect is designing an IAM policy for developers who need read-only access to S3 buckets with a specific prefix. Which policy element restricts access to only those objects?

A) Principal
B) Condition with s3:prefix
C) Resource with the bucket ARN and prefix
D) Action with s3:GetObject*

---

**Question 9:**
A company runs a three-tier application. The web tier is stateless, the application tier processes business logic, and the data tier uses RDS Multi-AZ. During an AZ failure, the web and application tiers experience downtime. Which change ensures ALL tiers remain available during an AZ failure? (Select TWO)

A) Deploy the web tier in an Auto Scaling group across multiple AZs
B) Move the RDS database to a single-AZ deployment to reduce costs
C) Deploy the application tier in an Auto Scaling group across multiple AZs
D) Use RDS read replicas instead of Multi-AZ
E) Convert the application to a monolith

---

**Question 10:**
A company wants to simulate real-world failures in their AWS environment to validate their application's resilience. Which service allows them to run controlled fault injection experiments?

A) AWS CloudTrail
B) AWS Fault Injection Service (FIS)
C) Amazon Inspector
D) AWS Config

---

**Question 11:**
A media company stores large video files in S3 and needs to deliver them to users worldwide with low latency. Which service should they use?

A) S3 Transfer Acceleration
B) Amazon CloudFront
C) AWS Global Accelerator
D) Amazon Route 53

---

**Question 12:**
A company has a Multi-Site Active/Active DR setup across two Regions. Their application uses DynamoDB as the data store. Which DynamoDB feature enables low-latency reads and writes in both Regions?

A) DynamoDB Streams
B) DynamoDB Accelerator (DAX)
C) DynamoDB Global Tables
D) DynamoDB On-Demand Capacity

---

**Question 13:**
A company needs to encrypt data at rest in Amazon S3 and wants AWS to manage the encryption keys with automatic rotation. Which encryption option should they choose?

A) SSE-C with customer-provided keys
B) SSE-S3 with Amazon S3 managed keys
C) SSE-KMS with AWS managed keys
D) Client-side encryption

---

**Question 14:**
A solutions architect needs to design a disaster recovery solution for an on-premises VMware environment to AWS. The solution must maintain a continuous copy of the servers and allow rapid failover. Which service should they use?

A) AWS Application Migration Service (MGN)
B) AWS Elastic Disaster Recovery (DRS)
C) AWS DataSync
D) AWS Server Migration Service

---

**Question 15:**
A company runs an e-commerce platform that must be available 99.99% of the time. The database tier uses Amazon Aurora MySQL. Which Aurora feature provides the HIGHEST availability?

A) Aurora Multi-AZ with a single read replica
B) Aurora Global Database with cross-Region read replicas
C) Aurora Serverless v2
D) Aurora single instance with automated backups

---

**Question 16:**
A development team is building a microservices application. They need a message queue to decouple the services and ensure that each message is processed exactly once. Which service should they use?

A) Amazon SNS
B) Amazon SQS Standard queue
C) Amazon SQS FIFO queue
D) Amazon Kinesis Data Streams

---

**Question 17:**
A company uses AWS CloudFormation to deploy its infrastructure. They want to deploy the same stack in a secondary Region for disaster recovery purposes. What is the MOST efficient approach?

A) Manually create resources in the secondary Region through the console
B) Use CloudFormation StackSets to deploy across multiple Regions
C) Write separate templates for each Region
D) Use AWS CodePipeline to deploy to both Regions sequentially

---

**Question 18:**
A financial services company needs to ensure all API calls to their AWS account are logged and stored immutably for seven years. Which configuration meets this requirement?

A) Enable CloudTrail with logs delivered to an S3 bucket with Object Lock in Compliance mode
B) Enable CloudTrail with logs delivered to CloudWatch Logs
C) Enable VPC Flow Logs and store in S3
D) Use AWS Config to record all API activity

---

**Question 19:**
A company wants to run chaos engineering experiments on their production environment. They want to stop EC2 instances in a specific Auto Scaling group to test recovery. Which AWS service and action should they use?

A) AWS Systems Manager Run Command to stop instances
B) AWS FIS with an aws:ec2:stop-instances action targeting the Auto Scaling group
C) Amazon EventBridge to schedule instance stops
D) AWS Lambda function triggered by CloudWatch Alarms

---

**Question 20:**
A company is migrating a legacy application to AWS. The application requires a fixed IP address for incoming connections from partner networks. Which load balancer type provides a static IP address?

A) Application Load Balancer
B) Network Load Balancer
C) Classic Load Balancer
D) Gateway Load Balancer

---

**Question 21:**
A solutions architect is designing a VPC for a three-tier application. The database tier must not be accessible from the internet. Which configuration achieves this? (Select TWO)

A) Place the database instances in a private subnet
B) Place the database instances in a public subnet with no Elastic IP
C) Configure the database security group to deny all inbound internet traffic
D) Ensure the private subnet route table does not have a route to an Internet Gateway
E) Attach an Internet Gateway but do not create routes

---

**Question 22:**
A company operates a Pilot Light DR strategy. Their production environment has 10 application servers and an RDS Multi-AZ database in us-east-1. Which components should be running in the DR Region (us-west-2) under Pilot Light?

A) 10 application servers and an RDS Multi-AZ database
B) No resources — everything is deployed from CloudFormation during a disaster
C) An RDS cross-Region read replica and AMIs for application servers, with no running EC2 instances
D) 2 application servers and an RDS single-AZ database

---

**Question 23:**
An application uses an SQS queue to process orders. During peak hours, the processing takes longer and messages are being processed more than once. What should the architect do to prevent duplicate processing?

A) Increase the visibility timeout of the queue
B) Decrease the message retention period
C) Enable long polling on the queue
D) Increase the maximum message size

---

**Question 24:**
A company wants to monitor the health of their application and receive notifications when CPU utilization on any EC2 instance exceeds 80% for 5 consecutive minutes. Which services should they use? (Select TWO)

A) Amazon CloudWatch Alarms
B) AWS CloudTrail
C) Amazon SNS
D) AWS Config
E) Amazon Inspector

---

**Question 25:**
A solutions architect needs to design a highly available architecture for a stateful web application. User session data must persist even if an instance fails. Where should session data be stored?

A) On the EC2 instance's local storage
B) In Amazon ElastiCache Redis with Multi-AZ
C) In an EBS volume attached to the instance
D) In the EC2 instance memory

---

**Question 26:**
A company needs to replicate their on-premises Active Directory to AWS for hybrid authentication. Which AWS service provides managed Microsoft Active Directory?

A) AWS IAM Identity Center
B) AWS Directory Service for Microsoft Active Directory
C) Amazon Cognito
D) AWS Single Sign-On

---

**Question 27:**
An application stores user-uploaded images in S3. The images are frequently accessed for the first 30 days, then rarely accessed. After 365 days, they can be archived. Which S3 lifecycle configuration is MOST cost-effective?

A) Store in S3 Standard, transition to S3 Standard-IA after 30 days, transition to S3 Glacier Deep Archive after 365 days
B) Store in S3 Standard, transition to S3 One Zone-IA after 30 days, delete after 365 days
C) Store in S3 Intelligent-Tiering for all objects
D) Store in S3 Standard, transition to S3 Glacier Instant Retrieval after 30 days

---

**Question 28:**
A company is designing a Warm Standby disaster recovery solution. Their production environment in us-east-1 consists of an ALB, Auto Scaling group with 6 instances, and an Aurora cluster. What should the Warm Standby in us-west-2 look like?

A) An ALB, Auto Scaling group with 2 instances, and an Aurora cross-Region read replica
B) No running resources — only CloudFormation templates
C) An identical copy of production with 6 instances
D) Only an Aurora cross-Region read replica with no compute

---

**Question 29:**
A company wants to use infrastructure as code to provision and manage AWS resources. They need drift detection and automatic remediation. Which service provides these capabilities?

A) AWS CloudFormation with drift detection
B) AWS CodeDeploy
C) AWS OpsWorks
D) AWS Elastic Beanstalk

---

**Question 30:**
A solutions architect is designing an architecture for a real-time data processing application. The application must process millions of records per second and the data must be available for replay for 7 days. Which service should they use?

A) Amazon SQS
B) Amazon SNS
C) Amazon Kinesis Data Streams
D) Amazon MQ

---

**Question 31:**
A company has an application that uses an RDS PostgreSQL database. They need to create a disaster recovery copy in another Region with minimal impact on the production database. Which approach should they use?

A) Create a manual snapshot and copy it to the DR Region daily
B) Create a cross-Region read replica
C) Use AWS DMS for continuous replication
D) Export the database to S3 and replicate the bucket

---

**Question 32:**
A web application serves static assets from S3 through CloudFront. The company wants to restrict access so that users can only access the S3 content through CloudFront, not directly from S3. What should they configure?

A) S3 bucket policy allowing public access
B) CloudFront Origin Access Control (OAC) with an S3 bucket policy
C) S3 pre-signed URLs
D) CloudFront signed cookies

---

**Question 33:**
A company needs to deploy an application across multiple AZs. The application uses EBS volumes for persistent storage. An architect notices that EBS volumes cannot be shared across AZs. What is the BEST solution for shared storage across AZs?

A) Use EBS Multi-Attach
B) Use Amazon EFS
C) Use instance store volumes
D) Copy EBS snapshots between AZs

---

**Question 34:**
A gaming company needs to implement a leaderboard that provides single-digit millisecond response times. The data changes frequently. Which database solution is MOST appropriate?

A) Amazon RDS MySQL with read replicas
B) Amazon ElastiCache Redis with sorted sets
C) Amazon DynamoDB with on-demand capacity
D) Amazon Aurora with query caching

---

**Question 35:**
A company wants to ensure that their EC2 instances in a private subnet can download software updates from the internet without being directly accessible from the internet. Which solution should they implement?

A) Attach an Elastic IP to each instance
B) Place instances in a public subnet
C) Configure a NAT Gateway in a public subnet
D) Create a VPC peering connection to a public VPC

---

**Question 36:**
A company runs a batch processing workload on EC2 instances. The processing jobs take 2-4 hours to complete and can be restarted if interrupted. Which pricing model is MOST cost-effective?

A) On-Demand Instances
B) Reserved Instances
C) Spot Instances
D) Dedicated Hosts

---

**Question 37:**
A solutions architect is designing a multi-Region active/active architecture. The application uses a relational database. Which database service supports active writes in multiple Regions?

A) Amazon RDS Multi-AZ
B) Amazon Aurora Global Database with write forwarding
C) Amazon DynamoDB Global Tables
D) Amazon RDS with cross-Region read replicas

---

**Question 38:**
A company uses AWS Organizations to manage multiple accounts. They want to enforce a policy that prevents any account from launching EC2 instances outside of approved Regions. Which feature should they use?

A) IAM policies
B) Service Control Policies (SCPs)
C) AWS Config Rules
D) Security Groups

---

**Question 39:**
A company's application processes sensitive customer data. They need to ensure that all data in transit between their VPC and an S3 bucket is encrypted. Which approach should they use?

A) Enable SSE-S3 on the bucket
B) Use a VPC Gateway Endpoint for S3 with HTTPS
C) Enable S3 Transfer Acceleration
D) Use AWS PrivateLink for S3

---

**Question 40:**
A retail company needs their DR environment to be ready to handle full production traffic within 10 minutes. Their RPO must be near-zero. Which DR strategy meets these requirements?

A) Backup & Restore
B) Pilot Light
C) Warm Standby
D) Multi-Site Active/Active

---

**Question 41:**
A company wants to automate the backup of their Amazon EBS volumes, RDS databases, and DynamoDB tables with consistent scheduling and retention policies. Which service provides centralized backup management?

A) Amazon Data Lifecycle Manager
B) AWS Backup
C) AWS Systems Manager
D) Custom Lambda functions with CloudWatch Events

---

**Question 42:**
A company hosts a web application on EC2 instances behind an ALB. They notice that the application is slow during peak hours. CloudWatch shows CPU utilization is consistently at 95%. Which scaling approach addresses this?

A) Vertical scaling — change to a larger instance type
B) Add more EBS volumes
C) Horizontal scaling — configure Auto Scaling based on CPU utilization
D) Enable Enhanced Networking

---

**Question 43:**
A solutions architect needs to establish a dedicated, private network connection between an on-premises data center and AWS. The connection must provide consistent network performance. Which service should they use?

A) AWS Site-to-Site VPN
B) AWS Direct Connect
C) AWS Transit Gateway
D) Amazon CloudFront

---

**Question 44:**
A company uses Amazon SNS to send notifications to subscribers. They want to filter messages so that each subscriber only receives relevant notifications. Which SNS feature should they use?

A) SNS FIFO topics
B) SNS message filtering
C) SNS message attributes
D) SNS dead-letter queues

---

**Question 45:**
A healthcare company must encrypt all data at rest in their RDS database and retain the ability to manage the encryption keys, including key rotation on a custom schedule. Which encryption approach should they use?

A) RDS encryption with AWS managed KMS key
B) RDS encryption with customer managed KMS key
C) Application-level encryption before storing in RDS
D) SSL/TLS encryption for data in transit

---

**Question 46:**
A company is running a containerized microservices application. They want to use containers but do not want to manage the underlying EC2 instances. Which service should they use?

A) Amazon ECS on EC2
B) Amazon ECS on Fargate
C) Amazon EC2 with Docker installed
D) AWS Elastic Beanstalk

---

**Question 47:**
A solutions architect is designing a system where an S3 upload triggers image processing. The processing takes about 3 minutes per image. Which architecture is MOST appropriate?

A) S3 event notification to Lambda, which processes the image
B) S3 event notification to SQS, with EC2 instances polling the queue
C) S3 event notification to SNS, which emails an operator to process the image
D) CloudWatch Events rule to trigger a Step Functions workflow

---

**Question 48:**
A company needs to perform automated security assessments of their EC2 instances to identify vulnerabilities and unintended network exposure. Which service should they use?

A) Amazon GuardDuty
B) Amazon Inspector
C) AWS Shield
D) AWS WAF

---

**Question 49:**
An application requires a NoSQL database that provides consistent single-digit millisecond performance at any scale. The application's traffic pattern is unpredictable. Which DynamoDB capacity mode is MOST appropriate?

A) Provisioned capacity with Auto Scaling
B) On-Demand capacity mode
C) Reserved capacity
D) Provisioned capacity with fixed throughput

---

**Question 50:**
A company is testing their disaster recovery plan. They want to validate that their Pilot Light DR environment in us-west-2 can scale up to handle production traffic. Which AWS service helps them run this test as a controlled experiment?

A) AWS CloudFormation Change Sets
B) AWS Fault Injection Service (FIS)
C) Amazon CloudWatch Synthetics
D) AWS Systems Manager Automation

---

**Question 51:**
A company needs to route traffic to the AWS Region closest to the user for an application deployed in multiple Regions. Which Route 53 routing policy should they use?

A) Simple routing
B) Weighted routing
C) Latency-based routing
D) Failover routing

---

**Question 52:**
A solutions architect is designing an application that requires a managed graph database for social networking features like friend recommendations. Which AWS database service should they use?

A) Amazon DynamoDB
B) Amazon Neptune
C) Amazon DocumentDB
D) Amazon Keyspaces

---

**Question 53:**
A company's compliance team requires that all changes to AWS resources are recorded and can be audited. They need to evaluate resource configurations against compliance rules automatically. Which service provides this? (Select TWO)

A) AWS CloudTrail
B) AWS Config
C) Amazon CloudWatch
D) Amazon GuardDuty
E) AWS Trusted Advisor

---

**Question 54:**
A company operates an online store. During a Black Friday sale, their application must handle 10x normal traffic. After the sale, traffic returns to normal. Which EC2 purchasing option should they use for the additional capacity during the sale?

A) Reserved Instances
B) On-Demand Instances
C) Spot Instances
D) Dedicated Instances

---

**Question 55:**
A solutions architect is designing a Multi-AZ deployment for a stateless application. The application runs on EC2 instances behind an ALB. Which configuration ensures the application survives the loss of one AZ without any capacity reduction?

A) Deploy 2 instances in each of 2 AZs (4 total), where 2 instances can handle full traffic
B) Deploy 1 instance in each of 3 AZs (3 total), where 2 instances can handle full traffic
C) Deploy 3 instances in 1 AZ
D) Deploy 2 instances in 1 AZ with a standby instance in another AZ

---

**Question 56:**
A company is using AWS Elastic Disaster Recovery to protect their on-premises servers. During a drill, they want to test the recovery without affecting the production replication. Which DRS feature supports this?

A) Creating a snapshot of the replication
B) Launching test instances in an isolated VPC using the Recovery Drill feature
C) Stopping replication and starting a new sync
D) Using CloudFormation to deploy test resources

---

**Question 57:**
A company wants to implement a caching layer in front of their RDS database to improve read performance. The cache must support complex data structures and pub/sub messaging. Which service should they use?

A) Amazon ElastiCache Memcached
B) Amazon ElastiCache Redis
C) Amazon DynamoDB Accelerator (DAX)
D) CloudFront caching

---

**Question 58:**
A company needs to transfer 10 TB of data daily from their on-premises NFS file server to Amazon S3. The transfer must be automated and incremental. Which service should they use?

A) AWS Snowball Edge
B) AWS DataSync
C) S3 Transfer Acceleration
D) AWS Storage Gateway

---

**Question 59:**
A solutions architect is designing a solution that requires a managed workflow orchestration service to coordinate multiple AWS services. Which service should they use?

A) Amazon SQS
B) AWS Step Functions
C) Amazon EventBridge
D) AWS Batch

---

**Question 60:**
A company operates a global application using a Multi-Site Active/Active DR strategy across us-east-1 and eu-west-1. Users should be routed to the nearest healthy Region. Which Route 53 configuration achieves this?

A) Simple routing with a single record pointing to both Regions
B) Failover routing with us-east-1 as primary
C) Latency-based routing with health checks on both Regions
D) Weighted routing with equal weights

---

**Question 61:**
A company wants to use AWS Backup to protect their resources. They need to enforce backup policies across all accounts in their AWS Organization and prevent local administrators from deleting backups. Which feature should they enable?

A) AWS Backup vault lock
B) AWS Backup audit manager
C) AWS Backup cross-account management with backup policies via Organizations
D) IAM policies denying backup deletion

---

**Question 62:**
A company needs to deploy a relational database that automatically scales storage up to 128 TB without downtime. Which database service provides this capability?

A) Amazon RDS MySQL
B) Amazon Aurora
C) Amazon DynamoDB
D) Amazon Redshift

---

**Question 63:**
A company has a VPC with public and private subnets. An EC2 instance in the private subnet needs to access DynamoDB without traffic traversing the internet. Which solution should they implement?

A) NAT Gateway
B) VPC Gateway Endpoint for DynamoDB
C) Internet Gateway
D) VPN connection

---

**Question 64:**
A company is building a disaster recovery solution and needs to understand the tradeoffs between DR strategies. Which statement CORRECTLY describes the relationship between DR strategies and their cost/recovery characteristics?

A) Backup & Restore has the lowest RTO but highest cost
B) Pilot Light has a lower RTO than Warm Standby
C) Multi-Site Active/Active has the lowest RTO and RPO but the highest cost
D) Warm Standby has the same cost as Backup & Restore

---

**Question 65:**
A company runs a critical application in us-east-1 with an RTO of 4 hours and an RPO of 24 hours. They want the MOST cost-effective DR strategy. Which approach should they choose?

A) Multi-Site Active/Active in us-west-2
B) Warm Standby in us-west-2
C) Pilot Light in us-west-2
D) Backup & Restore with cross-Region snapshot copies to us-west-2

---

## Answer Key

**Question 1 — B**
Warm Standby provides an RTO of minutes and RPO of near-zero through continuous data replication, which meets the 15-minute RTO and 1-hour RPO. Pilot Light would require more time to scale up, while Multi-Site Active/Active is more expensive than needed.

**Question 2 — B**
Aurora Global Database with Route 53 failover routing provides multi-Region resilience. The global database replicates data across Regions with low latency, and Route 53 failover routing directs traffic to the secondary Region during an outage.

**Question 3 — B, D**
Customers are responsible for configuring security groups and managing database user access/permissions. AWS manages the underlying OS patching, physical security, and storage subsystem for RDS.

**Question 4 — B**
The minimum capacity should be set so that if one AZ fails, the remaining AZs have enough capacity to handle the full load. This is the N+1 redundancy principle.

**Question 5 — B**
AWS Lambda is a serverless compute service that scales automatically and charges only for actual compute time used, making it ideal for pay-per-use requirements.

**Question 6 — B**
AWS Backup with Organizations integration provides centralized, policy-based backup management across multiple accounts and Regions with minimal operational overhead.

**Question 7 — B**
S3 Cross-Region Replication automatically replicates objects to a bucket in another Region, providing data availability even if an entire Region fails.

**Question 8 — C**
The Resource element in an IAM policy specifies the ARN of the resources the policy applies to. Using the bucket ARN with a specific prefix (e.g., arn:aws:s3:::bucket-name/prefix/*) restricts access to objects with that prefix.

**Question 9 — A, C**
Both the web tier and application tier need to be deployed across multiple AZs using Auto Scaling groups to ensure availability during an AZ failure. RDS Multi-AZ already handles the data tier.

**Question 10 — B**
AWS Fault Injection Service (FIS) is specifically designed for running controlled fault injection experiments to test application resilience.

**Question 11 — B**
Amazon CloudFront is a CDN that caches content at edge locations worldwide, providing low-latency delivery of large files to global users.

**Question 12 — C**
DynamoDB Global Tables provide multi-Region, multi-active replication with low-latency reads and writes in all participating Regions.

**Question 13 — C**
SSE-KMS with AWS managed keys provides server-side encryption with automatic key rotation managed by AWS through KMS.

**Question 14 — B**
AWS Elastic Disaster Recovery (DRS) provides continuous block-level replication of on-premises servers to AWS, enabling rapid failover with minimal data loss.

**Question 15 — B**
Aurora Global Database provides the highest availability by replicating data across Regions with sub-second replication lag and the ability to promote a secondary Region in under a minute.

**Question 16 — C**
Amazon SQS FIFO queues provide exactly-once processing through deduplication, ensuring each message is processed only once.

**Question 17 — B**
CloudFormation StackSets allow deploying the same template across multiple Regions and accounts from a single operation, making it the most efficient approach.

**Question 18 — A**
CloudTrail logs delivered to S3 with Object Lock in Compliance mode ensures immutability. Compliance mode prevents anyone, including root, from deleting the logs during the retention period.

**Question 19 — B**
AWS FIS provides controlled fault injection experiments, including stopping EC2 instances in specific Auto Scaling groups, with built-in safety controls like stop conditions.

**Question 20 — B**
Network Load Balancer provides static IP addresses (one per AZ) and can also use Elastic IP addresses, making it suitable for partner networks that require fixed IPs.

**Question 21 — A, D**
Placing database instances in a private subnet and ensuring the route table has no route to an Internet Gateway prevents internet access to the database tier.

**Question 22 — C**
Pilot Light maintains only the core data infrastructure running (RDS cross-Region read replica) and stores AMIs for application servers. Compute resources are not running until a disaster occurs.

**Question 23 — A**
Increasing the visibility timeout ensures that while a consumer is processing a message, it remains invisible to other consumers, preventing duplicate processing.

**Question 24 — A, C**
CloudWatch Alarms monitor metrics and trigger actions. SNS sends notifications to subscribers. Together, they provide monitoring and alerting for CPU utilization thresholds.

**Question 25 — B**
ElastiCache Redis with Multi-AZ provides a highly available, in-memory session store that persists across instance failures, making it ideal for stateful web applications.

**Question 26 — B**
AWS Directory Service for Microsoft Active Directory provides a fully managed AD in AWS that can establish trust relationships with on-premises AD for hybrid authentication.

**Question 27 — A**
This lifecycle configuration provides the most cost-effective solution by using Standard for frequent access, Standard-IA for infrequent access, and Glacier Deep Archive for long-term archival.

**Question 28 — A**
Warm Standby maintains a scaled-down but fully functional version of the production environment. It includes all components (ALB, Auto Scaling group, database replica) but at reduced capacity.

**Question 29 — A**
AWS CloudFormation provides drift detection to identify when resource configurations deviate from the template, enabling identification and remediation of configuration drift.

**Question 30 — C**
Amazon Kinesis Data Streams can process millions of records per second in real-time and supports data replay with configurable retention up to 365 days.

**Question 31 — B**
A cross-Region read replica provides asynchronous replication with minimal impact on the production database and can be promoted to a standalone instance during DR.

**Question 32 — B**
CloudFront Origin Access Control (OAC) restricts S3 access so that users can only access content through CloudFront. The S3 bucket policy is updated to allow access only from the CloudFront distribution.

**Question 33 — B**
Amazon EFS provides shared file storage that can be mounted by multiple EC2 instances across multiple Availability Zones simultaneously.

**Question 34 — B**
ElastiCache Redis with sorted sets provides sub-millisecond response times for leaderboard operations, making it ideal for frequently changing ranked data.

**Question 35 — C**
A NAT Gateway in a public subnet allows instances in private subnets to access the internet for updates while preventing inbound connections from the internet.

**Question 36 — C**
Spot Instances provide up to 90% cost savings compared to On-Demand and are ideal for fault-tolerant workloads that can handle interruptions, like batch processing.

**Question 37 — C**
DynamoDB Global Tables support active-active writes in multiple Regions. Aurora Global Database supports write forwarding but writes are still routed to the primary Region.

**Question 38 — B**
Service Control Policies (SCPs) in AWS Organizations can restrict which services and actions are available in member accounts, including limiting EC2 launches to specific Regions.

**Question 39 — B**
A VPC Gateway Endpoint for S3 keeps traffic within the AWS network, and using HTTPS ensures encryption in transit. This approach avoids sending data over the public internet.

**Question 40 — D**
Multi-Site Active/Active has both Regions handling traffic simultaneously with near-zero RPO and near-zero RTO, meeting the requirement for immediate availability and near-zero data loss.

**Question 41 — B**
AWS Backup provides centralized backup management for EBS, RDS, DynamoDB, and other AWS services with consistent scheduling, retention, and lifecycle policies.

**Question 42 — C**
Horizontal scaling with Auto Scaling based on CPU utilization automatically adds instances when CPU is high and removes them when demand decreases, addressing peak hour performance.

**Question 43 — B**
AWS Direct Connect provides a dedicated private network connection from on-premises to AWS, offering consistent network performance with lower latency than internet-based connections.

**Question 44 — B**
SNS message filtering allows subscribers to receive only the messages relevant to them by defining filter policies on the subscription.

**Question 45 — B**
Customer managed KMS keys allow full control over key management, including custom rotation schedules, key policies, and audit trails via CloudTrail.

**Question 46 — B**
Amazon ECS on Fargate is a serverless container service that eliminates the need to manage EC2 instances while running containerized applications.

**Question 47 — A**
S3 event notification to Lambda is the most appropriate for 3-minute processing tasks, as Lambda supports up to 15 minutes of execution time and provides serverless, event-driven processing.

**Question 48 — B**
Amazon Inspector performs automated security assessments of EC2 instances, identifying software vulnerabilities and unintended network exposure.

**Question 49 — B**
DynamoDB On-Demand capacity mode automatically scales to handle any traffic level without capacity planning, making it ideal for unpredictable workloads.

**Question 50 — B**
AWS FIS can simulate failures and test the ability of DR environments to scale up, validating the effectiveness of the DR plan through controlled experiments.

**Question 51 — C**
Latency-based routing directs users to the Region that provides the lowest latency based on network measurements, routing users to the nearest healthy Region.

**Question 52 — B**
Amazon Neptune is a fully managed graph database service designed for applications that work with highly connected datasets, such as social networking.

**Question 53 — A, B**
CloudTrail records all API calls for auditing, and AWS Config evaluates resource configurations against compliance rules automatically, providing continuous compliance monitoring.

**Question 54 — B**
On-Demand Instances are best for short-term, predictable spike events like Black Friday. Spot Instances could be interrupted, which is risky for customer-facing workloads during a sale.

**Question 55 — A**
Deploying 2 instances in each of 2 AZs (4 total) where 2 instances can handle full traffic ensures that losing one AZ still leaves 2 instances to handle the load without capacity reduction.

**Question 56 — B**
AWS Elastic Disaster Recovery provides a Recovery Drill feature that launches test instances in an isolated environment without affecting ongoing replication.

**Question 57 — B**
ElastiCache Redis supports complex data structures (strings, hashes, lists, sets, sorted sets) and pub/sub messaging, making it more feature-rich than Memcached.

**Question 58 — B**
AWS DataSync automates and accelerates data transfer between on-premises NFS storage and S3, supporting scheduled incremental transfers.

**Question 59 — B**
AWS Step Functions is a serverless workflow orchestration service that coordinates multiple AWS services into serverless workflows with visual monitoring.

**Question 60 — C**
Latency-based routing with health checks routes users to the nearest healthy Region. If one Region fails its health check, traffic is automatically routed to the other Region.

**Question 61 — C**
AWS Backup cross-account management with organizational backup policies enforces backup requirements across all accounts and prevents local administrators from modifying centrally managed backups.

**Question 62 — B**
Amazon Aurora automatically scales storage in 10 GB increments up to 128 TB without downtime or performance impact.

**Question 63 — B**
A VPC Gateway Endpoint for DynamoDB allows private subnet resources to access DynamoDB without traversing the internet, keeping traffic within the AWS network.

**Question 64 — C**
Multi-Site Active/Active provides the lowest RTO and RPO (both near-zero) because both sites actively handle traffic, but it has the highest cost due to running full infrastructure in multiple Regions.

**Question 65 — D**
Backup & Restore is the most cost-effective DR strategy, with the highest RTO/RPO (hours). Given the 4-hour RTO and 24-hour RPO requirements, this strategy meets the needs at the lowest cost.
