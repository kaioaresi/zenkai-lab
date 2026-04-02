# Module 04 - End-of-Module Exam Simulation (SAA-C03)

## Cumulative Practice Exam - Modules 01 to 04

**Time Allowed:** 130 minutes
**Number of Questions:** 65
**Passing Score:** 720 out of 1000
**Question Format:** Multiple choice and multiple response

**Coverage:** This exam covers all topics from Modules 01 through 04.

**Instructions:**
- Read each question carefully before selecting your answer
- Some questions ask you to select TWO or THREE correct answers
- There is no penalty for guessing — answer every question
- After completing, check your answers against the Answer Key at the end
- Aim to complete within 130 minutes to simulate real conditions

---

## Questions

**Question 1:**
A company has a regulatory requirement stating that all data at rest must be encrypted using keys managed by the company itself, not by AWS. They store large datasets in Amazon S3. Which encryption option meets this requirement?

A) SSE-S3
B) SSE-KMS with an AWS managed key
C) SSE-KMS with a customer managed key (CMK)
D) SSE-C

---

**Question 2:**
A media company stores video files in Amazon S3. The files are accessed frequently during the first 30 days after upload, then rarely accessed for up to one year, and must be retained for seven years for compliance. Which combination of S3 storage classes and lifecycle policies is MOST cost-effective?

A) S3 Standard for 30 days, then S3 Standard-IA, then S3 Glacier Deep Archive after one year
B) S3 Intelligent-Tiering for the entire lifecycle
C) S3 Standard for 30 days, then S3 One Zone-IA, then S3 Glacier Deep Archive after one year
D) S3 Standard for all seven years

---

**Question 3:**
According to the AWS Shared Responsibility Model, which of the following is the CUSTOMER's responsibility when using Amazon S3?

A) Physical security of the storage hardware
B) Encryption of the storage infrastructure
C) Configuring bucket policies and access controls
D) Patching the underlying S3 service software

---

**Question 4:**
A solutions architect needs to design a storage solution for a Linux-based application running on multiple EC2 instances that need to read and write to the same file system concurrently. Which storage service should they use?

A) Amazon EBS Multi-Attach
B) Amazon EFS
C) Amazon S3
D) Amazon FSx for Windows File Server

---

**Question 5:**
A company runs a production database on an EC2 instance using an EBS volume. The database requires high IOPS with consistent sub-millisecond latency. The database workload requires 50,000 IOPS. Which EBS volume type should the solutions architect recommend?

A) General Purpose SSD (gp3)
B) Provisioned IOPS SSD (io2 Block Express)
C) Throughput Optimized HDD (st1)
D) Cold HDD (sc1)

---

**Question 6:**
A company wants to migrate 80 TB of data from their on-premises data center to Amazon S3. Their internet connection has 1 Gbps bandwidth, but they can only allocate 500 Mbps for the migration. They need to complete the migration within one week. Which approach is MOST appropriate?

A) Use AWS DataSync over the internet
B) Use S3 Transfer Acceleration
C) Order an AWS Snowball Edge Storage Optimized device
D) Upload directly to S3 using multipart upload

---

**Question 7:**
An application running on EC2 instances in an Auto Scaling group needs shared, low-latency access to frequently updated configuration files. The files total less than 1 GB. Which storage option is MOST suitable?

A) Amazon S3 with caching
B) Amazon EFS
C) Store files on each instance's root EBS volume
D) Amazon FSx for Lustre

---

**Question 8:**
A startup is designing a new application following the AWS Well-Architected Framework. They want to ensure the architecture can automatically recover from failure. Which design principle from the Reliability pillar applies?

A) Make changes through automation
B) Test recovery procedures
C) Automatically recover from failure
D) Scale horizontally to increase aggregate workload availability

---

**Question 9:**
A company needs to enable cross-Region replication for an S3 bucket that stores compliance documents. Which prerequisites must be met? (Select TWO)

A) Both source and destination buckets must have versioning enabled
B) Both buckets must be in the same AWS account
C) An IAM role must be configured with permissions to replicate objects
D) Both buckets must use the same storage class
E) Both buckets must have the same bucket policy

---

**Question 10:**
A financial services company requires that deleted S3 objects be recoverable for at least 90 days. Which feature should they enable?

A) S3 Object Lock in Governance mode
B) S3 Versioning
C) S3 Lifecycle policies
D) S3 Cross-Region Replication

---

**Question 11:**
An IAM policy contains the following statement: `"Effect": "Deny", "Action": "s3:DeleteObject", "Resource": "arn:aws:s3:::company-bucket/*"`. A user has another policy that allows `s3:*` on the same bucket. What happens when the user tries to delete an object from the bucket?

