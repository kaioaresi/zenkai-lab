# Module 11 - End-of-Module Exam Simulation (SAA-C03)

## Cumulative Practice Exam - Modules 01 to 11

**Time Allowed:** 130 minutes
**Number of Questions:** 65
**Passing Score:** 720 out of 1000
**Question Format:** Multiple choice and multiple response

**Coverage:** This exam covers all topics from Modules 01 through 11.

**Instructions:**
- Read each question carefully before selecting your answer
- Some questions ask you to select TWO or THREE correct answers
- There is no penalty for guessing — answer every question
- After completing, check your answers against the Answer Key at the end
- Aim to complete within 130 minutes to simulate real conditions

---

## Questions

**Question 1:**
A company runs a fleet of EC2 instances for a production web application that operates 24/7. The workload is steady and predictable. The current monthly bill is $50,000 using On-Demand instances. The company wants to reduce costs without changing the architecture. Which purchasing option provides the GREATEST cost savings?

A) Spot Instances
B) 3-year All Upfront Reserved Instances
C) 1-year Compute Savings Plans
D) On-Demand with scheduled scaling

---

**Question 2:**
A data analytics team runs batch jobs every night from 2 AM to 6 AM. The jobs can tolerate interruptions and be restarted. The team wants to minimize costs. Which EC2 purchasing strategy is MOST cost-effective?

A) On-Demand Instances
B) Reserved Instances
C) Spot Instances with checkpointing
D) Dedicated Hosts

---

**Question 3:**
A company uses Amazon S3 to store application logs. The logs are written once and accessed unpredictably — sometimes heavily in the first week, sometimes not accessed for months. Which storage class minimizes cost while maintaining availability?

A) S3 Standard
B) S3 Standard-IA
C) S3 Intelligent-Tiering
D) S3 One Zone-IA

---

**Question 4:**
A solutions architect is designing a VPC for a multi-tier application. The application tier must communicate with the database tier but should not have direct internet access. Which architecture component provides internet access for software updates while keeping the tier private?

A) Internet Gateway
B) NAT Gateway in a public subnet
C) VPC Endpoint
D) Transit Gateway

---

**Question 5:**
A company wants to identify underutilized EC2 instances and receive recommendations for downsizing or terminating them. Which AWS service provides these recommendations?

A) AWS Trusted Advisor
B) AWS Compute Optimizer
C) Amazon CloudWatch
D) AWS Cost Explorer

---

**Question 6:**
A company has purchased 10 Standard Reserved Instances for m5.large in us-east-1a. They realize they now need m5.xlarge instances in us-east-1b instead. What can they do with the Standard Reserved Instances?

A) Modify them to m5.xlarge in us-east-1b
B) Exchange them for Convertible Reserved Instances
C) List them for sale on the Reserved Instance Marketplace
D) Convert them to Savings Plans

---

**Question 7:**
A company is evaluating their AWS bill and notices that data transfer costs are significant. Which data transfer scenario is FREE of charge? (Select TWO)

A) Data transfer IN from the internet to AWS
B) Data transfer between EC2 instances in different AZs
C) Data transfer between EC2 instances in the same AZ using private IPs
D) Data transfer OUT from AWS to the internet (first 100 GB/month)
E) Data transfer between Regions

---

**Question 8:**
A company runs an Auto Scaling group with a mix of On-Demand and Spot Instances. During peak hours, the application requires a minimum of 10 instances. Which Auto Scaling group configuration ensures availability while minimizing cost?

A) Set minimum to 10 On-Demand instances
B) Set a base capacity of 4 On-Demand instances and scale with Spot Instances
C) Use only Spot Instances with a minimum of 10
D) Use only Reserved Instances

---

**Question 9:**
According to the AWS Well-Architected Framework, which pillar specifically addresses the ability to run systems at the lowest price point?

A) Operational Excellence
B) Performance Efficiency
C) Cost Optimization
D) Reliability

---

**Question 10:**
A company wants to receive an alert when their monthly AWS spend exceeds $10,000. Which service should they configure?

A) AWS Cost Explorer
B) AWS Budgets with an alert threshold
C) AWS Pricing Calculator
D) Amazon CloudWatch billing alarm

---

**Question 11:**
A solutions architect needs to design a highly available architecture for a web application that uses session data. The current design stores sessions on the EC2 instance's local disk. What change improves both availability and cost efficiency?

