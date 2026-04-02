# Module 01 - End-of-Module Exam Simulation (SAA-C03)

## Cumulative Practice Exam - Module 01

**Time Allowed:** 130 minutes
**Number of Questions:** 65
**Passing Score:** 720 out of 1000
**Question Format:** Multiple choice and multiple response

**Coverage:** This exam covers all topics from Module 01: Cloud Computing concepts, Shared Responsibility Model, AWS Global Infrastructure, and the Well-Architected Framework.

**Instructions:**
- Read each question carefully before selecting your answer
- Some questions ask you to select TWO or THREE correct answers
- There is no penalty for guessing - answer every question
- After completing, check your answers against the Answer Key at the end
- Aim to complete within 130 minutes to simulate real conditions

---

## Questions

**Question 1**
A retail company currently maintains three on-premises data centers to handle peak holiday traffic. For the remaining 10 months of the year, average server utilization across all data centers is approximately 12%. The company is exploring AWS to reduce waste. Which cloud computing advantage MOST directly addresses their current inefficiency?

A. Go global in minutes
B. Benefit from massive economies of scale
C. Stop guessing capacity
D. Increase speed and agility

---

**Question 2**
A multinational bank is planning to deploy a customer-facing application on AWS. Regulations require that all customer financial data for European clients be stored and processed within the European Union. The bank also needs the application to serve customers in Asia Pacific with low latency. Which approach BEST meets both requirements?

A. Deploy the entire application in an EU Region and use CloudFront to cache content in Asia Pacific
B. Deploy the application in both an EU Region and an Asia Pacific Region, keeping EU customer data only in the EU Region
C. Deploy in a single US Region and rely on AWS Global Accelerator for worldwide performance
D. Use AWS Outposts in the company's EU offices and deploy a second copy in an Asia Pacific Region

---

**Question 3**
A company is running a containerized application using Amazon ECS with EC2 launch type. According to the Shared Responsibility Model, which of the following are the CUSTOMER's responsibility? (Select TWO.)

A. Patching the underlying host operating system managed by ECS
B. Securing the container images deployed to ECS
C. Managing the physical hardware running the EC2 instances
D. Configuring IAM task roles for the containers
E. Maintaining the ECS control plane infrastructure

---

**Question 4**
An architect is conducting a Well-Architected Framework Review for a workload. The team discovers that deployments are performed manually through the AWS Management Console, with no documentation of the steps. Deployment failures have increased over the past quarter. Which Well-Architected pillar and design principle should the architect recommend to address this issue?

A. Reliability - Test recovery procedures
B. Operational Excellence - Perform operations as code
C. Security - Automate security best practices
D. Performance Efficiency - Use serverless architectures

---

**Question 5**
A solutions architect is designing a photo-sharing application. The application stores user-uploaded photos and serves them to millions of users worldwide. The architect wants to minimize latency for photo retrieval regardless of the user's geographic location. Which combination of AWS infrastructure components should the architect use?

A. Store photos in Amazon S3 in a single Region and use Amazon CloudFront with Edge Locations for global distribution
B. Store photos in Amazon S3 replicated to every AWS Region and serve directly from S3
C. Store photos in Amazon EBS volumes across multiple Availability Zones
D. Store photos in Amazon S3 and use AWS Direct Connect for all users

---

**Question 6**
A startup is deciding between running their application on-premises and using AWS. Their CTO argues that the cloud is more expensive because they already own servers. The CFO wants to understand the true total cost of ownership. Which costs are typically OVERLOOKED in on-premises TCO calculations but are included in the AWS pricing model? (Select TWO.)

A. Application software licensing fees
B. Cooling, power, and physical space costs for the data center
C. Staff costs for hardware procurement and rack-and-stack operations
D. Network bandwidth charges for internet connectivity
E. Developer salaries for application development

---

**Question 7**
A healthcare company uses Amazon S3 to store patient records and Amazon RDS to manage patient databases. A compliance auditor asks who is responsible for encrypting patient data at rest. According to the Shared Responsibility Model, what is the correct answer?

A. AWS is responsible for encrypting all data at rest by default
B. The customer is responsible for enabling and managing encryption for their data at rest
C. AWS automatically encrypts all S3 and RDS data and the customer cannot change this
D. Encryption at rest is a shared responsibility between AWS and the customer equally

---

**Question 8**
A company is migrating a legacy application to AWS. The application currently runs on a single server and has never been designed for high availability. The operations team wants to achieve the highest level of availability with minimal architectural changes. What should the architect recommend as the FIRST step?

A. Refactor the application into microservices
B. Deploy the application across two Availability Zones with an Elastic Load Balancer
C. Deploy the application across three AWS Regions
D. Migrate the application to AWS Lambda

