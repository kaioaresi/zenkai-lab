# Module 13 - Final Practice Exam (SAA-C03)

## AWS Solutions Architect Associate - Full Exam Simulation

**Time Allowed:** 130 minutes
**Number of Questions:** 65
**Passing Score:** 720 out of 1000
**Question Format:** Multiple choice (single answer) and multiple response (select TWO)

This practice exam simulates the real SAA-C03 exam experience. The questions are distributed across the four domains according to the official exam weights:

| Domain | Weight | Questions |
|--------|--------|-----------|
| Domain 1: Design Secure Architectures | 30% | ~20 |
| Domain 2: Design Resilient Architectures | 26% | ~17 |
| Domain 3: Design High-Performance Architectures | 24% | ~15 |
| Domain 4: Design Cost-Optimized Architectures | 20% | ~13 |

**Instructions:**
- Read each question carefully before selecting your answer.
- Some questions ask you to select TWO correct answers.
- There is no penalty for guessing — answer every question.
- After completing all 65 questions, check your answers against the Answer Key at the end.
- Aim to complete the exam within 130 minutes to simulate real conditions.

---

## Questions

---

### Question 1 [Domain 1]

A company is migrating its on-premises application to AWS. The application stores sensitive customer data including personally identifiable information (PII). The security team requires that all data at rest be encrypted using keys managed by the company, and that the company retains full control over key rotation schedules. The team also needs the ability to audit key usage.

Which solution meets these requirements?

A) Use Amazon S3 with SSE-S3 encryption and enable default encryption on the bucket.
B) Use Amazon S3 with SSE-KMS encryption using an AWS managed key and enable CloudTrail logging.
C) Use Amazon S3 with SSE-KMS encryption using a customer managed key (CMK) in AWS KMS with automatic rotation enabled and CloudTrail logging.
D) Use Amazon S3 with SSE-C encryption and store the encryption keys in an on-premises HSM.

---

### Question 2 [Domain 1]

A solutions architect needs to design an architecture where an application running on Amazon EC2 in a private subnet can access an Amazon S3 bucket without traffic going over the internet. The company's security policy prohibits any internet-facing connections from the private subnet.

Which solution should the architect implement?

A) Create a NAT gateway in a public subnet and update the private subnet route table to route S3 traffic through it.
B) Create a VPC gateway endpoint for S3 and add a route to the private subnet route table pointing to the endpoint.
C) Create an internet gateway and add a route from the private subnet to the internet gateway for S3 IP ranges only.
D) Create a VPC peering connection between the VPC and the S3 service VPC.

---

### Question 3 [Domain 2]

A company runs a critical web application on Amazon EC2 instances behind an Application Load Balancer (ALB). The application uses an Amazon RDS MySQL Multi-AZ deployment for its database. The company requires the application to remain available even if an entire AWS Availability Zone becomes unavailable.

Which architecture change should the solutions architect recommend to improve resilience?

A) Deploy EC2 instances in a single Availability Zone with larger instance types and enable RDS read replicas.
B) Deploy EC2 instances across multiple Availability Zones using an Auto Scaling group with the ALB distributing traffic, and keep the Multi-AZ RDS deployment.
C) Deploy EC2 instances in a single Availability Zone and use Amazon Route 53 health checks to failover to a static S3 website.
D) Migrate the application to a single large EC2 instance with enhanced networking and use RDS Single-AZ with automated snapshots.

---

### Question 4 [Domain 1]

A company has multiple AWS accounts organized under AWS Organizations. The security team wants to ensure that no one in any member account can disable AWS CloudTrail logging or delete CloudTrail trails. This requirement must be enforced centrally and cannot be overridden by account administrators.

Which approach best meets this requirement?

A) Create an IAM policy in each member account that denies CloudTrail delete and stop actions, and attach it to all IAM users and roles.
B) Create a Service Control Policy (SCP) in the management account that denies CloudTrail StopLogging and DeleteTrail actions, and attach it to the appropriate organizational units.
C) Enable AWS Config rules in each account to detect CloudTrail changes and use a Lambda function to revert them.
D) Use Amazon EventBridge to monitor CloudTrail API calls and trigger an AWS Lambda function to re-enable logging if it is stopped.

---

### Question 5 [Domain 3]

A media company processes large video files that are uploaded to Amazon S3. The processing workflow involves multiple steps: transcoding, thumbnail generation, and metadata extraction. Each step takes between 2-10 minutes. The company needs the workflow to be reliable, with the ability to retry failed steps and track the overall progress of each video.

Which AWS service should the solutions architect recommend to orchestrate this workflow?

A) Amazon SQS with multiple queues for each processing step.
B) AWS Step Functions with AWS Lambda or Amazon ECS tasks for each processing step.
C) Amazon SNS with fan-out to multiple Lambda functions.
D) Amazon EventBridge with rules triggering Lambda functions for each step.

---

### Question 6 [Domain 1]

A company's application uses Amazon API Gateway and AWS Lambda to serve a REST API. The security team requires that the API be accessible only from the company's VPC and not from the public internet.

Which solution meets this requirement?

A) Deploy a public API Gateway with a resource policy that allows access only from the VPC's CIDR range.
B) Deploy a private API Gateway with a VPC endpoint for API Gateway, and configure a resource policy to allow access from the VPC endpoint.
C) Deploy a public API Gateway with AWS WAF rules to block requests that do not originate from the VPC.
D) Deploy the Lambda function inside the VPC and use an Application Load Balancer instead of API Gateway.

---

### Question 7 [Domain 2]

A company runs a stateless web application on Amazon EC2 instances in an Auto Scaling group behind an Application Load Balancer. During peak traffic hours, users experience slow response times because new instances take 5 minutes to bootstrap and install dependencies before they can serve traffic.

Which solution will MOST effectively reduce the time for new instances to become operational?

A) Increase the desired capacity of the Auto Scaling group permanently to handle peak loads.
B) Create a custom Amazon Machine Image (AMI) with all dependencies pre-installed and use it as the launch template for the Auto Scaling group.
C) Use larger EC2 instance types to process requests faster.
D) Enable sticky sessions on the Application Load Balancer.

---

### Question 8 [Domain 4]

A startup runs a development environment that is only used during business hours (8 AM to 6 PM) on weekdays. The environment consists of 10 Amazon EC2 instances (m5.large) running in a single region. The instances are currently On-Demand. The company wants to reduce costs without impacting availability during business hours.

Which combination of actions will provide the MOST cost savings? (Select TWO.)

A) Purchase Reserved Instances for all 10 instances with a 1-year term.
B) Use AWS Instance Scheduler to automatically start and stop instances based on a schedule.
C) Convert the instances to Spot Instances.
D) Migrate the development environment to AWS Lambda.
E) Use Savings Plans to cover the compute usage during business hours and stop instances outside of business hours.

---

### Question 9 [Domain 3]

A company serves a global user base and needs to deliver static content (images, CSS, JavaScript) with low latency to users around the world. The content is stored in an Amazon S3 bucket in us-east-1.

Which solution provides the LOWEST latency for global users?

A) Enable S3 Transfer Acceleration on the bucket.
B) Create S3 buckets in each region and use Amazon Route 53 latency-based routing.
C) Place an Amazon CloudFront distribution in front of the S3 bucket with edge locations worldwide.
D) Use an Application Load Balancer in front of the S3 bucket with cross-region load balancing.

---

### Question 10 [Domain 1]

A company stores confidential documents in Amazon S3. The compliance team requires that all objects be encrypted at rest with encryption keys that are automatically rotated every 365 days. The team also needs a complete audit trail of when keys were used and by whom.

Which encryption approach meets ALL these requirements with the LEAST operational overhead?

A) SSE-S3 with Amazon S3 managed keys.
B) SSE-KMS with an AWS managed key (aws/s3).
C) SSE-KMS with a customer managed key (CMK) configured with automatic annual rotation.
D) SSE-C with client-managed keys rotated manually using a cron job.

---

### Question 11 [Domain 2]

A company has an application that processes orders. The order processing can take up to 15 minutes and must not be lost even if the processing server crashes. The application receives approximately 1,000 orders per hour during peak times.

Which architecture pattern ensures reliable order processing?

A) Use Amazon SNS to publish orders and subscribe a Lambda function to process each order.
B) Write orders directly to an Amazon RDS database and have a worker process poll the database for new orders.
C) Use Amazon SQS standard queue to receive orders, with EC2 worker instances in an Auto Scaling group polling the queue and processing orders with the visibility timeout set appropriately.
D) Use Amazon Kinesis Data Streams with a single shard to process orders sequentially.

