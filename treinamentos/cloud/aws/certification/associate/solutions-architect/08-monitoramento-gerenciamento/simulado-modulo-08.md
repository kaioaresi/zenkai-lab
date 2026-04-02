# Module 08 - End-of-Module Exam Simulation (SAA-C03)

## Cumulative Practice Exam - Modules 01 to 08

**Time Allowed:** 130 minutes
**Number of Questions:** 65
**Passing Score:** 720 out of 1000
**Question Format:** Multiple choice and multiple response

**Coverage:** This exam covers all topics from Modules 01 through 08.

**Instructions:**
- Read each question carefully before selecting your answer
- Some questions ask you to select TWO or THREE correct answers
- There is no penalty for guessing — answer every question
- After completing, check your answers against the Answer Key at the end
- Aim to complete within 130 minutes to simulate real conditions

---

## Questions

**Question 1:**
A company has a production application running on EC2 instances behind an ALB. The operations team needs to be notified when the average CPU utilization across all instances exceeds 80% for 5 consecutive minutes. Which solution meets this requirement?

A) Create a CloudWatch metric alarm on the ALB's CPU metric
B) Create a CloudWatch metric alarm on the Auto Scaling group's CPUUtilization metric with a period of 60 seconds and evaluation periods of 5
C) Enable detailed monitoring on EC2 and use CloudTrail to track CPU usage
D) Use AWS Trusted Advisor to monitor CPU utilization

---

**Question 2:**
A company wants to track all changes made to their AWS resources, including who made each change and when. The logs must be stored securely for 1 year. Which solution provides the MOST comprehensive audit trail?

A) Enable VPC Flow Logs and store them in S3
B) Enable AWS CloudTrail with a trail that logs management events to an S3 bucket with a 1-year lifecycle policy
C) Enable CloudWatch Logs for all services
D) Enable AWS Config recording and store configuration history in S3

---

**Question 3:**
A development team needs to trace requests as they travel through a microservices architecture built on Lambda, API Gateway, and DynamoDB. They want to identify performance bottlenecks and debug latency issues. Which service should the architect recommend?

A) Amazon CloudWatch Logs Insights
B) AWS CloudTrail
C) AWS X-Ray
D) Amazon EventBridge

---

**Question 4:**
A company wants to automate patching of EC2 instances across multiple accounts and Regions. The patching must follow an approval process and maintain a maintenance window. Which service provides this capability?

A) AWS Config with remediation actions
B) AWS Systems Manager Patch Manager
C) Amazon Inspector with auto-patching
D) AWS Lambda with custom patching scripts

---

**Question 5:**
A company wants to detect when an IAM policy is changed and automatically trigger a Lambda function to evaluate the change. Which service combination provides event-driven automation for this use case?

A) CloudTrail logging with S3 event notifications
B) AWS Config rule with a custom Lambda evaluator
C) Amazon EventBridge rule matching IAM policy change events from CloudTrail
D) Amazon SNS topic subscribed to IAM events

---

**Question 6:**
A company needs to monitor custom application metrics from EC2 instances, such as memory utilization and disk queue depth. These metrics are not available in CloudWatch by default. How should the architect collect these metrics?

A) Enable detailed monitoring on the EC2 instances
B) Install the CloudWatch agent on the instances and configure custom metrics
C) Use AWS X-Ray to collect system metrics
D) Enable EC2 instance monitoring in AWS Config

---

**Question 7:**
A company wants to receive recommendations for cost optimization, performance improvement, security enhancements, and fault tolerance for their AWS resources. Which service provides these recommendations out of the box?

A) AWS Config
B) AWS CloudWatch
C) AWS Trusted Advisor
D) AWS Systems Manager

---

**Question 8:**
A solutions architect needs to centralize log collection from multiple sources including VPC Flow Logs, CloudTrail, and application logs from EC2 instances. The logs must be searchable and retained for 90 days. Which architecture is MOST cost-effective?

A) Send all logs to Amazon S3 and query with Athena
B) Send all logs to CloudWatch Logs with a 90-day retention period and use CloudWatch Logs Insights for queries
C) Send all logs to Amazon OpenSearch Service
D) Send all logs to Amazon Redshift for analysis

---

**Question 9:**
A company runs a critical application that must trigger an alarm if the application's health check fails for more than 2 consecutive checks. The health check runs every minute. The alarm should send a notification to the operations team and also trigger an Auto Scaling action. Which CloudWatch alarm configuration is correct?

A) Metric: HealthyHostCount, Threshold: less than 1, Period: 60 seconds, Evaluation Periods: 2, with SNS and Auto Scaling actions
B) Metric: UnHealthyHostCount, Threshold: greater than 0, Period: 300 seconds, Evaluation Periods: 1, with SNS action only
C) Metric: HTTPCode_Target_5XX_Count, Period: 60 seconds, Evaluation Periods: 2, with Lambda action
D) Metric: RequestCount, Threshold: equals 0, Period: 60 seconds, Evaluation Periods: 2

---

**Question 10:**
A security team wants to be notified whenever someone logs into the AWS Management Console using the root account. Which solution provides real-time notification?

A) AWS Config rule for root account usage
B) Amazon EventBridge rule matching root console login events from CloudTrail, triggering an SNS notification
C) CloudWatch Logs subscription filter on CloudTrail logs
D) GuardDuty finding for root account usage

---

**Question 11:**
A company uses AWS Systems Manager to manage a fleet of EC2 instances. The operations team needs to run a shell script on 500 instances simultaneously to update a configuration file. Which Systems Manager capability should be used?

A) Session Manager
B) Run Command
C) State Manager
D) Automation

---