---

**Question 9**
During a Well-Architected Framework Review, the architect discovers that the development team provisions resources manually and never reviews whether the selected instance types are still appropriate for the current workload. Which Well-Architected pillar is MOST concerned with this practice?

A. Cost Optimization
B. Security
C. Performance Efficiency
D. Operational Excellence

---

**Question 10**
A company needs to deploy a latency-sensitive trading application. The application components (web servers, application servers, and database) must communicate with the absolute lowest possible network latency. However, the company also needs protection against a complete data center failure. What should the architect recommend?

A. Place all components in a single Availability Zone for lowest latency
B. Place all components across two Availability Zones to protect against data center failure, accepting slightly higher inter-AZ latency
C. Place all components in two different Regions for maximum protection
D. Use Edge Locations to host the application components

---

**Question 11**
According to the Well-Architected Framework's Security pillar, which approach BEST implements the principle of defense in depth?

A. Using a single, strong firewall at the network perimeter
B. Applying security controls at multiple layers including network, application, and data
C. Encrypting all data and relying solely on encryption for security
D. Restricting all access to a single administrator account

---

**Question 12**
A company is evaluating the environmental impact of their IT operations. They currently run their own data centers with an average Power Usage Effectiveness (PUE) of 1.8. Which Well-Architected pillar and cloud benefit would help them reduce their environmental footprint?

A. Cost Optimization - pay only for what you use
B. Sustainability - share infrastructure with other customers to improve resource utilization
C. Reliability - deploy across multiple AZs to reduce failures
D. Operational Excellence - automate deployments

---

**Question 13**
A solutions architect is helping a customer understand the different cloud service models. The customer wants to deploy a custom application but does not want to manage servers, operating systems, or runtime environments. They only want to provide their application code. Which service model BEST fits their needs?

A. Infrastructure as a Service (IaaS)
B. Platform as a Service (PaaS)
C. Software as a Service (SaaS)
D. Desktop as a Service (DaaS)

---

**Question 14**
A company runs a mission-critical application on Amazon EC2 instances. The security team discovers that several instances have outdated operating systems with known vulnerabilities. The IT manager claims this is AWS's responsibility. Is the IT manager correct?

A. Yes, AWS is responsible for patching all operating systems on EC2
B. No, patching the guest operating system on EC2 instances is the customer's responsibility
C. Yes, but only for instances running Amazon Linux
D. It depends on whether the customer uses AWS Systems Manager

---

**Question 15**
A company is designing a disaster recovery strategy and wants to understand the differences between Availability Zones and Regions. Which statement is CORRECT?

A. Availability Zones within a Region are located in the same physical building but on different floors
B. Deploying across multiple Availability Zones protects against regional outages
C. Each Availability Zone has independent power, cooling, and physical security, and is connected to other AZs via low-latency links
D. Regions and Availability Zones are interchangeable terms in AWS

---

**Question 16**
A media company wants to launch a video streaming service. They expect 80% of their users to be in North America, 15% in Europe, and 5% in Asia. They want to optimize for both cost and performance. Which deployment strategy BEST meets their requirements?

A. Deploy in a single North American Region with CloudFront for global delivery
B. Deploy in three Regions (one per continent) with identical infrastructure
C. Deploy in a single European Region since it is geographically central
D. Deploy only at Edge Locations worldwide

---

**Question 17**
According to the Shared Responsibility Model, when a company uses Amazon DynamoDB, which of the following is AWS responsible for? (Select TWO.)

A. Managing access control for DynamoDB tables
B. Patching the underlying operating system and database engine
C. Maintaining the physical infrastructure hosting DynamoDB
D. Designing the table schema and partition key strategy
E. Configuring DynamoDB Auto Scaling policies

---

**Question 18**
A company's development team deploys new features every two weeks using a complex, manual deployment process that takes an entire weekend. The team frequently encounters deployment errors that require rollbacks. Which Well-Architected design principle would MOST improve this situation?

A. Anticipate failure
B. Make frequent, small, reversible changes
C. Use serverless architectures
D. Stop guessing capacity

---

**Question 19**
A government agency needs to deploy a classified workload on AWS. The workload requires ITAR compliance, and all personnel with physical access to the infrastructure must be U.S. citizens. Which AWS infrastructure option addresses this requirement?

A. Any AWS Region in the United States
B. AWS GovCloud (US) Regions
C. AWS Edge Locations in the United States
D. AWS Local Zones in the United States

---

**Question 20**
A solutions architect is evaluating whether to use a managed service (Amazon RDS) or self-managed database on EC2 for a new application. From a Shared Responsibility Model perspective, which statement is CORRECT?

