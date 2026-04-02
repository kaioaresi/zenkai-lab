# Module 03 - End-of-Module Exam Simulation (SAA-C03)

## Cumulative Practice Exam - Modules 01 to 03

**Time Allowed:** 130 minutes
**Number of Questions:** 65
**Passing Score:** 720 out of 1000
**Question Format:** Multiple choice and multiple response

**Coverage:** This exam covers all topics from Modules 01 through 03.

**Instructions:**
- Read each question carefully before selecting your answer
- Some questions ask you to select TWO or THREE correct answers
- There is no penalty for guessing - answer every question
- After completing, check your answers against the Answer Key at the end
- Aim to complete within 130 minutes to simulate real conditions

---

## Questions

**Question 1**
A media processing company needs to run a batch video transcoding workload on AWS. The jobs can be interrupted and restarted without data loss, and each job takes between 30 minutes and 2 hours. The workload is flexible on when it runs but must minimize cost. Which EC2 purchasing option is MOST cost-effective for this use case?

A. On-Demand Instances
B. Reserved Instances with a 1-year term
C. Spot Instances
D. Dedicated Hosts

---

**Question 2**
A solutions architect is designing a highly available web application. The application must remain accessible even if an entire data center experiences an outage. The architect plans to use an Application Load Balancer. How should the architect deploy the EC2 instances behind the ALB?

A. Deploy all instances in a single Availability Zone with Auto Scaling
B. Deploy instances across multiple Availability Zones within a single Region
C. Deploy instances in a single Availability Zone and use Elastic IP addresses for failover
D. Deploy instances in multiple Regions behind the same ALB

---

**Question 3**
A company runs a production database on a dedicated server and requires consistent performance with no CPU throttling. Regulatory requirements mandate that the physical server is not shared with any other customer. Which EC2 purchasing option meets these requirements?

A. Reserved Instances
B. Spot Instances
C. Dedicated Instances
D. Dedicated Hosts

---

**Question 4**
A company has deployed an application on Amazon EC2 instances behind an Application Load Balancer. The security team requires that all incoming traffic be encrypted in transit. Which ALB configuration meets this requirement?

A. Configure an HTTP listener on port 80 and redirect all traffic to HTTPS on port 443
B. Configure a TCP listener on port 443 and pass traffic through to instances
C. Configure an HTTPS listener on port 443 with an SSL/TLS certificate from AWS Certificate Manager
D. Configure an HTTP listener on port 443 and install SSL certificates on each EC2 instance

---

**Question 5**
According to the AWS Shared Responsibility Model, when using AWS Lambda, which of the following is the CUSTOMER's responsibility?

A. Patching the operating system that runs the Lambda function
B. Managing the function code and its dependencies
C. Maintaining the physical infrastructure running the Lambda service
D. Scaling the underlying compute resources for the function

---

**Question 6**
A solutions architect needs to design a system where thousands of IoT devices send small packets of data to a backend service running in AWS. The traffic is TCP-based (not HTTP) and requires ultra-low latency and static IP addresses. Which Elastic Load Balancer type should the architect choose?

A. Application Load Balancer
B. Classic Load Balancer
C. Network Load Balancer
D. Gateway Load Balancer

---

**Question 7**
A startup wants to deploy a web application quickly without managing the underlying infrastructure. The developers want to upload their application code and have AWS handle provisioning, load balancing, scaling, and health monitoring. Which AWS service BEST meets this need?

A. Amazon EC2 with Auto Scaling
B. AWS Elastic Beanstalk
C. AWS CloudFormation
D. Amazon ECS with Fargate

---

**Question 8**
A company is running a machine learning training workload that requires high-performance GPU instances. The workload runs continuously for 12 months and cannot be interrupted. The company wants to minimize costs for this predictable, steady-state usage. Which purchasing option is MOST appropriate?

A. On-Demand Instances
B. Spot Instances
C. Reserved Instances (1-year, All Upfront)
D. Dedicated Hosts with On-Demand pricing

---

**Question 9**
A company is designing a microservices architecture using containers. The team wants to run Docker containers on AWS but does not want to manage the underlying EC2 instances, patching, or cluster capacity. Which combination of AWS services should the solutions architect recommend?

A. Amazon ECS with EC2 launch type
B. Amazon ECS with AWS Fargate launch type
C. Amazon EKS with self-managed node groups
D. Amazon EC2 with Docker installed manually

---

**Question 10**
An architect is conducting a Well-Architected Framework Review and discovers that the application has a single EC2 instance running in one Availability Zone with no backup strategy. The instance hosts both the web server and the database. Which Well-Architected pillar is MOST at risk?

A. Cost Optimization
B. Performance Efficiency
C. Reliability
D. Operational Excellence

---

**Question 11**
A company wants to run a stateless image processing function that is triggered whenever an image is uploaded to an S3 bucket. The function takes approximately 5 seconds to process each image. The volume of uploads is highly unpredictable, ranging from zero to thousands per hour. Which compute solution is MOST cost-effective and operationally efficient?

A. An Auto Scaling group of EC2 instances polling the S3 bucket
B. An AWS Lambda function triggered by S3 event notifications
C. A continuously running ECS Fargate task processing a queue
D. An Elastic Beanstalk environment with time-based scaling

---