A) Use larger EC2 instances with more local storage
B) Store sessions in Amazon ElastiCache Redis with Multi-AZ
C) Store sessions on EBS volumes
D) Replicate sessions across instances using custom scripts

---

**Question 12:**
A company has a Convertible Reserved Instance for a c5.2xlarge. Their workload requirements have changed and they now need an r5.2xlarge. What can they do?

A) Modify the Reserved Instance to r5.2xlarge
B) Exchange the Convertible RI for a new Convertible RI of equal or greater value
C) Sell it on the Reserved Instance Marketplace
D) Cancel the RI and get a refund

---

**Question 13:**
A company operates a development environment that is only used during business hours (8 AM to 6 PM, Monday to Friday). Which approach provides the GREATEST cost savings for this environment?

A) Use Reserved Instances for the development instances
B) Use a combination of Instance Scheduler and On-Demand instances
C) Use Spot Instances for the development environment
D) Move the development environment to smaller instance types

---

**Question 14:**
A solutions architect needs to store infrequently accessed data that requires rapid retrieval when needed. The data is easily reproducible. Which S3 storage class is MOST cost-effective?

A) S3 Standard
B) S3 Standard-IA
C) S3 One Zone-IA
D) S3 Glacier Instant Retrieval

---

**Question 15:**
A company uses AWS Lambda functions that are invoked millions of times per month with consistent traffic patterns. Each invocation uses 256 MB of memory and runs for 200 ms. Which pricing mechanism would reduce Lambda costs?

A) Provisioned Concurrency for all functions
B) Lambda Reserved Concurrency
C) Compute Savings Plans applied to Lambda
D) Moving to EC2 Reserved Instances

---

**Question 16:**
A solutions architect is reviewing the AWS Cost and Usage Report (CUR) for a company. They notice high costs for NAT Gateway data processing. Which approach reduces NAT Gateway costs? (Select TWO)

A) Replace NAT Gateway with NAT instances
B) Use VPC Gateway Endpoints for S3 and DynamoDB traffic
C) Use VPC Interface Endpoints for other AWS services
D) Increase the NAT Gateway instance size
E) Route all traffic through an Internet Gateway instead

---

**Question 17:**
A company has deployed an RDS Multi-AZ database for their production application. During off-peak hours (nights and weekends), the database is underutilized. Which approach reduces database costs while maintaining high availability?

A) Switch to RDS Single-AZ during off-peak hours
B) Use Aurora Serverless v2 which scales down during low demand
C) Stop the RDS instance during off-peak hours
D) Reduce the instance size during off-peak hours using modify

---

**Question 18:**
A company wants a detailed breakdown of their AWS costs by service, account, and tag. They need to run custom queries and create visualizations. Which tool provides this capability?

A) AWS Budgets
B) AWS Cost Explorer
C) AWS Cost and Usage Report (CUR) with Amazon Athena
D) AWS Billing Dashboard

---

**Question 19:**
A company runs a production database on Amazon RDS for MySQL. The database handles both OLTP transactions and complex reporting queries. The reporting queries are degrading transaction performance. Which approach addresses this while being cost-effective?

A) Upgrade to a larger RDS instance
B) Create an RDS read replica for reporting queries
C) Migrate to Amazon Redshift
D) Add an ElastiCache layer

---

**Question 20:**
A company is using AWS Organizations with multiple accounts. They want to share Reserved Instance discounts across accounts. Which feature enables this?

A) Consolidated billing
B) Service Control Policies
C) AWS RAM (Resource Access Manager)
D) Cross-account IAM roles

---

**Question 21:**
A solutions architect needs to choose between Application Load Balancer and Network Load Balancer. The application is a simple TCP-based service that requires ultra-low latency. Which option is MOST cost-effective?

A) Application Load Balancer
B) Network Load Balancer
C) Classic Load Balancer
D) Multiple EC2 instances with round-robin DNS

---

**Question 22:**
A company stores 500 TB of data in S3 Standard. Analysis shows that 80% of the data hasn't been accessed in over 90 days, but the access patterns for individual objects are unpredictable. Which approach provides the BEST cost optimization?

A) Manually move data to S3 Glacier after 90 days
B) Enable S3 Intelligent-Tiering on the bucket
C) Create lifecycle rules to transition to S3 Standard-IA after 30 days
D) Move all data to S3 One Zone-IA

---

**Question 23:**
A company is designing their disaster recovery strategy. They have an RPO of 1 hour and RTO of 4 hours. Which DR strategy is MOST cost-effective for these requirements?