A) The user can delete objects because the Allow policy grants s3:* permissions
B) The user cannot delete objects because an explicit Deny always overrides an Allow
C) The action depends on which policy was attached first
D) The user receives an error because the policies conflict

---

**Question 12:**
A solutions architect must design a solution where application logs from multiple EC2 instances are stored durably and can be analyzed later. The log data does not need to be accessed in real-time but must be retained for five years. Which is the MOST cost-effective solution?

A) Store logs on EBS volumes attached to each instance
B) Send logs to Amazon S3 using the CloudWatch agent, then transition to S3 Glacier after 90 days
C) Store logs on instance store volumes
D) Use Amazon EFS to share a log directory

---

**Question 13:**
A company is deploying a high-performance computing (HPC) workload that requires a shared file system with sub-millisecond latencies and throughput of hundreds of GB/s. Which AWS storage service is BEST suited?

A) Amazon EFS with Max I/O performance mode
B) Amazon FSx for Lustre
C) Amazon S3 with Transfer Acceleration
D) Amazon EBS io2 volumes with Multi-Attach

---

**Question 14:**
A company has an on-premises application that uses NFS to access files. They want to extend their storage to AWS while keeping frequently accessed data cached locally. Which AWS service should they use?

A) AWS Storage Gateway - File Gateway
B) AWS DataSync
C) AWS Snowball
D) Amazon S3 Direct Connect

---

**Question 15:**
A web application serves user-uploaded images stored in S3. The architect wants to ensure that even if the primary Region becomes unavailable, users can still access their images. Which approach provides the BEST availability?

A) Enable S3 Cross-Region Replication to a bucket in another Region
B) Enable S3 versioning in the primary bucket
C) Use S3 Transfer Acceleration
D) Store images in S3 One Zone-IA

---

**Question 16:**
Which of the following are valid use cases for Amazon S3 Object Lock? (Select TWO)

A) Preventing accidental deletion of financial records required for regulatory compliance
B) Increasing the read performance of S3 objects
C) Meeting SEC Rule 17a-4(f) requirements for immutable storage
D) Reducing storage costs for infrequently accessed data
E) Encrypting objects at rest automatically

---

**Question 17:**
A company runs a workload on EC2 that performs sequential reads of large files for data analytics. The data does not require high IOPS but needs high throughput at a low cost. Which EBS volume type is MOST appropriate?

A) General Purpose SSD (gp3)
B) Provisioned IOPS SSD (io2)
C) Throughput Optimized HDD (st1)
D) Cold HDD (sc1)

---

**Question 18:**
A solutions architect is creating an S3 bucket policy that should allow only specific VPCs to access the bucket. Which S3 feature should they use in combination with bucket policies?

A) S3 Access Points with VPC-only access
B) S3 Object Lock
C) S3 Lifecycle policies
D) S3 Transfer Acceleration

---

**Question 19:**
A company needs to provide temporary, time-limited access to a private S3 object to an external partner without creating IAM credentials for them. Which approach should the architect use?

A) Make the object public temporarily and then remove public access
B) Generate a presigned URL with an expiration time
C) Create a new IAM user for the partner
D) Use S3 Cross-Origin Resource Sharing (CORS)

---

**Question 20:**
A company stores critical financial data on Amazon EBS volumes. They need to create point-in-time backups and copy them to another Region for disaster recovery. Which approach is MOST efficient?

A) Create EBS snapshots and copy them to the target Region
B) Use rsync to copy data from EBS to another instance in the target Region
C) Detach the EBS volume and reattach it in the target Region
D) Use S3 Cross-Region Replication

---

**Question 21:**
A global e-commerce company needs their application tier to be deployed across multiple Availability Zones. Each instance needs its own dedicated high-performance block storage. Which storage option is appropriate?

A) Amazon EFS
B) Amazon EBS
C) Amazon S3
D) Instance store

---

**Question 22:**
A startup is designing their first application on AWS. They want to follow the principle of least privilege. Which approach to IAM policy design is correct?

A) Start with full admin access and restrict as needed
B) Start with no permissions and add specific permissions as required
C) Copy policies from similar AWS accounts
D) Use AWS managed policies for all users

---

**Question 23:**
A solutions architect needs to choose a storage class for log files that are accessed unpredictably, sometimes multiple times a day and other times not for weeks. Which S3 storage class is MOST cost-effective?

A) S3 Standard
B) S3 Standard-IA
C) S3 Intelligent-Tiering
D) S3 One Zone-IA