---

### Question 12 [Domain 3]

A company's application queries an Amazon RDS PostgreSQL database. The application frequently runs the same complex read queries, which take several seconds to execute and put significant load on the database. Approximately 80% of database traffic consists of these repeated read queries.

Which solution will MOST improve the application's read performance?

A) Enable Multi-AZ for the RDS instance.
B) Add an Amazon ElastiCache Redis cluster in front of the database and cache frequently accessed query results.
C) Increase the RDS instance size to a larger instance type.
D) Convert the RDS instance from General Purpose SSD to Provisioned IOPS SSD storage.

---

### Question 13 [Domain 1]

A company is deploying a three-tier web application. The web tier runs in public subnets, the application tier runs in private subnets, and the database tier runs in isolated private subnets. The security team wants to control traffic between tiers at the subnet level.

Which AWS feature should the solutions architect use?

A) Security groups attached to each EC2 instance.
B) Network Access Control Lists (NACLs) configured on each subnet.
C) AWS WAF rules applied to the VPC.
D) VPC flow logs configured to block unwanted traffic.

---

### Question 14 [Domain 4]

A company runs a production workload on Amazon EC2 with consistent compute usage 24/7. The workload has been running for 6 months and will continue for at least 3 years. The company is currently using On-Demand instances and wants to significantly reduce compute costs.

Which purchasing option provides the HIGHEST cost savings?

A) 1-year Standard Reserved Instances with no upfront payment.
B) 3-year Standard Reserved Instances with all upfront payment.
C) 1-year Convertible Reserved Instances with partial upfront payment.
D) 3-year Compute Savings Plans with no upfront payment.

---

### Question 15 [Domain 2]

A company is designing a disaster recovery strategy for its mission-critical application. The application runs in us-east-1 and the company requires an RPO of 1 hour and an RTO of 15 minutes. The company also wants to minimize costs.

Which disaster recovery strategy meets these requirements?

A) Backup and Restore: Take periodic backups to S3 and restore in the recovery region when needed.
B) Pilot Light: Keep a minimal version of the environment running in us-west-2 with core infrastructure provisioned and data replication active.
C) Warm Standby: Run a scaled-down but functional version of the production environment in us-west-2.
D) Multi-Site Active/Active: Run the full production environment in both regions simultaneously.

---

### Question 16 [Domain 3]

A company has an application that needs to process streaming data from IoT sensors in real time. The data rate is approximately 5 MB/s and the company needs to analyze the data within seconds of arrival. Multiple consumers need to read the same data independently.

Which service should the solutions architect recommend?

A) Amazon SQS Standard queue with multiple consumers.
B) Amazon Kinesis Data Streams with multiple consumers using enhanced fan-out.
C) Amazon SNS topic with SQS queues as subscribers.
D) Amazon MQ with multiple consumer groups.

---

### Question 17 [Domain 1]

A solutions architect needs to grant a third-party auditing company temporary access to specific resources in the company's AWS account. The access should expire after 12 hours and should not require creating IAM users for the auditors.

Which approach is the MOST secure way to provide this access?

A) Create IAM users with temporary passwords for the auditors and delete the users after the audit.
B) Share the root account credentials with the auditors for the duration of the audit.
C) Create an IAM role with the necessary permissions and configure a trust policy allowing the third-party's AWS account to assume the role, with a maximum session duration of 12 hours.
D) Generate long-term access keys and share them with the auditors via encrypted email.

---

### Question 18 [Domain 2]

A company's application stores user session data in memory on individual EC2 instances. When an instance is terminated by the Auto Scaling group during a scale-in event, users lose their session data and must log in again.

Which solution will maintain user sessions while allowing the Auto Scaling group to function properly?

A) Disable scale-in actions on the Auto Scaling group.
B) Store session data in Amazon ElastiCache for Redis or Amazon DynamoDB instead of in-memory on the instances.
C) Use sticky sessions on the Application Load Balancer to ensure users always connect to the same instance.
D) Increase the minimum capacity of the Auto Scaling group to prevent scale-in events.

---

### Question 19 [Domain 4]

A company stores 50 TB of log data in Amazon S3 Standard. Analysis shows that logs older than 30 days are accessed approximately once per quarter, and logs older than 1 year are required for compliance but almost never accessed. The company wants to minimize storage costs.

Which S3 lifecycle configuration provides the MOST cost-effective solution?

A) Move all data to S3 Glacier Instant Retrieval immediately.
B) Keep data in S3 Standard for 30 days, transition to S3 Standard-IA after 30 days, transition to S3 Glacier Flexible Retrieval after 1 year, and delete after 7 years.
C) Keep data in S3 Standard for 30 days, then move all data to S3 Glacier Deep Archive.
D) Use S3 Intelligent-Tiering for all data and let AWS manage the transitions.

---

### Question 20 [Domain 1]

A company wants to protect its web application from common web exploits such as SQL injection and cross-site scripting (XSS) attacks. The application is served through an Application Load Balancer.

Which AWS service should the solutions architect use?

A) Amazon GuardDuty
B) AWS Shield Standard
C) AWS WAF associated with the ALB
D) Amazon Inspector

---

### Question 21 [Domain 3]

A company needs to migrate a 10 TB on-premises Oracle database to AWS. The company wants to take advantage of cloud-native features and improve database performance. The application uses complex SQL queries and stored procedures. The company wants to minimize migration effort.

Which migration strategy should the solutions architect recommend?

A) Use AWS DMS to migrate the data to Amazon DynamoDB.
B) Use AWS DMS with the Schema Conversion Tool (SCT) to migrate to Amazon Aurora PostgreSQL.
C) Use AWS DMS to perform a homogeneous migration to Amazon RDS for Oracle.
D) Export the database to CSV files and import them into Amazon Redshift.

---

### Question 22 [Domain 2]

A company runs a web application across two Availability Zones behind an Application Load Balancer. The application uses Amazon Aurora MySQL with one writer and two reader instances. During a recent Availability Zone failure, the application experienced 30 minutes of downtime because the ALB health checks were not configured properly.

Which actions should the solutions architect take to improve fault tolerance? (Select TWO.)

A) Configure ALB health checks with appropriate health check paths, intervals, and thresholds that verify the application is truly functional.
B) Deploy the application in a single Availability Zone with a larger instance type.
C) Configure the Auto Scaling group to span at least two Availability Zones with a minimum capacity that can handle full production load in a single AZ.
D) Replace Aurora with Amazon RDS MySQL Single-AZ for simpler management.
E) Remove the ALB and use Route 53 to route traffic directly to EC2 instances.

---

### Question 23 [Domain 1]

A company needs to detect and remediate unauthorized changes to the configuration of its AWS resources. For example, if someone modifies a security group to allow unrestricted SSH access (0.0.0.0/0 on port 22), the system should automatically revert the change.

Which combination of services should the solutions architect use?

A) AWS CloudTrail to log changes and Amazon SNS to notify administrators.
B) AWS Config rules to detect non-compliant resources and AWS Systems Manager Automation to remediate.
C) Amazon GuardDuty to detect threats and AWS Lambda to remediate.
D) Amazon CloudWatch Events to detect changes and Amazon SQS to queue remediation tasks.

---

### Question 24 [Domain 4]

A company runs a batch processing workload that can be interrupted without data loss. The workload processes tasks from an SQS queue and each task takes approximately 30 minutes to complete. The workload is not time-sensitive and can tolerate delays.

Which EC2 purchasing option provides the MOST cost-effective solution?

A) On-Demand Instances
B) Reserved Instances with a 1-year term
C) Spot Instances with Spot Fleet using a diversified allocation strategy
D) Dedicated Hosts

---

### Question 25 [Domain 3]

A company has a legacy application that connects to a MySQL database using a hardcoded connection string including the database password. The company wants to securely manage the database credentials and implement automatic password rotation without modifying the application code.

Which solution meets these requirements with the LEAST operational overhead?

A) Store the password in AWS Systems Manager Parameter Store as a SecureString and use a Lambda function to rotate it.
B) Use AWS Secrets Manager to store the database credentials and enable automatic rotation with a Lambda rotation function. Use the Secrets Manager SDK in the application to retrieve credentials.
C) Store the password in an encrypted S3 object and have the application retrieve it at startup.
D) Use AWS KMS to encrypt the password and store it in an environment variable on the EC2 instance.

---

### Question 26 [Domain 2]