**Question 12**
A company has an application running on multiple EC2 instances behind an Application Load Balancer. Users report that they are being logged out randomly during their sessions. The application stores session data locally on each instance. What should the solutions architect recommend to resolve this issue?

A. Enable sticky sessions (session affinity) on the ALB target group
B. Replace the ALB with a Network Load Balancer
C. Store session data in Amazon ElastiCache and configure the application to use it
D. Increase the number of EC2 instances in the Auto Scaling group

---

**Question 13**
An organization with multiple AWS accounts wants to apply a policy that prevents any account from launching EC2 instances larger than m5.xlarge. The policy must be centrally managed and enforced. Which AWS service and feature should the solutions architect use?

A. IAM policies attached to each account's root user
B. AWS Organizations with Service Control Policies (SCPs)
C. AWS Config rules in each account
D. Security groups applied at the VPC level

---

**Question 14**
A company is deploying a three-tier web application. The web tier must handle variable traffic with minimum and maximum instance counts. The application tier runs on a fixed set of instances. The architect needs the web tier to automatically add and remove instances based on CPU utilization. Which combination should the architect configure? (Select TWO.)

A. Create a launch template specifying the AMI, instance type, and security group
B. Create an Auto Scaling group with a target tracking scaling policy based on average CPU utilization
C. Create a scheduled scaling action that adds instances every morning
D. Manually launch instances when CPU utilization is high
E. Use an Elastic IP address for each web server

---

**Question 15**
A developer needs to grant an EC2 instance permission to read objects from a specific S3 bucket. The developer wants to follow AWS security best practices. How should this access be configured?

A. Store AWS access keys in environment variables on the EC2 instance
B. Embed AWS access keys in the application code
C. Attach an IAM role with the appropriate S3 permissions to the EC2 instance
D. Create an S3 bucket policy that allows access from any IP address

---

**Question 16**
A solutions architect is designing a distributed application that requires nodes to communicate with extremely low latency. The workload involves a tightly coupled High Performance Computing (HPC) cluster. Which EC2 placement group strategy should the architect use?

A. Spread placement group
B. Cluster placement group
C. Partition placement group
D. Default placement (no placement group)

---

**Question 17**
A company needs to deploy a third-party virtual firewall appliance to inspect all traffic entering and leaving their VPC. The appliance vendors provide their software as AMIs. Which type of Elastic Load Balancer is designed specifically for this use case?

A. Application Load Balancer
B. Network Load Balancer
C. Classic Load Balancer
D. Gateway Load Balancer

---

**Question 18**
A company is planning to migrate a critical Oracle database workload to AWS. The database license is tied to the number of physical CPU cores and sockets. The company needs visibility and control over the physical server placement for licensing compliance. Which EC2 option should the solutions architect recommend?

A. Reserved Instances
B. Dedicated Instances
C. Dedicated Hosts
D. Spot Instances

---

**Question 19**
A startup founder wants to understand the difference between AWS Regions and Availability Zones. Which statement accurately describes their relationship?

A. Each Availability Zone contains multiple Regions
B. A Region is a single data center, and an Availability Zone is a group of Regions
C. Each Region consists of multiple isolated Availability Zones connected by low-latency links
D. Regions and Availability Zones are the same concept with different names

---

**Question 20**
An application running on EC2 instances needs to automatically install security patches and application dependencies when new instances are launched by an Auto Scaling group. The architect does not want to create a new AMI every time the software is updated. Which feature should the architect use?

A. EC2 User Data scripts
B. EC2 Instance Store
C. EC2 Hibernation
D. EC2 Placement Groups

---

**Question 21**
A company has separate AWS accounts for development, staging, and production. They want to manage billing centrally and apply security guardrails across all accounts. Which AWS service should they use?

A. AWS IAM Identity Center (SSO)
B. AWS Organizations
C. AWS Control Tower
D. Amazon Cognito

---

**Question 22**
A solutions architect needs to host a containerized application on AWS. The application consists of 50 microservices, and the team has deep Kubernetes expertise. They need full control over the Kubernetes cluster configuration, including custom CNI plugins. Which solution BEST meets these requirements?

A. Amazon ECS with Fargate
B. Amazon EKS with managed node groups
C. AWS Elastic Beanstalk with Docker
D. Amazon Lightsail containers

---

**Question 23**
A company runs a web application that experiences peak traffic every weekday between 9:00 AM and 6:00 PM. Outside of these hours, traffic drops to near zero. The company wants to minimize costs while ensuring adequate capacity during peak hours. Which Auto Scaling approach is MOST appropriate?

A. Manual scaling - add instances in the morning and remove them at night
B. Scheduled scaling - configure scaling actions to match the known traffic pattern
C. Dynamic scaling with step scaling based on network I/O
D. Maintain a fixed number of instances sized for peak traffic

---

**Question 24**
A security engineer needs to ensure that IAM users in the production account can only assume cross-account roles if they have authenticated with multi-factor authentication (MFA). How should this be implemented?

A. Add an MFA condition to the trust policy of the cross-account IAM role
B. Enable MFA on all IAM users using an SCP
C. Configure MFA at the VPC level using security groups
D. Enable MFA on the root account only

---

**Question 25**
A solutions architect is selecting an EC2 instance type for a memory-intensive in-memory caching workload. The workload requires a high memory-to-CPU ratio. Which EC2 instance family is BEST suited for this use case?