---

**Question 24:**
An application uses Auto Scaling to add and remove EC2 instances based on load. Each instance must process data from the same shared dataset that changes frequently. Which storage solution works BEST?

A) Copy the dataset to each instance's EBS volume during bootstrap
B) Use Amazon EFS mounted on all instances
C) Use instance store volumes
D) Store the dataset on a single EBS volume with Multi-Attach

---

**Question 25:**
A company must ensure that once objects are written to S3, they cannot be deleted or overwritten by anyone, including the root account, for a retention period of three years. Which S3 feature should they use?

A) S3 Object Lock in Compliance mode
B) S3 Object Lock in Governance mode
C) S3 Versioning with MFA Delete
D) S3 Bucket Policy with explicit Deny

---

**Question 26:**
A company is running a legacy application on-premises that requires a block-storage iSCSI interface. They want to back up this storage to AWS without modifying the application. Which AWS service provides this capability?

A) AWS Storage Gateway - Volume Gateway
B) AWS Storage Gateway - File Gateway
C) AWS DataSync
D) Amazon EBS Direct APIs

---

**Question 27:**
Which of the following describes the durability design of Amazon S3 Standard?

A) Data is stored in a single Availability Zone with 99.99% durability
B) Data is redundantly stored across a minimum of three Availability Zones with 99.999999999% (11 9s) durability
C) Data is stored in two Availability Zones with 99.9% durability
D) Data is stored in a single data center with 99.99% durability

---

**Question 28:**
A company is deploying a three-tier web application. The web tier uses an Application Load Balancer, the application tier runs on EC2 instances in an Auto Scaling group, and the data tier uses Amazon RDS. Which AWS service distributes incoming web traffic across the application tier?

A) Amazon Route 53
B) Application Load Balancer (ALB)
C) Amazon CloudFront
D) AWS Global Accelerator

---

**Question 29:**
A developer needs to run a stateless containerized application on AWS with minimal management overhead. The application handles variable traffic with periods of zero usage. Which compute service is MOST cost-effective?

A) Amazon EC2 with Auto Scaling
B) AWS Lambda
C) AWS Fargate
D) Amazon ECS on EC2

---

**Question 30:**
A solutions architect is configuring an S3 bucket that will receive millions of PUT requests per day. The objects have keys prefixed with date timestamps (e.g., 2024/01/15/file001.json). Which concern should the architect be aware of?

A) S3 will throttle requests based on the prefix pattern, causing performance issues
B) S3 automatically distributes requests across partitions, so no special key design is needed
C) The bucket must have Transfer Acceleration enabled
D) Objects with similar prefixes must be stored in different buckets

---

**Question 31:**
A company wants to enforce MFA for any attempt to delete objects in a critical S3 bucket. Which feature should they enable?

A) S3 Object Lock
B) S3 Versioning with MFA Delete
C) S3 Bucket Policy with MFA condition
D) S3 Access Points

---

**Question 32:**
A company is running a web application using EC2 instances behind an ALB. They need to store session data that persists if an instance fails. Which is the BEST approach?

A) Store session data on the instance's EBS volume
B) Store session data in Amazon ElastiCache
C) Store session data on the instance's instance store
D) Store session data in local files on the EC2 instance

---

**Question 33:**
A solutions architect needs to create a centralized backup solution for resources across multiple AWS accounts and Regions, including EBS volumes, RDS databases, and EFS file systems. Which service should they use?

A) Custom scripts using AWS CLI
B) AWS Backup
C) Amazon S3 Cross-Region Replication
D) AWS CloudFormation

---

**Question 34:**
An organization is setting up IAM for a new AWS account. They want to ensure that all API calls are logged and auditable. Which service should they enable?

A) Amazon CloudWatch Logs
B) AWS CloudTrail
C) AWS Config
D) Amazon GuardDuty

---

**Question 35:**
A company has 500 TB of data on-premises that needs to be migrated to Amazon S3. Their internet bandwidth is limited to 100 Mbps and they have a 6-month deadline. Which migration approach should they use?

A) AWS Snowmobile
B) AWS Snowball Edge Storage Optimized devices (multiple shipments)
C) AWS Direct Connect followed by DataSync
D) S3 multipart upload over the internet

---

**Question 36:**
A solutions architect is designing a storage architecture for a machine learning training workload. The workload needs to read large datasets from S3 at high throughput. Which storage solution provides the BEST performance?

A) Copy data from S3 to EBS volumes before training
B) Use Amazon FSx for Lustre linked to the S3 bucket
C) Use S3 Transfer Acceleration
D) Mount S3 as a FUSE file system on EC2

