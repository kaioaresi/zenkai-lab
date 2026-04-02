# Module 07 - End-of-Module Exam Simulation (SAA-C03)

## Cumulative Practice Exam - Modules 01 to 07

**Time Allowed:** 130 minutes
**Number of Questions:** 65
**Passing Score:** 720 out of 1000
**Question Format:** Multiple choice and multiple response

**Coverage:** This exam covers all topics from Modules 01 through 07.

**Instructions:**
- Read each question carefully before selecting your answer
- Some questions ask you to select TWO or THREE correct answers
- There is no penalty for guessing — answer every question
- After completing, check your answers against the Answer Key at the end
- Aim to complete within 130 minutes to simulate real conditions

---

## Questions

**Question 1:**
A financial services company stores sensitive customer data in Amazon S3. The company's compliance team requires that all data at rest must be encrypted using keys that the company fully controls, including the ability to immediately revoke access. Which encryption approach meets this requirement?

A) SSE-S3 with Amazon-managed keys
B) SSE-KMS with AWS managed keys
C) SSE-KMS with customer managed keys (CMKs)
D) Client-side encryption with keys stored in AWS Secrets Manager

---

**Question 2:**
A solutions architect needs to design an architecture where an application running on EC2 instances can decrypt data using AWS KMS. The EC2 instances are in a private subnet with no internet access and no NAT gateway. How should the architect enable KMS access?

A) Create an internet gateway and update the route table
B) Create a VPC endpoint for AWS KMS
C) Deploy a NAT gateway in the public subnet
D) Peer the VPC with the KMS service VPC

---

**Question 3:**
A company is migrating a legacy application to AWS. The application requires a dedicated hardware security module to store and manage cryptographic keys for regulatory compliance. Which AWS service should the solutions architect recommend?

A) AWS KMS with customer managed keys
B) AWS CloudHSM
C) AWS Secrets Manager
D) AWS Certificate Manager

---

**Question 4:**
A company runs a multi-tier web application on AWS. The security team wants to protect the application against SQL injection and cross-site scripting (XSS) attacks. Which combination of services provides the MOST effective protection? (Select TWO)

A) AWS Shield Standard
B) AWS WAF with managed rule groups
C) Amazon GuardDuty
D) AWS WAF with custom rules targeting SQL injection and XSS
E) Amazon Inspector

---

**Question 5:**
A company wants to automatically rotate database credentials every 30 days for an Amazon RDS MySQL instance. The credentials are used by multiple Lambda functions. Which service provides the SIMPLEST solution?

A) AWS Systems Manager Parameter Store with a scheduled Lambda function
B) AWS Secrets Manager with automatic rotation enabled
C) AWS KMS with key rotation enabled
D) AWS Config with a custom rule

---

**Question 6:**
A healthcare company needs to discover and protect personally identifiable information (PII) stored across hundreds of S3 buckets. The solution must classify data and generate alerts when sensitive data is found unprotected. Which AWS service is BEST suited for this requirement?

A) Amazon GuardDuty
B) Amazon Inspector
C) Amazon Macie
D) AWS Config

---

**Question 7:**
A company runs a public-facing web application behind an Application Load Balancer. The security team observed a sudden spike in traffic from IP addresses in countries where the company has no customers. Which AWS service should be used to block traffic from specific geographic locations?

A) Security groups on the ALB
B) Network ACLs on the VPC
C) AWS WAF with a geographic match rule
D) AWS Shield Advanced

---

**Question 8:**
An organization is running workloads across multiple AWS accounts. The security team wants a centralized view of security findings from GuardDuty, Inspector, and Macie across all accounts. Which service provides this capability?

A) AWS CloudTrail
B) AWS Security Hub
C) Amazon Detective
D) AWS Config aggregator

---

**Question 9:**
A company has an Auto Scaling group of EC2 instances running Amazon Linux 2. The security team needs to continuously assess these instances for known software vulnerabilities and unintended network exposure. Which service should be used?

A) Amazon GuardDuty
B) Amazon Macie
C) Amazon Inspector
D) AWS Trusted Advisor

---

**Question 10:**
A solutions architect is designing a multi-account AWS environment. The organization needs to centrally manage AWS WAF rules across all accounts and automatically apply them to new resources. Which service should be used?

A) AWS Security Hub
B) AWS Firewall Manager
C) AWS Config
D) AWS Organizations with SCPs

---

**Question 11:**
A company stores configuration values and non-sensitive application settings that need to be accessed by multiple microservices. The values change infrequently and the company wants the MOST cost-effective storage solution. Which service should the architect recommend?

A) AWS Secrets Manager
B) AWS Systems Manager Parameter Store (Standard tier)
C) Amazon DynamoDB
D) AWS KMS

---

**Question 12:**
A security team detected a potential security incident involving unauthorized API calls in their AWS account. They need to investigate the sequence of events, including which resources were accessed and the relationships between findings. Which AWS service is BEST suited for this investigation?

A) Amazon GuardDuty
B) AWS CloudTrail
C) Amazon Detective
D) AWS Security Hub

---

**Question 13:**
A company wants to ensure that all S3 buckets across their AWS account have server-side encryption enabled. If a bucket is found without encryption, it should be automatically remediated. Which service combination achieves this?

A) AWS Security Hub with automated actions
B) AWS Config with a managed rule and auto-remediation
C) Amazon Macie with automated encryption
D) AWS GuardDuty with response actions