A) Multi-Site Active/Active
B) Warm Standby
C) Pilot Light
D) Backup & Restore

---

**Question 24:**
A company wants to encrypt all EBS volumes attached to their EC2 instances. They want to use a key managed by AWS. Which is the MOST cost-effective encryption approach?

A) Use AWS managed KMS keys (aws/ebs)
B) Use customer managed KMS keys
C) Use third-party encryption software
D) Use SSE-C encryption

---

**Question 25:**
A company runs a Spot Instance fleet for a batch processing workload. They want to minimize interruptions. Which strategies help reduce Spot interruptions? (Select TWO)

A) Use a single instance type and single AZ
B) Use multiple instance types across multiple AZs
C) Set a maximum price equal to the On-Demand price
D) Use capacity-optimized allocation strategy
E) Use lowest-price allocation strategy

---

**Question 26:**
A mobile application uses Amazon API Gateway and AWS Lambda. The same API responses are requested frequently with identical parameters. Which approach reduces costs by minimizing Lambda invocations?

A) Enable API Gateway caching
B) Increase Lambda memory allocation
C) Use Lambda Provisioned Concurrency
D) Add CloudFront in front of API Gateway

---

**Question 27:**
A company is evaluating whether to use Amazon RDS or Amazon Aurora for a new production MySQL database. The database requires high availability with fast failover. Considering cost and performance, which option is BEST?

A) RDS MySQL Multi-AZ is always cheaper and provides equivalent performance
B) Aurora MySQL provides faster failover and better performance, and can be more cost-effective at scale
C) Aurora MySQL is always more expensive than RDS MySQL
D) RDS MySQL Single-AZ with manual failover scripts

---

**Question 28:**
A company runs containers on Amazon ECS. Some services have unpredictable traffic patterns and others have steady traffic. Which combination of launch types optimizes costs? (Select TWO)

A) Use Fargate for all services for simplicity
B) Use Fargate for unpredictable traffic services
C) Use Fargate Spot for fault-tolerant batch processing tasks
D) Use EC2 launch type with Reserved Instances for steady-state services
E) Use EC2 launch type with Spot Instances for all services

---

**Question 29:**
A solutions architect is reviewing CloudWatch metrics and notices that several EC2 instances have average CPU utilization below 5% consistently. Which AWS service provides specific right-sizing recommendations?

A) AWS Trusted Advisor
B) AWS Cost Explorer right-sizing recommendations
C) AWS Compute Optimizer
D) Amazon CloudWatch anomaly detection

---

**Question 30:**
A company uses Amazon DynamoDB for a production workload. The table receives consistent read and write traffic during business hours and very little traffic at night. Which capacity mode is MOST cost-effective?

A) On-Demand capacity mode
B) Provisioned capacity with Auto Scaling
C) Provisioned capacity with fixed throughput
D) On-Demand with reserved capacity

---

**Question 31:**
A company hosts a static website on Amazon S3. They want to serve it globally with low latency. Which is the MOST cost-effective architecture?

A) Deploy the website in S3 buckets in every Region
B) Use S3 Transfer Acceleration
C) Use Amazon CloudFront with the S3 bucket as origin
D) Use AWS Global Accelerator

---

**Question 32:**
A solutions architect is tasked with reducing the blast radius if an AWS access key is compromised. Which IAM best practice addresses this? (Select TWO)

A) Use IAM roles instead of long-term access keys
B) Attach the AdministratorAccess policy to all users for convenience
C) Implement the principle of least privilege
D) Share access keys among team members
E) Disable MFA to simplify access

---

**Question 33:**
A company is running a message-driven architecture with SQS. Messages are processed by EC2 instances. During low-traffic periods, instances sit idle consuming costs. Which approach optimizes costs?

A) Use a scheduled scaling policy to reduce instances at night
B) Configure target tracking scaling based on the SQS queue depth (ApproximateNumberOfMessagesVisible)
C) Switch to a FIFO queue
D) Increase the message visibility timeout

---

**Question 34:**
A company wants to understand the total cost of running a proposed architecture on AWS before deployment. Which tool should they use?

A) AWS Cost Explorer
B) AWS Budgets
C) AWS Pricing Calculator
D) AWS Cost and Usage Report

---

**Question 35:**
A company needs to process images uploaded to S3. Each image takes 30 seconds to process. The upload rate varies between 10 to 10,000 images per hour. Which architecture is MOST cost-effective?