---

**Question 37:**
Which of the following are characteristics of Amazon EBS? (Select TWO)

A) Data persists independently of the life of the instance
B) Data is automatically replicated across multiple Availability Zones
C) Volumes can only be attached to one EC2 instance at a time (except io1/io2 Multi-Attach)
D) Provides object-level storage
E) Automatically scales storage capacity

---

**Question 38:**
A financial institution must encrypt all S3 objects using keys that are rotated annually and where key usage is tracked in AWS CloudTrail. Which encryption approach meets all requirements?

A) SSE-S3
B) SSE-KMS with a customer managed key
C) SSE-C
D) Client-side encryption

---

**Question 39:**
A company runs a critical production workload on EC2 instances. The instances use instance store volumes for temporary processing. After a stop-start cycle of an instance, engineers notice the data is gone. What explains this?

A) The instance store was not properly formatted
B) Instance store data is ephemeral and does not persist through instance stop/start cycles
C) The IAM role did not have permissions to retain the data
D) The security group blocked access to the volume

---

**Question 40:**
A solutions architect needs to host a static website on AWS. The website must be served over HTTPS with a custom domain name. Which combination of services should they use? (Select TWO)

A) Amazon S3 for static website hosting
B) Amazon EC2 to serve static files
C) Amazon CloudFront with an SSL/TLS certificate from ACM
D) AWS Elastic Beanstalk
E) Amazon RDS for content storage

---

**Question 41:**
An organization uses AWS Organizations to manage 50 AWS accounts. They want to enforce that no S3 bucket across any account can have public access enabled. Which approach is MOST effective?

A) Create IAM policies in each account to deny public access
B) Use a Service Control Policy (SCP) to restrict S3 public access actions
C) Enable S3 Block Public Access on each bucket manually
D) Use AWS Config rules to detect and notify

---

**Question 42:**
A company has an application running on EC2 that generates reports nightly and stores them on an EBS volume. The reports must be available in another Region for disaster recovery within 24 hours. Which approach is MOST cost-effective?

A) Use EBS snapshots with cross-Region copy on a daily schedule
B) Run a duplicate EC2 instance in the secondary Region continuously
C) Use S3 Cross-Region Replication
D) Set up an EBS Multi-Attach across Regions

---

**Question 43:**
A solutions architect is choosing an EBS volume type for a boot volume of a general-purpose web server. The workload requires 3,000 IOPS on average. Which volume type is the MOST cost-effective choice?

A) gp3
B) gp2
C) io2
D) st1

---

**Question 44:**
A company wants to set up an IAM role that allows EC2 instances to read objects from an S3 bucket. Which components are needed? (Select TWO)

A) An IAM policy granting s3:GetObject permissions on the bucket
B) An IAM user with access keys stored on the EC2 instance
C) An instance profile associated with the IAM role
D) A bucket ACL allowing the EC2 instance's IP address
E) An S3 VPC endpoint

---

**Question 45:**
A startup wants to run a containerized microservices application on AWS. They want to avoid managing the underlying infrastructure. Which service should they use?

A) Amazon ECS on EC2 instances
B) AWS Fargate
C) Amazon EC2 with Docker installed
D) AWS Elastic Beanstalk

---

**Question 46:**
A retail company stores customer transaction data in S3. They need to query this data using standard SQL without provisioning any servers. Which service should they use?

A) Amazon RDS
B) Amazon Athena
C) Amazon EMR
D) Amazon Redshift

---

**Question 47:**
A company is implementing S3 lifecycle policies. They want objects to transition from S3 Standard to S3 Glacier Flexible Retrieval after 90 days, and then be deleted after 365 days. Which constraint must they be aware of?

A) Objects must be at least 128 KB to transition to Glacier
B) The minimum storage duration for S3 Standard is 30 days
C) Objects in Glacier cannot be deleted before the minimum storage duration of 90 days
D) Lifecycle policies cannot combine transition and expiration actions

---

**Question 48:**
A company wants to deploy an application across two AWS Regions for high availability. They need DNS-based failover between the Regions. Which AWS service should they use?

A) Amazon CloudFront
B) Amazon Route 53 with failover routing
C) AWS Global Accelerator
D) Elastic Load Balancing

---

**Question 49:**
A company is using AWS Lambda functions triggered by S3 event notifications whenever a new file is uploaded. The Lambda function processes the file and stores results in DynamoDB. Which is a key consideration for this architecture?