**Question 12:**
A company has an application that generates logs at a rate of 10 GB per hour. The logs need to be analyzed in real-time for error patterns and stored for 30 days. The company wants to minimize costs. Which architecture should the architect recommend?

A) Send logs to CloudWatch Logs with a 30-day retention and use metric filters for error detection
B) Send logs to Amazon Kinesis Data Firehose to S3 and use Athena for analysis
C) Send logs to Amazon OpenSearch Service with a 30-day index retention
D) Store logs on EBS volumes attached to each instance

---

**Question 13:**
A company wants to enforce that all EC2 instances must have specific tags (Environment, Owner, CostCenter) when launched. If an instance is launched without these tags, it should be flagged as non-compliant. Which service provides this capability?

A) AWS CloudTrail with log analysis
B) AWS Config with the required-tags managed rule
C) AWS Trusted Advisor with tag checking
D) Amazon CloudWatch with custom metrics

---

**Question 14:**
A solutions architect needs to automate the creation of AMIs for a fleet of EC2 instances every week. The AMIs older than 30 days should be automatically deregistered. Which service provides the SIMPLEST automation?

A) AWS Lambda function triggered by EventBridge on a weekly schedule
B) AWS Systems Manager Automation with a maintenance window
C) AWS Backup with a backup plan
D) Custom script running on an EC2 instance via cron

---

**Question 15:**
A company has deployed a three-tier application. The operations team notices intermittent latency spikes. They need to correlate metrics from the ALB, EC2 instances, and RDS database on a single dashboard to identify the bottleneck. Which approach should the architect recommend?

A) Create a CloudWatch dashboard with widgets for ALB latency, EC2 CPU/network, and RDS read/write latency metrics
B) Use AWS X-Ray to trace every request through all tiers
C) Enable VPC Flow Logs and analyze network patterns
D) Use AWS Config to check resource configurations

---

**Question 16:**
A company needs to store database credentials that are accessed by Lambda functions. The credentials must be encrypted, automatically rotated every 30 days, and the rotation must not cause any application downtime. Which solution BEST meets these requirements?

A) AWS Systems Manager Parameter Store SecureString with a Lambda rotation function
B) AWS Secrets Manager with multi-user rotation strategy
C) Environment variables in the Lambda function configuration encrypted with KMS
D) AWS KMS with a custom key store

---

**Question 17:**
A company is deploying an application across two Availability Zones. The application requires a shared file system that supports NFS protocol and automatically scales storage capacity. Which storage solution should the architect recommend?

A) Amazon EBS with Multi-Attach
B) Amazon EFS with Standard storage class
C) Amazon FSx for Windows File Server
D) Amazon S3 with mountpoint

---

**Question 18:**
A company wants to implement a blue/green deployment strategy for their application running on EC2 instances behind an ALB. Which approach provides the safest deployment with the ability to quickly roll back?

A) Create a new target group with new instances, test, then switch the ALB listener rule to the new target group
B) Perform a rolling update of instances in the existing target group
C) Stop all current instances and launch new instances
D) Use CloudFront to switch between origins

---

**Question 19:**
A company has an application running on EC2 instances that processes messages from an SQS queue. During peak hours, the queue depth grows significantly. The architect needs to scale the number of EC2 instances based on the queue depth. Which metric should be used for Auto Scaling?

A) CPUUtilization of the EC2 instances
B) ApproximateNumberOfMessagesVisible in the SQS queue
C) NumberOfMessagesSent to the SQS queue
D) ApproximateAgeOfOldestMessage in the SQS queue

---

**Question 20:**
A company is using Amazon RDS with Multi-AZ deployment. The operations team wants to be notified when a failover event occurs. Which monitoring approach should be implemented?

A) CloudWatch alarm on the RDS ReplicaLag metric
B) RDS Event Subscriptions with SNS notification for failover events
C) CloudTrail log monitoring for RDS API calls
D) Custom health check script running on an EC2 instance

---

**Question 21:**
A solutions architect is designing a VPC for a new application. The VPC must support at least 1,000 IP addresses and be divided into 4 subnets (2 public, 2 private) across 2 Availability Zones. What is the SMALLEST VPC CIDR block that meets this requirement?

A) /24 (256 addresses)
B) /22 (1,024 addresses)
C) /21 (2,048 addresses)
D) /20 (4,096 addresses)

---

**Question 22:**
A company wants to migrate their on-premises MySQL database to AWS with minimal downtime. The database is 2 TB and the company wants to use Aurora MySQL as the target. Which migration approach minimizes downtime?

A) Use mysqldump to export and import the data
B) Use AWS Database Migration Service (DMS) with full load and CDC
C) Use AWS Snowball to transfer the database files
D) Create an Aurora read replica of the on-premises MySQL instance

---

**Question 23:**
A company has a web application that serves static assets (images, CSS, JavaScript) and dynamic API responses. The static assets rarely change but the API responses change frequently. Which caching strategy optimizes performance while ensuring API responses are current?

A) Use CloudFront for everything with a 24-hour TTL
B) Use CloudFront for static assets with a long TTL and short TTL for API responses, with cache invalidation as needed
C) Use ElastiCache for all content
D) Disable caching entirely to ensure freshness

---

**Question 24:**
A company runs a data analytics workload on EMR clusters that are needed for 8 hours per day, 5 days per week. The workload can tolerate interruptions. Which EC2 purchasing option provides the MOST cost savings for the worker nodes?

A) On-Demand instances
B) 1-year Reserved Instances
C) Spot Instances
D) Dedicated Hosts

---