---

**Question 14:**
A company needs to manage SSL/TLS certificates for their public-facing web applications running behind an Application Load Balancer. The certificates must be automatically renewed. Which AWS service should be used?

A) AWS KMS
B) AWS CloudHSM
C) AWS Certificate Manager (ACM)
D) AWS Secrets Manager

---

**Question 15:**
A company has an S3 bucket that stores audit logs. The compliance team requires that the KMS key used to encrypt this bucket cannot be deleted for at least 30 days after a deletion request. How should this be configured?

A) Enable MFA delete on the S3 bucket
B) Configure the KMS key with a 30-day waiting period before deletion
C) Create an S3 Object Lock with a 30-day retention period
D) Use an IAM policy to deny KMS key deletion

---

**Question 16:**
A company is running a three-tier web application. The web tier is in a public subnet and the database tier is in a private subnet. The solutions architect needs to ensure that only the application tier can communicate with the database tier on port 3306. Which is the MOST secure approach?

A) Configure a network ACL on the database subnet to allow port 3306 from the application subnet CIDR
B) Configure the database security group to allow port 3306 from the application tier security group
C) Use AWS PrivateLink to connect the application tier to the database
D) Place both tiers in the same subnet and use iptables

---

**Question 17:**
A company needs to deploy a highly available web application across two Availability Zones. The application must handle SSL termination and route traffic based on URL paths. Which architecture should the solutions architect recommend?

A) A Network Load Balancer with SSL passthrough
B) An Application Load Balancer with an ACM certificate and path-based routing rules
C) Two Classic Load Balancers, one per AZ
D) Amazon CloudFront with an origin group pointing to EC2 instances directly

---

**Question 18:**
A company is storing objects in an S3 bucket that must be retained for 7 years for regulatory compliance. No user, including the root account, should be able to delete the objects during this period. Which feature should the architect use?

A) S3 Versioning with MFA Delete
B) S3 Object Lock in Compliance mode
C) S3 Object Lock in Governance mode
D) S3 Lifecycle policies with transition to Glacier

---

**Question 19:**
A solutions architect needs to design a VPC that allows EC2 instances in a private subnet to download software updates from the internet but prevents inbound connections from the internet. Which solution should be implemented?

A) Attach an internet gateway and update the private subnet route table
B) Deploy a NAT gateway in a public subnet and update the private subnet route table
C) Create a VPC endpoint for the software repository
D) Configure a bastion host in the public subnet

---

**Question 20:**
A company is migrating an on-premises Oracle database to Amazon RDS for Oracle. The database contains 10 TB of data and the company can tolerate a maximum of 4 hours of downtime. Which migration strategy should the architect recommend?

A) Use AWS DMS with full load migration during the maintenance window
B) Use AWS DMS with full load and CDC (Change Data Capture) to minimize downtime
C) Export the database to S3 and import it into RDS
D) Use AWS Snowball to transfer the data and then set up replication

---

**Question 21:**
A company has an application that reads and writes data to an Amazon DynamoDB table. The application needs to cache frequently accessed items to reduce read latency and cost. Which service should the architect recommend?

A) Amazon ElastiCache for Redis
B) DynamoDB Accelerator (DAX)
C) Amazon CloudFront
D) Amazon ElastiCache for Memcached

---

**Question 22:**
An e-commerce company needs to store user session data that must be accessible across multiple EC2 instances. The session data has a TTL of 24 hours. Which storage solution is MOST appropriate?

A) Amazon S3 with lifecycle policies
B) Amazon EBS volumes shared across instances
C) Amazon ElastiCache for Redis with TTL support
D) Instance store volumes

---

**Question 23:**
A company runs a production workload on a fleet of EC2 instances behind an Application Load Balancer. The workload experiences predictable traffic spikes every weekday between 8 AM and 6 PM. Which Auto Scaling strategy is MOST cost-effective?

A) Simple scaling with CloudWatch CPU alarms
B) Target tracking scaling based on average CPU utilization
C) Scheduled scaling to increase capacity before 8 AM and decrease after 6 PM
D) Manual scaling each morning by the operations team

---

**Question 24:**
A media company needs to transcode video files uploaded to S3. Each transcoding job takes 15-30 minutes and the workload is unpredictable. The company wants to minimize costs. Which compute solution is MOST cost-effective?

A) On-Demand EC2 instances in an Auto Scaling group
B) Reserved EC2 instances with scheduled scaling
C) AWS Lambda functions triggered by S3 events
D) EC2 Spot instances in an Auto Scaling group with On-Demand base capacity

---

**Question 25:**
A company is using Amazon RDS Multi-AZ for a production database. During a planned maintenance window, the primary instance needs to be patched. What happens to the database availability during this process?

A) The database becomes unavailable for the duration of the maintenance
B) AWS performs the maintenance on the standby first, then fails over to the standby, then patches the old primary
C) AWS creates a new instance, patches it, and switches DNS
D) The maintenance is deferred until the next window if there is active traffic

---

**Question 26:**
A startup wants to deploy a containerized microservices application. The team has limited operational capacity and does not want to manage the underlying infrastructure. Which AWS service should the architect recommend?

A) Amazon ECS on EC2 instances
B) Amazon EKS on EC2 instances
C) AWS Fargate with Amazon ECS
D) EC2 instances with Docker installed manually

---