A) Lambda functions can run for a maximum of 15 minutes per invocation
B) Lambda functions require a dedicated VPC to access S3
C) S3 event notifications can only trigger one Lambda function per bucket
D) Lambda functions cannot write to DynamoDB directly

---

**Question 50:**
A solutions architect needs to grant cross-account access to an S3 bucket. The data owner wants to maintain control over the objects. Which approach is MOST appropriate?

A) Make the bucket public with IP-based restrictions
B) Use an S3 bucket policy granting access to the other account's IAM principal
C) Create IAM users in the source account for the other team
D) Copy the data to the other account's S3 bucket

---

**Question 51:**
A company has an on-premises Windows file server that uses SMB protocol. They want to migrate the file shares to AWS while maintaining SMB compatibility. Which storage service should they use?

A) Amazon EFS
B) Amazon FSx for Windows File Server
C) Amazon S3 with File Gateway
D) Amazon EBS

---

**Question 52:**
A solutions architect is tasked with optimizing costs for a workload that uses gp2 EBS volumes. The current volumes are 500 GB each but only use about 4,000 IOPS. Which optimization should they consider?

A) Switch to io2 volumes for better cost per IOPS
B) Switch to gp3 volumes and provision only the needed IOPS
C) Switch to st1 volumes for cost savings
D) Increase the gp2 volume size to get more baseline IOPS

---

**Question 53:**
A company deploys a multi-tier application using EC2 instances in public and private subnets. The web tier in the public subnet needs to communicate with the application tier in the private subnet. Which networking component enables this communication?

A) Internet Gateway
B) NAT Gateway
C) Route tables within the VPC
D) VPC Peering

---

**Question 54:**
An architect is designing a disaster recovery solution with an RPO (Recovery Point Objective) of 1 hour and RTO (Recovery Time Objective) of 4 hours. The application uses EC2 instances and EBS volumes. Which approach BEST meets these requirements?

A) Pilot light with hourly EBS snapshot replication to a secondary Region
B) Multi-site active-active deployment
C) Backup and restore with daily EBS snapshots
D) Warm standby with continuous data replication

---

**Question 55:**
A company is evaluating Reserved Instances versus On-Demand Instances for a workload that runs 24/7 for three years. Which pricing model provides the MOST savings?

A) On-Demand Instances
B) 1-year Standard Reserved Instances with no upfront payment
C) 3-year Standard Reserved Instances with all upfront payment
D) Spot Instances

---

**Question 56:**
A solutions architect is reviewing an S3 bucket that has both versioning enabled and a lifecycle policy to transition objects to S3 Glacier after 60 days. What happens to previous versions of objects?

A) Previous versions are automatically deleted when a new version is created
B) Previous versions follow the same lifecycle policy as current versions unless a separate rule is configured for noncurrent versions
C) Previous versions are always kept in S3 Standard
D) Versioning is disabled when lifecycle policies are applied

---

**Question 57:**
A data analytics company needs to provide different teams with isolated access to specific prefixes within a shared S3 bucket. Which feature simplifies this access management?

A) S3 Bucket ACLs
B) S3 Access Points
C) S3 Object Lock
D) S3 Inventory

---

**Question 58:**
A company runs a relational database on an EC2 instance using a 1 TB gp3 EBS volume. They discover that during month-end processing, the database experiences high latency due to I/O bottlenecks. Which solution addresses this without migrating the database?

A) Add additional gp3 volumes in a RAID 0 configuration
B) Enable EBS volume encryption
C) Switch to an io2 volume with provisioned IOPS matching the peak workload
D) Increase the instance type to one with more CPU

---

**Question 59:**
Which of the following are benefits of deploying resources across multiple Availability Zones? (Select TWO)

A) Reduced data transfer costs between AZs
B) High availability and fault tolerance
C) Protection against a single data center failure
D) Guaranteed zero downtime during AWS Region-level outages
E) Lower latency compared to single-AZ deployments

---

**Question 60:**
A company needs to store 100 TB of archived data that may be accessed once or twice per year. Retrieval time of 12 hours is acceptable. Which S3 storage class is MOST cost-effective?

A) S3 Standard
B) S3 Glacier Flexible Retrieval
C) S3 Glacier Deep Archive
D) S3 Standard-IA

---

**Question 61:**
A company uses AWS CloudFormation to deploy infrastructure. They want to ensure that any changes to deployed resources are detected. Which AWS service provides this capability?

A) AWS Config
B) AWS CloudTrail
C) Amazon CloudWatch
D) AWS Trusted Advisor

---