A. Using RDS increases the customer's security responsibility compared to EC2
B. Using RDS transfers some of the customer's responsibility (OS patching, backups) to AWS
C. The security responsibility is identical regardless of whether RDS or EC2 is used
D. Using EC2 means AWS manages more of the security stack

---

**Question 21**
A fintech company needs to select an AWS Region for their new application. The application requires Amazon Fraud Detector, and users are primarily in Brazil. The company's compliance team requires data to remain in South America. What should the architect verify FIRST?

A. Whether Amazon Fraud Detector is available in the sa-east-1 (Sao Paulo) Region
B. The pricing of EC2 instances in sa-east-1 compared to us-east-1
C. The number of Edge Locations in South America
D. Whether sa-east-1 has at least three Availability Zones

---

**Question 22**
An organization has a workload that processes batch jobs overnight. The jobs are fault-tolerant and can be restarted without data loss. The workload currently runs on On-Demand EC2 instances. According to the Cost Optimization pillar, what should the architect recommend?

A. Switch to Reserved Instances for a 3-year term
B. Use Spot Instances for the batch processing workload
C. Migrate the workload to AWS Lambda
D. Use Dedicated Hosts for better pricing

---

**Question 23**
A company's infrastructure team manually creates VPCs, subnets, and security groups through the AWS Console for each new environment. This process takes three days and is error-prone. Which Well-Architected design principle should they adopt?

A. Design for failure
B. Perform operations as code
C. Enable traceability
D. Use managed services

---

**Question 24**
A solutions architect needs to explain to a customer why their application should be deployed across multiple Availability Zones even though it increases costs slightly. Which argument is MOST compelling from a Well-Architected perspective?

A. Multi-AZ deployment is required by AWS terms of service
B. Multi-AZ deployment provides resilience against infrastructure failures with minimal additional cost compared to the business impact of downtime
C. Multi-AZ deployment automatically improves application performance
D. Multi-AZ deployment eliminates the need for application-level error handling

---

**Question 25**
According to the Shared Responsibility Model, a company is using Amazon S3 to host a static website. The website was recently defaced after an attacker modified the S3 bucket policy to allow public write access. Who is responsible for this security incident?

A. AWS, because they should prevent unauthorized changes to bucket policies
B. The customer, because configuring bucket policies and access controls is their responsibility
C. Both AWS and the customer share equal responsibility
D. Neither - S3 bucket policies cannot be modified by external parties

---

**Question 26**
A company is considering a multi-cloud strategy using both AWS and Azure. Their primary motivation is to avoid vendor lock-in. According to the Well-Architected Framework, which consideration should the architect raise?

A. Multi-cloud is always recommended by the Well-Architected Framework
B. Multi-cloud adds operational complexity and cost that should be weighed against the perceived benefit of avoiding lock-in
C. AWS prohibits the use of other cloud providers
D. Multi-cloud automatically improves reliability

---

**Question 27**
A global e-commerce company is experiencing latency issues for users in Australia. Their entire infrastructure is deployed in us-east-1. What should the architect recommend to reduce latency for dynamic application content?

A. Add more EC2 instances in us-east-1
B. Deploy application resources in an AWS Region closer to Australia (e.g., ap-southeast-2)
C. Use larger instance types in us-east-1
D. Enable enhanced networking on existing instances

---

**Question 28**
Which of the following BEST describes the relationship between Regions, Availability Zones, and Edge Locations in the AWS Global Infrastructure?

A. Regions contain Edge Locations, which contain Availability Zones
B. Edge Locations contain Regions, which contain Availability Zones
C. Regions contain Availability Zones; Edge Locations are separate and distributed globally for content delivery
D. Availability Zones contain Regions and Edge Locations

---

**Question 29**
A company is running a web application on EC2 instances behind an Application Load Balancer. The security team wants to implement encryption in transit. According to the Shared Responsibility Model, who is responsible for configuring SSL/TLS certificates on the load balancer?

A. AWS automatically configures SSL/TLS on all load balancers
B. The customer is responsible for configuring SSL/TLS certificates
C. AWS configures SSL/TLS, and the customer manages the certificates
D. SSL/TLS is not supported on Application Load Balancers

---

**Question 30**
A startup wants to test a new application idea quickly. On-premises, they estimate it would take 4 months to procure hardware, set up networking, and configure servers. On AWS, they can launch the infrastructure in hours. Which cloud benefit does this demonstrate?

A. Economies of scale
B. Global infrastructure
C. Speed and agility
D. High availability

---