A company has an application that uses Amazon S3 for storing critical business data. The company needs to protect against accidental deletion of objects and ensure that deleted objects can be recovered for up to 90 days.

Which combination of S3 features should be enabled? (Select TWO.)

A) Enable S3 Cross-Region Replication to another bucket.
B) Enable S3 Versioning on the bucket.
C) Enable MFA Delete on the bucket.
D) Configure an S3 Lifecycle policy to transition objects to Glacier after 90 days.
E) Enable S3 Object Lock in governance mode.

---

### Question 27 [Domain 1]

A company uses AWS Organizations to manage 50 AWS accounts. The security team wants to ensure that all Amazon EBS volumes created in any account are always encrypted. This should be enforced as a preventive control.

Which solution provides the MOST effective enforcement?

A) Use AWS Config rules in each account to detect unencrypted EBS volumes and send notifications.
B) Create a Service Control Policy (SCP) that denies the ec2:CreateVolume action unless the ec2:Encrypted condition key is set to true, and attach it to all organizational units.
C) Create an IAM policy in each account that requires EBS encryption and attach it to all roles.
D) Use Amazon EventBridge to detect unencrypted EBS volume creation and trigger a Lambda function to delete them.

---

### Question 28 [Domain 3]

A company needs to build a real-time analytics dashboard that displays aggregated metrics from data streaming in through Amazon Kinesis Data Streams. The data needs to be aggregated over 1-minute tumbling windows and the results need to be available within seconds.

Which service should process and aggregate the streaming data?

A) AWS Lambda consuming records from Kinesis using event source mapping.
B) Amazon Kinesis Data Analytics (Apache Flink) with SQL queries for windowed aggregations.
C) Amazon EMR running Spark Structured Streaming.
D) Amazon Redshift Streaming Ingestion with materialized views.

---

### Question 29 [Domain 4]

A company has a large data lake on Amazon S3 consisting of 200 TB of data. Data analysts use Amazon Athena to query the data. The analysts report that queries are slow and expensive. Investigation reveals that the data is stored as large CSV files without any partitioning.

Which optimization will MOST reduce query costs and improve performance?

A) Migrate the data from S3 to Amazon RDS for better query performance.
B) Convert the data to Apache Parquet format and partition the data by frequently queried columns (such as date).
C) Increase the number of Athena DPUs for faster processing.
D) Copy the data to Amazon EBS volumes attached to EC2 instances and query using a local database.

---

### Question 30 [Domain 1]

A company requires all traffic between its VPCs and AWS services to remain on the AWS private network and never traverse the public internet. The application in a private subnet needs to access Amazon DynamoDB.

Which solution meets this requirement?

A) Create a NAT gateway and route DynamoDB traffic through it.
B) Create a VPC gateway endpoint for DynamoDB and update the route table in the private subnet.
C) Create a VPC interface endpoint for DynamoDB with a private DNS entry.
D) Use VPC peering between the VPC and the DynamoDB service.

---

### Question 31 [Domain 2]

A company's application uses Amazon Route 53 to route traffic to resources in us-east-1 and eu-west-1. The primary region is us-east-1. The company wants to automatically route traffic to eu-west-1 if the application in us-east-1 becomes unhealthy.

Which Route 53 routing configuration should the solutions architect use?

A) Simple routing with two records pointing to both regions.
B) Weighted routing with 100% weight on us-east-1 and 0% on eu-west-1.
C) Failover routing with us-east-1 as primary and eu-west-1 as secondary, with health checks configured on the primary.
D) Geolocation routing with US users going to us-east-1 and European users going to eu-west-1.

---

### Question 32 [Domain 3]

A company is deploying a new application that requires a relational database with the ability to handle millions of read requests per second with microsecond latency for frequently accessed data. The database must also support standard SQL queries.

Which solution meets these requirements?

A) Amazon RDS for MySQL with Provisioned IOPS storage.
B) Amazon Aurora MySQL with Amazon ElastiCache for Redis as a caching layer.
C) Amazon DynamoDB with DAX (DynamoDB Accelerator).
D) Amazon Aurora MySQL with Aurora Serverless v2.

---

### Question 33 [Domain 4]

A company runs a data analytics platform that requires a large amount of compute capacity for 2 hours every night. During the day, the platform is idle. The nightly workload processes data from S3 and writes results back to S3.

Which solution is the MOST cost-effective?

A) Use On-Demand EC2 instances that run 24/7.
B) Use Reserved Instances for the analytics platform.
C) Use AWS Batch with Spot Instances to run the nightly processing jobs.
D) Use dedicated EC2 instances running on Dedicated Hosts.

---

### Question 34 [Domain 1]

A company wants to implement a least-privilege access model for its developers. Developers need access to specific S3 buckets and EC2 instances in the development account, but should not be able to access resources in the production account.

Which approach correctly implements least-privilege access?

A) Create a single IAM role with full S3 and EC2 permissions and allow developers to assume it in both accounts.
B) Create IAM policies that grant permissions only to the specific S3 buckets and EC2 instances needed in the development account, attach them to a developer IAM role, and ensure no trust relationship exists with the production account.
C) Give developers PowerUser access in the development account with an explicit deny for the production account.
D) Use S3 bucket policies to allow developer access and rely on the default deny for production resources.

---

### Question 35 [Domain 2]

A company runs a containerized microservices application. The team wants to deploy containers on AWS with minimal infrastructure management overhead. The application experiences variable traffic patterns and some services are idle for long periods.

Which compute platform should the solutions architect recommend?

A) Amazon ECS on EC2 instances managed by an Auto Scaling group.
B) Amazon EKS on self-managed EC2 worker nodes.
C) Amazon ECS with AWS Fargate.
D) Run Docker containers directly on Amazon EC2 instances.

---

### Question 36 [Domain 3]

A company needs to transfer 80 TB of data from its on-premises data center to Amazon S3. The company has a 1 Gbps Direct Connect connection but cannot afford to saturate it for weeks. The data must be transferred within 2 weeks.

Which solution should the solutions architect recommend?

A) Transfer the data over the existing Direct Connect connection using the AWS CLI with multipart upload.
B) Order an AWS Snowball Edge device, load the data, and ship it back to AWS.
C) Set up a VPN connection and transfer the data over the internet.
D) Use AWS DataSync over the Direct Connect connection with bandwidth throttling.

---

### Question 37 [Domain 1]

A company needs to ensure that its Amazon RDS database credentials are not exposed in application source code or configuration files. The credentials should be retrieved securely at runtime and rotated automatically every 30 days.

Which solution meets these requirements?

A) Store credentials in an encrypted file on the application server and update it manually every 30 days.
B) Store credentials in AWS Secrets Manager with automatic rotation configured for a 30-day schedule.
C) Store credentials in AWS Systems Manager Parameter Store as plain text and use a cron job to rotate.
D) Hardcode credentials in environment variables on the EC2 instance and rotate manually.

---

### Question 38 [Domain 2]

A company runs an e-commerce platform with an Amazon Aurora MySQL database. The database experiences heavy read traffic during sales events, causing the writer instance to become overloaded. The company wants to scale read operations independently of writes.

Which solution addresses this issue?

A) Vertically scale the Aurora writer instance to a larger instance class.
B) Add Aurora Read Replicas and configure the application to direct read queries to the reader endpoint.
C) Enable Multi-AZ deployment for Aurora.
D) Migrate from Aurora to Amazon DynamoDB.

---

### Question 39 [Domain 4]

A company has a fleet of 100 EC2 instances running a production workload. Analysis shows that average CPU utilization is consistently around 10% across all instances. The application is a monolithic web application behind an ALB.

Which action should the solutions architect recommend to optimize costs?

A) Switch all instances to Spot Instances.
B) Right-size the instances by using AWS Compute Optimizer recommendations to select smaller instance types, and consider consolidating workloads.
C) Purchase Reserved Instances for all 100 instances.
D) Move the application to a single large dedicated instance.

---

### Question 40 [Domain 1]

A company wants to centrally manage and enforce security configurations across all AWS accounts in its organization. The company needs to be alerted when any account deviates from the approved baseline configuration.

Which service should the solutions architect use?

A) AWS CloudFormation StackSets
B) AWS Control Tower with guardrails
C) AWS Service Catalog
D) AWS Systems Manager

---

### Question 41 [Domain 3]

A company is building a serverless API that needs to handle bursty traffic patterns, going from 0 to 10,000 requests per second in minutes. The API performs CRUD operations on a database. The operations must complete within 100 milliseconds.

Which combination of services should the solutions architect recommend?

