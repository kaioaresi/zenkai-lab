# Module 06 - End-of-Module Exam Simulation (SAA-C03)

## Cumulative Practice Exam - Modules 01 to 06

**Time Allowed:** 130 minutes
**Number of Questions:** 65
**Passing Score:** 720 out of 1000
**Question Format:** Multiple choice and multiple response

**Coverage:** This exam covers all topics from Modules 01 through 06.

**Instructions:**
- Read each question carefully before selecting your answer
- Some questions ask you to select TWO or THREE correct answers
- There is no penalty for guessing — answer every question
- After completing, check your answers against the Answer Key at the end
- Aim to complete within 130 minutes to simulate real conditions

---

## Questions

**Question 1:**
A company has a VPC with public and private subnets. EC2 instances in the private subnet need to access an S3 bucket without sending traffic over the internet. Which solution should the solutions architect implement?

A) Add a NAT Gateway to the public subnet
B) Create a VPC Gateway Endpoint for S3
C) Create a VPC Peering connection to the S3 service
D) Attach an Internet Gateway to the private subnet's route table

---

**Question 2:**
A company has applications running in two different VPCs in the same Region. They need the applications to communicate using private IP addresses. The VPC CIDR blocks do not overlap. Which is the simplest solution?

A) AWS Transit Gateway
B) VPC Peering
C) AWS PrivateLink
D) AWS Site-to-Site VPN

---

**Question 3:**
A solutions architect is configuring security for EC2 instances in a VPC. They need to allow inbound HTTP traffic on port 80 from any source and allow all outbound traffic. Which combination of Security Group rules achieves this?

A) Inbound: Allow port 80 from 0.0.0.0/0; Outbound: Allow all traffic (default)
B) Inbound: Allow port 80 from the VPC CIDR; Outbound: Deny all traffic
C) Inbound: Allow all traffic; Outbound: Allow port 80 to 0.0.0.0/0
D) Inbound: Deny all except port 80; Outbound: Allow all traffic

---

**Question 4:**
A company wants to route traffic for their domain name to an Application Load Balancer. They want to use a naked domain (example.com without www). Which Route 53 record type should they create?

A) CNAME record pointing to the ALB DNS name
B) A record (Alias) pointing to the ALB
C) MX record pointing to the ALB
D) TXT record with the ALB DNS name

---

**Question 5:**
A company hosts a web application behind a CloudFront distribution. They want to ensure that users can only access the application through CloudFront and not directly through the origin ALB. Which approach should they implement?

A) Remove the ALB from the public subnet
B) Configure CloudFront to add a custom header, and configure the ALB to only accept requests with that header
C) Use a security group on the ALB that allows traffic only from CloudFront IP ranges
D) Enable AWS WAF on the ALB to block direct access

---

**Question 6:**
A company has an on-premises data center connected to AWS via a VPN connection. They need a more reliable, consistent network connection with higher bandwidth. Which service should they use?

A) AWS Transit Gateway
B) AWS Direct Connect
C) Another VPN connection for redundancy
D) AWS PrivateLink

---

**Question 7:**
A solutions architect is designing a multi-tier application. The web tier in the public subnet can receive traffic from the internet, but the application tier in the private subnet should only accept traffic from the web tier. Which approach correctly implements this?

A) Use NACLs to allow traffic from the internet to the application tier
B) Configure the application tier's Security Group to allow inbound traffic only from the web tier's Security Group
C) Place both tiers in the public subnet with different Security Groups
D) Use a NAT Gateway to route traffic from the web tier to the application tier

---

**Question 8:**
A company needs to deploy an API that handles thousands of concurrent API calls with automatic scaling. The API backend is implemented as Lambda functions. Which service should they use to expose the API?

A) Application Load Balancer
B) Amazon API Gateway
C) Amazon CloudFront
D) Network Load Balancer

---

**Question 9:**
A company is comparing Security Groups and Network ACLs. Which statements are correct? (Select TWO)

A) Security Groups are stateful; return traffic is automatically allowed
B) Network ACLs are stateful; return traffic is automatically allowed
C) Security Groups evaluate all rules before making a decision
D) Network ACLs process rules in order, starting with the lowest numbered rule
E) Security Groups support both Allow and Deny rules

---

**Question 10:**
A company needs to provide low-latency access to their web application for users in Asia, Europe, and North America. The application is hosted in the us-east-1 Region. Which service improves performance for global users?

A) Amazon Route 53 with latency-based routing
B) Amazon CloudFront
C) AWS Global Accelerator
D) Both B and C could improve performance, but CloudFront is best for cacheable web content

---