A) A fleet of On-Demand EC2 instances polling S3
B) S3 event notification triggering Lambda functions
C) A dedicated GPU instance running 24/7
D) EC2 Spot Instances in an Auto Scaling group

---

**Question 36:**
A company manages multiple AWS accounts and wants a single view of costs across all accounts with the ability to allocate costs to business units. Which features should they use? (Select TWO)

A) AWS Organizations consolidated billing
B) Cost allocation tags
C) Individual account billing
D) AWS Artifact
E) Amazon Inspector

---

**Question 37:**
A company runs an application that requires a minimum of 3 EC2 instances at all times and scales up to 12 during peak hours. Peaks occur daily for about 4 hours. Which purchasing strategy is MOST cost-effective?

A) 12 On-Demand Instances
B) 12 Reserved Instances
C) 3 Reserved Instances for baseline + On-Demand for peaks
D) 3 Reserved Instances for baseline + Spot Instances for peaks (with On-Demand fallback)

---

**Question 38:**
A company is migrating an on-premises Oracle database to AWS. They want to reduce licensing costs. Which migration approach achieves this?

A) Migrate to RDS for Oracle with License Included
B) Re-platform to Amazon Aurora PostgreSQL
C) Use EC2 with BYOL for Oracle
D) Migrate to RDS for Oracle with BYOL

---

**Question 39:**
A solutions architect needs to store 100 TB of archival data that may need to be retrieved within 12 hours in rare cases. Which S3 storage class is MOST cost-effective?

A) S3 Standard
B) S3 Glacier Flexible Retrieval
C) S3 Glacier Deep Archive
D) S3 Standard-IA

---

**Question 40:**
A company uses an Application Load Balancer to distribute traffic to EC2 instances. They notice that many requests are for the same static content. Which change reduces both ALB processing costs and EC2 load?

A) Switch to a Network Load Balancer
B) Place Amazon CloudFront in front of the ALB
C) Increase the number of EC2 instances
D) Enable ALB connection draining

---

**Question 41:**
A company runs a development database on RDS. The database is only needed during business hours. Developers forget to stop it manually. Which solution automates cost savings?

A) Use RDS Multi-AZ to reduce costs
B) Use a Lambda function triggered by EventBridge to stop and start the RDS instance on a schedule
C) Move to DynamoDB
D) Use a larger instance to process work faster

---

**Question 42:**
A company has a workload that requires dedicated physical servers for regulatory compliance. Which EC2 purchasing option meets this requirement at the LOWEST cost?

A) On-Demand Instances
B) Dedicated Instances
C) Dedicated Hosts
D) Spot Instances

---

**Question 43:**
A solutions architect is designing a multi-AZ architecture with Auto Scaling. The application requires at least 4 instances to handle production traffic. How should the architect configure the Auto Scaling group across 2 AZs to handle an AZ failure?

A) Minimum of 4 instances (2 per AZ)
B) Minimum of 8 instances (4 per AZ)
C) Minimum of 6 instances (3 per AZ)
D) Minimum of 4 instances in a single AZ with cross-AZ failover

---

**Question 44:**
A company receives a large monthly bill for Amazon CloudWatch. Upon investigation, they find thousands of custom metrics being published every minute. Which approach reduces CloudWatch costs?

A) Disable all CloudWatch monitoring
B) Change custom metrics to standard resolution (60-second intervals) and remove unused metrics
C) Switch to a third-party monitoring solution
D) Increase the metric publishing frequency to reduce total data points

---

**Question 45:**
A company wants to implement a Savings Plan for their compute workloads. They run a mix of EC2 instances, Fargate containers, and Lambda functions. Which Savings Plan provides the MOST flexibility?

A) EC2 Instance Savings Plans
B) Compute Savings Plans
C) SageMaker Savings Plans
D) Reserved Instances

---

**Question 46:**
A company has a three-tier web application. The web tier uses t3.medium instances. CloudWatch shows that CPU credits are rarely consumed and average utilization is 15%. What does this indicate and what action should be taken?

A) The instances are right-sized; no action needed
B) The instances are over-provisioned; consider downsizing to t3.small or t3.micro
C) The instances need more CPU; upgrade to c5.large
D) Switch to burstable performance instances

---

**Question 47:**
A company uses AWS Direct Connect for hybrid connectivity. They want a backup connection that is cost-effective. Which option provides a backup connection at the LOWEST cost?