**Question 27:**
A company has a VPC in us-east-1 and a VPC in eu-west-1. Applications in both VPCs need to communicate privately. Which solution provides a private, low-latency connection between the two VPCs?

A) VPC Peering
B) AWS Site-to-Site VPN
C) AWS Transit Gateway with inter-Region peering
D) Internet gateway with public IP addresses

---

**Question 28:**
A company wants to use Amazon S3 to host a static website. The website should be accessible only through Amazon CloudFront for performance and security. Which configuration ensures that users cannot access the S3 bucket directly?

A) Enable S3 Block Public Access and use a CloudFront Origin Access Control (OAC)
B) Configure a bucket policy that allows all public access
C) Use S3 Transfer Acceleration
D) Configure CORS on the S3 bucket

---

**Question 29:**
A solutions architect needs to design a database solution for an application that requires microsecond read latency, stores key-value data, and handles millions of requests per second. Which database service is BEST suited?

A) Amazon RDS for MySQL with read replicas
B) Amazon Aurora Serverless
C) Amazon DynamoDB with DAX
D) Amazon Redshift

---

**Question 30:**
A company runs a batch processing workload every night that processes log files from S3. The workload requires 32 vCPUs and 256 GB of memory and runs for approximately 3 hours. The company wants to minimize costs. Which solution should the architect recommend?

A) A single On-Demand EC2 instance (r5.8xlarge)
B) Spot instances with checkpointing for fault tolerance
C) Reserved Instances with 1-year commitment
D) AWS Lambda functions processing files in parallel

---

**Question 31:**
A company needs to connect their on-premises data center to AWS. The connection must provide consistent network performance with at least 1 Gbps of bandwidth. The connection will be used for 2+ years. Which solution provides the MOST cost-effective dedicated connection?

A) AWS Site-to-Site VPN
B) AWS Direct Connect with a 1 Gbps dedicated connection
C) Multiple Site-to-Site VPN connections with load balancing
D) AWS Direct Connect with a hosted connection

---

**Question 32:**
A company has an application that generates large CSV reports and stores them in S3. Users download these reports infrequently — about once per quarter. The company wants to minimize storage costs while keeping the files available within 12 hours when requested. Which storage class should be used?

A) S3 Standard
B) S3 Standard-IA
C) S3 Glacier Flexible Retrieval
D) S3 Glacier Deep Archive

---

**Question 33:**
A development team is building a serverless application that uses API Gateway and Lambda. The Lambda function needs to access an RDS database in a private subnet. How should the architect configure connectivity?

A) Deploy the Lambda function in the same VPC and private subnet, and ensure a NAT gateway is available for internet-dependent operations
B) Configure the RDS instance with public accessibility
C) Use API Gateway to proxy requests to the RDS database
D) Create a VPN connection between Lambda and the VPC

---

**Question 34:**
A company is designing a disaster recovery plan with an RTO of 1 hour and RPO of 15 minutes. The primary application runs in us-east-1. Which DR strategy meets these requirements at the LOWEST cost?

A) Multi-site active-active across two Regions
B) Warm standby in us-west-2
C) Pilot light in us-west-2
D) Backup and restore from S3 cross-Region replication

---

**Question 35:**
A company stores sensitive documents in S3. The security team wants to be notified immediately when an S3 bucket policy is changed to allow public access. Which solution provides real-time notification?

A) Amazon Macie scanning for public buckets
B) AWS Config rule with an SNS notification
C) AWS Trusted Advisor with email notifications
D) S3 server access logging analysis

---

**Question 36:**
A company needs to run a stateful application that requires persistent block storage. The storage must survive instance termination and support up to 64,000 IOPS. Which storage solution should the architect recommend?

A) Instance store volumes
B) Amazon EBS io2 Block Express volume
C) Amazon EFS
D) Amazon S3

---

**Question 37:**
A company wants to implement a caching strategy for their REST API. The API responses change infrequently and are the same for all users requesting the same resource. Which caching solution adds the LEAST operational overhead?

A) Amazon ElastiCache for Redis cluster
B) API Gateway caching
C) CloudFront with API Gateway as origin
D) Application-level caching on EC2 instances

---

**Question 38:**
A company is designing a data lake on Amazon S3. Multiple analytics teams need to query the data using standard SQL without loading it into a database. Which service allows querying S3 data directly with SQL?

A) Amazon RDS
B) Amazon Redshift Spectrum
C) Amazon Athena
D) Amazon EMR

---

**Question 39:**
A solutions architect is designing a system to process real-time clickstream data from a popular website. The system must handle bursts of up to 100,000 records per second and allow multiple consumers to read the data independently. Which service should be used for data ingestion?

A) Amazon SQS
B) Amazon SNS
C) Amazon Kinesis Data Streams
D) AWS IoT Core

---

**Question 40:**
A company uses Amazon Aurora MySQL as their primary database. The database handles a read-heavy workload. The solutions architect needs to improve read performance without modifying the application code significantly. Which approach should be recommended?

A) Enable Aurora Auto Scaling for read replicas with a reader endpoint
B) Migrate to DynamoDB
C) Deploy ElastiCache and modify the application to check cache first
D) Enable Multi-AZ on Aurora

---

**Question 41:**
A company is implementing defense-in-depth for their web application. Which combination represents layers of security from the edge to the data tier? (Select THREE)

A) AWS WAF at CloudFront for application-layer protection
B) Security groups on EC2 instances for instance-level access control
C) S3 bucket policies for data access control
D) Route 53 health checks for availability monitoring
E) AWS Budgets for cost management