A. C-family (Compute Optimized)
B. M-family (General Purpose)
C. R-family (Memory Optimized)
D. T-family (Burstable)

---

**Question 26**
A company wants their ALB to route traffic based on the URL path. Requests to `/api/*` should go to one set of instances, and requests to `/web/*` should go to a different set. Which ALB feature enables this?

A. Host-based routing
B. Path-based routing
C. Weighted target groups
D. IP-based routing

---

**Question 27**
According to the Shared Responsibility Model, which of the following tasks is AWS responsible for when a customer uses Amazon EC2? (Select TWO.)

A. Configuring security groups and NACLs
B. Maintaining the physical servers in the data center
C. Patching the guest operating system on the EC2 instance
D. Managing the hypervisor software
E. Encrypting data at rest on EBS volumes

---

**Question 28**
A Lambda function needs to access resources inside a customer's VPC, such as an RDS database in a private subnet. What must be configured for the Lambda function to reach these resources?

A. Deploy the Lambda function on a Dedicated Host inside the VPC
B. Configure the Lambda function with VPC settings, specifying private subnets and security groups
C. Create a public endpoint for the RDS database so Lambda can reach it over the internet
D. Use AWS Direct Connect between Lambda and the VPC

---

**Question 29**
A company has a fleet of EC2 instances running a critical distributed database. They need to minimize the impact of underlying hardware failures. Each instance should be placed on separate physical hardware to reduce correlated failures. Which placement group strategy should the architect use?

A. Cluster placement group
B. Spread placement group
C. Partition placement group
D. No placement group with a Multi-AZ deployment

---

**Question 30**
An organization wants to allow employees to sign in to the AWS Management Console using their existing corporate Active Directory credentials. Which approach BEST achieves this?

A. Create individual IAM users for each employee with passwords matching their AD credentials
B. Use AWS IAM Identity Center (SSO) with Active Directory federation
C. Share a single IAM user account across all employees
D. Give all employees the root account credentials

---

**Question 31**
A solutions architect needs to build a custom AMI for a web application that includes pre-installed software, configuration files, and security hardening. After the AMI is created, new EC2 instances should launch with this exact configuration. What is the correct approach?

A. Launch an EC2 instance, configure it as needed, create an AMI from the instance, and use that AMI in the launch template
B. Store configuration scripts in S3 and download them manually after each instance launch
C. Use a placement group to share configuration between instances
D. Create a snapshot of an EBS volume and attach it to new instances

---

**Question 32**
A solutions architect is designing a serverless API. The API receives an average of 10 requests per second but spikes to 5,000 requests per second during flash sales. The backend processing for each request takes about 200 milliseconds. Which compute platform is BEST suited for this workload?

A. EC2 instances in an Auto Scaling group behind an ALB
B. AWS Lambda functions behind Amazon API Gateway
C. ECS tasks on Fargate behind a Network Load Balancer
D. A single large EC2 instance with vertical scaling

---

**Question 33**
A cloud architect reviews the current IAM setup and finds that several IAM users have both console access and programmatic access with long-lived access keys. Some access keys have not been rotated in over a year. Which TWO actions should the architect recommend to improve security? (Select TWO.)

A. Delete all IAM users and use only the root account
B. Implement a policy to rotate access keys regularly
C. Enable multi-factor authentication (MFA) for all IAM users
D. Share access keys between team members to reduce the total number
E. Remove the password policy to simplify user management

---

**Question 34**
A company is deploying a web application using Elastic Beanstalk. The development team needs to perform blue/green deployments to minimize downtime during releases. Which Elastic Beanstalk deployment approach supports this?

A. All-at-once deployment
B. Rolling deployment
C. Swap the environment URL (CNAME swap) between two separate Elastic Beanstalk environments
D. Immutable deployment within a single environment

---

**Question 35**
A company runs an application on EC2 instances that perform CPU-intensive scientific computations. The workload runs continuously throughout the year and cannot be interrupted. The company has committed to this workload for 3 years. Which purchasing option provides the LARGEST cost savings?

A. On-Demand Instances
B. Spot Instances
C. 3-year Reserved Instances (All Upfront)
D. 1-year Savings Plans (Compute)

---

**Question 36**
An architect is designing a system where an Auto Scaling group needs to replace unhealthy instances. The health checks should verify that the web application is responding correctly, not just that the instance is running. Which health check configuration should the architect use?

A. EC2 status checks only
B. ELB health checks configured on the Auto Scaling group
C. CloudWatch CPU utilization alarms
D. Manual health monitoring by the operations team

---

**Question 37**
A company operates in a regulated industry and must ensure that encryption keys are managed by the customer, not AWS. The company uses multiple AWS services including S3, EBS, and RDS. According to the Shared Responsibility Model, who is responsible for managing customer-managed encryption keys?

A. AWS is responsible because it provides the KMS service
B. The customer is responsible for creating, rotating, and managing their encryption keys
C. AWS and the customer share equal responsibility for key management
D. Neither party - encryption key management is optional

---

**Question 38**
A company is migrating a legacy application to AWS. The application requires a Windows Server environment with .NET Framework 4.8. The team wants to retain full control over the operating system for custom driver installations. Which compute service should the solutions architect recommend?