**Question 31**
A company is reviewing their Well-Architected workload and discovers that they have no mechanism to detect or respond to security events. Logs are not centralized, and there is no alerting system. Which Security pillar design principle is being violated?

A. Implement a strong identity foundation
B. Enable traceability
C. Apply security at all layers
D. Protect data in transit and at rest

---

**Question 32**
An architect is designing a multi-tier application. The web tier must be accessible from the internet, while the database tier must only be accessible from the application tier. Under the Shared Responsibility Model, who is responsible for implementing this network segmentation?

A. AWS automatically segments network traffic between tiers
B. The customer, using VPCs, subnets, security groups, and network ACLs
C. AWS, through their default network configuration
D. This is a shared responsibility - AWS manages subnets, and the customer manages security groups

---

**Question 33**
A company runs a data analytics application that processes large datasets. The processing job runs once a week for approximately 6 hours. The rest of the week, the compute resources sit idle. Which cloud computing benefit MOST directly reduces the cost of this workload?

A. Trading capital expense for variable expense
B. Benefiting from economies of scale
C. Stopping guessing capacity and paying only for consumed resources
D. Going global in minutes

---

**Question 34**
According to the Well-Architected Framework, an architect is designing a system that needs to handle a sudden 10x increase in traffic. Which Reliability pillar design principle is MOST relevant?

A. Test recovery procedures
B. Scale horizontally to increase aggregate workload availability
C. Stop guessing capacity
D. Manage change through automation

---

**Question 35**
A company is using multiple AWS services including EC2, RDS, S3, and Lambda. The CISO wants to understand the security responsibilities for each. Which statement about the Shared Responsibility Model is CORRECT?

A. The customer has the same level of responsibility regardless of which service is used
B. The customer's responsibility varies depending on the service - more responsibility with IaaS services like EC2, less with managed services like Lambda
C. AWS has more responsibility for EC2 than for Lambda since EC2 is more complex
D. The Shared Responsibility Model only applies to compute services

---

**Question 36**
A solutions architect is designing an application architecture. The team wants to ensure that if a code deployment introduces a bug, they can quickly return to the previous working version. Which Well-Architected design principle supports this?

A. Anticipate failure
B. Implement reversibility - make frequent, small, reversible changes
C. Drive architecture using data
D. Use serverless to avoid deployment issues

---

**Question 37**
A company has a workload running in a single Availability Zone. An Availability Zone failure causes a 4-hour outage, resulting in $2 million in lost revenue. Adding a second Availability Zone would cost $500 per month. What should the architect recommend?

A. Keep the single-AZ deployment to minimize costs
B. Deploy across two Availability Zones, as the cost of multi-AZ is insignificant compared to the business impact of downtime
C. Move to a different Region with better availability
D. Implement application-level redundancy without adding another AZ

---

**Question 38**
Which of the following scenarios demonstrates the cloud computing characteristic of "measured service"?

A. A company provisions 100 servers in 5 minutes
B. A company accesses their application from mobile devices and laptops
C. AWS automatically monitors and reports resource usage, and the company pays based on consumption
D. A company shares the same physical hardware with other AWS customers

---

**Question 39**
A company is deploying a critical application and wants to follow the Well-Architected Framework. The architect recommends implementing automated testing, continuous integration, and infrastructure as code. Which pillar's design principles is the architect following?

A. Security
B. Reliability
C. Performance Efficiency
D. Operational Excellence

---

**Question 40**
A government agency requires that their data never leaves a specific country. AWS does not have a Region in that country. What options does the agency have? (Select TWO.)

A. Use Edge Locations in that country to store data
B. Use AWS Outposts deployed in the agency's data center in that country
C. Use a nearby Region and configure S3 bucket policies to restrict data location
D. Wait for AWS to launch a Region in that country
E. Use AWS Local Zones if available in that country

---

**Question 41**
An e-commerce company experiences unpredictable traffic patterns. Some days they have 100 concurrent users, and on flash sale days they have 50,000 concurrent users. Their on-premises infrastructure is sized for 10,000 users. What cloud computing advantage would BEST help them handle this pattern?

A. Trade fixed expense for variable expense
B. Rapid elasticity - automatically scale resources based on demand
C. Go global in minutes
D. Benefit from economies of scale

---

**Question 42**
A company's security team wants to ensure that all API calls made within their AWS account are logged and auditable. According to the Shared Responsibility Model, who is responsible for enabling this logging?

A. AWS automatically logs all API calls without customer action
B. The customer is responsible for enabling AWS CloudTrail for API logging
C. This is a shared responsibility - AWS provides CloudTrail but automatically enables it
D. API logging is only available in AWS GovCloud Regions

---

