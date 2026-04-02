# Module 09 - End-of-Module Exam Simulation (SAA-C03)

## Cumulative Practice Exam - Modules 01 to 09

**Time Allowed:** 130 minutes
**Number of Questions:** 65
**Passing Score:** 720 out of 1000
**Question Format:** Multiple choice and multiple response

**Coverage:** This exam covers all topics from Modules 01 through 09.

**Instructions:**
- Read each question carefully before selecting your answer
- Some questions ask you to select TWO or THREE correct answers
- There is no penalty for guessing — answer every question
- After completing, check your answers against the Answer Key at the end
- Aim to complete within 130 minutes to simulate real conditions

---

## Questions

**Question 1:**
A company processes customer orders through a web application. Each order must be processed exactly once and in the exact sequence it was placed. The system currently loses orders during traffic spikes. Which messaging solution ensures ordered, exactly-once processing?

A) Amazon SQS Standard queue with visibility timeout
B) Amazon SQS FIFO queue with message group ID
C) Amazon SNS topic with message ordering enabled
D) Amazon Kinesis Data Firehose with buffering

---

**Question 2:**
A media company ingests millions of click-stream events per second from its website. The data must be available for real-time analytics dashboards and also stored in S3 for batch processing. Which architecture meets both requirements?

A) Amazon SQS Standard queue feeding Lambda functions that write to S3
B) Amazon Kinesis Data Streams with a real-time analytics consumer and a Kinesis Data Firehose delivery stream to S3
C) Amazon SNS topic with S3 and Lambda subscriptions
D) Amazon MQ broker with consumers writing to S3

---

**Question 3:**
A solutions architect needs to design a workflow that coordinates multiple Lambda functions in sequence. If any step fails, the entire workflow must retry from the failed step. The workflow must support long-running processes up to 1 year. Which service should the architect use?

A) Amazon SQS with dead-letter queues
B) AWS Step Functions with Standard Workflows
C) Amazon EventBridge Scheduler
D) AWS Lambda with recursive invocations

---

**Question 4:**
A company is migrating an on-premises application that uses RabbitMQ for message brokering. The application relies on AMQP protocol and complex routing patterns including topic exchanges. The migration must require minimal application code changes. Which AWS service should the architect recommend?

A) Amazon SQS with message attributes for routing
B) Amazon SNS with message filtering policies
C) Amazon MQ with a RabbitMQ broker
D) Amazon Kinesis Data Streams with enhanced fan-out

---

**Question 5:**
A company wants to send real-time notifications to multiple downstream systems when a new user registers. The notification must reach a mobile push service, an email service, and a Lambda function that updates a search index. Which architecture provides the MOST scalable fan-out?

A) SQS queue with multiple consumers polling the same queue
B) SNS topic with subscriptions for each downstream system
C) EventBridge event bus with multiple rules
D) Step Functions parallel state invoking all systems

---

**Question 6:**
An application produces messages to an SQS FIFO queue at a rate of 3,000 messages per second. The architect notices that throughput is limited to 300 transactions per second. Which approach increases throughput while maintaining message ordering within logical groups?

A) Switch to an SQS Standard queue
B) Enable high-throughput mode on the FIFO queue and use multiple message group IDs
C) Increase the visibility timeout to reduce reprocessing
D) Enable long polling with a 20-second wait time

---

**Question 7:**
A data engineering team needs to load streaming data into Amazon Redshift with minimal operational overhead. The data arrives continuously from IoT sensors at a rate of 50,000 records per second. Which service delivers data to Redshift with the LEAST management effort?

A) Amazon Kinesis Data Streams with a custom consumer writing to Redshift
B) Amazon Kinesis Data Firehose with Redshift as the destination
C) Amazon SQS queue with Lambda consumers inserting into Redshift
D) Amazon MSK with Kafka Connect and a Redshift sink connector

---

**Question 8:**
A company uses an SNS topic to notify multiple SQS queues. During a deployment, one of the subscribing queues was accidentally deleted. The company wants to ensure that messages sent during the outage can be recovered. What should the architect recommend?

A) Enable message retention on the SNS topic
B) Configure a dead-letter queue on the SNS subscription
C) Enable SNS message archiving to S3
D) Increase the SNS delivery retry policy duration

---

**Question 9:**
A mobile application backend uses AWS AppSync to provide a GraphQL API. The application needs to display real-time updates when data changes, such as new chat messages. Which AppSync feature provides this capability with the LEAST development effort?

A) AppSync queries with client-side polling every 5 seconds
B) AppSync subscriptions over WebSocket connections
C) AppSync mutations with Lambda resolvers that push to SNS
D) AppSync batch operations with DynamoDB Streams

---

**Question 10:**
A company is building an event-driven architecture where producers generate events at variable rates. During peak hours, the consumer services cannot keep up with the event rate. The architect needs to decouple producers from consumers and buffer events. Which solution provides reliable buffering with automatic scaling of consumers?

A) Amazon SNS topic with Lambda subscribers configured with reserved concurrency
B) Amazon SQS queue with an Auto Scaling group of EC2 consumers scaling on ApproximateNumberOfMessagesVisible
C) Amazon Kinesis Data Streams with on-demand capacity mode
D) Direct integration between producers and consumers with exponential backoff

---

**Question 11:**
A financial services company needs to process stock trade messages. Each trade must be processed exactly once, and trades for the same stock symbol must be processed in order. However, trades for different stock symbols can be processed in parallel. Which configuration achieves this?

A) SQS Standard queue with deduplication logic in the consumer
B) SQS FIFO queue with the stock symbol as the message group ID and content-based deduplication
C) Kinesis Data Streams with the stock symbol as the partition key
D) SNS FIFO topic with message grouping by stock symbol

---

**Question 12:**
A company is migrating from Apache Kafka to a managed AWS service. The application relies on Kafka-specific APIs and consumer group semantics. The team wants to minimize code changes. Which service should the architect recommend?

A) Amazon Kinesis Data Streams
B) Amazon SQS with message group IDs
C) Amazon MSK (Managed Streaming for Apache Kafka)
D) Amazon MQ with ActiveMQ engine

---

**Question 13:**
A Step Functions workflow orchestrates an order processing pipeline: validate order, charge payment, reserve inventory, and send confirmation. If the payment charge succeeds but inventory reservation fails, the payment must be refunded. Which Step Functions pattern handles this requirement?