A) A second AWS Direct Connect connection
B) AWS Site-to-Site VPN as backup
C) AWS Transit Gateway with a second Direct Connect
D) Internet-based VPN using third-party appliance

---

**Question 48:**
A company stores database backups in S3. They need to retain backups for 7 years for compliance. Backups older than 90 days are almost never accessed, but must be retrievable within 48 hours if needed. Which lifecycle policy is MOST cost-effective?

A) Keep all backups in S3 Standard for 7 years
B) Transition to S3 Standard-IA after 30 days, then S3 Glacier Deep Archive after 90 days
C) Transition to S3 Glacier Flexible Retrieval after 90 days
D) Delete backups after 90 days

---

**Question 49:**
A company wants to track and analyze their AWS spending trends over the past 12 months and forecast future costs. Which tool provides this?

A) AWS Budgets
B) AWS Cost Explorer
C) AWS Pricing Calculator
D) AWS Cost and Usage Report

---

**Question 50:**
A company operates an Amazon Aurora MySQL database. Read traffic is 10x write traffic. The company wants to optimize database costs while improving read performance. Which approach is BEST?

A) Scale up the primary Aurora instance
B) Add Aurora read replicas and direct read traffic to the reader endpoint
C) Switch to DynamoDB
D) Implement ElastiCache for all queries

---

**Question 51:**
A company runs a web application that must be available even if an entire Region fails. They have deployed the application in two Regions using Route 53 failover routing. Which component is essential for this to work correctly?

A) Route 53 weighted records
B) Route 53 health checks
C) Route 53 geolocation records
D) Route 53 CNAME records

---

**Question 52:**
A company is reviewing their monthly AWS bill. They notice high costs for Elastic IP addresses. Upon investigation, some EIPs are not associated with running instances. What should they do?

A) Attach all EIPs to running instances or release unassociated EIPs
B) Request a cost waiver from AWS Support
C) Convert EIPs to private IP addresses
D) Move instances to a VPC without EIPs

---

**Question 53:**
A company needs a managed Kubernetes service for their containerized applications. They want to minimize infrastructure management overhead. Which service should they use?

A) Self-managed Kubernetes on EC2
B) Amazon EKS with Fargate
C) Amazon ECS with EC2 launch type
D) AWS App Runner

---

**Question 54:**
A company uses Amazon Kinesis Data Streams for real-time data processing. They have provisioned 20 shards but metrics show that most shards are underutilized. Which action reduces costs?

A) Switch to Kinesis Data Firehose
B) Reduce the number of shards using UpdateShardCount
C) Increase the data retention period
D) Enable enhanced fan-out

---

**Question 55:**
A company needs to deploy a relational database for a test environment. The database will only be used during testing hours (approximately 4 hours per day). Which option is MOST cost-effective?

A) RDS On-Demand Multi-AZ instance running 24/7
B) Aurora Serverless v2 that scales to zero
C) RDS On-Demand Single-AZ instance stopped when not in use
D) DynamoDB On-Demand

---

**Question 56:**
A company is using AWS Budgets and receives an alert that their EC2 spending is forecasted to exceed their budget by 30%. Which actions should the solutions architect take? (Select TWO)

A) Review AWS Compute Optimizer for right-sizing recommendations
B) Ignore the alert since it is only a forecast
C) Check for idle or underutilized instances using Cost Explorer
D) Immediately terminate all EC2 instances
E) Switch all instances to Spot without evaluating workload requirements

---

**Question 57:**
A company operates a data lake on Amazon S3. They need to query the data using standard SQL without loading it into a separate database. Which service provides this at the LOWEST cost?

A) Amazon Redshift
B) Amazon Athena
C) Amazon RDS
D) Amazon EMR

---

**Question 58:**
A company uses AWS Lambda for API processing. They notice cold start latency affecting user experience for a subset of critical functions. Which feature addresses cold starts while the architect evaluates cost impact?

A) Lambda Provisioned Concurrency
B) Lambda Reserved Concurrency
C) Increasing Lambda memory
D) Using Lambda@Edge

---

**Question 59:**
A company has deployed an Amazon ElastiCache Redis cluster for session management. The cluster uses r6g.xlarge nodes, but monitoring shows memory utilization is consistently below 20%. What should the architect recommend?

A) Add more nodes to the cluster
B) Downsize to r6g.large or r6g.medium nodes
C) Switch to ElastiCache Memcached
D) Enable Redis cluster mode