---

**Question 42:**
A company needs to grant temporary access to a third-party auditor to review resources in their AWS account. The access should expire after 24 hours and should follow the principle of least privilege. Which approach is MOST secure?

A) Create a new IAM user with a console password and delete it after 24 hours
B) Create an IAM role with the necessary permissions and provide temporary credentials via STS AssumeRole with a session duration
C) Share the root account credentials for 24 hours
D) Create an IAM user with an access key and revoke it after 24 hours

---

**Question 43:**
A company operates a popular e-commerce site that experiences a DDoS attack targeting the DNS layer and the application layer. Which combination of services provides protection against BOTH types of attacks? (Select TWO)

A) AWS Shield Standard for network/transport layer protection
B) AWS WAF for application-layer attack mitigation
C) Amazon Inspector for vulnerability scanning
D) AWS Secrets Manager for credential rotation
E) Amazon Macie for data classification

---

**Question 44:**
A company has an application running on EC2 instances that needs to securely retrieve database credentials at startup. The credentials must be encrypted at rest and automatically rotated every 60 days. Which solution BEST meets these requirements?

A) Store credentials in an environment variable on the EC2 instance
B) Store credentials in AWS Systems Manager Parameter Store (SecureString)
C) Store credentials in AWS Secrets Manager with automatic rotation configured
D) Store credentials in an encrypted S3 object

---

**Question 45:**
A solutions architect needs to ensure that only encrypted EBS volumes are created in their AWS account. Which approach provides a preventive control?

A) AWS Config rule that detects unencrypted EBS volumes
B) Enable EBS encryption by default in the account settings
C) CloudWatch alarm when unencrypted volumes are created
D) GuardDuty finding for unencrypted volumes

---

**Question 46:**
A company is hosting a web application behind an ALB. They want to ensure that the connection between the client and ALB uses HTTPS, and that the connection between the ALB and EC2 instances also uses HTTPS (end-to-end encryption). Which steps are required? (Select TWO)

A) Install an ACM certificate on the ALB HTTPS listener
B) Install SSL certificates on the EC2 instances and configure the ALB target group to use HTTPS
C) Configure the ALB security group to allow only port 443
D) Enable S3 server-side encryption
E) Configure AWS WAF to enforce HTTPS

---

**Question 47:**
A company wants to detect unusual API activity in their AWS account, such as EC2 instances being launched in unusual Regions or cryptocurrency mining attempts. Which service provides this capability with NO manual setup of rules?

A) AWS CloudTrail
B) Amazon GuardDuty
C) AWS Config
D) AWS Security Hub

---

**Question 48:**
A company stores application secrets in SSM Parameter Store as SecureString parameters. A new security policy requires that all secrets must support automatic rotation and versioning with staging labels. What should the architect recommend?

A) Keep using SSM Parameter Store and implement rotation with Lambda
B) Migrate secrets to AWS Secrets Manager which natively supports rotation and staging labels
C) Store secrets in an encrypted DynamoDB table
D) Use AWS KMS directly to manage the secrets

---

**Question 49:**
A company is running a workload that requires exactly 10,000 IOPS with consistent performance for an Oracle database on EC2. Which EBS volume type should the architect choose?

A) gp3 with provisioned IOPS set to 10,000
B) io2 with provisioned IOPS set to 10,000
C) st1 (Throughput Optimized HDD)
D) gp2 with 3,334 GB to achieve baseline IOPS

---

**Question 50:**
A company has a VPC with both public and private subnets. An EC2 instance in the private subnet needs to access an S3 bucket without traversing the internet. Which solution should the architect implement?

A) NAT gateway in the public subnet
B) S3 Gateway VPC endpoint
C) Internet gateway with appropriate route table entries
D) AWS PrivateLink for S3

---

**Question 51:**
A company is implementing a microservices architecture using Amazon ECS. Each microservice needs its own isolated set of environment variables and secrets. The solutions architect wants to manage these secrets centrally. Which approach is recommended?

A) Embed secrets in the Docker image
B) Use ECS task definition environment variables in plaintext
C) Reference AWS Secrets Manager secrets in the ECS task definition
D) Store secrets in an S3 bucket and download them at container startup

---

**Question 52:**
A company has a globally distributed user base and wants to route users to the nearest healthy application endpoint. The application is deployed in three AWS Regions. Which Route 53 routing policy should be used?

A) Simple routing
B) Weighted routing
C) Latency-based routing
D) Failover routing

---

**Question 53:**
A company is using AWS Organizations with multiple accounts. The security team wants to ensure that no one in any member account can disable CloudTrail logging. Which approach provides the STRONGEST enforcement?

A) IAM policies in each account denying CloudTrail changes
B) Service Control Policy (SCP) that denies CloudTrail StopLogging and DeleteTrail actions
C) AWS Config rule to detect disabled CloudTrail
D) CloudWatch alarm on CloudTrail status changes

---

**Question 54:**
A company's application stores user uploads in S3. The compliance team requires that all objects uploaded must be scanned for malware before being made available to users. Which architecture approach should the architect design?

A) Enable Amazon Macie on the S3 bucket
B) Trigger a Lambda function on S3 upload that invokes a third-party malware scanning API, and move clean files to a separate bucket
C) Use AWS WAF to scan uploaded files
D) Enable GuardDuty S3 protection