A) A Catch block on the reserve inventory state that transitions to a refund state
B) A Retry block with exponential backoff on the reserve inventory state
C) A Parallel state running payment and inventory simultaneously
D) A Wait state before the inventory reservation to ensure payment settles

---

**Question 14:**
A company has a three-tier web application running on AWS. The application tier instances are in a private subnet. The security team requires that no instance in the private subnet has direct internet access, but the instances need to download software updates from the internet. Which solution meets this requirement?

A) Attach an internet gateway to the VPC and add a route in the private subnet route table
B) Deploy a NAT gateway in a public subnet and add a route from the private subnet to the NAT gateway
C) Create a VPC peering connection to a VPC with internet access
D) Use a transit gateway to route traffic to the internet

---

**Question 15:**
A company stores sensitive financial documents in S3. Compliance requires that all objects are encrypted at rest using keys managed by the company, with full control over key rotation. Which encryption approach meets these requirements?

A) SSE-S3 with automatic key rotation
B) SSE-KMS with a customer managed key and annual rotation enabled
C) SSE-C with customer-provided encryption keys
D) Client-side encryption with AWS Encryption SDK

---

**Question 16:**
A company runs a batch processing application that takes input files from S3, processes them using EC2 instances, and writes results back to S3. The processing is CPU-intensive and takes 2-6 hours per job. Jobs can be interrupted and restarted. The company wants to minimize costs. Which EC2 purchasing option is MOST cost-effective?

A) On-Demand Instances
B) Spot Instances with checkpointing
C) Reserved Instances with 1-year term
D) Dedicated Hosts with Savings Plan

---

**Question 17:**
An application uses Amazon DynamoDB as its primary database. The application performs many reads of the same popular items, causing high read capacity consumption. Which caching solution reduces DynamoDB read costs with the LEAST application changes?

A) Amazon ElastiCache for Redis with application-level caching
B) DynamoDB Accelerator (DAX)
C) Amazon CloudFront with DynamoDB as origin
D) AWS Lambda with in-memory caching

---

**Question 18:**
A company is designing a disaster recovery strategy for an RDS MySQL database. The RPO must be less than 5 minutes and the RTO must be less than 30 minutes. The DR Region is in a different geographic location. Which approach meets these requirements at the LOWEST cost?

A) RDS automated backups with cross-Region backup replication
B) RDS cross-Region read replica with promotion during failover
C) AWS DMS continuous replication to a standby RDS instance in the DR Region
D) RDS Multi-AZ deployment with cross-Region snapshot copy every 5 minutes

---

**Question 19:**
A Kinesis Data Streams application has 4 shards. The company notices that one shard is receiving significantly more data than others, causing processing delays. What is the MOST likely cause and solution?

A) The stream has insufficient shards; add more shards using UpdateShardCount
B) A hot partition key is causing uneven distribution; redesign the partition key strategy
C) The consumer is not using enhanced fan-out; enable enhanced fan-out for the consumer
D) The retention period is too short; increase the retention period to 7 days

---

**Question 20:**
A solutions architect needs to enable communication between two VPCs in different AWS accounts. The VPCs have non-overlapping CIDR ranges. Only specific resources in each VPC need to communicate. Which solution provides the MOST secure connectivity?

A) VPC peering connection with security groups limiting access to specific resources
B) AWS Transit Gateway connecting both VPCs with route table associations
C) AWS PrivateLink with interface VPC endpoints
D) VPN connection between the two VPCs

---

**Question 21:**
A company uses AWS Lambda functions triggered by API Gateway. During peak hours, users experience high latency due to cold starts. The Lambda functions require up to 5 seconds to initialize database connections. Which solution reduces cold start latency MOST effectively?

A) Increase the Lambda function memory allocation
B) Configure provisioned concurrency for the Lambda function
C) Enable API Gateway caching for all endpoints
D) Move database connection initialization outside the handler function

---

**Question 22:**
A company needs to collect, process, and analyze log data from 10,000 EC2 instances in near real-time. The data must be transformed (filtered and enriched) before being stored in S3. Which architecture handles this at scale with MINIMAL operational overhead?

A) CloudWatch Logs agent on each instance, with a subscription filter to Lambda for transformation, writing to S3
B) Kinesis Agent on each instance sending to Kinesis Data Firehose with a Lambda transformation function and S3 destination
C) Fluentd on each instance sending to an SQS queue, with Lambda consumers writing to S3
D) CloudWatch Logs agent on each instance, exporting logs to S3 daily via scheduled task

---

**Question 23:**
A company wants to enforce MFA for all IAM users accessing the AWS Management Console. The policy should deny all actions except managing their own MFA device until MFA is configured. Which IAM policy achieves this?

A) Attach an AWS managed policy that requires MFA for console access
B) Create a custom IAM policy with a Condition key of aws:MultiFactorAuthPresent that denies all actions except IAM MFA-related actions when MFA is not present
C) Enable MFA in the account password policy settings
D) Use AWS Organizations SCP to require MFA for all member accounts

---

**Question 24:**
An e-commerce application uses an SQS queue to process orders. A consumer fails while processing a message, and the message becomes visible again. After multiple failed processing attempts, the message should be moved to a separate queue for investigation. Which configuration achieves this?

A) Set a long visibility timeout on the main queue
B) Configure a dead-letter queue with a maxReceiveCount redrive policy on the source queue
C) Use SQS message timers to delay retry attempts
D) Configure an SNS topic to receive failed messages

---

**Question 25:**
A company needs to build a real-time data pipeline that processes streaming data and loads it into multiple destinations: S3 for data lake storage, Redshift for analytics, and OpenSearch for search capabilities. Which architecture provides the MOST operationally efficient solution?

A) Kinesis Data Streams with three separate consumer applications
B) Kinesis Data Firehose with S3 as the primary destination and Lambda to copy data to Redshift and OpenSearch
C) Kinesis Data Streams feeding three separate Kinesis Data Firehose delivery streams, each configured for one destination
D) Amazon MSK with three Kafka Connect sink connectors

---

**Question 26:**
A company hosts a static website on S3 with CloudFront distribution. After updating content in S3, users still see the old content. What is the MOST cost-effective way to ensure users see updated content immediately?