**Question 43**
A solutions architect is reviewing the Performance Efficiency pillar of the Well-Architected Framework. The team has been using the same m4.large instance type for three years without evaluating newer instance types. Which design principle are they violating?

A. Select the right resource type based on workload requirements
B. Democratize advanced technologies
C. Go global in minutes
D. Experiment more often and use technology evolution to your advantage

---

**Question 44**
A company deploys their application in the eu-west-1 Region. They want to ensure their application can survive the complete failure of one data center. What is the MINIMUM they need to do?

A. Deploy across multiple Regions
B. Deploy across multiple Availability Zones within eu-west-1
C. Deploy multiple instances within a single Availability Zone
D. Use Reserved Instances for better SLA

---

**Question 45**
According to the Shared Responsibility Model, for which of the following services does the customer have the LEAST operational security responsibility?

A. Amazon EC2 with self-managed database
B. Amazon RDS
C. Amazon DynamoDB
D. Amazon EKS with self-managed worker nodes

---

**Question 46**
A company is planning to migrate 50 applications to AWS over 18 months. They want to establish a framework for evaluating each application's architecture as it is migrated. Which AWS tool provides a structured approach for this evaluation?

A. AWS Trusted Advisor
B. AWS Well-Architected Tool
C. AWS Config
D. AWS CloudFormation

---

**Question 47**
A manufacturing company has IoT sensors in their factory that need to send data to AWS with single-digit millisecond latency. The factory is located 200 miles from the nearest AWS Region. Which AWS infrastructure option would BEST address this latency requirement?

A. AWS Regions with enhanced networking
B. AWS Wavelength Zones at the edge of a 5G network
C. AWS Edge Locations with Lambda@Edge
D. AWS Direct Connect to the nearest Region

---

**Question 48**
An organization is deploying a new application on AWS. The security team requires that all data at rest be encrypted. The team is debating who should manage the encryption keys. According to the Shared Responsibility Model, which statement is CORRECT?

A. AWS always manages all encryption keys and the customer has no option to manage their own
B. The customer can choose to use AWS-managed keys (SSE-S3) or customer-managed keys (SSE-KMS/SSE-C)
C. Encryption at rest is entirely AWS's responsibility for all services
D. Customer-managed keys are only available in GovCloud Regions

---

**Question 49**
A company wants to reduce costs by matching their infrastructure spending to actual usage. Currently, they pay a fixed monthly fee for their data center regardless of usage. Which cloud computing pricing model characteristic enables this?

A. On-demand self-service
B. Pay-as-you-go pricing with no upfront commitments
C. Broad network access
D. Resource pooling

---

**Question 50**
A solutions architect is designing an application that processes credit card payments. The application must be PCI DSS compliant. According to the Shared Responsibility Model, how is PCI DSS compliance handled on AWS?

A. AWS is fully PCI DSS compliant, so the customer automatically inherits full compliance
B. PCI DSS compliance is a shared responsibility - AWS maintains compliance for the infrastructure, and the customer must ensure their application and configurations are compliant
C. PCI DSS compliance is entirely the customer's responsibility on AWS
D. PCI DSS compliance is not possible on AWS

---

**Question 51**
An architect is evaluating the Well-Architected Framework for a workload that has been running for two years. The team has never reviewed whether their architecture still meets best practices. Which recommendation should the architect make?

A. Rebuild the entire application from scratch
B. Conduct regular Well-Architected Framework Reviews to identify improvement opportunities
C. Migrate to a different Region for better performance
D. Switch all instances to the latest generation without evaluation

---

**Question 52**
A company is using Amazon EC2 instances with Amazon EBS volumes. According to the Shared Responsibility Model, who is responsible for ensuring the durability of data stored on EBS volumes?

A. AWS is responsible for the durability of data on EBS volumes through replication within the AZ
B. The customer is solely responsible for data durability on EBS
C. AWS ensures EBS volume durability, but the customer should implement additional backup strategies for critical data
D. EBS volumes do not provide any durability guarantees

---

**Question 53**
A company is planning to deploy a workload that requires GPU instances for machine learning training. The Region closest to their users does not offer GPU instance types. What should the architect consider?

A. Deploy the training workload in a Region that has GPU instances and use CloudFront for data transfer
B. Deploy the training workload in a Region that has GPU instances, accepting higher latency for the training process since it is not user-facing
C. Wait until GPU instances are available in the preferred Region
D. Use CPU instances as a substitute for GPU instances

---

**Question 54**
According to the Well-Architected Framework's Reliability pillar, what is the recommended approach for testing disaster recovery procedures?