---

**Question 55:**
A company is planning a multi-Region deployment for a critical application. The database must support writes in multiple Regions simultaneously. Which database solution supports this requirement?

A) Amazon RDS Multi-AZ
B) Amazon Aurora Global Database with write forwarding
C) Amazon DynamoDB Global Tables
D) Amazon RDS with cross-Region read replicas

---

**Question 56:**
A company needs to store 500 TB of archival data that may need to be accessed once or twice per year. When accessed, the data must be available within 12 hours. Which is the MOST cost-effective storage solution?

A) Amazon S3 Standard
B) Amazon S3 Glacier Flexible Retrieval
C) Amazon S3 Glacier Deep Archive
D) Amazon EFS with Infrequent Access

---

**Question 57:**
A financial company must ensure that all API calls made to their AWS account are logged and the log files cannot be tampered with. Which combination of features provides this assurance? (Select TWO)

A) Enable CloudTrail with log file integrity validation
B) Store CloudTrail logs in an S3 bucket with Object Lock (Compliance mode)
C) Enable VPC Flow Logs
D) Enable S3 server access logging
E) Enable CloudWatch detailed monitoring

---

**Question 58:**
A company needs to restrict IAM users from launching EC2 instances larger than t3.medium in their development account. Which approach should the architect implement?

A) AWS Config rule to detect non-compliant instances
B) IAM policy with a condition key restricting instance types
C) Security group rules limiting instance sizes
D) AWS Budgets alert for large instance usage

---

**Question 59:**
A company has a stateless web application running on EC2 instances in an Auto Scaling group. The application uses sticky sessions on the ALB, which is causing uneven load distribution. How should the architect resolve this while maintaining session state?

A) Increase the stickiness duration
B) Disable sticky sessions and store session state in Amazon ElastiCache for Redis
C) Use a Network Load Balancer instead
D) Increase the number of instances in the Auto Scaling group

---

**Question 60:**
A company is deploying an application that requires an Amazon RDS PostgreSQL database. The application needs to read from the database with sub-millisecond latency for frequently accessed queries. Which caching solution integrates MOST seamlessly with RDS?

A) Amazon DynamoDB Accelerator (DAX)
B) Amazon ElastiCache for Redis
C) Amazon CloudFront
D) Application-level caching on EC2

---

**Question 61:**
A company needs to set up AWS WAF to protect resources across multiple accounts in their AWS Organization. The rules should be applied automatically to any new ALBs or CloudFront distributions created in any account. Which service simplifies this management?

A) AWS Security Hub
B) AWS Firewall Manager
C) AWS Config
D) AWS CloudFormation StackSets

---

**Question 62:**
A company wants to encrypt all data stored in Amazon S3 and Amazon EBS using a single customer managed KMS key. The key policy must allow key usage only by specific IAM roles. Which KMS feature allows the architect to control who can use the key for cryptographic operations?

A) Key grants
B) Key policy with kms:Encrypt and kms:Decrypt permissions for specific roles
C) IAM policy attached to the roles
D) KMS key rotation

---

**Question 63:**
A company needs to detect when an EC2 security group is modified to allow unrestricted SSH access (0.0.0.0/0 on port 22). The detection must happen within minutes and trigger an automatic remediation. Which solution meets this requirement?

A) AWS Trusted Advisor check with email notification
B) AWS Config rule (restricted-ssh) with automatic remediation via SSM Automation
C) CloudTrail log analysis with manual review
D) Amazon Inspector network assessment

---

**Question 64:**
A company stores customer credit card data and must comply with PCI DSS. They want to encrypt the data with keys that are FIPS 140-2 Level 3 validated. Which AWS service meets this specific requirement?

A) AWS KMS (FIPS 140-2 Level 2)
B) AWS CloudHSM (FIPS 140-2 Level 3)
C) SSE-S3 encryption
D) AWS Certificate Manager

---

**Question 65:**
A company is building a security monitoring solution. They need to aggregate findings from GuardDuty, Inspector, and Macie, correlate them with AWS Config compliance data, and provide a unified compliance score. Which architecture is MOST appropriate?

A) Build a custom Lambda function to aggregate data from each service
B) Enable AWS Security Hub with all integrations and use the security score dashboard
C) Use Amazon Detective for all aggregation
D) Create CloudWatch dashboards pulling metrics from each service

---

## Answer Key

**Question 1: C**
SSE-KMS with customer managed keys (CMKs) allows the company to control the key policy, enable/disable the key, and revoke access immediately. SSE-S3 keys are fully managed by AWS. Client-side encryption works but Secrets Manager isn't the typical key storage for S3 encryption.

**Question 2: B**
A VPC interface endpoint for KMS allows EC2 instances in a private subnet to access KMS without internet connectivity. The endpoint creates an ENI in the subnet with a private IP address that routes traffic privately to the KMS service.

**Question 3: B**
AWS CloudHSM provides dedicated hardware security modules that the customer fully controls. This meets regulatory requirements for dedicated HSM hardware. KMS uses shared infrastructure (though keys are isolated), Secrets Manager stores secrets but isn't an HSM, and ACM manages certificates.

**Question 4: B, D**
AWS WAF with managed rule groups provides pre-built protection against common attacks including SQLi and XSS. Custom WAF rules can be added for application-specific patterns. Shield Standard provides DDoS protection at the network layer, not application-layer attack filtering. GuardDuty detects threats but doesn't block them. Inspector scans for vulnerabilities, not active attacks.