A) Create a CloudFront invalidation for the updated files
B) Reduce the CloudFront default TTL to 0 seconds
C) Use versioned file names (e.g., style-v2.css) for updated content
D) Disable CloudFront caching entirely

---

**Question 27:**
A company is running a message-driven application that currently uses Amazon MQ with ActiveMQ. The application processes approximately 100 messages per second and needs to scale to handle 100,000 messages per second during peak events. Which migration provides the BEST scalability?

A) Upgrade the Amazon MQ broker to a larger instance type
B) Deploy Amazon MQ in active/standby mode across Availability Zones
C) Migrate to Amazon SQS for improved scalability and reduced operational overhead
D) Add more Amazon MQ brokers in a network of brokers configuration

---

**Question 28:**
A solutions architect is designing a serverless application that needs to aggregate data from multiple API calls, apply business logic, and return a combined response. Some API calls can be made in parallel, while others depend on previous results. Which service orchestrates this workflow MOST effectively?

A) AWS Lambda with nested function invocations
B) AWS Step Functions Express Workflows with Parallel and Map states
C) Amazon SQS with multiple queues and Lambda consumers
D) AWS AppSync with pipeline resolvers

---

**Question 29:**
A company has a Multi-AZ RDS PostgreSQL instance. During a planned maintenance window, the database experiences a brief outage. The application does not automatically reconnect to the database. What should the architect recommend to improve application resilience? (Select TWO.)

A) Implement connection retry logic with exponential backoff in the application
B) Use Amazon RDS Proxy to manage database connections
C) Convert to a Single-AZ deployment to avoid failover
D) Increase the RDS instance size to reduce maintenance time
E) Enable Enhanced Monitoring to prevent maintenance outages

---

**Question 30:**
An organization wants to centrally manage AWS accounts and enforce governance policies. They need to prevent any account from launching EC2 instances in Regions outside of us-east-1 and eu-west-1. Which solution provides this control?

A) IAM policies attached to all users in each account
B) AWS Organizations with an SCP that denies ec2:RunInstances outside the allowed Regions
C) AWS Config rules in each account to detect non-compliant instances
D) CloudWatch alarms monitoring EC2 launches in restricted Regions

---

**Question 31:**
A company needs to process messages from an SQS queue using Lambda. The messages arrive at a variable rate, from 10 per minute during off-hours to 10,000 per minute during peak hours. Which configuration ensures efficient processing with minimal cost?

A) Schedule a Lambda function every minute to poll the queue using the AWS SDK
B) Configure an SQS event source mapping on the Lambda function
C) Use an EventBridge rule to trigger Lambda when messages arrive in SQS
D) Deploy an EC2 instance running a continuous polling application

---

**Question 32:**
A healthcare company stores patient records in DynamoDB. Regulatory requirements mandate that all data access is logged and that data at rest and in transit is encrypted. Which combination of features meets these requirements? (Select TWO.)

A) Enable DynamoDB encryption at rest with AWS managed keys
B) Enable DynamoDB Streams to log all data modifications
C) Use CloudTrail to log all DynamoDB API calls including data-plane operations
D) Use VPC endpoints for DynamoDB to ensure traffic stays within the AWS network
E) Enable server-side encryption on the DynamoDB table using SSE-S3

---

**Question 33:**
A company has an application that sends 500 SNS messages per second. Each message must be delivered to exactly one of four SQS queues based on the message content (order type: standard, express, international, or returns). Which approach routes messages correctly?

A) Create four separate SNS topics, one for each order type
B) Create one SNS topic with four SQS subscriptions using filter policies based on message attributes
C) Use SNS message deduplication to route messages
D) Create an SNS FIFO topic with four message group IDs

---

**Question 34:**
A company runs a web application on EC2 instances behind an ALB. The application must handle SSL/TLS termination. The security team requires that the SSL certificate is managed centrally and renewed automatically. Which approach meets these requirements with the LEAST operational overhead?

A) Install SSL certificates on each EC2 instance and manage renewal with cron jobs
B) Use AWS Certificate Manager (ACM) to provision a public certificate and associate it with the ALB
C) Purchase an SSL certificate from a third-party CA and upload it to IAM
D) Use a self-signed certificate on the ALB for internal traffic

---

**Question 35:**
A gaming company uses Kinesis Data Streams to ingest player event data. Multiple applications need to read from the same stream independently without interfering with each other. Each consumer needs dedicated throughput. Which feature should the architect enable?

A) Kinesis Data Streams fan-out with shared throughput
B) Kinesis Data Streams enhanced fan-out with dedicated throughput per consumer
C) Multiple Kinesis Data Firehose delivery streams reading from the same source
D) Kinesis Client Library (KCL) with multiple consumer groups

---

**Question 36:**
A company wants to implement a blue/green deployment for an application running on ECS with Fargate behind an ALB. The deployment must allow automated rollback if health checks fail. Which service provides this capability?

A) AWS CodePipeline with a manual approval stage
B) AWS CodeDeploy with an ECS blue/green deployment configuration
C) ALB weighted target groups with manual traffic shifting
D) ECS rolling update deployment type

---

**Question 37:**
A solutions architect is designing a data lake architecture. Raw data lands in S3 and must be cataloged, transformed, and made available for SQL queries. Which combination of services provides a serverless ETL and query solution?

A) AWS Glue for ETL and cataloging, Amazon Athena for SQL queries
B) Amazon EMR for ETL, Amazon Redshift Spectrum for SQL queries
C) AWS Lambda for ETL, Amazon RDS for SQL queries
D) Amazon Kinesis Data Firehose for ETL, Amazon DynamoDB for queries

---

**Question 38:**
A company processes sensitive data and must ensure that EC2 instances only communicate with approved AWS services through private connections, never traversing the public internet. The instances need to access S3 and DynamoDB. Which solution meets this requirement?

A) Configure a NAT gateway and restrict security groups to only allow traffic to AWS service IP ranges
B) Create VPC gateway endpoints for S3 and DynamoDB
C) Use AWS PrivateLink for all AWS service access
D) Deploy all AWS services within the VPC

---

**Question 39:**
A Step Functions workflow processes insurance claims. The workflow runs for up to 48 hours and includes human approval steps where an adjuster reviews the claim. Which Step Functions configuration supports this long-running, human-in-the-loop workflow?