A. AWS Lambda
B. Amazon EC2
C. AWS Fargate
D. Amazon Lightsail

---

**Question 39**
A startup needs to deploy a microservices application using Docker containers. They have a small DevOps team with no Kubernetes experience. They want a managed container orchestration service that is simpler than Kubernetes. Which AWS service should they use?

A. Amazon EKS
B. Amazon ECS
C. AWS Elastic Beanstalk with single-container Docker
D. Amazon EC2 with Docker Compose

---

**Question 40**
An application behind a Network Load Balancer requires the backend EC2 instances to see the original client IP address for logging purposes. Is any special configuration required on the NLB?

A. Yes, you must enable the X-Forwarded-For header on the NLB
B. Yes, you must enable proxy protocol v2 on the NLB target group
C. No, NLB preserves the client source IP address by default when using instance targets
D. No, client IP preservation is impossible with any load balancer

---

**Question 41**
A company has an AWS Organization with multiple member accounts. The management account administrator wants to prevent any member account from leaving the organization. Which feature should be used?

A. An IAM policy attached to each member account
B. A Service Control Policy (SCP) that denies the LeaveOrganization action
C. An AWS Config rule that detects account departures
D. CloudTrail logging to monitor account changes

---

**Question 42**
A solutions architect needs to ensure that an Auto Scaling group always maintains at least 2 instances and can scale up to 10 instances. The current desired capacity is 4 instances. If one instance becomes unhealthy, what does the Auto Scaling group do?

A. It terminates the unhealthy instance and does nothing else
B. It terminates the unhealthy instance and launches a new one to maintain the desired capacity of 4
C. It terminates the unhealthy instance and scales down the desired capacity to 3
D. It ignores the unhealthy instance and launches an additional instance

---

**Question 43**
Which of the following are benefits of cloud computing that apply specifically to AWS? (Select TWO.)

A. Elimination of all security responsibilities for the customer
B. Ability to trade fixed capital expense for variable operational expense
C. Guaranteed zero downtime for all AWS services
D. Access to a global infrastructure with Regions and Availability Zones worldwide
E. Complete elimination of the need for IT staff

---

**Question 44**
A developer needs to create an IAM policy that allows an EC2 instance to read from a specific DynamoDB table named "Orders" in the us-east-1 region, account 123456789012. Which policy element correctly specifies this resource?

A. `"Resource": "*"`
B. `"Resource": "arn:aws:dynamodb:us-east-1:123456789012:table/Orders"`
C. `"Resource": "arn:aws:ec2:us-east-1:123456789012:instance/*"`
D. `"Resource": "arn:aws:s3:::orders-table"`

---

**Question 45**
A company is running a fault-tolerant big data application on EC2 using Apache Hadoop. The cluster has 100 nodes organized into groups, and each group has its own replicated data. If a single node fails, only nodes in the same group are affected. Which placement group strategy BEST suits this architecture?

A. Cluster placement group
B. Spread placement group
C. Partition placement group
D. No placement group

---

**Question 46**
A Lambda function processes messages from an SQS queue. During load testing, the team notices that some messages are being processed more than once. The function occasionally takes longer than the visibility timeout of the queue. What should the solutions architect do to prevent duplicate processing?

A. Increase the SQS visibility timeout to be greater than the Lambda function timeout
B. Reduce the Lambda function memory allocation
C. Switch from SQS Standard to SQS FIFO queue
D. Add more Lambda concurrency

---

**Question 47**
A company's security policy states that no IAM user should have administrative access. Instead, administrators should assume a role with elevated privileges only when needed and only after authenticating with MFA. Which IAM feature implements this pattern?

A. IAM groups with inline policies
B. IAM roles with a trust policy requiring MFA
C. IAM access keys with automatic rotation
D. IAM permission boundaries only

---

**Question 48**
A solutions architect is deploying a real-time multiplayer gaming backend. The backend requires persistent TCP connections, ultra-low latency, and must handle millions of concurrent connections. Which Elastic Load Balancer type is BEST suited?

A. Application Load Balancer
B. Classic Load Balancer
C. Network Load Balancer
D. Gateway Load Balancer

---

**Question 49**
An architect is reviewing the Well-Architected Framework for a workload. The team wants to ensure that the system can recover from infrastructure failures automatically. Which pillar and design principle is MOST relevant?

A. Security - Implement a strong identity foundation
B. Reliability - Automatically recover from failure
C. Performance Efficiency - Experiment more often
D. Cost Optimization - Adopt a consumption model

---

**Question 50**
A company wants to use EC2 instances with burstable performance for a development environment. The workload occasionally needs to burst above baseline CPU performance but does not require sustained high CPU. Which instance family should the architect choose?

A. M-family (General Purpose)
B. C-family (Compute Optimized)
C. T-family (Burstable)
D. R-family (Memory Optimized)

---

**Question 51**
A solutions architect is designing an architecture for a web application that will receive traffic from users worldwide. The architect needs to ensure that users are always directed to the AWS Region closest to them, with automatic failover if a Region becomes unavailable. Which AWS service should the architect use?

A. Amazon CloudFront
B. AWS Global Accelerator
C. Amazon Route 53 with latency-based routing
D. An Application Load Balancer with cross-Region targets

---