**Question 5: B**
AWS Secrets Manager natively supports automatic rotation of RDS credentials with built-in Lambda rotation functions. SSM Parameter Store requires building a custom rotation solution. KMS key rotation is for encryption keys, not database credentials.

**Question 6: C**
Amazon Macie is specifically designed to discover, classify, and protect sensitive data (including PII) in S3. It uses machine learning and pattern matching to identify sensitive data types. GuardDuty detects threats, Inspector scans for vulnerabilities, and Config tracks resource configurations.

**Question 7: C**
AWS WAF geographic match rules allow blocking or allowing traffic based on the country of origin. Security groups and NACLs don't support geographic filtering. Shield Advanced protects against DDoS but doesn't provide geographic blocking.

**Question 8: B**
AWS Security Hub provides a centralized dashboard that aggregates and prioritizes security findings from GuardDuty, Inspector, Macie, and other AWS services across multiple accounts. Detective investigates findings but doesn't aggregate them the same way. Config aggregator tracks configuration compliance, not security findings.

**Question 9: C**
Amazon Inspector continuously assesses EC2 instances for software vulnerabilities (CVEs) and unintended network exposure. GuardDuty detects threats and anomalies. Macie focuses on S3 data classification. Trusted Advisor provides broad recommendations, not detailed vulnerability assessments.

**Question 10: B**
AWS Firewall Manager centrally manages WAF rules, Shield Advanced protections, and security groups across multiple accounts in an AWS Organization. It automatically applies rules to new resources. Security Hub aggregates findings but doesn't manage WAF rules. SCPs restrict API calls but don't manage WAF configurations.

**Question 11: B**
SSM Parameter Store Standard tier is free for storing configuration values and supports up to 10,000 parameters. Secrets Manager charges per secret per month plus per API call, making it more expensive for non-sensitive configuration. DynamoDB adds unnecessary complexity for simple key-value config.

**Question 12: C**
Amazon Detective automatically collects and analyzes data from CloudTrail, VPC Flow Logs, and GuardDuty findings to create visualizations showing resource relationships and the timeline of events during a security investigation. GuardDuty detects threats, CloudTrail logs API calls, and Security Hub aggregates findings, but Detective is purpose-built for investigation.

**Question 13: B**
AWS Config managed rules (such as s3-bucket-server-side-encryption-enabled) can detect non-compliant S3 buckets and trigger automatic remediation using SSM Automation documents to enable encryption. This is a detective and corrective control combination.

**Question 14: C**
AWS Certificate Manager (ACM) provides free public SSL/TLS certificates that can be attached to ALBs, CloudFront distributions, and API Gateway. ACM automatically handles certificate renewal before expiration.

**Question 15: B**
AWS KMS keys have a configurable waiting period (7-30 days) before deletion. This ensures that keys cannot be immediately deleted, providing a safety window to cancel the deletion if needed. MFA delete on S3 protects objects, not KMS keys.

**Question 16: B**
Referencing the application tier's security group in the database security group's inbound rules is the most secure approach. It allows only instances that are members of the application security group to connect on port 3306, regardless of IP changes. NACL-based filtering using CIDR is less precise.

**Question 17: B**
An ALB supports HTTPS termination with ACM certificates and path-based routing, making it ideal for this use case. NLB operates at Layer 4 and doesn't natively support path-based routing. Classic Load Balancers are legacy.

**Question 18: B**
S3 Object Lock in Compliance mode prevents any user, including the root account, from deleting objects during the retention period. Governance mode can be overridden by users with special permissions. MFA Delete adds protection but can still be bypassed by the root account.

**Question 19: B**
A NAT gateway in a public subnet allows instances in private subnets to initiate outbound internet connections (for updates) while preventing inbound connections from the internet. An internet gateway alone would require public IPs. A VPC endpoint only works for specific AWS services.

**Question 20: B**
AWS DMS with full load and CDC allows the initial data migration to occur while the source database remains active. CDC captures ongoing changes during migration, minimizing cutover downtime to minutes rather than hours. Full load alone requires the source to be quiesced.

**Question 21: B**
DynamoDB Accelerator (DAX) is a fully managed, in-memory cache specifically designed for DynamoDB. It's API-compatible, requiring minimal code changes. ElastiCache works but requires application-level caching logic modifications.

**Question 22: C**
ElastiCache for Redis supports TTL on keys, making it ideal for session data with expiration. Redis also supports data persistence and replication. EBS cannot be shared across instances (without EBS Multi-Attach which is limited). S3 has higher latency for session data access patterns.

**Question 23: C**
Scheduled scaling is most cost-effective for predictable traffic patterns because instances are ready before the traffic spike begins. Target tracking reacts to metrics which introduces lag. Simple scaling also reacts rather than anticipates.

**Question 24: D**
EC2 Spot instances provide up to 90% savings over On-Demand pricing. For batch transcoding jobs that can handle interruptions (with checkpointing), Spot is ideal. Lambda has a 15-minute timeout limit, which is too short for 15-30 minute jobs. The On-Demand base capacity ensures minimum processing availability.

**Question 25: B**
In RDS Multi-AZ deployments, AWS patches the standby first, then performs a failover to make the standby the new primary, then patches the old primary (now standby). This minimizes downtime to the failover duration (typically 60-120 seconds).