**Question 11:**
A company has multiple VPCs across different AWS accounts and Regions that need to communicate with each other. Setting up VPC Peering between each pair is becoming unmanageable. Which service simplifies this network architecture?

A) AWS PrivateLink
B) AWS Transit Gateway
C) AWS Direct Connect
D) VPC Endpoint services

---

**Question 12:**
A company needs to expose a service running in their VPC to hundreds of customer VPCs without VPC Peering. The service should be accessible via private IP addresses. Which AWS feature enables this?

A) AWS Transit Gateway
B) VPC Peering
C) AWS PrivateLink (VPC Endpoint Services)
D) Internet Gateway with Security Groups

---

**Question 13:**
A solutions architect is configuring Route 53 for a web application deployed in two AWS Regions. They want traffic to be routed to the closest Region for each user. Which routing policy should they use?

A) Simple routing
B) Weighted routing
C) Latency-based routing
D) Failover routing

---

**Question 14:**
A company has a VPC with a CIDR block of 10.0.0.0/16. They have a public subnet (10.0.1.0/24) and a private subnet (10.0.2.0/24). Instances in the private subnet cannot access the internet for software updates. Which components are needed? (Select TWO)

A) An Internet Gateway attached to the VPC
B) A NAT Gateway in the public subnet
C) A route in the private subnet's route table pointing 0.0.0.0/0 to the NAT Gateway
D) A route in the private subnet's route table pointing 0.0.0.0/0 to the Internet Gateway
E) A VPC Endpoint for the software update repository

---

**Question 15:**
A company wants to protect their web application from common web exploits like SQL injection and cross-site scripting. The application is behind an ALB. Which AWS service should they use?

A) AWS Shield Standard
B) AWS WAF
C) Amazon GuardDuty
D) AWS Network Firewall

---

**Question 16:**
A company needs to set up DNS failover for their application. If the primary Region becomes unhealthy, traffic should automatically route to the secondary Region. Which Route 53 configuration is needed?

A) Weighted routing with equal weights
B) Failover routing with health checks
C) Geolocation routing
D) Multi-value answer routing

---

**Question 17:**
A solutions architect needs to allow an EC2 instance in a private subnet to access DynamoDB without internet access. Which solution is MOST appropriate?

A) NAT Gateway
B) VPC Gateway Endpoint for DynamoDB
C) Internet Gateway
D) VPC Peering with the DynamoDB service VPC

---

**Question 18:**
A company hosts their application on EC2 instances behind an ALB. They want to serve both static content (images, CSS, JavaScript) and dynamic content (API responses) efficiently to global users. Which architecture is BEST?

A) Use CloudFront with the ALB as the origin, caching static content at edge locations
B) Deploy EC2 instances in every Region
C) Use Route 53 geolocation routing to direct users to the nearest Region
D) Use S3 Transfer Acceleration for static content

---

**Question 19:**
A company has a Network ACL configured on their public subnet. They added a rule to allow inbound HTTP traffic (port 80) but users still cannot access the web server. Which is the MOST likely cause?

A) The Security Group is blocking the traffic
B) The NACL does not have a corresponding outbound rule allowing ephemeral ports (1024-65535)
C) The Internet Gateway is not attached
D) The route table is missing a default route

---

**Question 20:**
A company needs a TCP-based load balancer that can handle millions of requests per second with ultra-low latency. The application uses a custom protocol on port 9000. Which load balancer type should they use?

A) Application Load Balancer
B) Network Load Balancer
C) Classic Load Balancer
D) Gateway Load Balancer

---

**Question 21:**
A company uses Amazon RDS for MySQL in a private subnet. Application developers need to connect to the database for troubleshooting from their corporate network. The company has an AWS Direct Connect connection. Which approach is MOST secure?

A) Make the RDS instance publicly accessible
B) Use the Direct Connect connection to access the private subnet where RDS resides
C) Create a VPN over the internet to the VPC
D) Set up a bastion host in the public subnet and SSH tunnel to RDS

---

**Question 22:**
A solutions architect is designing a disaster recovery solution. The company's RTO is 4 hours and RPO is 1 hour. They use EC2 instances, RDS, and S3. Which DR strategy is MOST cost-effective while meeting the requirements?

A) Multi-site active-active
B) Warm standby
C) Pilot light with automated scaling
D) Backup and restore

---

**Question 23:**
A company stores customer data in DynamoDB. They need to ensure that all data is encrypted at rest and in transit. Which statements about DynamoDB encryption are correct? (Select TWO)

A) DynamoDB encrypts all data at rest by default
B) DynamoDB requires the customer to enable encryption manually
C) Data in transit to DynamoDB is encrypted using TLS
D) DynamoDB does not support encryption at rest
E) DynamoDB requires a VPN connection for encryption in transit