**Question 25:**
A company stores sensitive documents in S3 with SSE-KMS encryption. An auditor requests a report showing all KMS key usage (encrypt/decrypt operations) for the past 90 days. Which service provides this information?

A) Amazon S3 server access logs
B) AWS CloudTrail logs filtered for KMS API calls
C) AWS KMS key usage metrics in CloudWatch
D) AWS Config resource timeline for the KMS key

---

**Question 26:**
A company has a stateless web application running on EC2 instances. The application needs to be highly available and cost-effective. The company can tolerate up to 10 minutes of downtime during instance replacement. Which architecture is MOST cost-effective?

A) Multi-AZ deployment with Auto Scaling group (min: 2) behind an ALB
B) Single instance with an Elastic IP and CloudWatch alarm for auto-recovery
C) Auto Scaling group across two AZs with min: 1, desired: 1 behind an ALB with health checks
D) Two instances in the same AZ behind an ALB

---

**Question 27:**
A media company needs to deliver video content to users worldwide with low latency. The videos are stored in S3 and range from 100 MB to 5 GB. Which architecture provides the BEST user experience?

A) S3 Transfer Acceleration
B) Amazon CloudFront with S3 as the origin
C) S3 cross-Region replication with Route 53 latency-based routing
D) Multiple S3 buckets in different Regions with geographic routing

---

**Question 28:**
A company has an application that uses DynamoDB. The table has a partition key of "user_id" and a sort key of "timestamp". The application needs to query all items for a specific user within a date range. The application also needs to query by "order_status" across all users. How should the architect design the table?

A) Create a Global Secondary Index (GSI) with "order_status" as the partition key
B) Create a Local Secondary Index (LSI) with "order_status" as the sort key
C) Scan the table with a filter expression for "order_status"
D) Create a separate table for order status queries

---

**Question 29:**
A company has deployed a Lambda function that processes images uploaded to S3. The function occasionally times out when processing large images. The function currently has the default timeout of 3 seconds and 128 MB of memory. What should the architect recommend to address the timeout issue? (Select TWO)

A) Increase the Lambda function timeout to a value that accommodates large images
B) Increase the Lambda function memory allocation
C) Deploy the Lambda function in a VPC
D) Use provisioned concurrency for the Lambda function
E) Enable Lambda Edge for image processing

---

**Question 30:**
A company wants to implement a CI/CD pipeline for their application. Code changes should be automatically built, tested, and deployed to a staging environment. Which combination of AWS services provides a FULLY managed CI/CD pipeline?

A) AWS CodePipeline, AWS CodeBuild, and AWS CodeDeploy
B) Jenkins on EC2 with custom deployment scripts
C) GitHub Actions with AWS CLI
D) AWS Lambda triggered by S3 events

---

**Question 31:**
A company runs a web application that experiences varying traffic patterns. During the day, the application serves 1,000 requests per second, but at night it drops to 10 requests per second. The company wants a database that automatically scales capacity based on demand. Which database solution is MOST appropriate?

A) Amazon RDS for MySQL with read replicas
B) Amazon Aurora Serverless v2
C) Amazon DynamoDB with on-demand capacity mode
D) Amazon Redshift with concurrency scaling

---

**Question 32:**
A company's security team wants to continuously monitor their AWS environment for compliance with CIS AWS Foundations Benchmark. Non-compliant resources should be flagged and reported. Which service provides automated compliance checks against CIS benchmarks?

A) Amazon GuardDuty
B) AWS Security Hub with CIS AWS Foundations Benchmark standard enabled
C) AWS Trusted Advisor
D) Amazon Inspector

---

**Question 33:**
A solutions architect is designing a disaster recovery solution for a critical application. The primary site is in us-east-1. The RTO is 4 hours and RPO is 1 hour. The DR solution must be cost-effective. Which strategy is MOST appropriate?

A) Multi-site active-active
B) Warm standby
C) Pilot light
D) Backup and restore

---

**Question 34:**
A company needs to securely connect to EC2 instances in a private subnet for troubleshooting. The company does not want to manage SSH keys or open port 22 in security groups. Which solution provides secure access?

A) Deploy a bastion host in the public subnet
B) Use AWS Systems Manager Session Manager
C) Configure a VPN connection to the VPC
D) Assign public IP addresses to the instances

---

**Question 35:**
A company has an Auto Scaling group with a target tracking scaling policy based on CPU utilization at 60%. During a sudden traffic spike, the Auto Scaling group is slow to add instances, causing performance degradation. How should the architect improve scaling responsiveness? (Select TWO)

A) Use step scaling policies with aggressive scaling thresholds
B) Implement predictive scaling based on historical traffic patterns
C) Reduce the cooldown period
D) Increase the target CPU utilization to 80%
E) Decrease the health check grace period

---

**Question 36:**
A company has a workload that reads the same data repeatedly from an RDS PostgreSQL database. The queries are identical and return the same results for several hours. The architect wants to reduce database load. Which caching solution requires the LEAST application code changes?

A) Amazon ElastiCache for Redis with application-level caching
B) Amazon ElastiCache for Memcached
C) Amazon RDS Proxy
D) API Gateway caching

---

**Question 37:**
A company wants to monitor all API calls made within their AWS account and receive alerts for any calls made from outside the company's known IP address ranges. Which solution provides this capability?

A) VPC Flow Logs with CloudWatch metric filters
B) CloudTrail logs with EventBridge rules matching source IP conditions
C) GuardDuty with custom threat lists
D) Security Hub with custom insights

---

**Question 38:**
A company runs a legacy application on a single EC2 instance that cannot be modified to run on multiple instances. The instance uses an instance store volume for temporary data. If the instance fails, it must be automatically replaced. Which solution provides this capability?