A. Document the procedures but only execute them during an actual disaster
B. Test recovery procedures regularly and automate recovery where possible
C. Rely on AWS's built-in disaster recovery capabilities without testing
D. Test recovery procedures once during initial deployment and never again

---

**Question 55**
A company has deployed an application using Amazon EC2 instances. The instances use IAM instance profiles to access Amazon S3 and DynamoDB. A security audit reveals that the IAM role attached to the instances has full administrator access. Which Well-Architected Security principle is being violated?

A. Enable traceability
B. Implement a strong identity foundation with least privilege
C. Automate security best practices
D. Protect data in transit

---

**Question 56**
A financial services company needs to keep their cloud infrastructure costs predictable while still maintaining the ability to scale. Which combination of pricing models BEST achieves this? (Select TWO.)

A. Reserved Instances or Savings Plans for baseline capacity
B. Spot Instances for all production workloads
C. On-Demand Instances for variable, unpredictable workloads
D. Dedicated Hosts for all workloads
E. Pay upfront for all possible peak capacity

---

**Question 57**
A solutions architect is designing an application that must meet a Recovery Point Objective (RPO) of 1 hour and a Recovery Time Objective (RTO) of 15 minutes. Which disaster recovery strategy BEST meets these requirements at the LOWEST cost?

A. Backup and restore
B. Pilot light
C. Warm standby
D. Multi-site active-active

---

**Question 58**
A company wants to deploy their application close to mobile users at the edge of 5G networks for ultra-low latency. Which AWS infrastructure component is designed for this use case?

A. AWS Local Zones
B. AWS Wavelength Zones
C. AWS Outposts
D. Amazon CloudFront Edge Locations

---

**Question 59**
According to the Well-Architected Framework, which of the following are design principles of the Reliability pillar? (Select TWO.)

A. Automatically recover from failure
B. Use the largest possible instance size for reliability
C. Test recovery procedures
D. Minimize the number of Availability Zones to reduce complexity
E. Keep all resources in a single Region for simplicity

---

**Question 60**
A company is deciding which AWS Region to use for a new workload. They have identified three Regions that meet their compliance and service availability requirements. What should be the NEXT factor they evaluate?

A. The number of Edge Locations near each Region
B. Latency to end users and pricing differences between the Regions
C. The age of each Region
D. The number of other customers using each Region

---

**Question 61**
An organization is migrating to AWS and wants to eliminate the need to manage physical servers, storage arrays, and network equipment. Which cloud computing benefit does this represent?

A. Increase speed and agility
B. Stop spending money running and maintaining data centers
C. Go global in minutes
D. Benefit from economies of scale

---

**Question 62**
A company has a web application that must maintain a 99.99% uptime SLA. The architect needs to design the infrastructure to support this requirement. Which deployment approach is MOST appropriate?

A. Single Availability Zone with automated instance recovery
B. Multi-AZ deployment within a single Region
C. Multi-Region deployment with automated failover
D. Single instance with enhanced monitoring

---

**Question 63**
According to the Shared Responsibility Model, which of the following tasks are AWS's responsibility for Amazon S3? (Select TWO.)

A. Configuring S3 bucket policies and access control lists
B. Ensuring the physical infrastructure supporting S3 is secure and operational
C. Managing S3 lifecycle policies for objects
D. Replicating objects across multiple facilities for durability
E. Enabling S3 versioning for data protection

---

**Question 64**
A company wants to adopt the Well-Architected Framework but is overwhelmed by all six pillars. If they can only focus on one pillar initially, and their primary concern is preventing data breaches and unauthorized access, which pillar should they prioritize?

A. Operational Excellence
B. Security
C. Reliability
D. Cost Optimization

---

**Question 65**
A solutions architect is comparing different cloud deployment models for a company that needs to keep legacy mainframe applications on-premises while running new workloads on AWS. The two environments must communicate over a private network. Which deployment model and AWS service combination BEST fits this scenario?

A. Public cloud deployment with internet-based communication
B. Hybrid cloud deployment using AWS Direct Connect or VPN for private connectivity
C. Private cloud deployment using AWS Outposts for both environments
D. Multi-cloud deployment across AWS and Azure

---

## Answer Key

**1 - C.** Stop guessing capacity directly addresses the 12% utilization problem. The company over-provisions for peak demand, resulting in wasted resources for 10 months. Cloud allows scaling to actual demand.

**2 - B.** Deploying in both an EU Region (for data residency compliance) and an Asia Pacific Region (for low latency) meets both requirements. CloudFront alone would not keep data processing within the EU.

**3 - B, D.** With ECS on EC2 launch type, the customer is responsible for securing container images and configuring IAM task roles. AWS manages the host OS, physical hardware, and ECS control plane.