**Question 52**
A company has an Auto Scaling group with a minimum of 2, maximum of 8, and desired capacity of 4 instances. They configure a target tracking scaling policy to maintain average CPU utilization at 50%. If the average CPU spikes to 85%, what does the Auto Scaling group do?

A. Nothing, because the desired capacity is already at 4
B. Launches additional instances to bring average CPU closer to 50%
C. Terminates instances to reduce the overall CPU load
D. Changes the instance type to a larger size

---

**Question 53**
A security team has discovered that an IAM user has an inline policy and is also a member of two IAM groups, each with their own policies. One group policy explicitly denies S3 access. The inline policy explicitly allows S3 access. Can the user access S3?

A. Yes, because inline policies take precedence over group policies
B. Yes, because allow statements always override deny statements
C. No, because an explicit deny always overrides an explicit allow
D. No, because group policies always take precedence over inline policies

---

**Question 54**
A company needs to run a workload on EC2 that requires access to the instance's hardware-level instance store for high-performance temporary storage. The team understands this storage is ephemeral. Which statement about EC2 Instance Store is correct?

A. Instance Store data persists when the instance is stopped and restarted
B. Instance Store data is automatically replicated across Availability Zones
C. Instance Store data is lost when the instance is stopped, terminated, or experiences a hardware failure
D. Instance Store volumes can be detached and attached to other instances

---

**Question 55**
A company wants to consolidate billing for 20 AWS accounts and take advantage of volume pricing discounts across all accounts. Which feature of AWS Organizations provides this benefit?

A. Service Control Policies
B. Consolidated Billing
C. AWS IAM Identity Center
D. AWS Control Tower

---

**Question 56**
A solutions architect needs to configure an ALB to route traffic to different target groups based on the Host header in the HTTP request. Requests to `api.example.com` should go to one target group, and requests to `www.example.com` should go to another. Which ALB feature enables this?

A. Path-based routing
B. Host-based routing
C. Query string routing
D. Source IP routing

---

**Question 57**
A company runs an Auto Scaling group of EC2 instances that process jobs from an SQS queue. The processing time for each job varies significantly. The architect wants the Auto Scaling group to scale based on the number of messages in the queue rather than CPU utilization. Which scaling approach should the architect implement?

A. Target tracking scaling policy on the `ApproximateNumberOfMessagesVisible` metric
B. Scheduled scaling based on expected job submission times
C. Simple scaling with CloudWatch alarm on CPU utilization
D. Manual scaling by the operations team

---

**Question 58**
A developer is configuring an EC2 User Data script to install and start a web server when the instance launches. The script works when run manually but does not execute during instance launch. What is the MOST likely cause?

A. The User Data script exceeds the 16 KB size limit
B. The User Data script is missing the `#!/bin/bash` shebang line at the top
C. User Data scripts cannot install software packages
D. The EC2 instance type does not support User Data

---

**Question 59**
A company wants to allow a partner company's employees to access specific resources in their AWS account. The partner company has their own AWS account with IAM users. What is the MOST secure way to grant this access?

A. Create IAM users in the company's account for each partner employee
B. Share the root account credentials with the partner company
C. Create a cross-account IAM role in the company's account and allow the partner account to assume it
D. Make all resources public so the partner can access them

---

**Question 60**
A Lambda function is configured with 128 MB of memory and has a timeout of 3 seconds. During execution, the function occasionally runs out of memory and crashes. What should the architect do to resolve this issue?

A. Increase the Lambda function's memory allocation
B. Decrease the timeout to force faster execution
C. Move the function to an EC2 instance with more memory
D. Add more environment variables to the function

---

**Question 61**
Which of the following best describes the concept of elasticity in cloud computing?

A. The ability to manually add servers to handle peak load
B. The ability to automatically scale resources up and down based on demand
C. The ability to deploy applications in multiple programming languages
D. The ability to negotiate lower prices based on usage volume

---

**Question 62**
A solutions architect is deploying an application using ECS on Fargate. The application consists of a web frontend and a backend API, each running as separate ECS services. The architect needs the web frontend to communicate with the backend API using a DNS name that is only resolvable within the VPC. Which feature should the architect use?

A. Amazon Route 53 public hosted zone
B. ECS Service Discovery using AWS Cloud Map
C. An Application Load Balancer with public DNS
D. Elastic IP addresses assigned to each task

---

**Question 63**
An architect needs to select an EC2 instance type for a workload that requires high sequential disk I/O for a large data warehouse. The instance needs storage-optimized capabilities with high sequential read and write access to large datasets on local storage. Which instance family should the architect choose?

A. T-family (Burstable)
B. C-family (Compute Optimized)
C. I-family (Storage Optimized)
D. M-family (General Purpose)

---

**Question 64**
A company has AWS accounts organized into OUs (Organizational Units) in AWS Organizations. The Security OU contains accounts for security tooling, and the Production OU contains production workloads. The company wants to deny the ability to disable CloudTrail in all Production accounts. How should this be implemented?

A. Attach an SCP to the Production OU that denies the `cloudtrail:StopLogging` action
B. Create an IAM policy in each Production account that denies CloudTrail deletion
C. Use AWS Config to automatically re-enable CloudTrail if it is disabled
D. Use Amazon GuardDuty to detect CloudTrail being disabled

---