A) Auto Scaling group with min: 1, max: 1, desired: 1
B) CloudWatch alarm with EC2 auto-recovery action
C) Elastic IP with a health check script
D) Route 53 health check with failover routing

---

**Question 39:**
A company needs to create a unified view of operational data from multiple AWS services. They want to see EC2 instance status, patch compliance, and software inventory from a single console. Which service provides this operational visibility?

A) AWS CloudWatch dashboards
B) AWS Systems Manager Explorer
C) AWS Config aggregator
D) AWS Security Hub

---

**Question 40:**
A company has deployed an application on ECS Fargate. The application logs must be sent to CloudWatch Logs for monitoring. Which configuration is required?

A) Install the CloudWatch agent in the container
B) Configure the awslogs log driver in the ECS task definition
C) Mount an EFS volume and write logs to it
D) Use a sidecar container running Fluentd

---

**Question 41:**
A company wants to implement automatic remediation when an S3 bucket is made public. The remediation should remove the public access within minutes. Which architecture provides this automation?

A) AWS Trusted Advisor with manual remediation
B) AWS Config rule (s3-bucket-public-read-prohibited) with auto-remediation via SSM Automation
C) Amazon Macie with automated response
D) CloudWatch Events monitoring S3 access patterns

---

**Question 42:**
A company has an application that uses an RDS Multi-AZ MySQL database. The development team needs a copy of the production database for testing, but it must not impact production performance. Which approach is MOST appropriate?

A) Create a read replica and use it for testing
B) Create a snapshot of the production database and restore it to a new RDS instance
C) Use DMS to replicate data to a test database
D) Export the database using mysqldump during off-peak hours

---

**Question 43:**
A company runs a web application that must maintain PCI DSS compliance. The security team needs to generate a report showing which AWS resources are compliant and which are not. The report must be generated weekly. Which service provides this compliance reporting?

A) AWS Artifact
B) AWS Config with conformance packs for PCI DSS
C) AWS Trusted Advisor
D) Amazon Inspector

---

**Question 44:**
A company has configured CloudWatch alarms for their production environment. The operations team is receiving too many alarm notifications during normal auto-scaling events. How should the architect reduce alarm noise?

A) Delete all CloudWatch alarms
B) Configure composite alarms that combine multiple conditions before triggering notifications
C) Increase all alarm thresholds to 95%
D) Disable SNS notifications

---

**Question 45:**
A company wants to implement a tagging strategy across their AWS Organization. All resources must be tagged with "Department" and "Project" tags. Non-compliant resources should be reported. Which approach provides organization-wide tag compliance monitoring?

A) IAM policies requiring tags on resource creation
B) AWS Config organizational rules for required tags across all member accounts
C) SCPs requiring tags on all API calls
D) CloudFormation stack policies enforcing tags

---

**Question 46:**
A company has a Lambda function that connects to an RDS database in a private subnet. During peak load, the database is overwhelmed by the number of concurrent database connections opened by Lambda. Which solution addresses this issue?

A) Increase the RDS instance size
B) Use Amazon RDS Proxy to manage connection pooling
C) Reduce Lambda concurrency limit
D) Use DynamoDB instead of RDS

---

**Question 47:**
A company wants to track the operational health of their entire AWS environment, including resource utilization, application performance, and infrastructure issues. They want a single pane of glass for all operational data. Which service provides this capability?

A) AWS CloudWatch with cross-account observability
B) AWS Systems Manager OpsCenter
C) AWS Health Dashboard
D) AWS Config

---

**Question 48:**
A company has an application running on EC2 instances that writes logs to local disk. The operations team needs to collect these logs centrally and set up alerts when error rates exceed a threshold. Which solution provides centralized log collection and alerting?

A) Use S3 as log storage with Athena queries
B) Install the CloudWatch agent to send logs to CloudWatch Logs, then create metric filters and alarms for error patterns
C) Use EFS shared storage for centralized logging
D) Send logs to an SQS queue for processing

---

**Question 49:**
A company uses AWS KMS for encrypting data. The security team needs to understand which IAM principals have used a specific KMS key in the past 30 days. Which approach provides this information?

A) Review the KMS key policy
B) Query CloudTrail logs for KMS API calls (Encrypt, Decrypt, GenerateDataKey) filtered by the key ID
C) Check CloudWatch metrics for the KMS key
D) Review the KMS key grants

---

**Question 50:**
A company is designing a multi-tier architecture. The web tier uses EC2 instances in an Auto Scaling group. The application tier uses Lambda functions. The database tier uses Aurora Serverless. The architect needs to ensure that the Lambda functions can only be invoked by the web tier instances. Which approach is correct?

A) Use Lambda resource-based policy to allow invocation only from the IAM role attached to the web tier instances
B) Configure a security group on the Lambda function
C) Use a VPC endpoint for Lambda
D) Configure Lambda to only accept requests from specific IP addresses

---

**Question 51:**
A company wants to migrate 50 TB of data from their on-premises NFS file server to Amazon EFS. The migration must be completed within one week. Which service provides the FASTEST migration?

A) AWS DataSync
B) AWS Transfer Family
C) rsync over Direct Connect
D) AWS Snowball Edge

---

**Question 52:**
A company runs a real-time analytics dashboard that queries an RDS database. The dashboard is experiencing slow response times during business hours. Analysis shows that 80% of queries are read operations fetching the same data repeatedly. Which solution improves performance with MINIMAL code changes?

A) Add RDS read replicas and modify the application to use the reader endpoint
B) Deploy ElastiCache for Redis and implement application-level caching
C) Migrate to Aurora with read replicas
D) Use DynamoDB with DAX

---