---

**Question 60:**
A company processes log files stored in S3. They want to analyze logs from the last 30 days frequently and archive older logs. Which S3 storage configuration is MOST cost-effective?

A) Store all logs in S3 Standard
B) Store all logs in S3 Glacier Flexible Retrieval
C) Store recent logs in S3 Standard with lifecycle policy to transition to S3 Glacier Flexible Retrieval after 30 days
D) Store all logs in S3 Intelligent-Tiering

---

**Question 61:**
A solutions architect is comparing EC2 Instance Savings Plans with Compute Savings Plans. The company frequently changes instance families and Regions. Which plan is MOST appropriate?

A) EC2 Instance Savings Plans — they are cheaper and provide more flexibility
B) Compute Savings Plans — they apply across instance families, Regions, and compute services
C) Standard Reserved Instances — they provide the deepest discounts
D) On-Demand pricing — Savings Plans are not worth the commitment

---

**Question 62:**
A company uses an SQS queue with Lambda as the consumer. They want to handle message processing failures efficiently and avoid paying for repeated failed processing attempts. Which feature should they configure?

A) Increase the queue's message retention period
B) Configure a dead-letter queue to capture failed messages after a maximum receive count
C) Increase the Lambda function timeout
D) Enable SQS long polling

---

**Question 63:**
A company is running a PostgreSQL database on EC2 with manually managed backups and patching. They want to reduce operational overhead and potentially cost. Which migration provides these benefits?

A) Migrate to a larger EC2 instance
B) Migrate to Amazon RDS for PostgreSQL
C) Migrate to Amazon Redshift
D) Keep the current setup and automate with scripts

---

**Question 64:**
A company wants to set up a billing alarm to notify when actual or forecasted charges exceed a threshold. Which combination of services achieves this? (Select TWO)

A) AWS Budgets
B) AWS Config
C) Amazon SNS
D) AWS CloudTrail
E) AWS Artifact

---

**Question 65:**
A company's finance team wants to understand which business units are driving AWS costs. Resources are shared across multiple teams. Which approach enables cost attribution to business units?

A) Create separate AWS accounts for each business unit
B) Implement cost allocation tags and activate them for billing
C) Use AWS Budgets to set limits per team
D) Review the monthly invoice manually

---

## Answer Key

**Question 1 — B**
3-year All Upfront Reserved Instances provide the greatest discount (up to 72% off On-Demand) for steady, predictable workloads running 24/7.

**Question 2 — C**
Spot Instances with checkpointing provide up to 90% savings over On-Demand. Since the batch jobs can tolerate interruptions and be restarted, Spot is ideal.

**Question 3 — C**
S3 Intelligent-Tiering automatically moves objects between access tiers based on usage patterns, ideal for unpredictable access. There are no retrieval fees.

**Question 4 — B**
A NAT Gateway in a public subnet allows instances in private subnets to initiate outbound internet connections for updates while remaining inaccessible from the internet.

**Question 5 — B**
AWS Compute Optimizer analyzes resource utilization and provides specific right-sizing recommendations for EC2 instances, Auto Scaling groups, EBS volumes, and Lambda functions.

**Question 6 — C**
Standard Reserved Instances cannot be exchanged for different instance types or sizes. However, they can be listed for sale on the Reserved Instance Marketplace.

**Question 7 — A, C**
Data transfer IN from the internet to AWS is always free. Data transfer between instances in the same AZ using private IPs is also free.

**Question 8 — B**
A base capacity of On-Demand instances ensures minimum availability, while Spot Instances handle the scaling portion at lower cost. This mixed strategy optimizes cost and availability.

**Question 9 — C**
The Cost Optimization pillar of the Well-Architected Framework specifically focuses on avoiding unnecessary costs and running systems at the lowest price point.

**Question 10 — B**
AWS Budgets allows setting custom cost thresholds and configuring alerts (via SNS or email) when actual or forecasted spending exceeds the defined budget.

**Question 11 — B**
ElastiCache Redis with Multi-AZ provides a highly available, managed session store that is both cost-effective and eliminates the single point of failure of local disk storage.

**Question 12 — B**
Convertible Reserved Instances can be exchanged for a different instance family, OS, or tenancy, as long as the new RI is of equal or greater value.

**Question 13 — B**
Instance Scheduler (or Lambda/EventBridge) stops instances outside business hours. This reduces costs by ~70% since instances only run 50 hours/week instead of 168.