**Question 65**
A solutions architect is building a three-tier architecture on AWS. The web tier uses an Auto Scaling group behind an ALB. The application tier uses an Auto Scaling group behind an internal ALB. The database tier uses Amazon RDS Multi-AZ. Which statement about this architecture is correct? (Select TWO.)

A. The ALB for the web tier should be internet-facing and deployed across multiple Availability Zones
B. The internal ALB for the application tier is accessible directly from the internet
C. RDS Multi-AZ provides a standby replica in a different Availability Zone for automatic failover
D. The Auto Scaling group should be deployed in a single Availability Zone for simplicity
E. All three tiers should use public subnets for easier configuration

---

## Answer Key

**Question 1 - C**
Spot Instances provide up to 90% savings compared to On-Demand pricing. Since the video transcoding workload is fault-tolerant (can be interrupted and restarted) and time-flexible, Spot Instances are ideal. Reserved Instances are for steady-state workloads, and Dedicated Hosts are for licensing or compliance needs.

**Question 2 - B**
Deploying instances across multiple Availability Zones within a single Region provides high availability against data center failures. An ALB can distribute traffic across AZs. ALBs cannot span multiple Regions (D is incorrect). A single AZ does not protect against data center failure.

**Question 3 - D**
Dedicated Hosts provide visibility into the physical server, including sockets and cores, which is required for licensing compliance. Dedicated Instances ensure hardware isolation but do not give visibility into the physical server. Reserved Instances and Spot Instances do not guarantee single-tenant hardware.

**Question 4 - C**
Configuring an HTTPS listener on port 443 with an ACM certificate on the ALB ensures traffic between clients and the ALB is encrypted. Option A only redirects and does not itself handle HTTPS. The ALB does not support raw TCP listeners (that is NLB), so B is incorrect.

**Question 5 - B**
With Lambda, AWS manages the operating system, runtime patching, scaling, and infrastructure. The customer is responsible for the function code, its dependencies, and the IAM permissions assigned to the function.

**Question 6 - C**
Network Load Balancer operates at Layer 4 (TCP/UDP), provides ultra-low latency, handles millions of requests per second, and supports static IP addresses. ALB operates at Layer 7 (HTTP/HTTPS) and does not support raw TCP. Gateway Load Balancer is for third-party appliances.

**Question 7 - B**
AWS Elastic Beanstalk is a PaaS that automatically handles deployment, capacity provisioning, load balancing, scaling, and health monitoring. Developers upload their code and Beanstalk manages the rest. CloudFormation is an IaC service requiring template definitions.

**Question 8 - C**
Reserved Instances with a 1-year All Upfront payment offer significant savings (up to 72%) for predictable, steady-state workloads. Spot Instances cannot be used because the workload cannot be interrupted. On-Demand is more expensive for steady-state use.

**Question 9 - B**
Amazon ECS with AWS Fargate is a serverless container platform that eliminates the need to manage EC2 instances. AWS handles the underlying compute infrastructure, patching, and cluster capacity. ECS with EC2 launch type and EKS with self-managed nodes both require managing EC2 instances.

**Question 10 - C**
Reliability is the pillar most at risk. A single instance in a single AZ with no backup has no fault tolerance or resilience. The Reliability pillar focuses on the ability to recover from failures and meet demand.

**Question 11 - B**
Lambda is ideal for event-driven, unpredictable workloads. It scales automatically from zero to handle thousands of concurrent requests and charges only for execution time. An Auto Scaling group would have idle costs during zero-traffic periods.

**Question 12 - C**
Storing session data externally in ElastiCache ensures that any instance can serve any user regardless of which instance handled previous requests. Sticky sessions (A) work but reduce load balancing effectiveness and sessions are lost if the instance fails.

**Question 13 - B**
Service Control Policies (SCPs) in AWS Organizations provide centralized control over the maximum permissions for all accounts in the organization. An SCP can deny the `ec2:RunInstances` action for instance types larger than m5.xlarge.

**Question 14 - A, B**
A launch template defines the instance configuration (AMI, instance type, security group), and a target tracking scaling policy automatically adjusts the number of instances to maintain a target CPU utilization. Scheduled scaling is for predictable patterns, not CPU-based scaling.

**Question 15 - C**
IAM roles for EC2 instances are the recommended way to grant AWS service access. The role provides temporary credentials that are automatically rotated. Storing access keys (A, B) is insecure and difficult to manage.

**Question 16 - B**
Cluster placement groups place instances close together in a single Availability Zone on the same underlying hardware, providing the lowest latency and highest throughput for inter-node communication. This is ideal for HPC workloads.

**Question 17 - D**
Gateway Load Balancer (GWLB) is specifically designed to deploy, scale, and manage third-party virtual network appliances such as firewalls, intrusion detection systems, and deep packet inspection systems. It operates at Layer 3 (network layer).

**Question 18 - C**
Dedicated Hosts give the customer visibility and control over the physical server, including the number of sockets and physical cores. This is essential for bring-your-own-license (BYOL) scenarios where software is licensed per core or per socket.

**Question 19 - C**
Each AWS Region is a separate geographic area consisting of multiple isolated Availability Zones. AZs are connected by low-latency, high-bandwidth, redundant networking within the Region.