---

**Question 24:**
A company is using CloudFront to distribute content. They want to restrict access to content so that only users who pay for a subscription can view it. Which CloudFront feature should they use?

A) Origin Access Control (OAC)
B) CloudFront signed URLs or signed cookies
C) AWS WAF with CloudFront
D) CloudFront geo-restriction

---

**Question 25:**
A company is deploying a three-tier application. They need to inspect and filter all traffic entering and leaving their VPC at the network level, including traffic between subnets. Which service provides this capability?

A) Security Groups
B) Network ACLs
C) AWS Network Firewall
D) AWS WAF

---

**Question 26:**
A company has a hybrid architecture with an on-premises data center connected to AWS via Direct Connect. They want to ensure high availability for the connection. Which approach provides the BEST resilience?

A) Set up a second Direct Connect connection from a different Direct Connect location
B) Add a VPN connection as a backup to the Direct Connect
C) Use two Direct Connect connections from different locations plus VPN as backup
D) Increase the bandwidth of the existing Direct Connect connection

---

**Question 27:**
A solutions architect needs to configure an ALB to route requests to different target groups based on the URL path. Requests to /api/* should go to the API servers, and requests to /web/* should go to the web servers. Which ALB feature enables this?

A) Host-based routing
B) Path-based routing
C) Query string routing
D) Header-based routing

---

**Question 28:**
A company wants to migrate their on-premises application to AWS. The application uses a static IP address that is hardcoded in many client configurations. They need to maintain the same static IP after migration. Which load balancer supports static IP addresses?

A) Application Load Balancer
B) Network Load Balancer
C) Classic Load Balancer
D) Gateway Load Balancer

---

**Question 29:**
A company runs a global application and wants to improve performance by routing users to the nearest healthy endpoint using the AWS global network instead of the public internet. Which service provides this capability?

A) Amazon CloudFront
B) Amazon Route 53
C) AWS Global Accelerator
D) AWS Transit Gateway

---

**Question 30:**
A company has an S3 bucket that hosts a static website. They want to serve the website through CloudFront with HTTPS. The S3 bucket should not be publicly accessible. Which CloudFront feature restricts direct S3 access?

A) CloudFront signed URLs
B) Origin Access Control (OAC)
C) CloudFront geo-restriction
D) Custom error pages

---

**Question 31:**
A company is designing their VPC architecture. They plan to have 4 subnets (2 public, 2 private) across 2 Availability Zones. The VPC CIDR is 10.0.0.0/16. Which subnet sizing provides the MOST IP addresses per subnet while allowing for future subnet additions?

A) /20 subnets (4,096 addresses each)
B) /24 subnets (256 addresses each)
C) /28 subnets (16 addresses each)
D) /18 subnets (16,384 addresses each)

---

**Question 32:**
A company is using Auto Scaling with EC2 instances. They want instances to be distributed evenly across Availability Zones for high availability. Which Auto Scaling feature handles this automatically?

A) Scheduled scaling
B) AZ rebalancing
C) Target tracking scaling
D) Predictive scaling

---

**Question 33:**
An application uses an RDS Multi-AZ deployment. During a planned maintenance window, what happens to the database?

A) The database is unavailable for the entire maintenance duration
B) Maintenance is applied to the standby first, then a failover occurs, and maintenance is applied to the old primary
C) Both primary and standby are updated simultaneously
D) Maintenance is postponed until a manual failover is initiated

---

**Question 34:**
A solutions architect needs to allow a Lambda function in a VPC to access both DynamoDB and the internet. Which configuration is required? (Select TWO)

A) Place the Lambda function in a private subnet
B) Place the Lambda function in a public subnet
C) Create a VPC Gateway Endpoint for DynamoDB
D) Configure a NAT Gateway for internet access
E) Attach an Internet Gateway directly to the Lambda function

---

**Question 35:**
A company wants to use Route 53 to distribute traffic across multiple Regions based on the geographic location of users. European users should be routed to eu-west-1 and North American users to us-east-1. Which routing policy should they use?

A) Latency-based routing
B) Weighted routing
C) Geolocation routing
D) Failover routing

---

**Question 36:**
A company has deployed an API Gateway REST API with Lambda integration. They want to reduce API response times for frequently requested data. Which feature should they enable?

A) Lambda provisioned concurrency
B) API Gateway caching
C) CloudFront distribution in front of API Gateway
D) DynamoDB DAX

---

**Question 37:**
A company needs to filter inbound and outbound traffic at the subnet level in their VPC. They want to explicitly deny traffic from a specific IP range. Which component should they configure?

A) Security Groups
B) Network ACLs
C) AWS WAF rules
D) Route table entries

---

**Question 38:**
A company uses EBS-backed EC2 instances for a production workload. They need to ensure that EBS snapshots are automatically created daily and retained for 30 days. Which approach requires the LEAST operational effort?

A) Write a Lambda function triggered by CloudWatch Events to create snapshots
B) Use Amazon Data Lifecycle Manager (DLM) to create a snapshot lifecycle policy
C) Manually create snapshots daily using the AWS Console
D) Use AWS Backup with a backup plan

---

**Question 39:**
A company is building an application that needs to process real-time streaming data. The data comes from IoT sensors and must be analyzed within seconds. Which AWS service should they use for real-time data ingestion?

A) Amazon SQS
B) Amazon Kinesis Data Streams
C) Amazon S3
D) AWS Batch

---

**Question 40:**
A solutions architect needs to design a VPC that supports IPv6 for a new application. Which statement about IPv6 in a VPC is correct?

A) IPv6 CIDR blocks must be manually specified by the user
B) IPv6 addresses are assigned from an AWS-owned pool and are globally unique
C) IPv6 subnets can be private (no internet access) by default
D) Security Groups do not support IPv6 traffic

---

**Question 41:**
A company runs a critical web application and wants protection against DDoS attacks at layers 3, 4, and 7. They want 24/7 access to the AWS DDoS Response Team and cost protection for scaling during attacks. Which service tier should they use?

A) AWS Shield Standard
B) AWS Shield Advanced
C) AWS WAF alone
D) Amazon GuardDuty

---

**Question 42:**
A company has a REST API deployed on API Gateway. They want to allow only authenticated users to access the API. The company already uses Amazon Cognito for user authentication. Which API Gateway feature should they use?

A) API keys
B) Lambda authorizers
C) Amazon Cognito user pool authorizer
D) IAM authorization

---

**Question 43:**
A company needs to connect their on-premises network to multiple VPCs and also establish VPC-to-VPC routing. They currently have 15 VPCs and expect to grow to 50. Which service provides the MOST scalable solution?

A) VPC Peering between all VPCs
B) AWS Transit Gateway
C) AWS Direct Connect with multiple virtual interfaces
D) Site-to-Site VPN connections to each VPC

---

**Question 44:**
A company has a CloudFront distribution serving content from an S3 origin. They notice that users in certain countries are accessing content that should be restricted due to licensing agreements. Which CloudFront feature addresses this?

A) Origin Access Control
B) Signed URLs
C) Geo-restriction (Geographic restrictions)
D) Field-level encryption

---

**Question 45:**
A company needs a VPC endpoint to access Amazon SQS from instances in a private subnet. Which type of VPC endpoint should they create?

A) Gateway Endpoint
B) Interface Endpoint (powered by AWS PrivateLink)
C) Either Gateway or Interface Endpoint
D) VPC Peering connection

---

**Question 46:**
A solutions architect is setting up a multi-Region architecture. They need a DNS record that returns different IP addresses based on the health of the endpoints and the latency from the user's location. How should they configure Route 53?

A) Use simple routing with multiple IP addresses
B) Use latency-based routing with health checks
C) Use weighted routing with health checks
D) Use multi-value answer routing with health checks

---

**Question 47:**
A company wants to ensure that their S3 bucket policy restricts access to only HTTPS requests. Which condition key should they use in the bucket policy?

A) aws:SecureTransport
B) aws:SourceIp
C) aws:SourceVpc
D) s3:x-amz-server-side-encryption

---

**Question 48:**
A company has an Aurora PostgreSQL database and needs to create a read-only copy in another Region for disaster recovery and local read performance. Which feature should they use?

A) Aurora Cross-Region Read Replica
B) Aurora Global Database
C) Aurora Multi-AZ
D) Aurora Cloning

---

**Question 49:**
A company is deploying EC2 instances in a VPC. The instances need to communicate with an on-premises DNS server for name resolution of internal domains. Which Route 53 feature enables this?

A) Route 53 public hosted zone
B) Route 53 Resolver with forwarding rules
C) Route 53 health checks
D) Route 53 traffic flow

---

**Question 50:**
A company uses DynamoDB for their application and wants to implement a TTL (Time to Live) feature to automatically delete expired session data. What happens to items when TTL expires?

A) Items are immediately deleted when the TTL timestamp is reached
B) Items are typically deleted within 48 hours after the TTL timestamp
C) Items are moved to S3 Glacier automatically
D) Items are marked as deleted but remain in the table permanently

---

**Question 51:**
A company needs to deploy a Gateway Load Balancer. Which is the PRIMARY use case for this load balancer type?

A) Distributing HTTP/HTTPS traffic to web servers
B) Deploying, scaling, and managing third-party virtual network appliances (firewalls, IDS/IPS)
C) Load balancing TCP traffic with static IP addresses
D) Distributing traffic to Lambda functions

---

**Question 52:**
A company is using IAM and wants to grant temporary credentials to a mobile application to access S3. The app authenticates users through a social identity provider (Google). Which service should they use?

A) IAM users with access keys
B) Amazon Cognito Identity Pools (Federated Identities)
C) IAM groups
D) AWS STS directly from the mobile app

---

**Question 53:**
A company has deployed instances in both public and private subnets. They want to ensure that no one can modify the route table for the private subnet to add a route to the Internet Gateway. Which approach provides this control?

A) Use a Security Group to block internet traffic
B) Use an SCP in AWS Organizations to deny route table modifications
C) Use IAM policies to restrict route table modification permissions
D) Use a NACL to deny internet traffic

---

**Question 54:**
A company has a web application experiencing latency issues. The application serves users globally and uses an ALB in us-east-1. Static assets are large and account for 80% of the traffic. Which improvement has the MOST impact?

A) Upgrade the EC2 instance types behind the ALB
B) Deploy CloudFront with the ALB as origin and configure caching for static assets
C) Enable cross-zone load balancing on the ALB
D) Add more EC2 instances in us-east-1

---

**Question 55:**
A company needs to ensure that an S3 bucket can only be accessed from a specific VPC endpoint. Which S3 bucket policy condition should they use?

A) aws:SourceIp
B) aws:sourceVpce
C) aws:PrincipalOrgID
D) s3:prefix

---

**Question 56:**
A solutions architect is configuring a VPC with the CIDR block 10.0.0.0/16. They need to create a subnet that can hold at least 500 instances. What is the SMALLEST subnet CIDR block that meets this requirement, considering AWS reserves 5 IP addresses per subnet?

A) /23 (512 addresses, 507 usable)
B) /24 (256 addresses, 251 usable)
C) /22 (1,024 addresses, 1,019 usable)
D) /25 (128 addresses, 123 usable)

---

**Question 57:**
A company uses Amazon ElastiCache for Redis as a session store for their web application. They need to ensure session data is not lost if the primary Redis node fails. Which configuration provides this?

A) Redis cluster mode disabled with a single node
B) Redis with Multi-AZ and automatic failover enabled
C) Memcached with multiple nodes
D) Redis with read replicas only (no Multi-AZ)

---

**Question 58:**
A company is using API Gateway and wants to throttle requests to protect their backend from being overwhelmed. Which API Gateway feature provides this?

A) API Gateway caching
B) API Gateway usage plans and throttling
C) API Gateway custom domain names
D) API Gateway stages

---

**Question 59:**
A company runs a hybrid architecture with AWS and on-premises resources. They want EC2 instances to resolve DNS names for on-premises resources and on-premises servers to resolve DNS names for AWS resources. Which solution enables bidirectional DNS resolution?

A) Route 53 public hosted zones
B) Route 53 Resolver inbound and outbound endpoints
C) Custom DNS servers on EC2 instances
D) DHCP option sets with on-premises DNS servers

---

**Question 60:**
A company needs to implement a content delivery solution that supports WebSocket connections for their real-time chat application. Which service supports WebSocket protocol?

A) Amazon CloudFront
B) Amazon S3
C) Application Load Balancer
D) Both A and C support WebSocket

---

**Question 61:**
A company is storing sensitive data in an S3 bucket and wants to automatically detect and alert on any personally identifiable information (PII) stored in the bucket. Which AWS service should they use?

A) Amazon GuardDuty
B) Amazon Macie
C) AWS Config
D) Amazon Inspector

---

**Question 62:**
A company has deployed a multi-tier application in a VPC. They need the application tier instances to make API calls to AWS services like SQS and SNS without traversing the internet. Which is the MOST scalable approach?

A) NAT Gateway for all AWS API traffic
B) VPC Interface Endpoints for SQS and SNS
C) VPC Peering to AWS service VPCs
D) AWS Direct Connect to AWS service endpoints

---

**Question 63:**
A company is running an RDS for PostgreSQL instance and wants to monitor slow queries. Which approach should they use?

A) Enable Enhanced Monitoring
B) Enable Performance Insights
C) Check CloudWatch CPU metrics
D) Enable CloudTrail logging

---

**Question 64:**
A company needs to deploy a static website using S3 and CloudFront. They want the website to be available at both www.example.com and example.com. Which Route 53 configuration is needed?

A) Two CNAME records pointing to the CloudFront distribution
B) Two Alias records (A type) pointing to the CloudFront distribution
C) One A record and one CNAME record pointing to the CloudFront distribution
D) One Alias record for example.com and one CNAME record for www.example.com

---

**Question 65:**
A company is evaluating whether to use AWS Global Accelerator or Amazon CloudFront for their application. The application serves dynamic content that cannot be cached (real-time stock trading data). Which service is MOST appropriate?

A) Amazon CloudFront because it operates at the edge
B) AWS Global Accelerator because it optimizes the network path for non-cacheable dynamic content
C) Both services provide identical benefits for dynamic content
D) Neither service improves performance for dynamic content

---

## Answer Key

**Question 1 - B**
A VPC Gateway Endpoint for S3 allows traffic to flow directly from the VPC to S3 over the AWS private network without traversing the internet. Gateway Endpoints are free and support S3 and DynamoDB.

**Question 2 - B**
VPC Peering is the simplest way to connect two VPCs in the same Region using private IP addresses. It requires non-overlapping CIDR blocks and creates a direct network route between the VPCs.

**Question 3 - A**
Security Groups are stateful, so an inbound rule allowing port 80 from 0.0.0.0/0 automatically allows the return traffic. The default outbound rule allows all traffic. Security Groups only support Allow rules, not explicit Deny.

**Question 4 - B**
Route 53 Alias records support naked domains (zone apex). CNAME records cannot be used for the zone apex per DNS standards. An Alias A record pointing to the ALB resolves this limitation.

**Question 5 - B**
Configuring CloudFront to add a custom header (e.g., X-Custom-Header with a secret value) and configuring the ALB to only accept requests containing that header ensures traffic only flows through CloudFront.

**Question 6 - B**
AWS Direct Connect provides a dedicated private network connection from the on-premises data center to AWS, offering more consistent performance, lower latency, and higher bandwidth than VPN over the internet.

**Question 7 - B**
Security Groups can reference other Security Groups. Setting the application tier's SG to allow inbound only from the web tier's SG ensures that only the web tier can communicate with the application tier.

**Question 8 - B**
Amazon API Gateway is designed for creating, publishing, and managing APIs. It natively integrates with Lambda, provides automatic scaling, handles throttling, and supports REST and WebSocket APIs.

**Question 9 - A, D**
Security Groups are stateful (return traffic is automatically allowed). Network ACLs are stateless (both inbound and outbound rules must be defined) and process rules in numbered order, stopping at the first match.

**Question 10 - D**
Both CloudFront and Global Accelerator improve performance for global users. CloudFront is best for cacheable web content (static assets, images, videos) as it caches at edge locations, reducing origin load. Global Accelerator optimizes the network path for dynamic content.

**Question 11 - B**
AWS Transit Gateway acts as a central hub that connects multiple VPCs and on-premises networks. It eliminates the need for complex peering relationships and scales to thousands of VPCs.

**Question 12 - C**
AWS PrivateLink (VPC Endpoint Services) allows exposing a service in one VPC to other VPCs using private IP addresses via a Network Load Balancer, without requiring VPC Peering or public internet access.

**Question 13 - C**
Latency-based routing directs traffic to the Region with the lowest latency from the user's location, automatically routing users to the closest performing endpoint.

**Question 14 - B, C**
A NAT Gateway in the public subnet (B) allows private subnet instances to initiate outbound internet connections. The private subnet's route table needs a route for 0.0.0.0/0 pointing to the NAT Gateway (C). An IGW must already be attached for the NAT Gateway to function.

**Question 15 - B**
AWS WAF (Web Application Firewall) protects against common web exploits including SQL injection and XSS. It integrates with ALB, CloudFront, and API Gateway to filter malicious requests.

**Question 16 - B**
Route 53 failover routing with health checks monitors the primary endpoint and automatically routes traffic to the secondary endpoint when the primary is unhealthy.

**Question 17 - B**
A VPC Gateway Endpoint for DynamoDB allows private subnet instances to access DynamoDB over the AWS private network without requiring internet access through a NAT Gateway. Gateway Endpoints are free.

**Question 18 - A**
CloudFront with the ALB as origin caches static content at edge locations worldwide while forwarding dynamic requests to the origin. This provides low-latency delivery for both content types with a single architecture.

**Question 19 - B**
Network ACLs are stateless, meaning both inbound and outbound rules must be configured. Without an outbound rule allowing ephemeral ports (1024-65535), response traffic is blocked even though inbound HTTP is allowed.

**Question 20 - B**
Network Load Balancer operates at Layer 4 (TCP/UDP), handles millions of requests per second with ultra-low latency, and supports custom protocols on any port.

**Question 21 - B**
Using Direct Connect provides a private, secure connection to the VPC where RDS resides in the private subnet. This is more secure than making RDS publicly accessible or using a bastion host.

**Question 22 - C**
Pilot light with automated scaling keeps minimal resources running (e.g., database replication) and scales up when needed. It meets the 1-hour RPO with continuous replication and 4-hour RTO with automated provisioning, at lower cost than warm standby or multi-site.

**Question 23 - A, C**
DynamoDB encrypts all data at rest by default using AWS owned keys (or optionally KMS keys). Data in transit is encrypted using TLS/HTTPS connections to the DynamoDB endpoint.

**Question 24 - B**
CloudFront signed URLs or signed cookies restrict access to content by requiring a valid signature. Only users with the signed URL or cookie (issued after authentication/payment verification) can access the content.

**Question 25 - C**
AWS Network Firewall provides stateful inspection and filtering at the VPC level, including inter-subnet traffic. It supports intrusion detection/prevention, domain filtering, and protocol-level inspection.

**Question 26 - C**
Maximum resilience requires two Direct Connect connections from different locations (protecting against single-location failure) plus a VPN backup (protecting against both Direct Connect connections failing simultaneously).

**Question 27 - B**
ALB path-based routing evaluates the URL path of incoming requests and routes them to different target groups based on configured path patterns (e.g., /api/* to API servers, /web/* to web servers).

**Question 28 - B**
Network Load Balancer supports static IP addresses (one per AZ) and Elastic IP addresses. ALB uses dynamic DNS names that resolve to changing IP addresses.

**Question 29 - C**
AWS Global Accelerator provides static anycast IP addresses that route traffic through the AWS global network to the nearest healthy endpoint, improving performance for TCP/UDP applications.

**Question 30 - B**
Origin Access Control (OAC) restricts S3 bucket access so that only CloudFront can retrieve objects. Direct S3 access is blocked by the bucket policy, which only allows the CloudFront distribution's OAC principal.

**Question 31 - A**
/20 subnets provide 4,096 addresses each (4,091 usable). With a /16 VPC, this allows 16 possible /20 subnets, providing room for the current 4 subnets plus 12 more for future growth. /18 would be too large (only 4 possible) and /24 too small for growth.

**Question 32 - B**
Auto Scaling AZ rebalancing automatically maintains an even distribution of instances across configured Availability Zones, launching new instances in AZs with fewer instances.

**Question 33 - B**
In a Multi-AZ deployment, maintenance is applied to the standby first. After the standby is updated, a failover occurs (brief interruption), and then maintenance is applied to the old primary (now standby).

**Question 34 - A, D**
Lambda functions in a VPC must be in a private subnet (A). A NAT Gateway (D) provides internet access. A VPC Gateway Endpoint for DynamoDB is recommended for efficiency but the question asks about both DynamoDB and internet access, requiring NAT. Note: Gateway Endpoint (C) is also correct for DynamoDB but internet access requires NAT.

**Question 35 - C**
Geolocation routing returns records based on the geographic location of the user. It allows mapping specific continents, countries, or states to specific endpoints.

**Question 36 - B**
API Gateway caching stores responses from the backend and serves them directly for subsequent identical requests, reducing latency and backend load. This is the most direct solution for the described scenario.

**Question 37 - B**
Network ACLs operate at the subnet level and support both Allow and Deny rules, enabling explicit denial of traffic from specific IP ranges. Security Groups only support Allow rules.

**Question 38 - D**
AWS Backup provides a centralized, policy-based approach to create and manage backups including EBS snapshots. Amazon DLM (B) also works for EBS specifically, but AWS Backup provides broader service coverage with minimal effort.

**Question 39 - B**
Amazon Kinesis Data Streams is designed for real-time data ingestion and processing, capable of handling millions of events per second with sub-second processing latency.

**Question 40 - B**
IPv6 CIDR blocks are assigned from Amazon's pool of IPv6 addresses and are globally unique and publicly routable. Users cannot specify custom IPv6 CIDR blocks for their VPC.

**Question 41 - B**
AWS Shield Advanced provides DDoS protection at layers 3, 4, and 7, 24/7 access to the DDoS Response Team (DRT), and cost protection (credits for scaling charges during DDoS attacks). Shield Standard only covers layers 3 and 4 without DRT access.

**Question 42 - C**
Amazon Cognito user pool authorizer integrates natively with API Gateway, validating JWT tokens issued by the Cognito user pool. This is the simplest approach when already using Cognito for authentication.

**Question 43 - B**
AWS Transit Gateway serves as a hub for connecting multiple VPCs and on-premises networks. It scales to thousands of VPCs and eliminates the exponential complexity of VPC Peering (which would require n*(n-1)/2 peering connections).

**Question 44 - C**
CloudFront geo-restriction allows blocking or allowing access based on the viewer's geographic location (country). This is used to enforce licensing and distribution restrictions.

**Question 45 - B**
SQS uses an Interface Endpoint (powered by AWS PrivateLink). Gateway Endpoints are only available for S3 and DynamoDB. Interface Endpoints create an ENI in the subnet with a private IP address.

**Question 46 - B**
Latency-based routing with health checks routes traffic to the endpoint with the lowest latency from the user's location and automatically removes unhealthy endpoints from the response.

**Question 47 - A**
The aws:SecureTransport condition key checks whether the request was made using HTTPS (true) or HTTP (false). A Deny statement with "aws:SecureTransport": "false" blocks non-HTTPS requests.

**Question 48 - B**
Aurora Global Database provides cross-Region replication with typically less than 1-second replication lag. It supports promotion of a secondary Region for disaster recovery and serves local reads, unlike simple cross-Region Read Replicas which are being replaced by Global Database.

**Question 49 - B**
Route 53 Resolver with forwarding rules enables DNS queries from the VPC to be forwarded to on-premises DNS servers for specific domains, enabling hybrid DNS resolution.

**Question 50 - B**
DynamoDB TTL does not guarantee immediate deletion. Expired items are typically deleted within 48 hours of their TTL timestamp. They can optionally be captured by DynamoDB Streams before deletion.

**Question 51 - B**
Gateway Load Balancer is designed for deploying, scaling, and managing third-party virtual network appliances such as firewalls, intrusion detection/prevention systems, and deep packet inspection systems.

**Question 52 - B**
Amazon Cognito Identity Pools (Federated Identities) integrate with social identity providers like Google and exchange social tokens for temporary AWS credentials, allowing mobile apps to securely access S3.

**Question 53 - C**
IAM policies can restrict permissions to modify specific route tables, preventing unauthorized changes. SCPs could also work at the organizational level, but IAM policies provide granular per-account control.

**Question 54 - B**
CloudFront caches static assets (80% of traffic) at edge locations worldwide, dramatically reducing latency for global users and offloading 80% of traffic from the origin. This has the most significant impact.

**Question 55 - B**
The aws:sourceVpce condition key restricts S3 bucket access to traffic coming from a specific VPC endpoint, ensuring the bucket can only be accessed through that endpoint.

**Question 56 - A**
A /23 subnet provides 512 IP addresses. After AWS reserves 5 addresses, 507 are usable, which meets the 500-instance requirement. A /24 only provides 251 usable addresses, which is insufficient.

**Question 57 - B**
Redis with Multi-AZ and automatic failover replicates data to a standby in another AZ. If the primary fails, automatic failover promotes the standby to primary, preserving session data.

**Question 58 - B**
API Gateway usage plans and throttling allow setting request rate limits and burst limits per API key or stage, protecting backend services from being overwhelmed by excessive requests.

**Question 59 - B**
Route 53 Resolver inbound endpoints allow on-premises servers to resolve AWS DNS names, and outbound endpoints allow AWS resources to resolve on-premises DNS names, providing bidirectional DNS resolution.

**Question 60 - D**
Both CloudFront and Application Load Balancer support WebSocket connections. CloudFront passes WebSocket connections through to the origin, and ALB natively supports WebSocket at Layer 7.

**Question 61 - B**
Amazon Macie uses machine learning and pattern matching to discover and protect sensitive data in S3, including PII. It can automatically alert on findings and integrates with Security Hub.

**Question 62 - B**
VPC Interface Endpoints for SQS and SNS create private endpoints within the VPC using AWS PrivateLink, allowing API calls to these services without traversing the internet or requiring a NAT Gateway.

**Question 63 - B**
Performance Insights provides a dashboard that visualizes database load and identifies slow queries, wait events, and bottleneck SQL statements. Enhanced Monitoring focuses on OS-level metrics.

**Question 64 - D**
For the naked domain (example.com), an Alias record is required since CNAME cannot be used at the zone apex. For www.example.com, either an Alias or CNAME record works. Using one Alias and one CNAME is a valid and common configuration.

**Question 65 - B**
AWS Global Accelerator optimizes the network path for dynamic, non-cacheable content by routing traffic through the AWS global network instead of the public internet. CloudFront primarily benefits cacheable content, though it can also help dynamic content through persistent origin connections.