A) Amazon API Gateway with AWS Lambda and Amazon Aurora Serverless v2.
B) Amazon API Gateway with AWS Lambda and Amazon DynamoDB.
C) Application Load Balancer with Amazon ECS Fargate and Amazon RDS.
D) Amazon API Gateway with Amazon EC2 and Amazon RDS.

---

### Question 42 [Domain 2]

A company hosts a web application on Amazon EC2. The application stores data on Amazon EBS volumes. The company needs to create a disaster recovery solution that can restore the application in a different AWS Region within 4 hours (RTO) with a data loss tolerance of 1 hour (RPO).

Which solution meets these requirements with the LEAST cost?

A) Run a duplicate environment in the recovery region at full scale.
B) Use Amazon Data Lifecycle Manager (DLM) to create automated EBS snapshots every hour and copy them to the recovery region. Use CloudFormation templates to launch the environment when needed.
C) Use Amazon EFS instead of EBS with cross-region replication.
D) Manually create EBS snapshots daily and copy them to the recovery region.

---

### Question 43 [Domain 4]

A company uses Amazon RDS for PostgreSQL with a Multi-AZ deployment. The database is used for an analytics workload that runs complex queries. The company is paying for a db.r5.4xlarge instance but needs to reduce costs. The workload is variable, with heavy usage during business hours and minimal usage at night.

Which solution will MOST reduce costs while maintaining performance during peak hours?

A) Switch to an RDS Single-AZ deployment.
B) Migrate to Amazon Aurora PostgreSQL with Aurora Serverless v2, which automatically scales capacity based on demand.
C) Downgrade to a db.r5.large instance permanently.
D) Move the database to Amazon DynamoDB.

---

### Question 44 [Domain 1]

A company needs to enable secure connectivity between its on-premises data center and its AWS VPC. The company requires the connection to be encrypted and wants to establish it quickly while a Direct Connect connection is being provisioned.

Which solution should the solutions architect implement?

A) Set up an AWS Site-to-Site VPN connection over the internet as an immediate solution, and later establish a Direct Connect connection with a VPN overlay for encryption.
B) Use VPC peering between the on-premises network and the AWS VPC.
C) Set up a Direct Connect connection only and wait until it is provisioned.
D) Use an internet gateway with IP whitelisting to allow on-premises traffic.

---

### Question 45 [Domain 2]

A company runs a critical application with a backend Amazon DynamoDB table. The table needs to be available globally with low-latency access for users in North America, Europe, and Asia. Data written in one region must be available in all other regions within seconds.

Which DynamoDB feature should the solutions architect use?

A) DynamoDB Streams with Lambda functions to replicate data.
B) DynamoDB Global Tables.
C) DynamoDB on-demand backups with cross-region restore.
D) DynamoDB with DAX deployed in multiple regions.

---

### Question 46 [Domain 3]

A company has a hybrid architecture with an on-premises data center and AWS. The company needs consistent, low-latency connectivity between on-premises and AWS for latency-sensitive workloads. The current VPN connection over the internet experiences variable latency.

Which solution provides the MOST consistent network performance?

A) Set up a second VPN connection for redundancy.
B) Establish an AWS Direct Connect connection with a private virtual interface.
C) Use AWS Global Accelerator to optimize the VPN path.
D) Increase the bandwidth of the internet connection for the VPN.

---

### Question 47 [Domain 4]

A company has an application that serves images stored in Amazon S3. The images are accessed frequently for the first 7 days after upload, then access drops significantly. After 90 days, images are rarely accessed but must be retained for 5 years.

Which S3 storage strategy minimizes costs?

A) Store all images in S3 Standard and let users manage archival manually.
B) Store images in S3 Standard, use a lifecycle policy to transition to S3 Standard-IA after 7 days, transition to S3 Glacier Flexible Retrieval after 90 days, and expire after 5 years.
C) Store all images directly in S3 Glacier Deep Archive.
D) Use S3 One Zone-IA for all images from day one.

---

### Question 48 [Domain 1]

A company is using Amazon CloudFront to serve its web application. The company wants to restrict access to the content so that users can only access it through CloudFront and not directly from the S3 origin.

Which solution should the solutions architect implement?

A) Make the S3 bucket public and use signed URLs for all content.
B) Use an Origin Access Control (OAC) for CloudFront and update the S3 bucket policy to allow access only from the CloudFront distribution.
C) Enable S3 bucket versioning and use pre-signed URLs.
D) Configure the S3 bucket to allow access only from specific IP ranges.

---

### Question 49 [Domain 2]

A company's application uses an Amazon SQS queue to decouple a front-end web tier from a back-end processing tier. The processing tier occasionally crashes, causing messages to be processed multiple times or lost. Some messages are critical and must be processed exactly once.

Which solution ensures reliable message processing?

A) Use an SQS FIFO queue with message deduplication and visibility timeout configured appropriately. Implement dead-letter queues for messages that fail processing after multiple attempts.
B) Use Amazon SNS instead of SQS for guaranteed delivery.
C) Increase the SQS queue's message retention period to 14 days.
D) Use multiple SQS standard queues to distribute the load.

---

### Question 50 [Domain 3]

A company is designing a multi-tier application that needs to scale the web tier and application tier independently. The web tier receives HTTP/HTTPS traffic from the internet, and the application tier processes business logic. The tiers communicate via HTTP.

Which load balancing configuration should the solutions architect use?

A) A single Network Load Balancer for both tiers.
B) An internet-facing Application Load Balancer for the web tier and an internal Application Load Balancer between the web tier and the application tier.
C) A single internet-facing Application Load Balancer with path-based routing to both tiers.
D) An internet-facing Classic Load Balancer for the web tier with no load balancer for the application tier.

---

### Question 51 [Domain 4]

A company processes large datasets using Amazon EMR clusters. The clusters run for 4-6 hours daily for ETL jobs. The company wants to minimize costs. The master node must remain stable, but task nodes can tolerate interruptions.

Which instance purchasing strategy should the solutions architect recommend?

A) Use On-Demand Instances for all nodes.
B) Use Reserved Instances for all nodes.
C) Use On-Demand Instances for the master node and core nodes, and Spot Instances for task nodes.
D) Use Spot Instances for all nodes including the master node.

---

### Question 52 [Domain 1]

A company needs to enable its security team to investigate and analyze security events across all AWS accounts in real time. The team needs to detect threats such as compromised EC2 instances, unusual API calls, and unauthorized access attempts.

Which service should the solutions architect recommend?

A) AWS CloudTrail with Amazon Athena for querying logs.
B) Amazon GuardDuty enabled across all accounts with findings sent to a central Security Hub.
C) AWS Config with custom rules for security events.
D) Amazon CloudWatch Logs with metric filters for security events.

---

### Question 53 [Domain 2]

A company is migrating its on-premises application to AWS. The application uses a shared NFS file system that is accessed by multiple application servers simultaneously. The data must be accessible across multiple Availability Zones.

Which AWS storage service should the solutions architect recommend?

A) Amazon EBS Multi-Attach volumes.
B) Amazon S3 with S3 File Gateway.
C) Amazon EFS (Elastic File System).
D) Amazon FSx for Windows File Server.

---

### Question 54 [Domain 3]

A company wants to reduce the response time of its web application. The application makes calls to multiple downstream microservices, and the solutions architect needs to identify which microservice calls are causing the highest latency.

Which AWS service provides this visibility?

A) Amazon CloudWatch Logs Insights
B) AWS X-Ray
C) Amazon CloudWatch Metrics
D) AWS CloudTrail

---

### Question 55 [Domain 4]

A company runs a three-tier application entirely on AWS. The company is spending significant amounts on data transfer between Availability Zones. The web tier, application tier, and database are each in different AZs.

Which architectural change will reduce data transfer costs?

A) Move all tiers to a single Availability Zone.
B) Deploy each tier across the same set of Availability Zones so that traffic between tiers stays within the same AZ when possible, using AZ-aware routing.
C) Use a VPN connection between Availability Zones.
D) Enable VPC peering between Availability Zones.

---

### Question 56 [Domain 1]

A company needs to allow an AWS Lambda function to access resources in two different VPCs that are in the same region. The VPCs have overlapping CIDR ranges.

Which solution allows the Lambda function to access resources in both VPCs?

A) Configure the Lambda function with connections to both VPCs simultaneously using dual VPC configuration.
B) Deploy the Lambda function in one VPC and use VPC peering to connect to the other VPC.
C) Create two Lambda functions, one in each VPC, and have them communicate through Amazon SQS or another AWS service.
D) Use a transit gateway to connect the two VPCs and deploy Lambda in one of them.