**Question 53:**
A company wants to enforce that all EBS volumes in their account are encrypted. Any unencrypted volume should be detected and reported. Which solution provides continuous compliance monitoring?

A) CloudWatch alarm on EBS volume creation
B) AWS Config rule (encrypted-volumes) with continuous evaluation
C) AWS Trusted Advisor security check
D) GuardDuty policy findings

---

**Question 54:**
A company needs to schedule automated tasks in response to AWS resource state changes. For example, when an EC2 instance changes to a "stopped" state, a Lambda function should be triggered to send a notification. Which service enables this event-driven automation?

A) AWS CloudTrail
B) Amazon EventBridge
C) Amazon SNS
D) AWS Config

---

**Question 55:**
A company has a VPC with both IPv4 and IPv6 enabled. EC2 instances in a private subnet need to access the internet using IPv6 but should not be reachable from the internet. Which component should the architect add?

A) NAT gateway
B) Internet gateway
C) Egress-only internet gateway
D) VPC endpoint

---

**Question 56:**
A company wants to run a batch processing job every day at 2 AM UTC. The job runs a script on 10 EC2 instances that are part of a Systems Manager managed fleet. Which approach automates this scheduling?

A) CloudWatch alarm triggering a Lambda function
B) Systems Manager Maintenance Window with a Run Command task
C) EventBridge rule with a cron expression triggering SSM Run Command
D) EC2 user data script with a cron job

---

**Question 57:**
A company has an S3 bucket with versioning enabled. Objects are frequently updated, and the company is concerned about storage costs from accumulating old versions. Which feature helps manage storage costs for versioned objects?

A) S3 Lifecycle rules to transition or expire non-current object versions
B) S3 Intelligent-Tiering
C) S3 Object Lock
D) S3 Replication

---

**Question 58:**
A company needs to collect and analyze VPC Flow Logs to identify unusual network traffic patterns, such as unexpected data transfers to external IP addresses. Which approach provides actionable insights from flow log data?

A) Store flow logs in S3 and query with Amazon Athena using SQL
B) Store flow logs in CloudWatch Logs and use basic search
C) Export flow logs to a spreadsheet for manual analysis
D) Use AWS Config to analyze network traffic

---

**Question 59:**
A company operates a global application and wants to route users to the closest Region while providing automatic failover if a Region becomes unhealthy. Which Route 53 configuration achieves this?

A) Simple routing with multiple values
B) Weighted routing with health checks
C) Latency-based routing with health checks and failover
D) Geolocation routing without health checks

---

**Question 60:**
A company needs to perform vulnerability assessments on their EC2 instances to check for CVEs and CIS benchmarks. The assessment must run continuously and report findings automatically. Which service provides this capability?

A) AWS Trusted Advisor
B) Amazon Inspector
C) Amazon GuardDuty
D) AWS Config

---

**Question 61:**
A company has an EventBridge rule that triggers a Lambda function when an EC2 instance is terminated. The Lambda function logs the event details and notifies the operations team. Recently, some termination events were missed. What is the MOST likely cause?

A) The Lambda function has reached its concurrency limit
B) EventBridge has a delivery delay
C) The IAM role for the EventBridge rule lacks permission to invoke the Lambda function
D) CloudTrail is not enabled in the Region

---

**Question 62:**
A solutions architect is designing a solution to process CloudTrail logs in near real-time to detect specific API calls and trigger automated responses. Which architecture provides near real-time processing?

A) CloudTrail delivering logs to S3 with periodic Athena queries
B) CloudTrail integration with CloudWatch Logs and metric filters with alarms
C) CloudTrail delivering logs to S3 with Lambda triggered by S3 events
D) Manual review of CloudTrail logs in the AWS Console

---

**Question 63:**
A company has deployed 200 EC2 instances across 5 AWS accounts. The operations team needs to view the software inventory and patch compliance status across all instances from a single location. Which service provides this centralized view?

A) AWS Config aggregator
B) AWS Systems Manager with resource data sync and Explorer
C) Amazon CloudWatch cross-account dashboards
D) AWS Organizations with consolidated billing

---

**Question 64:**
A company wants to implement a canary deployment for their Lambda function. They want to gradually shift traffic from the old version to the new version while monitoring for errors. Which feature supports this requirement?

A) Lambda versions with weighted alias routing
B) API Gateway canary deployment
C) CloudFront with multiple origins
D) Route 53 weighted routing

---

**Question 65:**
A company needs to detect configuration drift from their desired baseline across their AWS environment. For example, if someone modifies a security group rule, the change should be detected within minutes and recorded. Which service provides continuous configuration change detection?

A) AWS CloudTrail
B) Amazon GuardDuty
C) AWS Config with configuration recording enabled
D) AWS Trusted Advisor

---

## Answer Key

**Question 1: B**
CloudWatch metric alarms can monitor the Auto Scaling group's CPUUtilization metric. Setting a period of 60 seconds with 5 evaluation periods means the alarm triggers when CPU exceeds 80% for 5 consecutive minutes. ALBs don't have a CPU metric. CloudTrail logs API calls, not metrics.

**Question 2: B**
AWS CloudTrail logs all API calls (management events) in your AWS account, including the identity of the caller, time, source IP, and parameters. A trail storing logs to S3 with a lifecycle policy provides secure, long-term storage. VPC Flow Logs capture network traffic, not API calls. Config tracks resource configurations, not user actions.

**Question 3: C**
AWS X-Ray provides distributed tracing across microservices, showing request flow, latency at each service, and error identification. It integrates natively with Lambda, API Gateway, and DynamoDB. CloudWatch Logs Insights queries logs but doesn't provide visual trace maps. CloudTrail logs API calls, not request traces.