**Question 62:**
A solutions architect is designing a solution that requires an EBS volume to be attached to multiple EC2 instances simultaneously in the same Availability Zone. Which EBS volume type supports this?

A) gp3
B) st1
C) io2 with Multi-Attach enabled
D) gp2

---

**Question 63:**
A company stores sensitive customer data in S3. They want to ensure all access to the bucket is logged, including which IAM principal accessed which objects and when. Which feature should they enable?

A) S3 server access logging
B) S3 versioning
C) S3 Object Lock
D) S3 Transfer Acceleration

---

**Question 64:**
A solutions architect is building a serverless image processing pipeline. When images are uploaded to an S3 bucket, a Lambda function resizes them and stores the results in another S3 bucket. They need to monitor the number of failed Lambda invocations. Which service should they use?

A) AWS CloudTrail
B) Amazon CloudWatch Metrics
C) AWS X-Ray
D) Amazon S3 Analytics

---

**Question 65:**
A media company needs to transfer tape backups to AWS. They want to maintain their existing tape-based backup workflow while storing data in S3 and Glacier. Which AWS service should they use?

A) AWS Storage Gateway - File Gateway
B) AWS Storage Gateway - Tape Gateway
C) AWS Snowball Edge
D) AWS DataSync

---

## Answer Key

**Question 1 - D**
SSE-C (Server-Side Encryption with Customer-Provided Keys) allows the customer to manage and provide their own encryption keys. The customer sends the key with each request, and AWS uses it to encrypt/decrypt but never stores the key.

**Question 2 - A**
S3 Standard for frequent access during the first 30 days, then S3 Standard-IA for infrequent access up to one year, then S3 Glacier Deep Archive for long-term retention provides the most cost-effective lifecycle. One Zone-IA (option C) lacks the multi-AZ resilience needed for compliance documents.

**Question 3 - C**
Under the Shared Responsibility Model, the customer is responsible for configuring access controls such as bucket policies, IAM policies, and ACLs for S3. AWS manages the physical infrastructure and service software.

**Question 4 - B**
Amazon EFS provides a fully managed NFS file system that can be mounted on multiple EC2 instances simultaneously, supporting concurrent read/write access across instances.

**Question 5 - B**
Provisioned IOPS SSD (io2 Block Express) supports up to 256,000 IOPS and provides consistent sub-millisecond latency, making it ideal for demanding database workloads requiring 50,000 IOPS.

**Question 6 - C**
At 500 Mbps, transferring 80 TB would take approximately 15 days, exceeding the one-week deadline. AWS Snowball Edge Storage Optimized (80 TB capacity) allows physical data transfer, which can be completed within one week including shipping time.

**Question 7 - B**
Amazon EFS provides a shared file system that can be mounted by multiple EC2 instances in an Auto Scaling group, with low latency and automatic scaling. It is ideal for small, frequently updated shared configuration files.

**Question 8 - C**
"Automatically recover from failure" is a design principle of the Reliability pillar. It involves monitoring systems and automatically initiating recovery when thresholds are breached.

**Question 9 - A, C**
Cross-Region Replication requires versioning to be enabled on both source and destination buckets and an IAM role with the necessary permissions to perform the replication. Cross-account replication is supported, and buckets can use different storage classes.

**Question 10 - B**
S3 Versioning preserves every version of every object, including deleted objects (via delete markers). This allows recovery of deleted objects within the versioning history.

**Question 11 - B**
In IAM policy evaluation, an explicit Deny always takes precedence over any Allow. The Deny on s3:DeleteObject prevents deletion regardless of any other Allow statements.

**Question 12 - B**
Sending logs to S3 (via CloudWatch agent) and then transitioning to Glacier after 90 days provides durable, cost-effective long-term storage. S3 provides 11 9s of durability, and Glacier significantly reduces costs for archival data.

**Question 13 - B**
Amazon FSx for Lustre is a high-performance file system designed for HPC workloads, providing sub-millisecond latencies and throughput of hundreds of GB/s.

**Question 14 - A**
AWS Storage Gateway File Gateway provides an NFS/SMB interface on-premises and stores files as objects in S3, with a local cache for frequently accessed data.

**Question 15 - A**
S3 Cross-Region Replication automatically copies objects to a bucket in another Region, providing availability even if the primary Region fails. Combined with Route 53 failover, this provides a complete solution.

**Question 16 - A, C**
S3 Object Lock prevents object deletion or overwriting for a specified retention period. It is used for regulatory compliance (A) and meets SEC Rule 17a-4(f) requirements for immutable storage (C).