---

### Question 57 [Domain 2]

A company needs to migrate a large amount of data from on-premises to Amazon S3 on an ongoing basis. The data changes frequently and the company needs to keep the S3 copy synchronized with the on-premises data. The transfers should be automated, encrypted, and bandwidth-efficient.

Which service should the solutions architect use?

A) AWS Snowball Edge for continuous data transfer.
B) AWS DataSync with a task scheduled to run periodically.
C) Custom scripts using the AWS CLI s3 sync command run via cron.
D) AWS Transfer Family with SFTP protocol.

---

### Question 58 [Domain 3]

A company has a web application that serves users globally. The application is deployed in us-east-1 and users in Asia-Pacific experience high latency. The application requires session affinity and serves both static and dynamic content.

Which solution will MOST effectively reduce latency for Asia-Pacific users?

A) Deploy the application in an Asia-Pacific region and use Route 53 latency-based routing.
B) Use Amazon CloudFront with edge locations for static content and keep dynamic content serving from us-east-1.
C) Use AWS Global Accelerator to route traffic to the application in us-east-1 over the AWS backbone network, and use CloudFront for static content caching.
D) Set up a VPN connection from the Asia-Pacific users to the application in us-east-1.

---

### Question 59 [Domain 4]

A company is evaluating the cost of running a workload on AWS. The workload consists of several Lambda functions triggered by API Gateway, a DynamoDB table with on-demand capacity, and an S3 bucket. The workload has unpredictable traffic that varies from 100 to 100,000 requests per day.

Which pricing benefit does this serverless architecture provide?

A) The company pays a fixed monthly fee regardless of usage.
B) The company pays only for actual usage with no idle capacity costs, and the architecture scales automatically with demand.
C) The company gets a significant discount by committing to a 1-year term.
D) The company pays based on the number of deployed resources regardless of usage.

---

### Question 60 [Domain 1]

A company has enabled AWS CloudTrail in all regions for all accounts. The security team needs to be alerted within 5 minutes of any root user activity in any account.

Which solution meets this requirement?

A) Configure Amazon CloudWatch Logs metric filters on CloudTrail logs to detect root user API calls, and create a CloudWatch alarm that triggers an SNS notification.
B) Manually review CloudTrail logs daily for root user activity.
C) Use AWS Config rules to check for root user activity.
D) Enable AWS Trusted Advisor and check the security dashboard weekly.

---

### Question 61 [Domain 2]

A company runs an application that stores state in a local file system on Amazon EC2 instances. The Auto Scaling group frequently launches and terminates instances, causing state to be lost. The company needs to maintain the application state externally.

Which solutions allow the application to maintain state across instance replacements? (Select TWO.)

A) Store state in Amazon DynamoDB.
B) Store state on instance store volumes.
C) Store state in Amazon EFS mounted to all instances.
D) Store state in the EC2 instance metadata.
E) Store state on the root EBS volume of each instance.

---

### Question 62 [Domain 3]

A company needs a database solution for its e-commerce product catalog. The catalog contains millions of items with varying attributes (some products have color/size, others have technical specifications). The application needs single-digit millisecond reads at any scale and the ability to handle up to 100,000 reads per second.

Which database solution is MOST appropriate?

A) Amazon RDS for PostgreSQL with read replicas.
B) Amazon DynamoDB with provisioned capacity or on-demand mode.
C) Amazon Aurora MySQL with Aurora Auto Scaling.
D) Amazon Redshift for high-throughput reads.

---

### Question 63 [Domain 4]

A company has an Amazon S3 bucket receiving 10,000 PUT requests per day. The objects average 100 KB each. The company wants to understand and reduce S3 costs. Analysis reveals that 60% of objects are never accessed after upload.

Which actions will reduce costs? (Select TWO.)

A) Enable S3 Intelligent-Tiering to automatically move infrequently accessed objects to lower-cost tiers.
B) Enable S3 Requester Pays on the bucket.
C) Review and modify the application to avoid uploading unnecessary objects, reducing the total number of PUT operations and stored data.
D) Switch from S3 Standard to S3 Glacier Deep Archive for all objects.
E) Enable S3 Transfer Acceleration.

---

### Question 64 [Domain 2]

A company is designing a multi-region architecture for a critical application. The application uses Amazon Aurora MySQL as its database. The company needs the database to be available for reads in three different AWS Regions and needs the ability to promote a secondary region to primary within minutes if the primary region fails.

Which Aurora feature should the solutions architect use?

A) Aurora Read Replicas within the same region.
B) Aurora Global Database with secondary clusters in two additional regions.
C) Aurora Multi-Master within a single region.
D) Aurora Serverless v2 with cross-region failover.

---

### Question 65 [Domain 4]

A company runs a workload on Amazon EC2 that requires a specific operating system configuration and must run on dedicated physical servers for licensing compliance. The company commits to running this workload for 3 years.

Which purchasing option provides the MOST cost-effective solution while meeting the compliance requirement?

A) On-Demand Dedicated Instances.
B) Dedicated Host Reservation with a 3-year term.
C) Standard Reserved Instances with default tenancy.
D) Spot Instances with dedicated tenancy.

---

## Answer Key

---

### Question 1 - Answer: C

**Explanation:** SSE-KMS with a customer managed key (CMK) provides the company with full control over encryption keys, including key rotation schedules and the ability to audit key usage through AWS CloudTrail. AWS managed keys (option B) do not allow custom rotation schedules. SSE-S3 (option A) provides no key management visibility. SSE-C (option D) requires the customer to manage keys entirely, adding significant operational overhead.

---

### Question 2 - Answer: B

**Explanation:** A VPC gateway endpoint for Amazon S3 allows instances in a private subnet to access S3 without requiring internet access. The endpoint creates a route in the subnet route table that directs S3 traffic to the endpoint, keeping all traffic within the AWS network. NAT gateways (option A) would technically work but route traffic through the internet, violating the security policy. Internet gateways (option C) are for public subnets. VPC peering (option D) cannot be established with AWS services.

---

### Question 3 - Answer: B

**Explanation:** Deploying EC2 instances across multiple Availability Zones using an Auto Scaling group ensures that if one AZ fails, instances in the other AZ(s) can handle traffic. The ALB automatically routes traffic to healthy instances. Combined with the existing Multi-AZ RDS deployment, this provides resilience against AZ failures. Single-AZ deployments (options A, C, D) do not protect against AZ failure.

---

### Question 4 - Answer: B

**Explanation:** Service Control Policies (SCPs) are the only mechanism that can enforce restrictions across all accounts in an organization that cannot be overridden by account administrators, including root users of member accounts. IAM policies (option A) could be modified by account administrators. AWS Config (option C) and EventBridge (option D) are detective/reactive controls, not preventive.

---

### Question 5 - Answer: B

**Explanation:** AWS Step Functions is designed to orchestrate multi-step workflows with built-in state management, error handling, and retry logic. It provides visual workflow tracking and can integrate with Lambda, ECS, and other AWS services. SQS (option A) requires custom orchestration logic. SNS (option C) is a pub/sub service not designed for workflow orchestration. EventBridge (option D) is event-driven and lacks built-in workflow state tracking.

---

### Question 6 - Answer: B

**Explanation:** A private API Gateway endpoint is accessible only from within the VPC through a VPC interface endpoint. The resource policy further restricts access to the specific VPC endpoint. A public API Gateway (options A, C) is inherently internet-facing. An ALB (option D) changes the architecture and doesn't use API Gateway.

---

### Question 7 - Answer: B

**Explanation:** Creating a custom AMI (golden image) with all dependencies pre-installed eliminates the 5-minute bootstrap time. New instances launched from this AMI can begin serving traffic almost immediately. Increasing capacity permanently (option A) wastes resources. Larger instances (option C) don't solve the bootstrap problem. Sticky sessions (option D) don't address the scaling issue.

---

### Question 8 - Answer: B, E

**Explanation:** Stopping instances outside of business hours (option B via Instance Scheduler) eliminates charges for approximately 62% of the week (nights and weekends). Savings Plans (option E) provide discounted rates for the compute usage during active hours. Reserved Instances (option A) provide savings only when running continuously. Spot Instances (option C) can be interrupted. Lambda migration (option D) is a significant re-architecture effort.

---

### Question 9 - Answer: C