A) Step Functions Express Workflows with callback tasks
B) Step Functions Standard Workflows with a Task state using .waitForTaskToken integration
C) Step Functions Standard Workflows with Wait states polling for approval
D) Step Functions Express Workflows with activity tasks

---

**Question 40:**
A company needs to deploy an application across two AWS Regions for high availability. The application uses a PostgreSQL database. Both Regions must be able to accept write operations. Which database solution supports multi-Region active-active writes?

A) Amazon RDS PostgreSQL with cross-Region read replica and manual promotion
B) Amazon Aurora PostgreSQL with Aurora Global Database and write forwarding
C) Amazon DynamoDB Global Tables
D) Amazon Aurora PostgreSQL with Multi-Master (no longer available; use Global Database with managed planned failover)

---

**Question 41:**
A company has an S3 bucket that receives 10,000 PUT requests per second. Some objects need to be processed immediately by a Lambda function, while other objects should be archived to S3 Glacier after 90 days. Which combination of features implements both requirements?

A) S3 Event Notifications to trigger Lambda, and an S3 Lifecycle policy for Glacier transition
B) S3 Replication to a second bucket with Lambda trigger, and manual Glacier migration
C) CloudWatch Events monitoring S3 metrics, and a cron job for Glacier migration
D) SNS notifications from S3, and AWS Backup for Glacier archival

---

**Question 42:**
A company is building a GraphQL API that aggregates data from DynamoDB, a REST API, and an Aurora database. The API must support offline data synchronization for mobile clients. Which service provides this capability natively?

A) Amazon API Gateway with Lambda integrations
B) AWS AppSync with multiple data source resolvers
C) Amazon CloudFront with Lambda@Edge
D) AWS Step Functions with API integrations

---

**Question 43:**
A company has a fleet of 500 EC2 instances generating application logs. The logs must be retained for 7 years for compliance. The logs are frequently accessed for the first 30 days, occasionally accessed for the next 11 months, and rarely accessed after that. Which storage strategy MINIMIZES cost?

A) Store all logs in CloudWatch Logs with a 7-year retention period
B) Store logs in S3 Standard, transition to S3 Standard-IA after 30 days, and transition to S3 Glacier Deep Archive after 1 year
C) Store logs in S3 Standard with a 7-year retention policy
D) Store logs in EBS volumes attached to each instance with snapshots every 30 days

---

**Question 44:**
A company runs a containerized microservices application on ECS. One service publishes events and three other services need to consume those events independently. The events must be persisted for 7 days to allow consumers to replay events if needed. Which messaging solution meets these requirements?

A) Amazon SNS topic with SQS queue subscriptions for each consumer
B) Amazon Kinesis Data Streams with one consumer application per service
C) Amazon SQS with three identical queues receiving copies of each message
D) Amazon MQ with durable topic subscriptions

---

**Question 45:**
A solutions architect must design a solution that allows an on-premises data center to access resources in multiple VPCs. The company has 15 VPCs and expects to add more. The solution must scale and simplify network management. Which approach is MOST scalable?

A) Create VPC peering connections between each VPC and a central VPC connected to on-premises via VPN
B) Use AWS Transit Gateway to connect all VPCs and the on-premises network via VPN or Direct Connect
C) Set up individual VPN connections from on-premises to each VPC
D) Use AWS PrivateLink to expose services from each VPC to on-premises

---

**Question 46:**
An application uses SQS to decouple a front-end from a back-end processing tier. Messages are being processed, but some are processed more than once, causing duplicate entries in the database. The application currently uses an SQS Standard queue. Which solution prevents duplicate processing with MINIMAL code changes?

A) Switch to an SQS FIFO queue with content-based deduplication
B) Implement idempotency logic in the consumer application using a DynamoDB table to track processed message IDs
C) Reduce the visibility timeout to prevent message redelivery
D) Enable long polling to avoid duplicate message delivery

---

**Question 47:**
A company needs to provide temporary access to an S3 bucket for a third-party auditor. The access should expire after 24 hours and be limited to a specific prefix in the bucket. Which approach is MOST secure?

A) Create an IAM user with an access key that expires after 24 hours
B) Generate a pre-signed URL for the S3 bucket prefix with a 24-hour expiration
C) Create an IAM role with a trust policy for the auditor's AWS account and a session duration of 24 hours, with a policy scoped to the specific prefix
D) Make the specific prefix public for 24 hours then remove the bucket policy

---

**Question 48:**
A company is designing a solution to process payment transactions. Each transaction must go through validation, fraud check, payment processing, and notification steps. If the fraud check identifies a suspicious transaction, it must be routed to a manual review queue instead of continuing to payment processing. Which service handles this conditional workflow?

A) Amazon SQS with message attributes and consumer-side routing
B) AWS Step Functions with a Choice state after the fraud check step
C) Amazon SNS with filter policies routing to different SQS queues
D) Amazon EventBridge with content-based routing rules

---

**Question 49:**
A company has an Auto Scaling group behind an ALB. The application performs heavy initialization that takes 3 minutes. New instances are receiving traffic before they are ready, causing errors. What should the architect configure to resolve this issue?

A) Increase the ALB idle timeout to 5 minutes
B) Configure a health check grace period on the Auto Scaling group and increase the ALB health check interval
C) Add a lifecycle hook for the EC2_INSTANCE_LAUNCHING event with a 3-minute heartbeat timeout
D) Use a target group slow start duration of 180 seconds

---

**Question 50:**
A company needs to encrypt all data stored in an S3 bucket using a KMS key. The architect wants to ensure that any unencrypted object upload is automatically rejected. Which approach enforces this requirement?

A) Enable default encryption on the S3 bucket with SSE-KMS
B) Create an S3 bucket policy with a condition that denies s3:PutObject when the x-amz-server-side-encryption header is not aws:kms
C) Use AWS Config to detect and delete unencrypted objects
D) Enable S3 Object Lock to prevent unencrypted uploads

---

**Question 51:**
A company migrates a legacy application that uses JMS (Java Message Service) to AWS. The application has both point-to-point queues and publish-subscribe topics using JMS APIs. The company wants a managed service that supports JMS natively. Which service should the architect recommend?

A) Amazon SQS with the Amazon SQS Java Messaging Library
B) Amazon MQ with ActiveMQ engine
C) Amazon SNS with SQS subscriptions
D) Amazon MSK with a JMS client wrapper