**Question 17 - C**
Throughput Optimized HDD (st1) is designed for frequently accessed, throughput-intensive workloads with large sequential reads, providing high throughput at lower cost than SSD options.

**Question 18 - A**
S3 Access Points can be configured with VPC-only access, restricting access to the bucket to only traffic originating from a specific VPC. This simplifies bucket policy management for VPC-restricted access.

**Question 19 - B**
Presigned URLs provide time-limited access to specific S3 objects without requiring IAM credentials for the recipient. The URL creator must have permissions to the object.

**Question 20 - A**
EBS snapshots are incremental, point-in-time backups stored in S3. They can be copied to another Region for disaster recovery, providing an efficient and cost-effective approach.

**Question 21 - B**
Amazon EBS provides dedicated block storage for individual EC2 instances with high performance. Each instance gets its own EBS volume, which is the standard approach for instance-specific block storage.

**Question 22 - B**
The principle of least privilege dictates starting with zero permissions and granting only the specific permissions needed for each role or user. This minimizes the attack surface.

**Question 23 - C**
S3 Intelligent-Tiering automatically moves objects between access tiers based on actual access patterns, making it ideal for data with unpredictable access patterns without retrieval fees.

**Question 24 - B**
Amazon EFS provides a shared file system that can be mounted by all instances in an Auto Scaling group. Changes are immediately visible to all instances, making it ideal for frequently updated shared datasets.

**Question 25 - A**
S3 Object Lock in Compliance mode prevents any user, including the root account, from deleting or overwriting objects during the retention period. Governance mode allows users with special permissions to bypass the lock.

**Question 26 - A**
Storage Gateway Volume Gateway provides iSCSI block storage backed by S3, allowing on-premises applications to use cloud-backed storage without modification.

**Question 27 - B**
Amazon S3 Standard stores data across a minimum of three Availability Zones and provides 99.999999999% (11 9s) durability.

**Question 28 - B**
The Application Load Balancer distributes incoming HTTP/HTTPS traffic across targets (EC2 instances) in the application tier, operating at Layer 7.

**Question 29 - C**
AWS Fargate is a serverless compute engine for containers that handles infrastructure management. For variable traffic with zero-usage periods, Fargate charges only for resources used, unlike EC2-based solutions. Lambda has a 15-minute timeout, which may not suit all containerized apps.

**Question 30 - B**
As of the S3 performance improvements, S3 automatically distributes requests across partitions. There is no longer a need to randomize key prefixes for performance optimization.

**Question 31 - B**
S3 Versioning with MFA Delete requires MFA authentication to permanently delete object versions, adding an extra layer of protection against accidental or malicious deletion.

**Question 32 - B**
Amazon ElastiCache provides an in-memory data store ideal for session management. Session data persists even if individual EC2 instances fail, and it provides low-latency access.

**Question 33 - B**
AWS Backup provides a centralized, policy-based solution for backing up AWS resources across multiple accounts and Regions, supporting EBS, RDS, EFS, and many other services.

**Question 34 - B**
AWS CloudTrail records API calls made in the AWS account, providing an audit trail of all actions taken by users, roles, and services.

**Question 35 - B**
For 500 TB over limited bandwidth, multiple Snowball Edge devices are appropriate. Each device holds up to 80 TB and can be shipped in parallel. Snowmobile is for exabyte-scale migrations. At 100 Mbps, internet transfer would take over a year.

**Question 36 - B**
Amazon FSx for Lustre can be linked to an S3 bucket, providing a high-performance file system that transparently presents S3 data. It is optimized for machine learning workloads requiring high throughput.

**Question 37 - A, C**
EBS data persists independently of the EC2 instance lifecycle (A), and standard EBS volumes can only be attached to one instance at a time, with io1/io2 Multi-Attach being the exception (C). EBS data is replicated within a single AZ, not across multiple AZs.

**Question 38 - B**
SSE-KMS with a customer managed key allows annual key rotation (can be configured in KMS), and all key usage is automatically logged in AWS CloudTrail. SSE-C does not log key usage in CloudTrail, and SSE-S3 does not allow custom rotation policies.

**Question 39 - B**
Instance store volumes are ephemeral storage physically attached to the host machine. Data on instance store is lost when the instance is stopped, terminated, or the underlying hardware fails.

**Question 40 - A, C**
S3 provides cost-effective static website hosting, and CloudFront with an ACM certificate enables HTTPS delivery with a custom domain name.

**Question 41 - B**
Service Control Policies (SCPs) in AWS Organizations provide organization-wide guardrails that apply to all accounts, ensuring no account can enable S3 public access regardless of individual IAM permissions.