**Explanation:** Amazon CloudFront is a CDN with edge locations worldwide. It caches content close to users, providing the lowest latency. S3 Transfer Acceleration (option A) optimizes uploads, not downloads. Multiple S3 buckets (option B) add complexity and require cross-region replication. ALB (option D) cannot be placed in front of S3 for this purpose.

---

### Question 10 - Answer: C

**Explanation:** SSE-KMS with a customer managed key (CMK) provides automatic annual rotation and full audit trail through CloudTrail of every key usage. SSE-S3 (option A) provides no audit trail of key usage and no control over rotation. AWS managed keys (option B) rotate every 3 years by default and cannot be customized. SSE-C (option D) requires manual key management, adding significant operational overhead.

---

### Question 11 - Answer: C

**Explanation:** Amazon SQS provides reliable message delivery with at-least-once processing. Messages remain in the queue until explicitly deleted after successful processing, so they won't be lost if a worker crashes (the visibility timeout will expire and the message will become available again). Auto Scaling ensures enough workers are available during peak. SNS (option A) doesn't persist messages if Lambda fails. Database polling (option B) is inefficient. A single Kinesis shard (option D) provides limited throughput.

---

### Question 12 - Answer: B

**Explanation:** Amazon ElastiCache for Redis is an in-memory data store that provides microsecond read latency for cached data. Since 80% of queries are repeated reads, caching them in ElastiCache dramatically reduces database load and improves response times. Multi-AZ (option A) provides availability, not read performance. Larger instances (option C) provide incremental improvement at high cost. IOPS storage (option D) helps I/O-bound workloads but won't solve repeated complex query performance.

---

### Question 13 - Answer: B

**Explanation:** Network ACLs operate at the subnet level and provide stateless traffic filtering between subnets, making them ideal for controlling traffic between tiers at the subnet level. Security groups (option A) operate at the instance level, not the subnet level. AWS WAF (option C) is for web application protection, not inter-tier traffic control. VPC flow logs (option D) are for monitoring, not blocking traffic.

---

### Question 14 - Answer: B

**Explanation:** 3-year Standard Reserved Instances with all upfront payment provide the highest discount (up to 72% compared to On-Demand). The longer term and full upfront payment maximize savings. A 1-year Standard RI (option A) provides less savings. Convertible RIs (option C) provide less discount due to conversion flexibility. Savings Plans (option D) with no upfront provide less savings than all-upfront RIs for the same term.

---

### Question 15 - Answer: C

**Explanation:** Warm Standby maintains a scaled-down functional environment in the recovery region, enabling rapid scaling to full production capacity. This meets the 15-minute RTO requirement. Backup and Restore (option A) has too long an RTO for 15 minutes. Pilot Light (option B) may not meet the 15-minute RTO as it requires provisioning additional resources during failover. Multi-Site (option D) exceeds the requirements and is unnecessarily costly.

---

### Question 16 - Answer: B

**Explanation:** Amazon Kinesis Data Streams is designed for real-time streaming data ingestion and processing. Enhanced fan-out provides dedicated throughput for each consumer, allowing multiple consumers to read the same data independently with low latency. SQS (option A) is not suitable for real-time streaming with multiple consumers reading the same data. SNS+SQS (option C) doesn't provide streaming semantics. Amazon MQ (option D) is for traditional message broker migrations.

---

### Question 17 - Answer: C

**Explanation:** Creating an IAM role with a cross-account trust policy is the most secure approach for granting temporary access. The auditors assume the role from their own account, and the session expires after the specified duration. No permanent credentials are created. Creating IAM users (option A) creates permanent credentials. Sharing root credentials (option B) is a severe security risk. Long-term access keys (option D) are less secure than temporary role-based access.

---

### Question 18 - Answer: B

**Explanation:** Externalizing session data to ElastiCache for Redis or DynamoDB decouples session state from individual instances, allowing any instance to serve any user. This enables the Auto Scaling group to freely scale in/out. Disabling scale-in (option A) wastes resources. Sticky sessions (option C) still lose sessions when instances terminate. Increasing minimum capacity (option D) wastes resources and doesn't prevent session loss during deployments.

---

### Question 19 - Answer: B

**Explanation:** This lifecycle configuration matches access patterns precisely: Standard for frequently accessed data (first 30 days), Standard-IA for quarterly access (30 days to 1 year), Glacier Flexible Retrieval for compliance retention (after 1 year), with deletion after the retention period. Glacier Instant Retrieval (option A) is more expensive than needed for all data. Moving everything to Deep Archive after 30 days (option C) makes quarterly access very slow and costly. Intelligent-Tiering (option D) has monitoring fees and may not transition to Glacier tiers without configuration.

---

### Question 20 - Answer: C

**Explanation:** AWS WAF (Web Application Firewall) protects web applications from common web exploits like SQL injection and XSS. It can be associated directly with an ALB. GuardDuty (option A) detects threats but doesn't block web exploits. Shield Standard (option B) protects against DDoS attacks, not application-layer exploits. Inspector (option D) assesses EC2 instance vulnerabilities, not web traffic.

---

### Question 21 - Answer: C

**Explanation:** Since the application uses complex SQL queries and stored procedures specific to Oracle, a homogeneous migration to Amazon RDS for Oracle using AWS DMS minimizes migration effort. Converting Oracle-specific stored procedures to PostgreSQL (option B) requires significant effort. DynamoDB (option A) is NoSQL and cannot support Oracle SQL/stored procedures. Redshift (option D) is a data warehouse, not an OLTP database.

---

### Question 22 - Answer: A, C

**Explanation:** Proper ALB health checks (option A) ensure that the ALB quickly detects unhealthy instances and stops routing traffic to them. Configuring the Auto Scaling group to span multiple AZs with sufficient capacity to handle load in a single AZ (option C) ensures the application can survive an AZ failure. Single AZ deployment (option B) reduces resilience. Removing RDS Multi-AZ (option D) reduces resilience. Removing the ALB (option E) eliminates automated health checking.

---

### Question 23 - Answer: B

**Explanation:** AWS Config rules can continuously evaluate resource configurations against desired settings. When a non-compliant configuration is detected (like an open security group), Systems Manager Automation runbooks can automatically remediate the issue. CloudTrail+SNS (option A) only notifies, doesn't automatically remediate. GuardDuty (option C) focuses on threat detection, not configuration compliance. CloudWatch+SQS (option D) requires custom development and isn't purpose-built for configuration management.

---

### Question 24 - Answer: C

**Explanation:** Spot Instances provide up to 90% discount compared to On-Demand and are ideal for fault-tolerant, interruptible workloads. Using a diversified allocation strategy across multiple instance types reduces the chance of interruption. Since tasks are pulled from SQS, interrupted work can be retried. On-Demand (option A) is the most expensive. Reserved Instances (option B) require commitment and are unnecessary for batch workloads. Dedicated Hosts (option D) are the most expensive option.

---

### Question 25 - Answer: B

**Explanation:** AWS Secrets Manager is specifically designed for managing database credentials with built-in automatic rotation support. However, the question states "without modifying the application code" — Secrets Manager requires using its SDK to retrieve credentials. Despite this, option B is the best answer among the choices as Secrets Manager provides the most complete solution with the least ongoing operational overhead for credential management and rotation. Parameter Store (option A) requires custom rotation logic. S3 (option C) requires custom rotation logic. Environment variables (option D) are not rotatable.

---

### Question 26 - Answer: B, C

**Explanation:** S3 Versioning (option B) preserves every version of every object, allowing recovery of accidentally deleted objects (which creates a delete marker that can be removed). MFA Delete (option C) adds an additional layer of protection by requiring MFA to permanently delete object versions. Cross-Region Replication (option A) would replicate deletions. Lifecycle policy to Glacier (option D) is about archiving, not deletion protection. Object Lock (option E) prevents deletion but governance mode can be overridden by users with specific permissions.

---

### Question 27 - Answer: B

**Explanation:** An SCP that denies ec2:CreateVolume unless the ec2:Encrypted condition is true is a preventive control that applies organization-wide. It prevents unencrypted volumes from ever being created. AWS Config (option A) is a detective control, not preventive. IAM policies (option C) can be modified by account administrators. EventBridge+Lambda (option D) is reactive, not preventive — unencrypted volumes are briefly created before deletion.

---

### Question 28 - Answer: B

**Explanation:** Amazon Kinesis Data Analytics (managed Apache Flink) is purpose-built for real-time streaming analytics with native support for SQL-based windowed aggregations (tumbling, sliding, session windows). It integrates natively with Kinesis Data Streams. Lambda (option A) doesn't natively support windowed aggregations. EMR Spark (option C) has higher operational overhead and startup latency. Redshift (option D) is better for batch analytics than real-time streaming.