**Question 4: B**
AWS Systems Manager Patch Manager provides automated patching with patch baselines (approval rules), maintenance windows (scheduling), and multi-account/multi-Region support through AWS Organizations integration. Inspector detects vulnerabilities but doesn't patch them.

**Question 5: C**
Amazon EventBridge can match CloudTrail management events in near real-time, including IAM policy changes. An EventBridge rule can target a Lambda function for evaluation and response. This is more efficient than processing CloudTrail logs from S3, which has a delay.

**Question 6: B**
The CloudWatch agent must be installed on EC2 instances to collect OS-level metrics like memory utilization and disk metrics. Detailed monitoring increases EC2 metrics frequency to 1 minute but doesn't add new metrics. X-Ray provides tracing, not system metrics.

**Question 7: C**
AWS Trusted Advisor provides checks across five categories: Cost Optimization, Performance, Security, Fault Tolerance, and Service Limits. It provides actionable recommendations for improving your AWS environment. Full checks require Business or Enterprise support plans.

**Question 8: B**
CloudWatch Logs with a 90-day retention period provides a cost-effective centralized log solution. CloudWatch Logs Insights enables interactive querying with a serverless SQL-like syntax. OpenSearch provides more powerful search but is more expensive and requires cluster management. S3 with Athena works but requires more setup for near real-time searching.

**Question 9: A**
The HealthyHostCount metric with a threshold of less than 1 (or UnHealthyHostCount > 0), a 60-second period, and 2 evaluation periods means the alarm triggers after 2 consecutive failed health checks. CloudWatch alarms can have multiple actions including SNS notifications and Auto Scaling policies.

**Question 10: B**
Amazon EventBridge (formerly CloudWatch Events) can match CloudTrail events for root console logins in near real-time and trigger an SNS notification. This provides the fastest notification. GuardDuty also detects root usage but may have a slight delay compared to EventBridge.

**Question 11: B**
Systems Manager Run Command allows executing commands (shell scripts, PowerShell) on managed instances at scale without SSH access. It supports rate control and error thresholds. Session Manager provides interactive shell access. State Manager applies configurations continuously. Automation runs multi-step workflows.

**Question 12: A**
CloudWatch Logs with metric filters provides real-time error detection at scale. The 30-day retention meets storage requirements. Metric filters can count error patterns and trigger alarms. At 10 GB/hour, CloudWatch Logs pricing is competitive, especially with log class selection (Standard vs. Infrequent Access).

**Question 13: B**
AWS Config with the required-tags managed rule evaluates resources for required tags and marks non-compliant resources. This provides continuous monitoring and can trigger remediation. CloudTrail logs API calls but doesn't evaluate tag compliance.

**Question 14: C**
AWS Backup provides a fully managed backup service with backup plans that can schedule AMI creation and manage retention policies (including deleting AMIs older than 30 days). It requires minimal setup compared to custom Lambda functions or SSM Automation documents.

**Question 15: A**
A CloudWatch dashboard can display metrics from ALB (TargetResponseTime, HTTPCode), EC2 (CPUUtilization, NetworkIn/Out), and RDS (ReadLatency, WriteLatency, DatabaseConnections) on a single page with synchronized time ranges. This provides the best correlation view. X-Ray provides request tracing but requires application instrumentation.

**Question 16: B**
AWS Secrets Manager with multi-user rotation strategy uses two sets of credentials. While one set is being rotated, the other remains active, ensuring zero downtime during rotation. Single-user rotation has a brief period where the old password is invalid. SSM Parameter Store requires custom rotation logic.

**Question 17: B**
Amazon EFS supports NFS protocol, is accessible from multiple AZs, and automatically scales storage capacity with no provisioning needed. EBS Multi-Attach is limited to io1/io2 volumes in the same AZ and doesn't support NFS. FSx for Windows uses SMB protocol, not NFS.

**Question 18: A**
Creating a new target group with new instances allows testing before switching traffic. The ALB listener rule can be updated to point to the new target group. If issues arise, simply switching the listener rule back provides instant rollback. This is the standard ALB blue/green pattern.

**Question 19: B**
ApproximateNumberOfMessagesVisible represents the queue depth (backlog) and is the best metric for scaling consumers. If the queue grows, more instances are needed. CPU utilization doesn't reflect queue backlog. NumberOfMessagesSent indicates producer rate, not consumer capacity needs.

**Question 20: B**
RDS Event Subscriptions allow you to subscribe to specific event categories (including failover) and receive notifications via SNS. This is the native RDS notification mechanism for operational events. ReplicaLag is for read replicas, not Multi-AZ failover detection.

**Question 21: C**
A /22 provides 1,024 addresses, but AWS reserves 5 addresses per subnet. With 4 subnets from a /22 (each /24 = 256 - 5 = 251 usable), total usable is 1,004. This barely meets 1,000 but the subnets would need to be /24 each, and a /22 can only be divided into four /24 subnets. A /21 (2,048 addresses) provides more comfortable room with four /23 subnets (512 - 5 = 507 usable each).

**Question 22: B**
AWS DMS with full load and CDC (Change Data Capture) minimizes downtime by performing an initial full load while the source remains active, then continuously replicating changes until cutover. mysqldump requires downtime during the full export/import cycle.

**Question 23: B**
CloudFront can serve static assets with a long TTL (e.g., days/weeks) and dynamic API responses with a short TTL (e.g., seconds). Cache invalidation can be used when static assets are updated. This optimizes performance for static content while ensuring API freshness.