---

**Question 52:**
A company wants to implement a data pipeline where data from multiple SQS queues is aggregated, transformed, and loaded into a data warehouse every 15 minutes. The transformation involves joining data from different queues and applying business rules. Which solution provides this capability?

A) Lambda functions triggered by each SQS queue, writing results to S3, then Redshift COPY
B) AWS Step Functions scheduled every 15 minutes, reading from SQS queues, invoking Lambda for transformation, and loading into Redshift
C) Kinesis Data Firehose with Lambda transformation and Redshift destination
D) AWS Glue with a scheduled ETL job reading from the SQS queues

---

**Question 53:**
A company needs to ensure that all EC2 instances are launched only from approved AMIs. If a non-approved AMI is used, the instance should be flagged as non-compliant. Which service provides continuous compliance monitoring?

A) AWS Systems Manager Inventory
B) AWS Config with a custom rule evaluating the AMI ID
C) Amazon Inspector with a custom assessment template
D) AWS Trusted Advisor with a custom check

---

**Question 54:**
A company is building an event-driven architecture on AWS. When a new file is uploaded to S3, a series of processing steps must occur: thumbnail generation, metadata extraction, and indexing. Each step is independent and can run in parallel. Which architecture is MOST efficient?

A) S3 event notification to an SNS topic, with separate Lambda subscriptions for each processing step
B) S3 event notification to a single Lambda function that performs all three steps sequentially
C) S3 event notification to an SQS queue with a single consumer performing all three steps
D) S3 event notification to Step Functions with a sequential workflow

---

**Question 55:**
A company runs a web application that stores session data in ElastiCache for Redis. The Redis cluster is in a single AZ. The company needs to improve availability without significant application changes. Which configuration provides high availability for the Redis cluster?

A) Enable Redis cluster mode with sharding across multiple AZs
B) Create a Redis replication group with Multi-AZ enabled and automatic failover
C) Deploy a second Redis cluster in another AZ with application-level failover logic
D) Enable Redis backups every hour and restore in case of failure

---

**Question 56:**
A Kinesis Data Streams consumer application processes records with a 24-hour retention period. A bug in the consumer caused it to skip records for 6 hours. After fixing the bug, the team needs to reprocess the skipped records. How can they reprocess the records?

A) Increase the stream retention period and reset the consumer's iterator to the correct timestamp using AT_TIMESTAMP
B) Records cannot be reprocessed; they are automatically deleted after being read
C) Create a new Kinesis stream and replay the records from the source
D) Use Kinesis Data Firehose to replay the records from S3

---

**Question 57:**
A company has a web application that occasionally experiences sudden traffic spikes of 10x the normal load lasting 5-10 minutes. The Auto Scaling group uses target tracking scaling on CPU utilization. The application struggles during these spikes because new instances take 4 minutes to launch and configure. Which combination of strategies improves the application's response to traffic spikes? (Select TWO.)

A) Use predictive scaling to anticipate traffic patterns and pre-warm capacity
B) Switch to simple scaling policy with a lower CPU threshold
C) Configure a warm pool of pre-initialized stopped instances that can be started quickly
D) Increase the maximum capacity of the Auto Scaling group by 50%
E) Reduce the health check grace period to detect failures faster

---

**Question 58:**
A company is designing a solution that uses SNS to deliver messages to subscribers in multiple AWS Regions. The messages contain personally identifiable information (PII) and must be encrypted in transit and at rest. Which configuration meets these security requirements?

A) Enable SNS message encryption with an AWS KMS key and use HTTPS endpoints for all subscriptions
B) Use client-side encryption before publishing to SNS
C) Enable VPC endpoints for SNS and restrict access with security groups
D) Create separate SNS topics in each Region with cross-Region replication

---

**Question 59:**
A solutions architect is designing a serverless API that needs to handle 50,000 requests per second at peak. The API performs simple CRUD operations on DynamoDB. Which architecture handles this load with the LOWEST latency?

A) API Gateway REST API with Lambda integration and DynamoDB
B) API Gateway HTTP API with Lambda integration and DynamoDB
C) ALB with Lambda targets and DynamoDB
D) API Gateway REST API with direct DynamoDB integration using VTL mapping templates

---

**Question 60:**
A company has a VPC with public and private subnets across two AZs. An application in the private subnet needs to access an SQS queue. The security team mandates that traffic to SQS must not traverse the public internet. Which solution meets this requirement?

A) Create a NAT gateway in the public subnet for SQS access
B) Create a VPC interface endpoint for SQS
C) Create a VPC gateway endpoint for SQS
D) Peer the VPC with the AWS SQS service VPC

---

**Question 61:**
A company uses Amazon MSK to stream transaction data. The cluster has three brokers. During a broker failure, the company experiences data loss. Which MSK configuration change prevents data loss during broker failures?

A) Increase the number of brokers to six
B) Set the topic replication factor to 3 and min.insync.replicas to 2
C) Enable MSK Serverless mode for automatic fault tolerance
D) Configure S3 as a backup storage tier for MSK

---

**Question 62:**
A company wants to use AWS Step Functions to process a list of 1,000 items. Each item requires an independent Lambda invocation for processing. The total processing must complete within 5 minutes. Which Step Functions configuration processes items MOST efficiently?

A) A Standard Workflow with a Map state in inline mode processing all items in parallel with a maxConcurrency of 1000
B) An Express Workflow with a Map state processing items in batches via nested Express Workflows
C) A Standard Workflow processing items sequentially in a loop
D) A Standard Workflow with a Distributed Map state processing items in parallel

---

**Question 63:**
A company has an application running on EC2 instances that require access to S3 and DynamoDB. The security team mandates that credentials must not be stored on the instances and must be automatically rotated. Which approach meets these requirements?

A) Store access keys in AWS Secrets Manager with automatic rotation
B) Attach an IAM role to the EC2 instances with policies granting access to S3 and DynamoDB
C) Use environment variables to store credentials on each instance
D) Create an IAM user and store the access keys in AWS Systems Manager Parameter Store

---

**Question 64:**
A company has a data pipeline that receives data from Kinesis Data Streams, transforms it using Lambda, and stores results in DynamoDB. The Lambda function occasionally fails due to timeout. Failed records are retried multiple times, blocking newer records in the shard. Which configuration prevents failed records from blocking the pipeline? (Select TWO.)