---

### Question 29 - Answer: B

**Explanation:** Converting to Parquet (columnar format) dramatically reduces the amount of data scanned because Athena only reads the columns needed. Partitioning by frequently queried columns (like date) allows Athena to skip irrelevant data entirely. Together, these can reduce costs and improve performance by 10-100x. RDS migration (option A) is expensive and unnecessary. Athena DPUs (option C) are not configurable in this way. EBS-based queries (option D) are more expensive and complex.

---

### Question 30 - Answer: B

**Explanation:** A VPC gateway endpoint for DynamoDB allows private subnet resources to access DynamoDB without internet connectivity. Gateway endpoints are free and route traffic through the AWS private network. NAT gateways (option A) route through the internet. Interface endpoints (option C) are used for other services but DynamoDB uses gateway endpoints. VPC peering (option D) cannot be established with AWS services directly.

---

### Question 31 - Answer: C

**Explanation:** Route 53 failover routing with health checks automatically detects when the primary endpoint is unhealthy and routes traffic to the secondary. This is the standard approach for active-passive failover between regions. Simple routing (option A) doesn't support health check-based failover. Weighted routing (option B) with 0% would never send traffic to the secondary. Geolocation routing (option D) routes based on user location, not health status.

---

### Question 32 - Answer: B

**Explanation:** Aurora MySQL provides a fully relational SQL database, while ElastiCache for Redis provides microsecond read latency for frequently accessed data. This combination satisfies both the SQL requirement and the millions of reads per second with microsecond latency requirement. RDS alone (option A) cannot achieve microsecond latency at millions of reads/second. DynamoDB+DAX (option C) provides low latency but doesn't support standard SQL. Aurora Serverless (option D) alone cannot achieve microsecond latency for millions of reads.

---

### Question 33 - Answer: C

**Explanation:** AWS Batch manages the compute environment and can use Spot Instances for maximum savings. It automatically provisions and terminates instances, so there are no charges during the idle 22 hours per day. On-Demand 24/7 (option A) wastes 22 hours of daily compute. Reserved Instances (option B) commit to running continuously. Dedicated Hosts (option D) are the most expensive option.

---

### Question 34 - Answer: B

**Explanation:** Creating IAM policies with permissions scoped to specific resources (specific S3 bucket ARNs and EC2 instance ARNs) attached to a role without cross-account trust to production implements least-privilege access. A single role with full permissions (option A) violates least privilege. PowerUser access (option C) is overly permissive. Relying only on bucket policies (option D) doesn't secure EC2 access and misses other resource types.

---

### Question 35 - Answer: C

**Explanation:** Amazon ECS with Fargate is serverless — no EC2 instances to manage. Fargate scales to zero when services are idle, and you pay only for the vCPU and memory used by your containers. ECS on EC2 (option A) and EKS on EC2 (option B) require managing EC2 instances. Running Docker directly on EC2 (option D) has the highest management overhead.

---

### Question 36 - Answer: B

**Explanation:** At 1 Gbps, transferring 80 TB would take approximately 8 days at full link saturation, which the company cannot do. AWS Snowball Edge can hold up to 80 TB and can be loaded locally, then shipped to AWS within the 2-week window. DataSync (option D) over Direct Connect would saturate the connection. The AWS CLI (option A) would also saturate the connection. VPN (option C) offers less bandwidth than Direct Connect.

---

### Question 37 - Answer: B

**Explanation:** AWS Secrets Manager is designed specifically for managing, retrieving, and automatically rotating database credentials. It supports built-in rotation for Amazon RDS databases on configurable schedules. Encrypted files (option A) require manual rotation and management. Parameter Store plain text (option C) is not secure and requires custom rotation logic. Hardcoded environment variables (option D) are not secure and require manual rotation.

---

### Question 38 - Answer: B

**Explanation:** Aurora Read Replicas allow read traffic to be distributed across multiple reader instances using the reader endpoint. This offloads reads from the writer instance. Aurora supports up to 15 read replicas. Vertically scaling (option A) is more expensive and has limits. Multi-AZ (option C) provides high availability but doesn't offload read traffic. DynamoDB migration (option D) requires re-architecture and may not support all SQL use cases.

---

### Question 39 - Answer: B

**Explanation:** At 10% CPU utilization, the instances are significantly oversized. AWS Compute Optimizer analyzes usage patterns and recommends optimal instance types. Right-sizing can reduce costs by 50% or more while maintaining performance. Spot Instances (option A) risk interruptions for production workloads. Reserved Instances (option C) for oversized instances lock in waste. A single instance (option D) creates a single point of failure.

---

### Question 40 - Answer: B

**Explanation:** AWS Control Tower provides a pre-configured multi-account environment with guardrails (both preventive and detective) that enforce security and compliance policies across all accounts. It integrates with Organizations, Config, and CloudTrail. CloudFormation StackSets (option A) deploys infrastructure but doesn't monitor compliance. Service Catalog (option C) manages approved products, not security configurations. Systems Manager (option D) manages operational tasks, not organization-wide governance.

---

### Question 41 - Answer: B

**Explanation:** API Gateway + Lambda + DynamoDB is a fully serverless stack that can scale from 0 to thousands of requests per second almost instantly. DynamoDB provides consistent single-digit millisecond latency at any scale, meeting the 100ms requirement. Aurora Serverless v2 (option A) has cold start latency and connection management overhead. ECS Fargate (option C) and EC2 (option D) don't scale as quickly to handle sudden bursts from 0 to 10,000 RPS.

---

### Question 42 - Answer: B

**Explanation:** Amazon DLM automates EBS snapshot creation on an hourly schedule (meeting 1-hour RPO). Copying snapshots to the recovery region and using CloudFormation templates to restore the environment when needed (meeting 4-hour RTO) is cost-effective since there's no running infrastructure in the recovery region during normal operations. A full duplicate (option A) is unnecessarily expensive. EFS cross-region replication (option C) changes the storage architecture. Daily manual snapshots (option D) don't meet the 1-hour RPO.

---

### Question 43 - Answer: B

**Explanation:** Aurora Serverless v2 automatically scales capacity up and down based on actual demand, scaling to zero during idle periods. This is ideal for variable workloads — the company pays for high capacity only during business hours and minimal capacity at night. Single-AZ (option A) reduces availability and provides minimal cost savings. A permanent downgrade (option C) would hurt peak-hour performance. DynamoDB (option D) requires re-architecture and doesn't support complex analytical SQL.

---

### Question 44 - Answer: A

**Explanation:** An AWS Site-to-Site VPN can be established within hours over the public internet, providing immediate encrypted connectivity. Once Direct Connect is provisioned (which takes weeks), a VPN overlay can be established over the Direct Connect connection for encryption. VPC peering (option B) doesn't work with on-premises networks. Waiting for Direct Connect only (option C) doesn't provide immediate connectivity. Internet gateway with IP whitelisting (option D) doesn't provide encryption.

---

### Question 45 - Answer: B

**Explanation:** DynamoDB Global Tables provide fully managed multi-region, multi-active replication with eventual consistency (typically sub-second). Data written in any region is automatically replicated to all other regions. DynamoDB Streams + Lambda (option A) requires custom replication logic. On-demand backups (option C) are not suitable for real-time replication. DAX (option D) is a read cache within a single region, not a replication mechanism.

---

### Question 46 - Answer: B

**Explanation:** AWS Direct Connect provides dedicated, private network connectivity between on-premises and AWS with consistent, predictable latency. A private virtual interface enables access to VPC resources. A second VPN (option A) still uses the internet with variable latency. Global Accelerator (option C) doesn't optimize VPN connections to VPCs. Increasing internet bandwidth (option D) doesn't solve the latency variability of internet routing.

---

### Question 47 - Answer: B

**Explanation:** This lifecycle configuration matches the access patterns precisely: S3 Standard for the first 7 days of frequent access, S3 Standard-IA for the reduced access period (7-90 days), Glacier Flexible Retrieval for the rare access period (90 days to 5 years), and expiration at 5 years. Storing all in Standard (option A) is the most expensive. Glacier Deep Archive (option C) makes the first 7 days of frequent access very expensive in retrieval fees. One Zone-IA (option D) sacrifices durability and is expensive for frequent access.

---

### Question 48 - Answer: B