**Question 20 - A**
EC2 User Data scripts run when an instance first starts (or on every boot if configured). They can install packages, pull code, and configure the instance without requiring a new AMI for each change.

**Question 21 - B**
AWS Organizations provides centralized billing management, account grouping with OUs, and security guardrails through SCPs. While IAM Identity Center and Control Tower complement Organizations, Organizations itself is the core service for multi-account management and consolidated billing.

**Question 22 - B**
Amazon EKS with managed node groups provides a managed Kubernetes control plane with the ability to customize cluster configuration. Managed node groups simplify node management while still allowing advanced Kubernetes features and custom CNI plugins.

**Question 23 - B**
Scheduled scaling allows the architect to pre-configure scaling actions based on known, predictable traffic patterns. Adding instances before 9 AM and removing them after 6 PM ensures capacity is available when needed while minimizing costs during off-peak hours.

**Question 24 - A**
Adding an `aws:MultiFactorAuthPresent` condition to the trust policy of the cross-account role ensures that only users who have authenticated with MFA can assume the role. This is the standard pattern for enforcing MFA on role assumption.

**Question 25 - C**
R-family instances (Memory Optimized) are designed for workloads that require large amounts of memory relative to CPU, such as in-memory caching, in-memory databases, and real-time big data analytics.

**Question 26 - B**
Path-based routing (also called URL-based routing) allows the ALB to route requests to different target groups based on the URL path. This enables routing `/api/*` and `/web/*` to different backends.

**Question 27 - B, D**
AWS is responsible for the physical infrastructure (hardware, data centers) and the hypervisor in EC2. The customer is responsible for the guest OS, security groups, and data encryption. This is the "security OF the cloud" vs "security IN the cloud" distinction.

**Question 28 - B**
Lambda can be configured to connect to a VPC by specifying subnets and security groups. This creates an ENI in the specified subnets, allowing the Lambda function to access VPC resources like RDS databases in private subnets.

**Question 29 - B**
Spread placement groups ensure that each instance is placed on distinct underlying hardware, reducing the risk of simultaneous failure. This is appropriate when you have a small number of critical instances that need to be isolated from each other.

**Question 30 - B**
AWS IAM Identity Center (formerly AWS SSO) integrates with Active Directory to provide federated access to the AWS Management Console. Users sign in with their corporate credentials without needing separate IAM users.

**Question 31 - A**
The standard process for creating a custom AMI is: launch an instance, configure it with the required software and settings, create an AMI from that instance, and then use the AMI in launch templates or configurations. This ensures all new instances launch with the identical configuration.

**Question 32 - B**
Lambda behind API Gateway is ideal for unpredictable, spiky workloads. Lambda scales instantly from 10 to 5,000 requests per second without pre-provisioning. With 200ms execution time, it is well within Lambda's capabilities. You pay only for actual execution time.

**Question 33 - B, C**
Rotating access keys regularly (B) reduces the risk from compromised credentials. Enabling MFA (C) adds a second factor of authentication, significantly improving security. Deleting all IAM users (A) and sharing keys (D) are security anti-patterns.

**Question 34 - C**
Blue/green deployment in Elastic Beanstalk is achieved by running two separate environments and swapping the CNAME (environment URL) when the new version is validated. This provides instant cutover with the ability to roll back by swapping back.

**Question 35 - C**
A 3-year Reserved Instance with All Upfront payment provides the largest discount (up to 72% savings). Since the workload is continuous for 3 years and cannot be interrupted, Spot Instances are not suitable. On-Demand and 1-year Savings Plans offer less savings than a 3-year RI.

**Question 36 - B**
ELB health checks verify that the application is responding correctly on a specified path and port. When configured on the Auto Scaling group, instances that fail the ELB health check are automatically replaced. EC2 status checks only verify that the instance is running at the infrastructure level.

**Question 37 - B**
Under the Shared Responsibility Model, when customers choose to manage their own encryption keys (CMKs), they are responsible for creating, rotating, and managing those keys. AWS provides the KMS service, but the customer controls key lifecycle when using customer-managed keys.

**Question 38 - B**
Amazon EC2 provides full control over the operating system, including the ability to install custom drivers, specific .NET Framework versions, and Windows Server configurations. Lambda and Fargate are serverless and do not provide OS-level access.

**Question 39 - B**
Amazon ECS (Elastic Container Service) is a managed container orchestration service that is simpler than Kubernetes. It integrates natively with AWS services and has a lower learning curve than EKS, making it ideal for teams without Kubernetes experience.

**Question 40 - C**
NLB preserves the client source IP address by default when using instance-type targets. No additional configuration (like proxy protocol or X-Forwarded-For) is needed. This is a key differentiator from ALB, which uses X-Forwarded-For headers.

**Question 41 - B**
A Service Control Policy (SCP) attached to the root or specific OUs can deny the `organizations:LeaveOrganization` action, preventing any member account from leaving the organization. SCPs are the mechanism for centrally enforced guardrails.

**Question 42 - B**
Auto Scaling maintains the desired capacity. When an instance is detected as unhealthy, it is terminated and a new instance is launched to replace it, maintaining the desired capacity of 4. The desired capacity does not change unless a scaling policy or manual action modifies it.