A) Configure a maximum retry attempts limit on the event source mapping
B) Configure a bisect batch on function error to isolate the failing record
C) Increase the Lambda function timeout to the maximum of 15 minutes
D) Increase the Kinesis shard count to distribute the load
E) Enable enhanced fan-out on the Kinesis stream

---

**Question 65:**
A company is deploying a microservices application. Service A publishes order events. Service B needs all order events. Service C only needs events for orders above $1,000. Service D needs events for international orders only. All events must be processed asynchronously. Which architecture provides content-based routing with the LEAST complexity?

A) Three separate SQS queues with Service A publishing to each queue based on routing logic
B) An SNS topic with three SQS queue subscriptions, using SNS message filtering policies on Services C and D subscriptions
C) An EventBridge event bus with three rules using event pattern matching
D) A Kinesis Data Stream with three consumer applications filtering records client-side

---

## Answer Key

**Question 1: B**
SQS FIFO queues provide exactly-once processing and maintain strict ordering within a message group. The message group ID ensures that messages with the same group ID are processed in order. Standard queues offer at-least-once delivery and best-effort ordering, which does not guarantee sequence.

**Question 2: B**
Kinesis Data Streams supports multiple consumers reading the same data independently. One consumer performs real-time analytics while a Kinesis Data Firehose delivery stream captures and delivers data to S3 for batch processing. This architecture handles millions of records per second.

**Question 3: B**
AWS Step Functions Standard Workflows support execution durations up to 1 year, provide built-in retry with configurable backoff, and maintain state so workflows can resume from the failed step. Express Workflows are limited to 5 minutes. Lambda recursive invocations are an anti-pattern.

**Question 4: C**
Amazon MQ with a RabbitMQ broker supports AMQP protocol natively, including topic exchanges, direct exchanges, and all RabbitMQ routing patterns. This requires minimal code changes since the existing application already uses RabbitMQ-compatible protocols. SQS and SNS do not support AMQP.

**Question 5: B**
SNS provides native fan-out by delivering a single published message to multiple subscribers (SQS, Lambda, HTTP, email, SMS, mobile push) simultaneously. This is the standard pattern for one-to-many message distribution on AWS. SQS is designed for point-to-point messaging where only one consumer processes each message.

**Question 6: B**
SQS FIFO queues with high-throughput mode support up to 70,000 messages per second (with batching). Using multiple message group IDs allows parallel processing of different groups while maintaining ordering within each group. The default limit of 300 TPS applies per message group ID, so distributing across groups increases total throughput.

**Question 7: B**
Kinesis Data Firehose (now Amazon Data Firehose) natively supports Redshift as a delivery destination. It handles batching, compression, encryption, and loading data via S3 intermediate storage and Redshift COPY command automatically. This requires no custom consumer code or infrastructure management.

**Question 8: B**
SNS supports dead-letter queues (DLQs) on subscriptions. If a message delivery to an SQS subscription fails (e.g., the queue is deleted), SNS retries based on the delivery policy and then sends undeliverable messages to the configured DLQ. SNS does not natively archive messages to S3 or retain them.

**Question 9: B**
AWS AppSync subscriptions use WebSocket connections to push real-time updates to clients automatically when a mutation occurs. This is built into AppSync with minimal configuration — just define a subscription type in the GraphQL schema linked to mutations. No additional infrastructure is needed.

**Question 10: B**
SQS provides reliable buffering with message retention up to 14 days. The ApproximateNumberOfMessagesVisible metric is the ideal scaling metric for an Auto Scaling group of consumers. As the queue depth grows, more consumers are launched automatically, and they scale in when the queue drains.

**Question 11: B**
SQS FIFO queues with message group IDs ensure that messages within the same group (stock symbol) are processed in strict order, while different groups are processed in parallel. Content-based deduplication uses a hash of the message body to prevent duplicate messages within the 5-minute deduplication window.

**Question 12: C**
Amazon MSK is a fully managed Apache Kafka service that runs open-source Kafka. Applications using Kafka APIs, consumer groups, and Kafka-specific features can migrate with minimal code changes — only connection strings need updating. Kinesis and SQS require significant API changes.

**Question 13: A**
Step Functions Catch blocks define fallback states when a state encounters an error. When the inventory reservation fails, the Catch block transitions the workflow to a refund state that reverses the payment charge. This implements the Saga pattern for distributed transactions.

**Question 14: B**
A NAT gateway in a public subnet allows instances in private subnets to initiate outbound connections to the internet (for software updates) while preventing inbound connections from the internet. The private subnet route table directs internet-bound traffic (0.0.0.0/0) to the NAT gateway.

**Question 15: B**
SSE-KMS with a customer managed key (CMK) gives the company full control over the encryption key, including key policies, access control, and the ability to enable annual automatic key rotation. SSE-S3 uses AWS-managed keys with no customer control. SSE-C requires the customer to manage and provide keys with every request.

**Question 16: B**
Spot Instances offer up to 90% savings over On-Demand pricing. Since the batch processing jobs can be interrupted and restarted (with checkpointing to save progress), Spot Instances are ideal. Checkpointing ensures work is not lost if the Spot Instance is reclaimed.

**Question 17: B**
DynamoDB Accelerator (DAX) is a fully managed, in-memory caching layer specifically designed for DynamoDB. It requires minimal application changes — just update the DynamoDB client to the DAX client. DAX provides microsecond read latency for cached items and is API-compatible with DynamoDB.

**Question 18: B**
A cross-Region read replica provides continuous asynchronous replication with an RPO typically under 5 minutes. During failover, the replica can be promoted to a standalone instance within minutes, meeting the 30-minute RTO. Automated backups with cross-Region replication may exceed the 30-minute RTO for restore.

**Question 19: B**
A hot partition key means that a disproportionate number of records are assigned to the same shard based on the partition key hash. The solution is to redesign the partition key to distribute data more evenly across shards. Adding shards does not help if the partition key causes all records to route to the same shard.

**Question 20: A**
VPC peering with security groups provides direct network connectivity between VPCs while allowing granular access control at the resource level. Security groups can restrict traffic to specific instances and ports. PrivateLink is for service access patterns, not general VPC-to-VPC communication.