**Explanation:** Origin Access Control (OAC) is the recommended way to restrict S3 access to CloudFront only. The S3 bucket policy is updated to allow access only from the CloudFront distribution's OAC, preventing direct S3 access. Public bucket with signed URLs (option A) doesn't restrict direct S3 access. Versioning (option C) is unrelated to access control. IP-based restrictions (option D) are difficult to maintain as CloudFront edge IPs change.

---

### Question 49 - Answer: A

**Explanation:** SQS FIFO queues provide exactly-once processing semantics through message deduplication. Configuring an appropriate visibility timeout prevents duplicate processing from concurrent workers. Dead-letter queues capture messages that fail processing after a configured number of attempts, preventing poison messages from blocking the queue. SNS (option B) provides at-most-once delivery. Longer retention (option C) doesn't prevent duplicate processing. Multiple standard queues (option D) don't provide exactly-once semantics.

---

### Question 50 - Answer: B

**Explanation:** An internet-facing ALB receives HTTP/HTTPS traffic from the internet for the web tier. An internal ALB between the web and application tiers enables independent scaling of each tier and provides load balancing for the internal communication. A single NLB (option A) operates at layer 4 and doesn't provide HTTP-level features. A single ALB with path-based routing (option C) doesn't allow independent scaling. Classic LB (option D) is legacy and lacks internal load balancing for the app tier.

---

### Question 51 - Answer: C

**Explanation:** The master node and core nodes require stability (they manage the cluster and store HDFS data), so On-Demand is appropriate. Task nodes only run compute tasks and can be terminated without data loss, making them ideal for Spot Instances. Reserved Instances (option B) are wasteful for 4-6 hour daily jobs. On-Demand for all (option A) is more expensive than necessary. Spot for the master (option D) risks cluster failure if the master is interrupted.

---

### Question 52 - Answer: B

**Explanation:** Amazon GuardDuty is a threat detection service that uses machine learning to analyze CloudTrail logs, VPC flow logs, and DNS logs to detect compromised instances, unusual API activity, and unauthorized access. AWS Security Hub aggregates findings from GuardDuty across accounts for centralized visibility. CloudTrail+Athena (option A) requires manual query creation and doesn't provide real-time detection. Config (option C) focuses on configuration compliance, not threat detection. CloudWatch (option D) requires custom metric filters and significant manual effort.

---

### Question 53 - Answer: C

**Explanation:** Amazon EFS provides a fully managed NFS file system that can be mounted by multiple EC2 instances across multiple Availability Zones simultaneously. It is the direct replacement for on-premises NFS. EBS Multi-Attach (option A) is limited to a single AZ and supports only io1/io2 volumes. S3 with File Gateway (option B) is for hybrid scenarios and adds latency. FSx for Windows (option D) uses SMB protocol, not NFS.

---

### Question 54 - Answer: B

**Explanation:** AWS X-Ray provides distributed tracing that traces requests through the entire application stack, showing the time spent in each microservice. It creates service maps and identifies latency bottlenecks. CloudWatch Logs Insights (option A) analyzes logs but doesn't trace requests across services. CloudWatch Metrics (option C) shows general metrics but not per-request tracing. CloudTrail (option D) logs API calls, not application-level performance.

---

### Question 55 - Answer: B

**Explanation:** Deploying each tier across the same AZs and using AZ-aware routing ensures that communication between tiers stays within the same AZ when possible. Data transfer within the same AZ is free, while cross-AZ data transfer incurs charges. A single AZ (option A) eliminates fault tolerance. VPN between AZs (option C) doesn't exist and wouldn't help. VPC peering between AZs (option D) is not applicable as AZs are within the same VPC.

---

### Question 56 - Answer: C

**Explanation:** Lambda functions can only be connected to a single VPC. Since the VPCs have overlapping CIDR ranges, VPC peering (option B) and transit gateways (option D) cannot be used. The solution is to deploy separate Lambda functions in each VPC and have them communicate through a non-VPC AWS service like SQS, SNS, or DynamoDB. Dual VPC configuration (option A) does not exist for Lambda.

---

### Question 57 - Answer: B

**Explanation:** AWS DataSync is designed for automated, accelerated data transfer between on-premises and AWS. It supports scheduling, handles incremental transfers (only changed data), provides encryption in transit and at rest, and has built-in data integrity verification. Snowball (option A) is for bulk offline transfers, not continuous sync. CLI scripts (option C) lack the reliability, bandwidth optimization, and monitoring of DataSync. Transfer Family (option D) is for SFTP/FTP workflows, not automated data synchronization.

---

### Question 58 - Answer: C

**Explanation:** AWS Global Accelerator uses the AWS global backbone network to route traffic from Asia-Pacific to us-east-1 with lower and more consistent latency than internet routing. Combined with CloudFront for static content caching at edge locations, this provides the most comprehensive latency reduction. Deploying in another region (option A) requires maintaining two environments and data synchronization. CloudFront alone (option B) only caches static content — dynamic content still has full round-trip latency. A VPN (option D) would likely increase latency.

---

### Question 59 - Answer: B

**Explanation:** Serverless architectures (Lambda, API Gateway, DynamoDB on-demand, S3) use a pay-per-use pricing model with no minimum fees or idle capacity costs. Resources scale automatically with demand, so the company pays proportionally to actual usage. There is no fixed monthly fee (option A). No commitment is required (option C). Pricing is based on usage, not deployed resources (option D).

---

### Question 60 - Answer: A

**Explanation:** CloudTrail logs can be sent to CloudWatch Logs, where metric filters can detect specific patterns (like root user API activity). A CloudWatch alarm triggers when the metric filter detects a match, and SNS sends the notification. This can alert within minutes. Manual review (option B) is not timely. Config rules (option C) evaluate resource configurations, not API activity. Trusted Advisor weekly checks (option D) are not real-time.

---

### Question 61 - Answer: A, C

**Explanation:** Amazon DynamoDB (option A) provides a managed, highly available key-value store accessible from any instance. Amazon EFS (option C) provides a shared file system that can be mounted by all instances in the Auto Scaling group, persisting data across instance replacements. Instance store volumes (option B) are ephemeral and lost when instances terminate. Instance metadata (option D) is read-only AWS-provided data. Root EBS volumes (option E) are terminated with the instance by default and aren't shared.

---

### Question 62 - Answer: B

**Explanation:** Amazon DynamoDB is a NoSQL database ideal for product catalogs with varying attributes (schemaless). It provides consistent single-digit millisecond performance at any scale and can handle 100,000+ reads per second with provisioned or on-demand capacity. RDS (option A) has rigid schemas that don't suit varying attributes and can't easily scale to 100K reads/sec. Aurora (option C) has the same schema limitations. Redshift (option D) is an analytics data warehouse, not suitable for high-throughput low-latency reads.

---

### Question 63 - Answer: A, C

**Explanation:** S3 Intelligent-Tiering (option A) automatically moves objects that are not accessed to lower-cost tiers, directly addressing the 60% of never-accessed objects. Reducing unnecessary uploads (option C) eliminates both PUT request costs and storage costs for objects that are never used. Requester Pays (option B) shifts costs but doesn't reduce them. Deep Archive for all objects (option D) makes frequently accessed objects expensive to retrieve. Transfer Acceleration (option E) is for upload speed, not cost reduction.

---

### Question 64 - Answer: B

**Explanation:** Aurora Global Database provides read access in up to five secondary regions with typical replication lag under 1 second. In a disaster, a secondary region can be promoted to primary, typically within minutes. Read replicas within one region (option A) don't provide multi-region access. Aurora Multi-Master (option C) is single-region only. Aurora Serverless v2 (option D) doesn't have built-in cross-region failover capability.

---

### Question 65 - Answer: B

**Explanation:** Dedicated Host Reservations provide dedicated physical servers (meeting licensing compliance) with significant discounts for 1-year or 3-year terms. A 3-year term provides the maximum savings. On-Demand Dedicated Instances (option A) provide dedicated hardware but at much higher cost without reservation discounts. Standard Reserved Instances with default tenancy (option C) run on shared hardware, not meeting the dedicated server requirement. Spot Instances (option D) can be interrupted and don't guarantee specific physical servers for licensing.

---

## Scoring Guide

| Score | Rating |
|-------|--------|
| 59-65 (90-100%) | Excellent - You are very well prepared for the exam |
| 49-58 (75-89%) | Good - You are likely to pass but review weak areas |
| 40-48 (62-74%) | Needs Improvement - Review the domains where you scored lowest |
| Below 40 (<62%) | More Study Required - Focus on fundamentals before retaking |

**Tip:** Review any questions you got wrong, identify the domain they belong to, and revisit the relevant module materials before taking the real exam.