**Question 43 - B, D**
Trading CapEx for OpEx (B) is a core benefit of cloud computing - you pay for what you use instead of investing in physical infrastructure. AWS has a global infrastructure with Regions and AZs worldwide (D). AWS does not eliminate all security responsibilities or guarantee zero downtime.

**Question 44 - B**
The correct ARN format for a DynamoDB table is `arn:aws:dynamodb:region:account-id:table/table-name`. Using `"Resource": "*"` would grant access to all DynamoDB tables, violating the principle of least privilege.

**Question 45 - C**
Partition placement groups divide instances into logical partitions, each on separate racks with independent power and network. This aligns perfectly with Hadoop's rack-awareness feature, where each partition can map to a Hadoop rack group.

**Question 46 - A**
If the Lambda function takes longer than the SQS visibility timeout, the message becomes visible again and is processed by another Lambda invocation. Increasing the visibility timeout to be greater than the Lambda function timeout prevents this duplicate processing.

**Question 47 - B**
IAM roles with a trust policy that includes an `aws:MultiFactorAuthPresent` condition implement the pattern of requiring MFA for elevated privileges. Users must authenticate with MFA before they can assume the role.

**Question 48 - C**
Network Load Balancer is designed for extreme performance scenarios requiring ultra-low latency, persistent TCP connections, and millions of concurrent connections. It operates at Layer 4 and can handle the demands of real-time multiplayer gaming backends.

**Question 49 - B**
The Reliability pillar includes the design principle of automatically recovering from failure. This covers self-healing architectures, multi-AZ deployments, health checks, and automated replacement of failed components.

**Question 50 - C**
T-family instances (T3, T3a, T4g) provide burstable performance. They accumulate CPU credits during low-usage periods and spend them during bursts. This is ideal for development environments with variable and intermittent CPU usage.

**Question 51 - C**
Amazon Route 53 with latency-based routing directs users to the Region with the lowest network latency. Combined with health checks, it provides automatic failover if a Region becomes unavailable. CloudFront and Global Accelerator improve performance but do not route to different Regions based on latency the same way.

**Question 52 - B**
Target tracking scaling adjusts the number of instances to maintain the target metric (50% CPU). When CPU spikes to 85%, Auto Scaling launches additional instances to bring the average back toward 50%, up to the maximum of 8.

**Question 53 - C**
In IAM policy evaluation, an explicit deny always takes precedence over any allow, regardless of where the policies are attached (inline, group, or resource-based). Since the group policy explicitly denies S3 access, the user cannot access S3.

**Question 54 - C**
EC2 Instance Store provides temporary block-level storage physically attached to the host. Data on instance store volumes is lost when the instance is stopped, terminated, hibernated, or when the underlying hardware fails. It cannot be detached or replicated across AZs.

**Question 55 - B**
Consolidated Billing is a feature of AWS Organizations that combines the usage from all member accounts into a single bill. This enables volume pricing discounts (tiered pricing) because the combined usage across accounts may reach higher discount tiers.

**Question 56 - B**
Host-based routing (also called host header routing) allows the ALB to route requests to different target groups based on the Host header in the HTTP request. This enables serving multiple domains (api.example.com, www.example.com) from a single ALB.

**Question 57 - A**
A target tracking scaling policy on the `ApproximateNumberOfMessagesVisible` CloudWatch metric (or a custom metric like backlog per instance) scales the Auto Scaling group based on queue depth. This ensures enough instances are running to process the messages in the queue.

**Question 58 - B**
User Data scripts must begin with a shebang line (e.g., `#!/bin/bash`) to be recognized as executable scripts. Without it, the system does not know how to interpret the script, and it fails silently during instance launch.

**Question 59 - C**
Cross-account IAM roles are the most secure way to grant access to another AWS account. The partner account's users assume the role, receiving temporary credentials. This avoids creating duplicate IAM users and avoids sharing long-lived credentials.

**Question 60 - A**
Increasing the Lambda function's memory allocation also increases the proportional CPU power allocated to the function. This resolves out-of-memory errors and may also improve execution speed, potentially keeping the function within the timeout.

**Question 61 - B**
Elasticity in cloud computing is the ability to automatically scale resources up and down based on demand. This ensures you have the right amount of resources at any given time, avoiding over-provisioning and under-provisioning.

**Question 62 - B**
ECS Service Discovery using AWS Cloud Map registers ECS tasks with a private DNS namespace. Other services within the VPC can resolve the service name to discover task IP addresses without needing a load balancer or public DNS.

**Question 63 - C**
I-family instances (Storage Optimized) are designed for workloads requiring high sequential read/write access to large datasets on local storage. They provide high I/O performance with NVMe SSD instance storage, ideal for data warehousing and distributed file systems.

**Question 64 - A**
Attaching an SCP to the Production OU that denies `cloudtrail:StopLogging` is the most effective centralized approach. SCPs apply to all accounts within the OU and cannot be overridden by account-level IAM policies. AWS Config and GuardDuty detect but do not prevent the action.

**Question 65 - A, C**
The internet-facing ALB for the web tier must be deployed across multiple AZs for high availability (A). RDS Multi-AZ maintains a synchronous standby replica in a different AZ that provides automatic failover (C). The internal ALB is not accessible from the internet (B is incorrect). Auto Scaling groups should span multiple AZs (D is incorrect). Application and database tiers should use private subnets (E is incorrect).