**Question 42 - A**
Automated EBS snapshots with cross-Region copy on a daily schedule meets the 24-hour requirement at minimal cost. Snapshots are incremental, and cross-Region copy ensures DR availability.

**Question 43 - A**
gp3 volumes provide a baseline of 3,000 IOPS at a lower cost than gp2 (which requires a 1 TB volume to get 3,000 IOPS baseline). gp3 decouples IOPS from volume size, making it more cost-effective.

**Question 44 - A, C**
An IAM policy granting s3:GetObject permissions defines what the role can do, and an instance profile is required to associate the IAM role with EC2 instances. Access keys should never be stored on EC2 instances.

**Question 45 - B**
AWS Fargate is a serverless compute engine for containers, eliminating the need to manage EC2 instances. It handles infrastructure provisioning, scaling, and management.

**Question 46 - B**
Amazon Athena is a serverless interactive query service that allows querying data directly in S3 using standard SQL without provisioning any infrastructure.

**Question 47 - C**
S3 Glacier Flexible Retrieval has a minimum storage duration of 90 days. Objects deleted before 90 days are still charged for the full 90-day period. This is important when combining transition and expiration rules.

**Question 48 - B**
Amazon Route 53 failover routing policy directs traffic to a secondary Region when the primary becomes unhealthy, based on health checks.

**Question 49 - A**
Lambda functions have a maximum execution timeout of 15 minutes. This is a key constraint when designing processing pipelines triggered by S3 events, as large files may require different processing approaches.

**Question 50 - B**
An S3 bucket policy granting access to the other account's IAM principal allows cross-account access while the bucket owner retains control. This is the recommended approach for cross-account S3 access.

**Question 51 - B**
Amazon FSx for Windows File Server provides a fully managed Windows-native file system with SMB protocol support, Active Directory integration, and DFS namespaces.

**Question 52 - B**
gp3 volumes allow provisioning IOPS independently of volume size. Switching from gp2 (where 500 GB provides only 1,500 baseline IOPS) to gp3 (baseline 3,000 IOPS, can provision up to 16,000) is more cost-effective for this workload.

**Question 53 - C**
Route tables within the VPC control traffic routing between subnets. Communication between public and private subnets within the same VPC is handled by the VPC's local route in the route tables.

**Question 54 - A**
Pilot light with hourly EBS snapshot replication meets the 1-hour RPO (point-in-time snapshots every hour) and can be scaled up within the 4-hour RTO. Multi-site is more expensive than needed, and backup/restore with daily snapshots does not meet the 1-hour RPO.

**Question 55 - C**
3-year Standard Reserved Instances with all upfront payment provide the highest discount (up to 72% compared to On-Demand), making them the most cost-effective for predictable, long-running workloads.

**Question 56 - B**
Lifecycle policies apply to current versions by default. To manage noncurrent versions (previous versions), a separate lifecycle rule targeting noncurrent versions must be configured.

**Question 57 - B**
S3 Access Points provide named network endpoints with distinct permissions policies, allowing different teams to have isolated access to specific prefixes within a shared bucket.

**Question 58 - C**
Switching to an io2 volume with provisioned IOPS allows the architect to specify the exact IOPS needed for peak workloads, eliminating I/O bottlenecks without changing the instance type or adding complexity.

**Question 59 - B, C**
Multi-AZ deployments provide high availability and fault tolerance (B) and protect against the failure of a single data center or Availability Zone (C). Data transfer between AZs incurs costs, and Region-level outages affect all AZs.

**Question 60 - C**
S3 Glacier Deep Archive is the lowest-cost S3 storage class, designed for data that is accessed once or twice per year with a retrieval time of up to 12 hours.

**Question 61 - A**
AWS Config records and evaluates resource configurations. It can detect drift from desired configurations, including changes made outside of CloudFormation.

**Question 62 - C**
EBS io2 volumes with Multi-Attach enabled allow a single volume to be attached to up to 16 Nitro-based EC2 instances in the same Availability Zone simultaneously.

**Question 63 - A**
S3 server access logging captures detailed records of requests made to an S3 bucket, including the requester, bucket name, request time, request action, response status, and error codes.

**Question 64 - B**
Amazon CloudWatch Metrics captures Lambda function metrics including invocation count, duration, errors, and throttles. CloudWatch alarms can be set on the error metric to monitor failed invocations.

**Question 65 - B**
AWS Storage Gateway Tape Gateway provides a virtual tape library (VTL) interface compatible with existing tape-based backup workflows. Virtual tapes are stored in S3 and archived to Glacier.