**Question 24: C**
Spot Instances provide up to 90% savings over On-Demand pricing. For an 8-hour daily workload that can tolerate interruptions, Spot is ideal for EMR worker nodes. The EMR master node should use On-Demand for stability. Reserved Instances require 24/7 usage to be cost-effective.

**Question 25: B**
CloudTrail logs all KMS API calls including Encrypt, Decrypt, GenerateDataKey, and ReEncrypt. These logs include the calling principal, key ID, and timestamp. Filtering CloudTrail logs by KMS service and key ID provides a complete usage audit trail.

**Question 26: C**
An Auto Scaling group with min:1, desired:1 across two AZs behind an ALB provides automatic instance replacement if the instance fails. The ALB health check detects failures and the Auto Scaling group replaces the instance within minutes. This is more cost-effective than running two instances (min:2) and provides better availability than a single instance with auto-recovery.

**Question 27: B**
Amazon CloudFront caches content at edge locations worldwide, providing low-latency delivery. For large video files, CloudFront supports byte-range fetching and edge caching. S3 Transfer Acceleration speeds up uploads to S3, not downloads to users. Cross-Region replication adds cost and complexity.

**Question 28: A**
A Global Secondary Index (GSI) with "order_status" as the partition key allows efficient queries across all users by status. LSIs must share the same partition key as the base table. Scanning the entire table is inefficient and expensive. A separate table adds complexity.

**Question 29: A, B**
Increasing the timeout allows more time for large image processing. Increasing memory also increases CPU allocation proportionally in Lambda, providing more processing power. VPC deployment doesn't improve processing speed. Provisioned concurrency reduces cold starts but doesn't affect processing time.

**Question 30: A**
AWS CodePipeline orchestrates the pipeline, CodeBuild compiles and tests code, and CodeDeploy deploys to EC2/ECS/Lambda. This is a fully managed, integrated CI/CD solution. Jenkins requires infrastructure management. GitHub Actions is external to AWS.

**Question 31: B**
Aurora Serverless v2 automatically scales compute capacity based on demand, ideal for applications with varying traffic. It scales up in seconds and scales down when not needed. DynamoDB on-demand also auto-scales but is a NoSQL database, which may not suit the relational data model.

**Question 32: B**
AWS Security Hub supports the CIS AWS Foundations Benchmark as a built-in security standard. It automatically runs checks against CIS controls and provides a compliance score. GuardDuty detects threats but doesn't check CIS compliance. Trusted Advisor provides limited checks, not comprehensive CIS benchmarks.

**Question 33: C**
Pilot light maintains core infrastructure (database replication) in the DR Region with minimal cost. During a disaster, additional resources are quickly provisioned. With an RTO of 4 hours, there's enough time to scale up from pilot light. Warm standby meets the RTO more comfortably but costs more. Backup and restore may exceed the 4-hour RTO for complex applications.

**Question 34: B**
Systems Manager Session Manager provides secure shell access to EC2 instances without SSH keys, open inbound ports, or bastion hosts. It uses the SSM agent (pre-installed on Amazon Linux and Windows AMIs) and logs all session activity. Access is controlled through IAM policies.

**Question 35: A, B**
Step scaling policies allow aggressive scaling actions (add more instances) at higher thresholds, responding faster to sudden spikes. Predictive scaling uses ML to anticipate traffic patterns and pre-scale. Reducing cooldown could cause oscillation. Increasing target CPU means scaling later, worsening the problem.

**Question 36: A**
ElastiCache for Redis with application-level caching is the standard solution for caching database queries. While it requires some code changes, it provides the most control and performance. RDS Proxy helps with connection management but doesn't cache query results. API Gateway caching only works for API responses, not direct database queries.

**Question 37: B**
CloudTrail logs include the source IP address of every API call. EventBridge can filter CloudTrail events and match conditions including source IP ranges. This enables near real-time alerting for API calls from unknown IP addresses.

**Question 38: A**
An Auto Scaling group with min:1, max:1, desired:1 automatically replaces a failed instance. If the instance is terminated or fails health checks, the Auto Scaling group launches a new one. EC2 auto-recovery only works for system-level failures (status checks), not application-level failures, and instance store data is lost anyway.

**Question 39: B**
AWS Systems Manager Explorer provides an aggregated view of operational data across AWS accounts and Regions, including EC2 status, patch compliance, and inventory data. It provides a customizable dashboard for operational visibility. OpsCenter manages operational issues but doesn't provide the same breadth of overview.

**Question 40: B**
The awslogs log driver is the native ECS logging driver that sends container logs directly to CloudWatch Logs. It's configured in the task definition and requires no agent installation within the container. The Fargate launch type doesn't allow installing agents directly.

**Question 41: B**
AWS Config with the s3-bucket-public-read-prohibited rule detects public S3 buckets and can trigger automatic remediation via SSM Automation documents. The remediation runs a document that removes public access policies/ACLs. This provides detection and response within minutes.

**Question 42: B**
Creating a snapshot of the production database and restoring it to a new RDS instance has no impact on production performance. Snapshots are taken from the standby instance in Multi-AZ deployments. Read replicas consume replication bandwidth. mysqldump can impact production performance.

**Question 43: B**
AWS Config with conformance packs provides pre-built templates for compliance frameworks including PCI DSS. Conformance packs evaluate resources against PCI DSS controls and generate compliance reports. AWS Artifact provides compliance documents (SOC, PCI reports) from AWS, not customer-specific resource compliance.

**Question 44: B**
CloudWatch composite alarms combine multiple alarms using AND/OR logic. For example, a composite alarm can trigger only when BOTH high CPU AND high error rate occur, filtering out normal auto-scaling events. This reduces false positives without losing important notifications.