**Question 26: C**
AWS Fargate is a serverless compute engine for containers that eliminates the need to manage underlying EC2 instances. Combined with ECS, it provides a fully managed container orchestration platform. ECS/EKS on EC2 still requires managing the EC2 instances.

**Question 27: A**
VPC Peering supports inter-Region peering with private, encrypted connectivity over the AWS backbone network. It provides low latency and high bandwidth. Transit Gateway with inter-Region peering is also valid but adds complexity and cost for just two VPCs. VPN goes over the internet.

**Question 28: A**
CloudFront Origin Access Control (OAC) restricts S3 access to only CloudFront. Combined with S3 Block Public Access, this ensures users must go through CloudFront. OAC is the recommended replacement for the older Origin Access Identity (OAI).

**Question 29: C**
DynamoDB with DAX provides microsecond read latency for hot data. DynamoDB handles millions of requests per second with consistent performance. DAX adds an in-memory caching layer for the most frequently accessed items. RDS and Redshift are relational and not optimized for key-value access patterns at this scale.

**Question 30: B**
Spot instances with checkpointing offer the lowest cost for batch processing that can handle interruptions. The 3-hour nightly job can be restarted from a checkpoint if interrupted. Reserved Instances are cost-effective for continuous workloads, not 3-hour nightly batches. Lambda has a 15-minute timeout.

**Question 31: B**
AWS Direct Connect with a 1 Gbps dedicated connection provides consistent network performance with dedicated bandwidth. For a 2+ year commitment, Direct Connect pricing is more economical than multiple VPN connections. VPN goes over the internet and doesn't guarantee consistent performance.

**Question 32: C**
S3 Glacier Flexible Retrieval offers very low storage costs and provides retrieval within 3-12 hours (expedited retrieval within 1-5 minutes). This meets the 12-hour retrieval requirement at lower cost than Standard-IA. Deep Archive takes 12-48 hours for standard retrieval, which might not meet the 12-hour SLA reliably.

**Question 33: A**
Lambda functions can be deployed inside a VPC to access private resources like RDS. However, when placed in a VPC, Lambda loses internet access, so a NAT gateway is needed for any internet-dependent operations (external APIs, etc.). Making RDS publicly accessible is a security risk.

**Question 34: B**
Warm standby keeps a scaled-down version of the production environment running in another Region, providing an RTO of minutes to an hour. Pilot light has a longer RTO (typically hours) because resources need to be scaled up. Backup and restore has the longest RTO. Multi-site active-active meets requirements but is the most expensive.

**Question 35: B**
AWS Config can detect S3 bucket policy changes in near real-time using the s3-bucket-public-read-prohibited and s3-bucket-public-write-prohibited managed rules. When non-compliance is detected, Config can trigger an SNS notification. Trusted Advisor checks are not real-time.

**Question 36: B**
Amazon EBS io2 Block Express volumes support up to 256,000 IOPS and survive instance termination (unlike instance store). They are designed for I/O-intensive workloads requiring consistent high IOPS performance. Instance store doesn't survive instance termination.

**Question 37: B**
API Gateway built-in caching requires minimal configuration — just enable caching on the API stage and set TTL. It requires no additional infrastructure to manage. CloudFront caching is also low overhead but adds complexity for API-specific caching. ElastiCache requires provisioning and managing a cluster.

**Question 38: C**
Amazon Athena is a serverless query service that allows running SQL queries directly against data stored in S3. It requires no data loading or infrastructure management. Redshift Spectrum also queries S3 but requires a Redshift cluster. EMR requires cluster management.

**Question 39: C**
Amazon Kinesis Data Streams handles real-time streaming data ingestion with the ability to process hundreds of thousands of records per second. Multiple consumers can read from the same stream independently using enhanced fan-out. SQS doesn't support multiple independent consumers reading the same message, and SNS pushes messages rather than allowing consumer pull.

**Question 40: A**
Aurora Auto Scaling for read replicas dynamically adds or removes read replicas based on workload. The Aurora reader endpoint automatically distributes connections across available replicas, requiring minimal application changes. Multi-AZ improves availability but doesn't improve read performance.

**Question 41: A, B, C**
Defense-in-depth means implementing security at every layer. WAF at CloudFront protects the edge/application layer. Security groups protect the compute layer. S3 bucket policies protect the data layer. Route 53 health checks and Budgets are not security controls.

**Question 42: B**
An IAM role with STS AssumeRole provides temporary credentials with a defined session duration. This follows the principle of least privilege and automatically expires. Creating IAM users requires manual cleanup and poses a risk of forgotten credentials.

**Question 43: A, B**
AWS Shield Standard provides automatic protection against DDoS attacks at the network and transport layers (Layer 3/4). AWS WAF provides application-layer (Layer 7) protection against attacks like HTTP floods and bot traffic. Together they address both DNS-layer and application-layer attacks.

**Question 44: C**
AWS Secrets Manager provides encryption at rest via KMS, automatic rotation with built-in Lambda functions for supported databases (including RDS), and native integration with many AWS services. SSM Parameter Store SecureString provides encryption but requires custom rotation implementation.

**Question 45: B**
Enabling EBS encryption by default in account settings is a preventive control — all new EBS volumes will be encrypted automatically. AWS Config is a detective control (detects after creation). CloudWatch alarms are reactive. This is a best practice for ensuring compliance at the account level.