**Question 14 — C**
S3 One Zone-IA is the most cost-effective for infrequently accessed, reproducible data since it costs less than Standard-IA and the data can be recreated if the AZ is lost.

**Question 15 — C**
Compute Savings Plans provide up to 17% savings on Lambda and apply automatically to consistent Lambda usage without changing the architecture.

**Question 16 — B, C**
VPC Gateway Endpoints for S3/DynamoDB eliminate NAT Gateway data processing charges for those services. Interface Endpoints similarly reduce NAT traffic for other AWS services.

**Question 17 — B**
Aurora Serverless v2 automatically scales capacity based on demand, scaling down to a minimum ACU during off-peak hours, reducing costs while maintaining Multi-AZ availability.

**Question 18 — C**
The Cost and Usage Report (CUR) provides the most detailed billing data. When combined with Athena, it enables custom SQL queries and detailed cost analysis by any dimension.

**Question 19 — B**
An RDS read replica offloads reporting queries from the primary database, improving transaction performance without the cost of upgrading the primary instance.

**Question 20 — A**
Consolidated billing in AWS Organizations enables RI and Savings Plan discounts to be shared across all accounts in the organization automatically.

**Question 21 — B**
NLB is optimized for TCP traffic with ultra-low latency and costs less than ALB for simple TCP load balancing without HTTP-level features.

**Question 22 — B**
S3 Intelligent-Tiering is ideal for large datasets with unpredictable access patterns. It automatically moves objects between tiers without retrieval fees, optimizing costs.

**Question 23 — C**
Pilot Light meets the 1-hour RPO with continuous data replication and 4-hour RTO with pre-provisioned core infrastructure that can be scaled up during a disaster.

**Question 24 — A**
AWS managed KMS keys (aws/ebs) are provided at no additional charge for EBS encryption, making them the most cost-effective option. Customer managed keys incur monthly fees.

**Question 25 — B, D**
Using multiple instance types across multiple AZs increases the available Spot capacity pool. Capacity-optimized allocation strategy selects pools with the most available capacity, reducing interruptions.

**Question 26 — A**
API Gateway caching stores responses and serves them for identical requests without invoking Lambda, directly reducing invocation costs and improving response times.

**Question 27 — B**
Aurora provides up to 5x better performance than standard MySQL, faster failover (typically under 30 seconds), and can be more cost-effective at scale due to its efficient storage architecture.

**Question 28 — B, D**
Fargate is cost-effective for variable workloads (pay-per-use), while EC2 with Reserved Instances provides the best pricing for steady-state workloads.

**Question 29 — C**
AWS Compute Optimizer uses machine learning to analyze utilization metrics and provides specific instance type recommendations for right-sizing, including CPU, memory, and network.

**Question 30 — B**
Provisioned capacity with Auto Scaling adjusts throughput based on actual demand, scaling down at night to reduce costs while scaling up during business hours.

**Question 31 — C**
CloudFront with S3 origin is the most cost-effective way to serve static content globally. It caches content at edge locations and reduces S3 data transfer costs.

**Question 32 — A, C**
Using IAM roles eliminates the risk of long-term credential exposure. Least privilege ensures that even if access is compromised, the blast radius is minimized.

**Question 33 — B**
Target tracking scaling based on SQS queue depth automatically adjusts the number of instances based on actual message volume, scaling to zero during quiet periods.

**Question 34 — C**
AWS Pricing Calculator allows estimating costs for proposed architectures before deployment by configuring services and seeing estimated monthly costs.

**Question 35 — B**
Lambda is most cost-effective for variable workloads with 30-second processing times. You only pay for actual compute time, and it scales automatically from 10 to 10,000 invocations.

**Question 36 — A, B**
Consolidated billing provides a unified view of costs across accounts, and cost allocation tags enable attributing costs to specific business units, projects, or environments.

**Question 37 — D**
3 Reserved Instances cover the always-on baseline at a discount. Spot Instances handle peaks cost-effectively, with On-Demand fallback ensuring availability if Spot is unavailable.

**Question 38 — B**
Re-platforming to Aurora PostgreSQL eliminates Oracle licensing costs entirely, providing significant cost savings while maintaining relational database capabilities.

**Question 39 — C**
S3 Glacier Deep Archive is the lowest-cost storage class. Standard retrieval within 12 hours meets the requirement, and the archival nature of the data matches the use case.