**Question 45: B**
AWS Config organizational rules can be deployed across all member accounts in an AWS Organization. The required-tags rule evaluates all resources for specified tag keys. This provides centralized, continuous compliance monitoring across the organization.

**Question 46: B**
Amazon RDS Proxy sits between Lambda and RDS, managing a connection pool. It multiplexes many Lambda function connections into a smaller number of database connections, preventing the database from being overwhelmed. This requires minimal code changes — just update the connection string.

**Question 47: A**
CloudWatch with cross-account observability provides a comprehensive monitoring solution with metrics, logs, and dashboards across accounts. It supports custom dashboards combining infrastructure and application metrics. Systems Manager OpsCenter focuses on operational issues, not comprehensive monitoring.

**Question 48: B**
The CloudWatch agent collects log files from EC2 instances and sends them to CloudWatch Logs. Metric filters can parse log entries for error patterns and create custom metrics. CloudWatch alarms on these metrics provide alerting. This is the standard architecture for centralized log monitoring on AWS.

**Question 49: B**
CloudTrail logs all KMS API calls including the calling principal (IAM user/role ARN), the key ARN, and the specific operation. Querying CloudTrail logs filtered by the KMS key ID shows exactly who has used the key and when. Key policies show who CAN use the key, not who HAS used it.

**Question 50: A**
Lambda resource-based policies control which principals can invoke the function. By specifying the IAM role attached to the web tier EC2 instances, only those instances can invoke the Lambda function. Security groups don't apply to Lambda invocations (they apply to VPC-connected Lambda for outbound traffic only).

**Question 51: A**
AWS DataSync is optimized for transferring large datasets between on-premises storage and AWS. It supports NFS as a source and EFS as a destination, handles scheduling, integrity verification, and can transfer data at up to 10 Gbps over a single agent. Snowball is better for environments with limited bandwidth.

**Question 52: A**
Adding RDS read replicas and using the reader endpoint distributes read queries across replicas with minimal code changes (just update the connection string for reads). ElastiCache provides better performance but requires significant application changes to implement caching logic. Aurora with read replicas is more expensive and requires migration.

**Question 53: B**
AWS Config with the encrypted-volumes managed rule continuously evaluates all EBS volumes and flags unencrypted volumes as non-compliant. It provides a compliance dashboard and can trigger remediation. Trusted Advisor checks are periodic, not continuous.

**Question 54: B**
Amazon EventBridge natively supports EC2 instance state-change notification events. An EventBridge rule can match the "stopped" state and target a Lambda function. This is event-driven with near zero latency. CloudTrail logs API calls but EventBridge is the recommended event bus for state changes.

**Question 55: C**
An egress-only internet gateway allows outbound IPv6 traffic from instances in private subnets while blocking inbound IPv6 connections from the internet. NAT gateways only work with IPv4. A regular internet gateway allows both inbound and outbound IPv6 traffic.

**Question 56: B**
Systems Manager Maintenance Windows provide scheduled task execution on managed instances with rate control, error thresholds, and logging. Combined with Run Command, it executes scripts on target instances at scheduled times. EventBridge with cron also works but Maintenance Windows are designed specifically for this use case with built-in features.

**Question 57: A**
S3 Lifecycle rules can be configured to transition non-current object versions to cheaper storage classes (like Glacier) after a specified number of days, or permanently delete them. This directly addresses storage cost growth from accumulating old versions.

**Question 58: A**
Storing VPC Flow Logs in S3 and querying with Amazon Athena provides a cost-effective, serverless solution for analyzing network traffic. Athena's SQL queries can identify patterns like unusual data transfers, top talkers, and connections to known bad IP ranges. CloudWatch Logs Insights is limited for large-scale flow log analysis.

**Question 59: C**
Latency-based routing directs users to the Region with the lowest latency. Combined with health checks, Route 53 automatically fails over to the next-lowest-latency Region if the closest Region becomes unhealthy. Geolocation routing doesn't account for network latency, and without health checks, failover doesn't occur.

**Question 60: B**
Amazon Inspector provides continuous, automated vulnerability assessments for EC2 instances, checking for CVEs and CIS benchmarks. It automatically scans instances when new CVEs are published or when instances change. Trusted Advisor provides broad recommendations but not detailed CVE assessments. GuardDuty detects threats, not vulnerabilities.

**Question 61: C**
If the EventBridge rule's IAM role lacks permission to invoke the target Lambda function (lambda:InvokeFunction), the events will be matched but not delivered. This is a common misconfiguration that results in silently dropped events. The Lambda function's resource-based policy must also allow EventBridge to invoke it.

**Question 62: B**
CloudTrail integration with CloudWatch Logs delivers events in near real-time (typically within 5 minutes). Metric filters on the log group can match specific API calls and create metrics. CloudWatch alarms on these metrics trigger notifications or automated responses. S3 delivery has a longer delay.

**Question 63: B**
AWS Systems Manager with resource data sync aggregates inventory and compliance data from multiple accounts and Regions into a central location. Systems Manager Explorer provides a unified dashboard for viewing this data. Config aggregator tracks configuration compliance but not software inventory or patch status.

**Question 64: A**
Lambda weighted alias routing allows splitting traffic between two function versions. For example, route 90% to the stable version and 10% to the new version. CodeDeploy can automate this with canary, linear, or all-at-once deployment preferences. If the new version shows errors, traffic is automatically rolled back.

**Question 65: C**
AWS Config continuously records resource configurations and evaluates them against desired baselines (rules). When a configuration change occurs (like a security group modification), Config detects it within minutes and records the change. CloudTrail logs the API call but doesn't evaluate compliance against a baseline.