**4 - B.** Operational Excellence's "Perform operations as code" principle addresses manual, error-prone deployments by recommending infrastructure as code and automated deployment pipelines.

**5 - A.** S3 for storage combined with CloudFront Edge Locations provides global content delivery with low latency. Replicating to every Region is costly and unnecessary.

**6 - B, C.** On-premises TCO often overlooks facility costs (cooling, power, space) and operational staff costs (procurement, rack-and-stack). These are included in AWS pricing implicitly.

**7 - B.** Enabling and managing encryption at rest is the customer's responsibility. AWS provides encryption capabilities (SSE-S3, SSE-KMS, SSE-C) but the customer must enable and configure them.

**8 - B.** Deploying across two AZs with a load balancer is the first practical step to improve availability with minimal architectural changes. Refactoring to microservices or Lambda requires significant changes.

**9 - C.** Performance Efficiency focuses on using the right resource types and continuously evaluating whether current choices remain optimal as workloads and instance types evolve.

**10 - B.** Multi-AZ deployment balances low latency (inter-AZ latency is very low within a Region) with resilience against data center failure. Single-AZ has no failure protection.

**11 - B.** Defense in depth applies security at multiple layers (network, application, data), not relying on any single security control.

**12 - B.** The Sustainability pillar focuses on minimizing environmental impact. Shared infrastructure in the cloud improves utilization and energy efficiency compared to private data centers.

**13 - B.** PaaS (Platform as a Service) handles servers, OS, and runtime. The customer only provides application code. Examples include Elastic Beanstalk.

**14 - B.** Under the Shared Responsibility Model, patching the guest OS on EC2 instances is always the customer's responsibility, regardless of the OS or tools used.

**15 - C.** Each AZ has independent power, cooling, and physical security, and AZs within a Region are connected via low-latency, high-bandwidth links.

**16 - A.** Single Region in North America (where 80% of users are) with CloudFront for global delivery optimizes both cost and performance without the complexity of multi-Region.

**17 - B, C.** For DynamoDB (fully managed), AWS patches the underlying OS/engine and maintains physical infrastructure. The customer manages access control, schema design, and scaling policies.

**18 - B.** Making frequent, small, reversible changes reduces deployment risk. Smaller changes are easier to test, deploy, and roll back compared to large, infrequent releases.

**19 - B.** AWS GovCloud (US) Regions are designed for government workloads requiring ITAR compliance, with access restricted to U.S. persons.

**20 - B.** RDS is a managed service where AWS takes on more responsibility (OS patching, database engine updates, backups), reducing the customer's operational burden compared to self-managed EC2.

**21 - A.** Service availability should be verified first. If Amazon Fraud Detector is not available in sa-east-1, other factors become irrelevant for that Region.

**22 - B.** Spot Instances are ideal for fault-tolerant batch workloads, offering up to 90% savings. Reserved Instances commit to 24/7 usage, which is wasteful for overnight-only jobs.

**23 - B.** "Perform operations as code" means using infrastructure as code tools (CloudFormation, Terraform) to automate and standardize resource provisioning.

**24 - B.** The business case for multi-AZ is clear when the cost of downtime ($2M in this context) far exceeds the marginal cost of a second AZ. This aligns with Reliability pillar principles.

**25 - B.** The customer is responsible for configuring bucket policies and access controls. AWS provides the tools, but configuration is the customer's responsibility.

**26 - B.** Multi-cloud adds operational complexity, requires expertise in multiple platforms, and may prevent leveraging managed services fully. These tradeoffs should be evaluated carefully.

**27 - B.** For dynamic content, deploying resources in a Region closer to users (ap-southeast-2 for Australia) directly reduces latency. CloudFront helps with static content but dynamic content requires origin proximity.

**28 - C.** Regions contain Availability Zones (2+). Edge Locations are separate infrastructure points distributed globally, primarily for CloudFront content delivery.

**29 - B.** Configuring SSL/TLS certificates on load balancers and other resources is the customer's responsibility. AWS provides AWS Certificate Manager to help, but the customer must configure it.

**30 - C.** Speed and agility refers to the ability to provision resources in minutes/hours instead of months, enabling rapid experimentation and deployment.

**31 - B.** "Enable traceability" requires centralized logging, monitoring, and alerting to detect and respond to security events.

**32 - B.** Network segmentation using VPCs, subnets, security groups, and NACLs is the customer's responsibility under the Shared Responsibility Model.

**33 - C.** Stop guessing capacity means you can provision resources only when needed and release them when done, paying only for the 6 hours of actual usage per week.

**34 - B.** Scaling horizontally distributes load across multiple smaller resources, increasing aggregate availability and the ability to handle traffic spikes.