**Question 40 — B**
CloudFront caches static content at edge locations, reducing both ALB processing (fewer requests reach the ALB) and EC2 load (fewer requests reach the instances).

**Question 41 — B**
A Lambda function triggered by EventBridge on a cron schedule can automatically stop the RDS instance outside business hours and start it before work hours.

**Question 42 — B**
Dedicated Instances run on single-tenant hardware but are less expensive than Dedicated Hosts since you don't pay for the entire physical server.

**Question 43 — B**
With 2 AZs, you need 4 instances per AZ (8 total) so that if one AZ fails, the remaining AZ has 4 instances to handle production traffic.

**Question 44 — B**
Switching to standard resolution (60 seconds) reduces the number of data points by up to 60x compared to high-resolution metrics. Removing unused metrics eliminates unnecessary charges.

**Question 45 — B**
Compute Savings Plans apply to EC2, Fargate, and Lambda across any Region and instance family, providing the most flexibility for diverse compute workloads.

**Question 46 — B**
A t3.medium with 15% average CPU utilization and unused CPU credits is over-provisioned. Downsizing to t3.small or t3.micro reduces costs while still providing adequate performance.

**Question 47 — B**
AWS Site-to-Site VPN provides encrypted connectivity as a backup for Direct Connect at a fraction of the cost of a second Direct Connect connection.

**Question 48 — B**
Transitioning to Standard-IA after 30 days saves on frequently unaccessed data, and Glacier Deep Archive after 90 days provides the lowest cost for long-term retention with 48-hour retrieval capability.

**Question 49 — B**
AWS Cost Explorer provides historical spending analysis, trend visualization, and cost forecasting capabilities for up to 12 months of historical data.

**Question 50 — B**
Aurora read replicas distribute read traffic efficiently. The reader endpoint automatically load-balances across replicas, improving performance and allowing the primary to focus on writes.

**Question 51 — B**
Route 53 health checks monitor the health of resources in each Region. Without health checks, Route 53 cannot detect a Regional failure and trigger failover.

**Question 52 — A**
Unassociated Elastic IP addresses incur hourly charges. Attaching them to running instances or releasing unused ones eliminates unnecessary costs.

**Question 53 — B**
Amazon EKS with Fargate provides managed Kubernetes with serverless compute, eliminating the need to manage EC2 instances for the worker nodes.

**Question 54 — B**
Reducing the number of shards using UpdateShardCount right-sizes the stream to actual throughput needs, directly reducing the per-shard hourly cost.

**Question 55 — C**
An RDS Single-AZ instance that is stopped when not in use only incurs storage costs when stopped. This is the most cost-effective for intermittent testing workloads.

**Question 56 — A, C**
Compute Optimizer provides right-sizing recommendations, and Cost Explorer helps identify idle or underutilized instances. Both actions address the root cause of overspending.

**Question 57 — B**
Amazon Athena is a serverless query service that charges per query based on data scanned. There is no infrastructure to manage, making it the lowest cost for ad-hoc SQL queries on S3 data.

**Question 58 — A**
Lambda Provisioned Concurrency keeps functions initialized and ready to respond, eliminating cold start latency for critical functions.

**Question 59 — B**
With consistently low memory utilization (below 20%), the cluster nodes are significantly over-provisioned. Downsizing to smaller node types reduces costs while maintaining adequate capacity.

**Question 60 — C**
Keeping recent logs in S3 Standard enables fast access for analysis, while transitioning older logs to Glacier Flexible Retrieval after 30 days significantly reduces storage costs.

**Question 61 — B**
Compute Savings Plans apply across EC2 instance families, Regions, OS, tenancy, and also apply to Fargate and Lambda, providing maximum flexibility for changing requirements.

**Question 62 — B**
A dead-letter queue captures messages that fail processing after the maximum receive count, preventing repeated (and costly) failed processing attempts while preserving the messages for investigation.

**Question 63 — B**
Migrating to Amazon RDS eliminates the operational overhead of managing backups, patching, and high availability. RDS automated backups and Multi-AZ reduce both cost and effort.

**Question 64 — A, C**
AWS Budgets creates cost thresholds and triggers alerts. Amazon SNS delivers notifications to subscribers via email, SMS, or other protocols.

**Question 65 — B**
Cost allocation tags (both AWS-generated and user-defined) enable granular cost attribution. When activated for billing, they appear in cost reports and Cost Explorer for analysis by business unit.