**Question 21: B**
Provisioned concurrency keeps a specified number of Lambda execution environments initialized and ready to respond immediately, eliminating cold start latency. This is the most effective solution for functions with long initialization times. Moving the database connection outside the handler helps with warm invocations but does not eliminate cold starts.

**Question 22: B**
Kinesis Data Firehose handles data ingestion at scale, supports Lambda transformation inline, and delivers directly to S3. The Kinesis Agent on instances simplifies data collection. This architecture requires minimal operational overhead compared to managing CloudWatch subscriptions or custom consumer infrastructure at the scale of 10,000 instances.

**Question 23: B**
A custom IAM policy using the aws:MultiFactorAuthPresent condition key can deny all actions except IAM MFA-related actions (iam:CreateVirtualMFADevice, iam:EnableMFADevice, etc.) when MFA is not authenticated. This forces users to set up and use MFA before performing any other actions.

**Question 24: B**
A dead-letter queue (DLQ) with a maxReceiveCount redrive policy on the source queue automatically moves messages to the DLQ after the specified number of receive attempts. This prevents poison messages from blocking the queue and isolates them for investigation.

**Question 25: C**
Using Kinesis Data Streams as the ingestion layer with three separate Firehose delivery streams — one for S3, one for Redshift, and one for OpenSearch — provides independent, fully managed delivery to each destination with built-in buffering, compression, and error handling. Each delivery stream is configured independently.

**Question 26: C**
Versioned file names (cache busting) is the most cost-effective approach because it requires no CloudFront invalidation requests (which cost money) and works immediately. When the file name changes, CloudFront treats it as a new object and fetches it from the origin. Invalidation works but incurs costs at scale.

**Question 27: C**
Amazon SQS scales automatically to handle virtually unlimited throughput without any infrastructure management. Amazon MQ, based on ActiveMQ, is limited by broker instance size and requires manual scaling. For applications that can adapt to SQS APIs, migrating from MQ to SQS provides dramatically better scalability.

**Question 28: B**
Step Functions Express Workflows support both Parallel states (for concurrent API calls) and sequential states (for dependent calls). They are optimized for high-volume, short-duration workflows with sub-second billing. Express Workflows support execution durations up to 5 minutes and are cost-effective for API orchestration.

**Question 29: A, B**
Connection retry logic with exponential backoff ensures the application recovers automatically after a brief failover event. RDS Proxy maintains a connection pool and handles failover transparently, reducing connection disruption for applications. Together, they provide robust database connection resilience.

**Question 30: B**
AWS Organizations SCPs provide guardrails that restrict what actions member accounts can perform. An SCP with a Deny effect on ec2:RunInstances with a condition on aws:RequestedRegion excluding us-east-1 and eu-west-1 prevents launching instances in any other Region. SCPs apply to all users and roles in affected accounts.

**Question 31: B**
The SQS event source mapping is the native Lambda integration for SQS. Lambda automatically polls the queue, scales the number of concurrent executions based on queue depth, and processes messages in batches. There is no cost when no messages are in the queue, and it scales to thousands of concurrent executions during peak hours.

**Question 32: A, C**
DynamoDB encryption at rest (enabled by default) encrypts all data, indexes, streams, and backups using KMS keys. CloudTrail with data event logging captures all DynamoDB GetItem, PutItem, and other data-plane API calls, providing a comprehensive access audit trail. DynamoDB Streams logs modifications but not read access.

**Question 33: B**
SNS message filtering policies allow each subscription to define a filter based on message attributes. When a message is published with an "orderType" attribute, SNS evaluates the filter policy on each subscription and delivers the message only to subscriptions whose filter matches. This avoids publishing to multiple topics.

**Question 34: B**
AWS Certificate Manager provides free public SSL/TLS certificates that are automatically renewed. When associated with an ALB, ACM handles certificate deployment and renewal with zero operational overhead. The ALB performs SSL termination, offloading encryption from EC2 instances.

**Question 35: B**
Enhanced fan-out provides dedicated 2 MB/sec throughput per consumer per shard, using HTTP/2 push delivery. This ensures that multiple consumers reading from the same stream do not compete for shared throughput. Without enhanced fan-out, all consumers share the 2 MB/sec per-shard read limit.

**Question 36: B**
AWS CodeDeploy supports ECS blue/green deployments natively. It creates a new task set (green), routes traffic gradually or all at once, monitors health checks, and automatically rolls back to the original task set (blue) if health checks fail. This integrates with ALB listener rules for traffic shifting.

**Question 37: A**
AWS Glue provides serverless ETL with built-in crawlers that catalog data in the Glue Data Catalog. Amazon Athena provides serverless SQL queries directly on S3 data using the Glue Data Catalog as its metastore. This combination is fully serverless with no infrastructure to manage.

**Question 38: B**
VPC gateway endpoints for S3 and DynamoDB route traffic through the AWS private network without requiring a NAT gateway or internet gateway. Gateway endpoints are free and configured via route tables. This ensures traffic to these services never traverses the public internet.

**Question 39: B**
Step Functions Standard Workflows support execution durations up to 1 year, making them suitable for long-running processes. The .waitForTaskToken integration pattern pauses the workflow until an external system (the human adjuster) sends a success or failure callback with the task token. Express Workflows are limited to 5 minutes.

**Question 40: C**
DynamoDB Global Tables provide fully managed, multi-Region, active-active replication with the ability to write to any Region. Aurora Global Database supports write forwarding but not true multi-master writes — it has a single primary Region for writes. For true active-active writes across Regions, DynamoDB Global Tables is the correct choice.

**Question 41: A**
S3 Event Notifications trigger Lambda functions automatically when objects are created, meeting the immediate processing requirement. S3 Lifecycle policies handle automatic transition to Glacier after 90 days. Both features are native to S3 and require no additional infrastructure.

**Question 42: B**
AWS AppSync is a managed GraphQL service that natively supports multiple data sources (DynamoDB, HTTP/REST APIs, Aurora, Lambda) with individual resolvers for each. It includes built-in offline data synchronization for mobile clients using local caching and conflict resolution.

**Question 43: B**
S3 Lifecycle policies automate transitions between storage classes based on age. S3 Standard for the first 30 days provides frequent access performance. S3 Standard-IA reduces cost for occasional access over the next 11 months. S3 Glacier Deep Archive provides the lowest cost for long-term archival of rarely accessed data.