**35 - B.** The Shared Responsibility Model is a spectrum - IaaS services like EC2 require more customer responsibility, while managed/serverless services like Lambda shift more responsibility to AWS.

**36 - B.** Making frequent, small, reversible changes allows quick rollback when issues are detected, minimizing the blast radius of deployments.

**37 - B.** The cost-benefit analysis clearly favors multi-AZ: $500/month vs. potential $2M loss from a single outage. This is a fundamental Cost Optimization and Reliability principle.

**38 - C.** Measured service means cloud systems automatically monitor and report resource usage, enabling pay-per-use billing and transparency.

**39 - D.** Operational Excellence emphasizes automated testing, CI/CD, and infrastructure as code as core practices for reliable operations.

**40 - B, E.** AWS Outposts extends AWS infrastructure to customer premises, and Local Zones (if available) extend Regions to specific locations, both allowing data to remain in-country.

**41 - B.** Rapid elasticity allows automatic scaling from 100 to 50,000 users and back, matching resources to actual demand without over-provisioning.

**42 - B.** The customer is responsible for enabling CloudTrail. While AWS provides CloudTrail as a service and enables it by default for management events in recent accounts, comprehensive logging configuration is the customer's responsibility.

**43 - D.** The Performance Efficiency pillar recommends experimenting with newer technologies and instance types to take advantage of improvements, rather than sticking with legacy choices.

**44 - B.** Multi-AZ deployment within the same Region protects against individual data center (AZ) failures. Multi-Region is overkill for surviving a single data center failure.

**45 - C.** DynamoDB is fully managed (serverless), so the customer has the least operational security responsibility. They only manage data and access policies, not OS, engine, or infrastructure.

**46 - B.** The AWS Well-Architected Tool provides a structured approach for reviewing workloads against the Well-Architected Framework's best practices.

**47 - B.** AWS Wavelength Zones deploy compute at the edge of 5G networks, providing single-digit millisecond latency for applications that need to be close to end devices.

**48 - B.** The customer has flexibility in key management: AWS-managed keys (simplest), customer-managed KMS keys (more control), or customer-provided keys (full control).

**49 - B.** Pay-as-you-go pricing with no upfront commitments directly replaces fixed data center costs with variable costs tied to actual consumption.

**50 - B.** PCI DSS compliance is shared: AWS maintains PCI DSS compliance for the infrastructure (certified as a Level 1 Service Provider), and the customer must ensure their application and configurations meet PCI DSS requirements.

**51 - B.** The Well-Architected Framework recommends regular reviews to identify risks and improvement opportunities, not one-time assessments.

**52 - C.** AWS provides EBS durability through replication within the AZ (99.999%), but customers should implement additional backups (snapshots) for critical data to protect against logical errors or AZ failures.

**53 - B.** ML training is a backend process that doesn't require low latency to end users. Deploying in a Region with GPU instances is acceptable since training latency doesn't impact user experience.

**54 - B.** The Reliability pillar emphasizes regular testing of recovery procedures and automating recovery to ensure they work when needed.

**55 - B.** The principle of least privilege (part of "implement a strong identity foundation") requires granting only the minimum permissions needed. Full administrator access violates this principle.

**56 - A, C.** Reserved Instances/Savings Plans provide cost predictability for baseline capacity, while On-Demand handles variable workloads without overcommitting.

**57 - C.** Warm standby maintains scaled-down but functional resources in the DR Region, enabling an RTO of minutes and RPO within the specified range, at lower cost than multi-site active-active.

**58 - B.** AWS Wavelength Zones are specifically designed to deploy compute at the edge of 5G carrier networks for ultra-low latency mobile and edge applications.

**59 - A, C.** "Automatically recover from failure" and "Test recovery procedures" are core Reliability pillar design principles.

**60 - B.** After compliance and service availability are confirmed, latency to end users and pricing are the most impactful factors for Region selection.

**61 - B.** Eliminating the need to manage physical infrastructure is the core benefit of "stop spending money running and maintaining data centers."

**62 - C.** A 99.99% uptime SLA (approximately 52 minutes of downtime per year) typically requires multi-Region deployment with automated failover to protect against both AZ and Regional failures.

**63 - B, D.** AWS is responsible for the physical infrastructure security and for replicating objects across multiple facilities to achieve 99.999999999% durability.

**64 - B.** If the primary concern is preventing data breaches and unauthorized access, the Security pillar should be prioritized as it directly addresses identity, access, data protection, and incident response.

**65 - B.** Hybrid cloud with AWS Direct Connect or VPN provides private, secure connectivity between on-premises legacy systems and new AWS workloads.