**Question 46: A, B**
For end-to-end encryption: (1) An ACM certificate on the ALB handles client-to-ALB HTTPS, and (2) SSL certificates on the EC2 instances with the ALB target group configured for HTTPS handles ALB-to-instance encryption. Security groups control access but don't enforce encryption.

**Question 47: B**
Amazon GuardDuty uses machine learning, anomaly detection, and threat intelligence to detect unusual API activity, cryptocurrency mining, unauthorized access, and other threats. It requires no manual rule creation — just enable it. CloudTrail logs events but doesn't analyze them. Config tracks resource configurations.

**Question 48: B**
AWS Secrets Manager natively supports automatic rotation with staging labels (AWSCURRENT, AWSPENDING, AWSPREVIOUS) for safe rotation. SSM Parameter Store requires custom Lambda functions for rotation and doesn't support staging labels natively.

**Question 49: B**
io2 volumes provide guaranteed provisioned IOPS with 99.999% durability. For workloads requiring exact IOPS guarantees (like Oracle databases), io2 is the recommended choice. gp3 also supports provisioned IOPS up to 16,000 and would work, but io2 provides higher durability and is the standard recommendation for critical database workloads requiring guaranteed IOPS.

**Question 50: B**
An S3 Gateway VPC endpoint allows traffic from private subnets to S3 without traversing the internet or requiring a NAT gateway. Gateway endpoints are free and provide a route-table-based path to S3. PrivateLink (Interface endpoint) for S3 also works but has hourly charges.

**Question 51: C**
ECS task definitions can reference Secrets Manager secrets, which are securely injected as environment variables at container startup. This provides central management, encryption, rotation, and fine-grained access control. Embedding secrets in Docker images is a security anti-pattern.

**Question 52: C**
Latency-based routing directs users to the Region with the lowest latency from their location. This is ideal for globally distributed applications deployed in multiple Regions. Geolocation routing uses the user's geographic location, which may not always correspond to the lowest latency.

**Question 53: B**
Service Control Policies (SCPs) in AWS Organizations provide a guardrail that cannot be overridden by any IAM policy in the member account. An SCP denying CloudTrail modifications prevents even administrators from disabling logging. IAM policies can be changed by administrators, and Config/CloudWatch are detective, not preventive.

**Question 54: B**
Triggering a Lambda function on S3 upload to perform malware scanning is a common architectural pattern. Clean files are moved to a separate "clean" bucket, and infected files are quarantined. Macie discovers sensitive data, not malware. GuardDuty S3 protection detects suspicious access patterns, not malware in files.

**Question 55: C**
DynamoDB Global Tables support multi-Region, multi-active writes with automatic replication. Each Region can accept writes independently. Aurora Global Database supports write forwarding, but writes are still processed by the primary Region. RDS Multi-AZ and cross-Region read replicas don't support multi-Region writes.

**Question 56: C**
S3 Glacier Deep Archive is the lowest-cost storage class and provides retrieval within 12 hours (standard retrieval) or 48 hours. For data accessed once or twice per year with a 12-hour retrieval requirement, Deep Archive provides the most cost-effective solution.

**Question 57: A, B**
CloudTrail log file integrity validation creates a digest file that can be used to verify that log files haven't been tampered with. Storing the logs in an S3 bucket with Object Lock in Compliance mode prevents any user from deleting or modifying the log files during the retention period. Together they ensure logs are complete and tamper-proof.

**Question 58: B**
An IAM policy with a condition key (ec2:InstanceType) can restrict which instance types users are allowed to launch. This is a preventive control that blocks the API call before the instance is created. Config rules are detective controls that detect after the fact.

**Question 59: B**
Disabling sticky sessions and externalizing session state to ElastiCache for Redis allows the ALB to distribute requests evenly across all instances. Any instance can serve any user because session data is centrally stored. This improves load distribution and availability.

**Question 60: B**
Amazon ElastiCache for Redis provides sub-millisecond read latency and integrates well with RDS databases for caching query results. DAX is exclusively for DynamoDB and cannot be used with RDS. CloudFront is for edge caching of HTTP responses, not database queries.

**Question 61: B**
AWS Firewall Manager centrally manages WAF rules across all accounts in an AWS Organization and automatically applies them to new resources (ALBs, CloudFront distributions, API Gateway). This eliminates the need to manually configure WAF in each account.

**Question 62: B**
KMS key policies are the primary mechanism for controlling access to KMS keys. By specifying which IAM roles can perform kms:Encrypt and kms:Decrypt operations in the key policy, the architect controls who can use the key for cryptographic operations. Key grants provide delegated access but the key policy is the primary control.

**Question 63: B**
AWS Config with the restricted-ssh managed rule detects security groups that allow unrestricted SSH access. Auto-remediation via SSM Automation can automatically remove the offending rule. Config evaluates changes in near real-time. Trusted Advisor checks are not real-time and don't support automatic remediation.

**Question 64: B**
AWS CloudHSM provides FIPS 140-2 Level 3 validated hardware security modules. AWS KMS is FIPS 140-2 Level 2 validated (Level 3 in some aspects). For strict PCI DSS compliance requiring Level 3 validation, CloudHSM is the correct choice.

**Question 65: B**
AWS Security Hub aggregates findings from multiple AWS security services (GuardDuty, Inspector, Macie, Config, and more), provides a unified dashboard, calculates a security score based on CIS benchmarks and AWS best practices, and supports automated response actions. Detective is for investigation, not aggregation and scoring.