**Question 44: B**
Kinesis Data Streams supports multiple independent consumers reading from the same stream using separate consumer applications. The 7-day retention period (configurable up to 365 days) allows consumers to replay events. Each consumer maintains its own checkpoint position and can re-read from any point in the retention window.

**Question 45: B**
AWS Transit Gateway acts as a central hub connecting multiple VPCs and on-premises networks. It scales to thousands of VPCs and simplifies network management with centralized routing tables. VPC peering creates a full mesh topology that becomes unmanageable at scale.

**Question 46: B**
Implementing idempotency logic using a DynamoDB table to track processed message IDs prevents duplicate processing regardless of the queue type. Before processing, the consumer checks if the message ID exists in DynamoDB. This approach works with Standard queues and requires no queue migration. Switching to FIFO reduces but does not eliminate all duplicates.

**Question 47: C**
Creating an IAM role with a trust policy for the auditor's AWS account allows the auditor to assume the role with temporary credentials. The session duration limits access to 24 hours, and the IAM policy scopes access to the specific S3 prefix. Pre-signed URLs work per object, not per prefix.

**Question 48: B**
Step Functions Choice states evaluate conditions and route the workflow to different states based on the result. After the fraud check step returns a result, the Choice state can route suspicious transactions to a manual review queue or continue to payment processing for legitimate transactions.

**Question 49: D**
The ALB target group slow start duration gradually increases the proportion of requests sent to newly registered targets. Setting it to 180 seconds gives new instances time to initialize before receiving full traffic. The health check grace period prevents premature unhealthy markings, but slow start directly addresses the traffic distribution issue.

**Question 50: B**
An S3 bucket policy with a Deny condition on s3:PutObject when x-amz-server-side-encryption is not aws:kms rejects any upload that does not specify KMS encryption. Default encryption only applies when no encryption header is specified — it does not prevent uploads with other encryption types or unencrypted uploads from older SDK versions.

**Question 51: B**
Amazon MQ with ActiveMQ engine natively supports JMS, including both point-to-point queues and publish-subscribe topics. Applications using JMS APIs connect directly to Amazon MQ with minimal code changes (just update the broker endpoint). SQS has a JMS library but does not support native JMS topics.

**Question 52: B**
Step Functions scheduled every 15 minutes can orchestrate the complete workflow: reading from multiple SQS queues, invoking Lambda functions to join and transform data, and loading results into Redshift. Step Functions supports complex workflows with branching, error handling, and retries, making it ideal for multi-step data pipelines.

**Question 53: B**
AWS Config with a custom rule (or the approved-amis-by-id managed rule) continuously evaluates EC2 instances against a list of approved AMI IDs. Non-compliant instances are flagged automatically whenever a new instance is launched or the rule is re-evaluated. This provides continuous compliance monitoring.

**Question 54: A**
S3 event notification to an SNS topic enables parallel fan-out to multiple Lambda functions. Each Lambda subscription processes independently — thumbnail generation, metadata extraction, and indexing run concurrently. This is more efficient than sequential processing in a single Lambda and simpler than Step Functions for independent parallel tasks.

**Question 55: B**
A Redis replication group with Multi-AZ enabled creates replica nodes in different AZs. With automatic failover enabled, if the primary node fails, ElastiCache automatically promotes a replica to primary within seconds. This requires no application code changes since the endpoint remains the same.

**Question 56: A**
Kinesis Data Streams retains records for the configured retention period (default 24 hours, extendable to 365 days). Using the AT_TIMESTAMP shard iterator type, the consumer can reset its position to the exact timestamp where the bug caused records to be skipped. Records are not deleted after being read — they remain available until the retention period expires.

**Question 57: A, C**
Predictive scaling uses machine learning to analyze historical patterns and pre-scale capacity before anticipated demand increases. A warm pool maintains pre-initialized stopped instances that can be started in seconds rather than the 4 minutes required to launch and configure new instances from scratch. Together, they dramatically improve response to traffic spikes.

**Question 58: A**
SNS server-side encryption using AWS KMS keys encrypts messages at rest within the SNS service. Using HTTPS endpoints for all subscriptions ensures encryption in transit. This combination provides end-to-end encryption for messages containing PII without requiring application-level encryption changes.

**Question 59: D**
API Gateway REST API with direct DynamoDB integration using VTL mapping templates eliminates the Lambda function entirely, reducing latency by removing one network hop and Lambda cold start overhead. For simple CRUD operations, the VTL templates can map HTTP requests directly to DynamoDB API calls. HTTP API has lower latency than REST API for Lambda integrations but cannot do direct DynamoDB integration.

**Question 60: B**
SQS requires a VPC interface endpoint (powered by AWS PrivateLink) to access SQS from within a VPC without traversing the public internet. VPC gateway endpoints are only available for S3 and DynamoDB. The interface endpoint creates an ENI in the subnet that routes SQS traffic through the AWS private network.

**Question 61: B**
Setting the topic replication factor to 3 ensures that each message is replicated across all three brokers. Setting min.insync.replicas to 2 ensures that writes are acknowledged only when at least two replicas have received the data. This prevents data loss even if one broker fails, as the remaining two brokers have the data.

**Question 62: D**
Step Functions Distributed Map state is designed for processing large datasets at scale. It processes items in parallel with high concurrency (up to 10,000 concurrent child executions), making it ideal for processing 1,000 items within the 5-minute window. Inline Map mode has a lower concurrency limit. Express Workflows could work but the Distributed Map state on Standard Workflows is the purpose-built solution.

**Question 63: B**
IAM roles attached to EC2 instances provide temporary credentials that are automatically rotated by the AWS STS service. The EC2 instance metadata service delivers these credentials to applications running on the instance. No long-term credentials are stored anywhere, and the credentials are rotated automatically.

**Question 64: A, B**
Setting a maximum retry attempts limit prevents indefinite retries of a failing record. Bisect batch on function error splits the failed batch in half and retries each half separately, isolating the problematic record. Together, these configurations prevent a single bad record from blocking all processing on the shard.

**Question 65: B**
An SNS topic with SQS queue subscriptions provides asynchronous processing. SNS message filtering policies on Services C and D subscriptions route only matching messages (orders above $1,000 and international orders respectively). Service B's subscription has no filter, receiving all messages. This is the simplest content-based routing approach with no custom routing logic needed.
