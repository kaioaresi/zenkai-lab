# Module 05 - End-of-Module Exam Simulation (SAA-C03)

## Cumulative Practice Exam - Modules 01 to 05

**Time Allowed:** 130 minutes
**Number of Questions:** 65
**Passing Score:** 720 out of 1000
**Question Format:** Multiple choice and multiple response

**Coverage:** This exam covers all topics from Modules 01 through 05.

**Instructions:**
- Read each question carefully before selecting your answer
- Some questions ask you to select TWO or THREE correct answers
- There is no penalty for guessing — answer every question
- After completing, check your answers against the Answer Key at the end
- Aim to complete within 130 minutes to simulate real conditions

---

## Questions

**Question 1:**
A company is deploying a new application that requires a relational database with automatic failover capability. The database must support MySQL compatibility and provide up to 5x better performance than standard MySQL. Which AWS database service should the solutions architect recommend?

A) Amazon RDS for MySQL with Multi-AZ
B) Amazon Aurora MySQL
C) Amazon DynamoDB
D) Amazon RDS for MySQL with Read Replicas

---

**Question 2:**
A social media application stores user profiles and needs single-digit millisecond read performance for millions of requests per second. The data model is key-value based with predictable access patterns. Which database service is MOST appropriate?

A) Amazon RDS for PostgreSQL
B) Amazon Aurora
C) Amazon DynamoDB
D) Amazon Redshift

---

**Question 3:**
A company has an Amazon RDS for PostgreSQL database in a single Availability Zone. The CTO wants to improve availability without changing the application connection strings. Which approach should the solutions architect recommend?

A) Create a Read Replica in another AZ
B) Enable Multi-AZ deployment
C) Take automated snapshots more frequently
D) Deploy a second RDS instance and use Route 53

---

**Question 4:**
A gaming company uses DynamoDB to store player session data. They need to query the table by both the primary key (PlayerID) and an alternate key pattern (GameID + Score). The query on GameID + Score needs to access all items in the table regardless of the partition key. Which DynamoDB feature should they use?

A) Local Secondary Index (LSI)
B) Global Secondary Index (GSI)
C) DynamoDB Streams
D) DynamoDB Accelerator (DAX)

---

**Question 5:**
A company needs to cache frequently accessed database query results to reduce load on their RDS instance. The caching solution must support complex data structures like sorted sets and pub/sub messaging. Which service should they use?

A) Amazon ElastiCache for Memcached
B) Amazon ElastiCache for Redis
C) Amazon DynamoDB DAX
D) Amazon CloudFront

---

**Question 6:**
A data warehouse team needs to analyze petabytes of structured data using complex SQL queries with joins across multiple large tables. The queries run periodically for business intelligence reporting. Which AWS service is BEST suited?

A) Amazon RDS for PostgreSQL
B) Amazon DynamoDB
C) Amazon Redshift
D) Amazon Athena

---

**Question 7:**
An e-commerce application uses Amazon Aurora MySQL as its primary database. During peak sales events, the read workload increases 10x while write workload remains constant. Which approach scales reads MOST effectively?

A) Enable Aurora Multi-AZ
B) Add Aurora Read Replicas with Aurora Auto Scaling
C) Upgrade the Aurora writer instance to a larger instance class
D) Switch to DynamoDB for the peak period

---

**Question 8:**
A company wants to migrate their on-premises MongoDB database to AWS with minimal code changes. Which AWS database service provides MongoDB compatibility?

A) Amazon RDS for MongoDB
B) Amazon DocumentDB (with MongoDB compatibility)
C) Amazon DynamoDB
D) Amazon Neptune

---

**Question 9:**
According to the AWS Shared Responsibility Model, which of the following is AWS's responsibility when using Amazon RDS?

A) Managing database user accounts and permissions
B) Patching the underlying operating system of the RDS instance
C) Encrypting data at rest in the database
D) Optimizing SQL queries for performance

---

**Question 10:**
A company has an application that reads the same DynamoDB items repeatedly within short time intervals. The read latency is currently around 5 milliseconds, but the application requires microsecond latency. Which solution addresses this requirement?

A) Increase the provisioned read capacity units
B) Enable DynamoDB Streams
C) Use DynamoDB Accelerator (DAX)
D) Add a Global Secondary Index

---

**Question 11:**
A solutions architect needs to design a database solution for a graph-based social network application that traverses relationships between users, posts, and interests. Which AWS database service is purpose-built for this use case?

A) Amazon RDS for PostgreSQL
B) Amazon DynamoDB
C) Amazon Neptune
D) Amazon DocumentDB

---

**Question 12:**
A company uses Amazon RDS for MySQL and needs to create a disaster recovery solution in another Region. They want the secondary copy to also serve read traffic to users in that Region. Which feature should they use?

A) Multi-AZ deployment
B) Cross-Region Read Replica
C) RDS automated backups with cross-Region copy
D) AWS Database Migration Service (DMS) for continuous replication

---

**Question 13:**
A financial application running on EC2 instances uses an RDS database. The security team requires that all data in the database is encrypted at rest using a customer managed key. The database is already running with data. What should the solutions architect do?

A) Enable encryption on the existing RDS instance
B) Create an encrypted snapshot of the database, then restore a new encrypted instance from the snapshot
C) Create an encrypted Read Replica, then promote it to a standalone instance
D) Modify the RDS instance to add encryption

---

**Question 14:**
A company is designing a DynamoDB table for an IoT application that records sensor readings. The table needs to be queried by SensorID (partition key) and Timestamp (sort key). They also need to query readings by Timestamp alone across all sensors. Which indexing strategy should they use?

A) Create a Local Secondary Index with Timestamp as the partition key
B) Create a Global Secondary Index with Timestamp as the partition key
C) Create a composite primary key with Timestamp as the partition key
D) Use DynamoDB Scan operations with a filter expression

---

**Question 15:**
A company stores time-series data from manufacturing equipment sensors. They need to query this data with SQL-compatible syntax, and the data must automatically be managed across storage tiers based on age. Which AWS database service is MOST appropriate?

A) Amazon DynamoDB
B) Amazon Timestream
C) Amazon RDS for PostgreSQL with partitioning
D) Amazon Redshift

---

**Question 16:**
An application uses DynamoDB with provisioned capacity mode. During unexpected traffic spikes, the application receives ProvisionedThroughputExceededException errors. Which TWO actions can help address this issue? (Select TWO)

A) Enable DynamoDB Auto Scaling
B) Switch to on-demand capacity mode
C) Add a Local Secondary Index
D) Reduce the item size
E) Enable DynamoDB Streams

---

**Question 17:**
A company runs a critical production database on Amazon Aurora PostgreSQL. They need to ensure the database can survive the loss of an entire AWS Region. Which Aurora feature provides this capability?

A) Aurora Multi-AZ
B) Aurora Global Database
C) Aurora Read Replicas
D) Aurora Serverless

---

**Question 18:**
A solutions architect is choosing between ElastiCache for Redis and ElastiCache for Memcached. The application requires multi-AZ failover, data persistence, and support for complex data types like lists and sets. Which option should they choose?

A) ElastiCache for Memcached because it supports multi-threading
B) ElastiCache for Redis because it supports persistence, replication, and complex data types
C) Either option since both support all these features
D) Neither option; they should use DynamoDB instead

---

**Question 19:**
A company has a DynamoDB table that stores order data. They need to trigger a Lambda function whenever a new order is inserted or an existing order is updated. Which DynamoDB feature enables this?

A) DynamoDB DAX
B) DynamoDB Global Tables
C) DynamoDB Streams
D) DynamoDB Time to Live (TTL)

---

**Question 20:**
A startup needs a fully managed relational database for their web application. They expect unpredictable workload patterns with periods of heavy traffic followed by long idle periods. They want to minimize costs during idle times. Which database solution is MOST appropriate?

A) Amazon RDS for MySQL with a small instance size
B) Amazon Aurora Serverless
C) Amazon DynamoDB with on-demand capacity
D) Amazon RDS with Reserved Instances

---

**Question 21:**
A company stores sensitive customer data in S3. They need to ensure all objects are encrypted at rest and that the encryption keys are automatically rotated every year. Which encryption method meets these requirements with the LEAST operational overhead?

A) SSE-S3
B) SSE-KMS with AWS managed keys
C) SSE-KMS with customer managed keys and automatic rotation enabled
D) SSE-C with manual key rotation

---

**Question 22:**
A solutions architect is designing a backup strategy for an Amazon RDS database. The company requires point-in-time recovery capability and automated backups retained for 30 days. Which RDS feature provides this?

A) Manual DB snapshots
B) Automated backups with custom retention period
C) Read Replicas
D) Multi-AZ deployment

---

**Question 23:**
A web application uses Auto Scaling with EC2 instances. The application stores user session data on each instance's local storage. Users report being logged out randomly. What is the MOST likely cause and solution?

A) The Auto Scaling group is terminating instances; store sessions in ElastiCache
B) The security groups are blocking session traffic; update inbound rules
C) EBS volumes are detaching; use instance store instead
D) The ALB is misconfigured; enable session affinity

---

**Question 24:**
A company wants to migrate their on-premises Oracle database to AWS. They want to reduce licensing costs and are willing to refactor the application to use an open-source database engine. Which combination provides the BEST approach? (Select TWO)

A) Use AWS Database Migration Service (DMS) for the migration
B) Use AWS Schema Conversion Tool (SCT) to convert the schema
C) Deploy Amazon RDS for Oracle on AWS
D) Migrate directly using pg_dump
E) Use Amazon Redshift as the target database

---

**Question 25:**
A company uses IAM roles for their EC2 instances to access AWS services. They want to allow instances in the application tier to read from a DynamoDB table but not write to it. Which IAM policy action should they allow?

A) dynamodb:*
B) dynamodb:GetItem, dynamodb:Query, dynamodb:Scan
C) dynamodb:PutItem, dynamodb:UpdateItem
D) dynamodb:FullAccess

---

**Question 26:**
A solutions architect is designing a read-heavy application that uses Amazon RDS for MySQL. The application experiences 90% reads and 10% writes. The single RDS instance cannot handle the read load. What should they do?

A) Enable Multi-AZ to distribute reads
B) Create Read Replicas and point read traffic to the replica endpoints
C) Increase the RDS instance size
D) Switch to DynamoDB

---

**Question 27:**
A company runs a web application on EC2 instances behind an Application Load Balancer. The application needs to store files uploaded by users. Which storage solution allows all EC2 instances to access the uploaded files?

A) Instance store volumes
B) EBS volumes attached to each instance
C) Amazon EFS mounted on all instances
D) Local SSDs on the EC2 instances

---

**Question 28:**
A company is evaluating DynamoDB for a new application. They estimate consistent traffic of 10,000 reads per second and 2,000 writes per second. They want predictable pricing. Which capacity mode should they choose?

A) On-demand capacity mode
B) Provisioned capacity mode with Auto Scaling
C) Provisioned capacity mode without Auto Scaling
D) Reserved capacity mode

---

**Question 29:**
A healthcare company stores patient records in Amazon RDS and must comply with data retention requirements. They need to keep database backups for 7 years. The automated backup retention period maximum is 35 days. How should they handle long-term retention?

A) Increase the automated backup retention period to 7 years
B) Create manual RDS snapshots and retain them
C) Export data to S3 and use lifecycle policies for long-term retention
D) Use AWS Backup with a 7-year retention policy

---

**Question 30:**
A company needs to deploy an application across multiple AWS Regions for low-latency access. The application uses DynamoDB and requires read and write capability in all Regions. Which feature should they use?

A) DynamoDB Streams with Lambda replication
B) DynamoDB Global Tables
C) DynamoDB Cross-Region Read Replicas
D) DynamoDB DAX in each Region

---

**Question 31:**
A company has an S3 bucket containing log files. They want objects older than 90 days to automatically move to S3 Glacier Flexible Retrieval and objects older than 365 days to be permanently deleted. Which feature should they configure?

A) S3 Replication rules
B) S3 Lifecycle policies
C) S3 Intelligent-Tiering
D) S3 Object Lock

---

**Question 32:**
A solutions architect is deploying an application that requires a shared Windows file system accessible from multiple EC2 instances running Windows Server. The file system must support Active Directory integration. Which service should they use?

A) Amazon EFS
B) Amazon FSx for Windows File Server
C) Amazon S3 with Storage Gateway
D) Amazon EBS with Multi-Attach

---

**Question 33:**
A company is using AWS CloudTrail to log API calls. They want to be alerted within minutes when any IAM policy change occurs. Which approach should they implement?

A) CloudTrail with S3 and a scheduled Lambda function to check logs
B) CloudTrail integrated with CloudWatch Logs and a metric filter with an alarm
C) AWS Config rules that evaluate IAM policy changes
D) Amazon GuardDuty for IAM monitoring

---

**Question 34:**
A company is deploying a three-tier web application. The web servers need to be in a public subnet, and the database servers need to be in a private subnet. The database servers need to download software updates from the internet. Which component allows the database servers to access the internet without being directly accessible from the internet?

A) Internet Gateway
B) NAT Gateway
C) VPC Endpoint
D) Bastion Host

---

**Question 35:**
A solutions architect needs to choose a database for a reporting application that performs complex analytical queries on 10 TB of data. The queries involve joins across multiple tables and aggregate functions. Which database is MOST appropriate?

A) Amazon DynamoDB
B) Amazon Aurora MySQL
C) Amazon Redshift
D) Amazon ElastiCache for Redis

---

**Question 36:**
A company is building a new microservices application. One microservice needs to store user preferences as JSON documents with flexible schemas. The documents are typically less than 10 KB and are read frequently but updated infrequently. Which database is MOST appropriate?

A) Amazon RDS for MySQL
B) Amazon DynamoDB
C) Amazon Redshift
D) Amazon Neptune

---

**Question 37:**
A solutions architect is configuring an Aurora MySQL cluster. They need to understand the storage architecture. Which statement about Aurora storage is correct?

A) Aurora stores data on EBS volumes attached to each instance
B) Aurora automatically replicates data six ways across three Availability Zones
C) Aurora stores data on instance store volumes for maximum performance
D) Aurora requires manual configuration of storage replication

---

**Question 38:**
A company has a DynamoDB table with a partition key of UserID. They notice that a small number of users generate a disproportionately large number of reads, causing hot partition issues. Which solution BEST addresses this?

A) Add a sort key to the table
B) Use DynamoDB DAX to cache hot items
C) Increase provisioned read capacity
D) Create a Global Secondary Index

---

**Question 39:**
An application requires an in-memory caching layer that supports multi-threaded performance and simple key-value caching. Data persistence is not required. Which caching service is MOST appropriate?

A) ElastiCache for Redis
B) ElastiCache for Memcached
C) DynamoDB DAX
D) Amazon CloudFront

---

**Question 40:**
A company is running an RDS for PostgreSQL instance in a single AZ. They enable Multi-AZ. What happens during the conversion process?

A) The database experiences extended downtime during the conversion
B) A synchronous standby replica is created in another AZ with a brief I/O suspension
C) A Read Replica is created that can serve read traffic
D) The database is moved to a different AZ

---

**Question 41:**
A company is designing a serverless API using API Gateway and Lambda. The Lambda function queries a DynamoDB table. The API receives bursty traffic with peaks of 5,000 concurrent requests. Which DynamoDB capacity mode handles this BEST without pre-planning?

A) Provisioned capacity with a fixed high value
B) Provisioned capacity with Auto Scaling
C) On-demand capacity mode
D) Reserved capacity

---

**Question 42:**
Which of the following are valid use cases for Amazon Redshift? (Select TWO)

A) Real-time transaction processing for an e-commerce application
B) Business intelligence dashboards with complex SQL queries
C) Data lake analytics on petabytes of historical sales data
D) Session management for a web application
E) Real-time gaming leaderboard with sub-millisecond latency

---

**Question 43:**
A company needs to store objects in S3 with a legal hold that prevents deletion until explicitly removed, regardless of retention periods. Which S3 feature should they use?

A) S3 Object Lock - Compliance mode
B) S3 Object Lock - Governance mode
C) S3 Object Lock - Legal Hold
D) S3 Versioning with MFA Delete

---

**Question 44:**
A solutions architect is designing a disaster recovery strategy for an application running on EC2 with an RDS MySQL database. The RPO is 5 minutes and the RTO is 1 hour. Which DR strategy BEST meets these requirements?

A) Backup and restore
B) Pilot light with cross-Region Read Replica
C) Warm standby
D) Multi-site active-active

---

**Question 45:**
A company wants to use IAM to enforce that all users in a development team can only launch EC2 instances of type t3.micro or smaller. Which IAM policy element should they use?

A) An Allow statement with a Resource condition
B) An Allow statement with a Condition key for ec2:InstanceType
C) A Deny statement for all EC2 actions
D) A separate IAM policy for each instance type

---

**Question 46:**
A company is running a batch processing application on Spot Instances. The application writes intermediate results to storage and resumes processing if interrupted. Which storage type is BEST for the intermediate results?

A) Instance store volumes
B) Amazon S3
C) Amazon EBS volumes
D) Amazon EFS

---

**Question 47:**
A company needs to replicate their DynamoDB table data in real-time to an Amazon OpenSearch cluster for full-text search capabilities. Which approach is MOST efficient?

A) Create a Lambda function that runs on a schedule to scan the DynamoDB table and update OpenSearch
B) Enable DynamoDB Streams and use a Lambda function to process changes and update OpenSearch
C) Use AWS DataSync to replicate data between DynamoDB and OpenSearch
D) Export DynamoDB data to S3 and import into OpenSearch periodically

---

**Question 48:**
A company is deploying a web application that must remain available even if an entire Availability Zone fails. The application uses an ALB and EC2 instances. What is the MINIMUM configuration for high availability?

A) One EC2 instance in one AZ behind the ALB
B) Two EC2 instances in the same AZ behind the ALB
C) At least one EC2 instance in each of two different AZs behind the ALB
D) Three EC2 instances in three different AZs behind the ALB

---

**Question 49:**
A company is using Amazon Aurora and wants to create a clone of their production database for testing without affecting production performance. Which Aurora feature should they use?

A) Aurora Read Replica
B) Aurora Cloning
C) Aurora Snapshot restore
D) Aurora Backtrack

---

**Question 50:**
A solutions architect needs to choose between Amazon RDS Multi-AZ and Read Replicas. Which statement is correct?

A) Multi-AZ provides both high availability and read scaling
B) Read Replicas provide automatic failover like Multi-AZ
C) Multi-AZ standby instances can serve read traffic
D) Read Replicas use asynchronous replication while Multi-AZ uses synchronous replication

---

**Question 51:**
A company is running a web application on EC2 instances in an Auto Scaling group. The group is configured with a minimum of 2 instances and a maximum of 10. During a sudden traffic spike, the application becomes slow before new instances are ready. Which feature helps address this?

A) Increase the maximum instance count to 20
B) Configure a scaling policy with a lower cooldown period
C) Use predictive scaling or pre-warm instances with scheduled scaling
D) Change to a larger instance type

---

**Question 52:**
A company needs to enforce that all EBS volumes attached to EC2 instances in their production account are encrypted. Which approach provides preventive enforcement?

A) Use AWS Config rules to detect unencrypted volumes
B) Enable EBS encryption by default in the AWS account settings
C) Create a CloudWatch alarm for unencrypted volumes
D) Use AWS Trusted Advisor to check for unencrypted volumes

---

**Question 53:**
A company is building a data pipeline. Raw data lands in an S3 bucket, needs to be transformed, and loaded into a Redshift data warehouse. Which AWS service orchestrates this ETL workflow?

A) Amazon Kinesis
B) AWS Glue
C) Amazon EMR
D) AWS Step Functions

---

**Question 54:**
A company has an RDS for MySQL database with a Read Replica. The primary database fails and automatic failover is not available because Multi-AZ is not enabled. What must the solutions architect do to recover?

A) Wait for AWS to automatically repair the primary instance
B) Manually promote the Read Replica to a standalone database and update the application connection string
C) The Read Replica automatically becomes the new primary
D) Restore from the most recent automated backup

---

**Question 55:**
A company is using S3 for data lake storage. They want to catalog the data and make it queryable by multiple analytics services including Athena, Redshift Spectrum, and EMR. Which service provides a centralized metadata catalog?

A) Amazon S3 Inventory
B) AWS Glue Data Catalog
C) Amazon DynamoDB
D) AWS Lake Formation

---

**Question 56:**
A company runs a globally distributed application and needs a database that supports multi-Region, multi-active writes with conflict resolution. Which database solution meets this requirement?

A) Amazon RDS with Cross-Region Read Replicas
B) Amazon Aurora Global Database
C) Amazon DynamoDB Global Tables
D) Amazon ElastiCache Global Datastore

---

**Question 57:**
Which pillar of the AWS Well-Architected Framework focuses on the ability to run and monitor systems to deliver business value and to continually improve supporting processes and procedures?

A) Security
B) Reliability
C) Operational Excellence
D) Cost Optimization

---

**Question 58:**
A solutions architect needs to design a database solution for a new application. The database must automatically scale storage capacity as data grows, support up to 128 TB of storage, and provide MySQL compatibility. Which solution BEST meets these requirements?

A) Amazon RDS for MySQL
B) Amazon Aurora MySQL
C) Amazon DynamoDB
D) Amazon Redshift

---

**Question 59:**
A company has an application that needs to read items from a DynamoDB table immediately after writing them. Which read consistency option should they use?

A) Eventually consistent reads
B) Strongly consistent reads
C) Transactional reads
D) DAX cached reads

---

**Question 60:**
A company needs to run complex queries on their RDS database for monthly reporting, but the queries impact production performance. Which approach resolves this without affecting production?

A) Schedule the queries during off-peak hours
B) Create a Read Replica and run reports against it
C) Increase the RDS instance size
D) Enable Multi-AZ and run queries on the standby

---

**Question 61:**
A solutions architect is designing the partition key for a DynamoDB table that stores customer orders. The table will have billions of items. Which partition key design provides the BEST performance?

A) Use OrderDate as the partition key
B) Use a sequential OrderID as the partition key
C) Use CustomerID as the partition key with OrderTimestamp as the sort key
D) Use a single static value as the partition key

---

**Question 62:**
A company stores files in S3 and needs to restrict access so that files can only be accessed from within their VPC. Which approach should they use?

A) S3 bucket policy with a VPC endpoint condition (aws:sourceVpce)
B) S3 Block Public Access
C) S3 ACLs restricting to the VPC CIDR range
D) IAM policies with IP address conditions

---

**Question 63:**
A company wants to implement a caching strategy for their RDS database using ElastiCache. They want to ensure the cache is always up-to-date. Which caching strategy is MOST appropriate for write-heavy workloads?

A) Lazy loading (cache-aside)
B) Write-through
C) TTL-based expiration only
D) Cache invalidation on every read

---

**Question 64:**
A company has an Amazon Aurora cluster and wants to automatically pause the database during periods of inactivity to save costs. Which Aurora feature provides this?

A) Aurora Multi-AZ
B) Aurora Serverless
C) Aurora Auto Scaling
D) Aurora Global Database

---

**Question 65:**
A company needs to store and query IoT device data that arrives at a rate of millions of events per second. Each event includes a device ID, timestamp, and sensor readings. The data must be queryable by device ID and time range. Which database solution is MOST suitable?

A) Amazon RDS for PostgreSQL
B) Amazon DynamoDB with a composite primary key (DeviceID as partition key, Timestamp as sort key)
C) Amazon Redshift
D) Amazon Neptune

---

## Answer Key

**Question 1 - B**
Amazon Aurora MySQL provides up to 5x the performance of standard MySQL, includes automatic failover with Multi-AZ by default (using Aurora Replicas), and is fully managed. RDS for MySQL with Multi-AZ provides failover but not the performance benefit.

**Question 2 - C**
Amazon DynamoDB is a fully managed NoSQL database that provides single-digit millisecond performance at any scale. It is designed for key-value and document data models with predictable access patterns.

**Question 3 - B**
Multi-AZ deployment creates a synchronous standby replica in another AZ with automatic failover. The DNS endpoint remains the same, so no application connection string changes are needed.

**Question 4 - B**
A Global Secondary Index (GSI) has a different partition key than the base table, allowing queries across all items regardless of the base table's partition key. An LSI must share the same partition key as the base table.

**Question 5 - B**
ElastiCache for Redis supports complex data structures (sorted sets, lists, hashes), pub/sub messaging, data persistence, and replication. Memcached only supports simple key-value caching.

**Question 6 - C**
Amazon Redshift is a fully managed data warehouse designed for OLAP workloads, optimized for complex SQL queries with joins across large tables containing petabytes of structured data.

**Question 7 - B**
Aurora Read Replicas with Auto Scaling automatically add or remove replicas based on demand. Aurora supports up to 15 read replicas that share the same storage volume, providing efficient read scaling.

**Question 8 - B**
Amazon DocumentDB is a managed document database service that is compatible with MongoDB workloads. It supports MongoDB APIs and drivers, enabling migration with minimal code changes.

**Question 9 - B**
AWS is responsible for patching the underlying operating system of RDS instances. Customers are responsible for managing database users, encryption configuration, and query optimization.

**Question 10 - C**
DynamoDB Accelerator (DAX) is an in-memory cache for DynamoDB that provides microsecond read latency. It is a drop-in replacement that requires minimal application changes.

**Question 11 - C**
Amazon Neptune is a fully managed graph database service designed for applications that need to traverse highly connected datasets, making it ideal for social networks and relationship data.

**Question 12 - B**
Cross-Region Read Replicas provide both disaster recovery (can be promoted to standalone) and read scaling in the secondary Region. Multi-AZ only provides failover within the same Region.

**Question 13 - B**
RDS encryption cannot be enabled on an existing unencrypted instance. The correct approach is to create an encrypted snapshot copy and restore a new instance from it, then redirect the application.

**Question 14 - B**
A GSI with Timestamp as the partition key allows querying across all sensors by time. An LSI cannot change the partition key; it must use the same partition key (SensorID) as the base table.

**Question 15 - B**
Amazon Timestream is purpose-built for time-series data, supports SQL-compatible queries, and automatically manages data lifecycle with storage tiering based on data age.

**Question 16 - A, B**
DynamoDB Auto Scaling (A) adjusts provisioned capacity based on actual usage patterns. Switching to on-demand mode (B) eliminates capacity planning entirely and handles unpredictable spikes automatically.

**Question 17 - B**
Aurora Global Database spans multiple AWS Regions with replication latency typically under 1 second. In case of a Region failure, a secondary Region can be promoted to take over.

**Question 18 - B**
ElastiCache for Redis supports Multi-AZ with automatic failover, data persistence (AOF/RDB), replication, and complex data types. Memcached does not support persistence, replication, or complex data types.

**Question 19 - C**
DynamoDB Streams captures a time-ordered sequence of item-level modifications (inserts, updates, deletes) and can trigger Lambda functions for real-time processing.

**Question 20 - B**
Aurora Serverless automatically scales compute capacity based on demand and can pause during idle periods, reducing costs to only storage charges. This is ideal for unpredictable workloads.

**Question 21 - C**
SSE-KMS with customer managed keys allows enabling automatic key rotation (annually) while providing full control over key policies. AWS managed keys also rotate automatically but offer less control.

**Question 22 - B**
RDS automated backups support point-in-time recovery and can be configured with a retention period of up to 35 days. This provides continuous backups with transaction log captures.

**Question 23 - A**
When Auto Scaling terminates an instance, session data stored locally is lost, causing users to be logged out. Storing sessions in ElastiCache (or DynamoDB) provides persistent, shared session storage across all instances.

**Question 24 - A, B**
AWS DMS handles the data migration, and AWS SCT converts the Oracle schema and stored procedures to the target open-source database format (e.g., PostgreSQL). These tools work together for heterogeneous migrations.

**Question 25 - B**
dynamodb:GetItem, dynamodb:Query, and dynamodb:Scan are read-only operations. This follows the principle of least privilege by granting only the necessary read permissions.

**Question 26 - B**
Read Replicas serve read traffic, offloading 90% of queries from the primary instance. Multi-AZ standby instances cannot serve read traffic (they are for failover only).

**Question 27 - C**
Amazon EFS provides a shared file system that can be mounted by multiple EC2 instances concurrently, making uploaded files accessible to all instances in the Auto Scaling group.

**Question 28 - B**
Provisioned capacity mode with Auto Scaling provides predictable pricing for known, consistent workloads while still handling moderate variations. On-demand mode is better for truly unpredictable traffic.

**Question 29 - D**
AWS Backup supports long-term retention policies for RDS snapshots and can manage backup lifecycle for up to the required retention period. Manual snapshots also work but require more operational effort.

**Question 30 - B**
DynamoDB Global Tables provide multi-Region, multi-active (read and write in any Region) replication with conflict resolution, designed for globally distributed applications.

**Question 31 - B**
S3 Lifecycle policies automate transitions between storage classes and object expiration based on age, providing exactly the behavior described.

**Question 32 - B**
Amazon FSx for Windows File Server provides a fully managed Windows-native file system with SMB protocol support and Active Directory integration.

**Question 33 - B**
CloudTrail integrated with CloudWatch Logs allows creating metric filters for specific API calls (like IAM policy changes), which can trigger CloudWatch alarms for near-real-time notification.

**Question 34 - B**
NAT Gateway allows instances in private subnets to initiate outbound internet connections (for updates, patches) while preventing inbound connections from the internet.

**Question 35 - C**
Amazon Redshift is optimized for analytical queries with complex joins and aggregations on large datasets, making it ideal for reporting and business intelligence workloads.

**Question 36 - B**
DynamoDB natively supports JSON documents with flexible schemas, provides single-digit millisecond reads, and is ideal for key-value access patterns with small items.

**Question 37 - B**
Aurora uses a distributed storage system that automatically replicates data six ways across three Availability Zones, providing high durability and availability without using traditional EBS volumes.

**Question 38 - B**
DynamoDB DAX caches frequently accessed items, reducing read load on the base table and mitigating hot partition issues by serving repeated reads from the in-memory cache.

**Question 39 - B**
ElastiCache for Memcached supports multi-threaded performance and simple key-value caching without the overhead of persistence features. It is ideal when data persistence is not required.

**Question 40 - B**
When enabling Multi-AZ on an existing RDS instance, AWS creates a synchronous standby in another AZ. There is a brief I/O suspension during the snapshot phase, but the database remains available.

**Question 41 - C**
DynamoDB on-demand capacity mode instantly accommodates workload spikes without pre-planning. It automatically handles up to double the previous peak traffic and scales as needed.

**Question 42 - B, C**
Redshift is designed for business intelligence dashboards with complex SQL (B) and data lake analytics on large historical datasets using Redshift Spectrum (C). It is not designed for real-time transactions or sub-millisecond caching.

**Question 43 - C**
S3 Object Lock Legal Hold prevents object deletion until the legal hold is explicitly removed, independent of any retention period settings. It is designed for legal and compliance scenarios.

**Question 44 - B**
Pilot light with a cross-Region Read Replica provides continuous replication (achieving the 5-minute RPO) and can be promoted within the 1-hour RTO. Backup/restore cannot meet a 5-minute RPO, and multi-site is more expensive than needed.

**Question 45 - B**
An IAM policy Condition key using ec2:InstanceType restricts which instance types can be launched, allowing fine-grained control over resource usage.

**Question 46 - C**
Amazon EBS volumes persist independently of EC2 instances. If a Spot Instance is interrupted, the EBS volume retains the intermediate results and can be reattached when the instance resumes. Instance store data would be lost.

**Question 47 - B**
DynamoDB Streams with Lambda provides real-time, event-driven replication. Each change to the DynamoDB table triggers the Lambda function, which updates OpenSearch in near real-time.

**Question 48 - C**
To survive an AZ failure, at least one instance must be in each of two different AZs. If one AZ fails, the instance in the other AZ continues serving traffic through the ALB.

**Question 49 - B**
Aurora Cloning creates a copy of the database using a copy-on-write protocol, which is fast (typically minutes regardless of database size) and does not impact production performance.

**Question 50 - D**
Read Replicas use asynchronous replication (there may be replica lag), while Multi-AZ uses synchronous replication to ensure the standby is always up to date. Multi-AZ standby cannot serve read traffic.

**Question 51 - C**
Predictive scaling uses machine learning to anticipate traffic patterns and pre-scale, while scheduled scaling can pre-warm instances before known traffic spikes, reducing the delay of reactive scaling.

**Question 52 - B**
Enabling EBS encryption by default ensures all newly created EBS volumes are automatically encrypted. This is a preventive control that eliminates the possibility of unencrypted volumes.

**Question 53 - B**
AWS Glue is a fully managed ETL service that can extract data from S3, transform it, and load it into Redshift. It also provides a Data Catalog for metadata management.

**Question 54 - B**
Without Multi-AZ, there is no automatic failover. The Read Replica must be manually promoted to a standalone database, and the application connection string must be updated to point to the new endpoint.

**Question 55 - B**
AWS Glue Data Catalog serves as a centralized metadata repository compatible with Athena, Redshift Spectrum, and EMR, providing a unified view of data stored in the data lake.

**Question 56 - C**
DynamoDB Global Tables support multi-Region, multi-active writes with built-in conflict resolution (last-writer-wins). Aurora Global Database supports only single-Region writes with read-only secondary Regions.

**Question 57 - C**
Operational Excellence focuses on running and monitoring systems, automating changes, responding to events, and defining standards to manage daily operations.

**Question 58 - B**
Amazon Aurora MySQL automatically scales storage from 10 GB to 128 TB without downtime. It provides MySQL compatibility with enhanced performance and automatic storage management.

**Question 59 - B**
Strongly consistent reads return the most up-to-date data, reflecting all successful write operations prior to the read. Eventually consistent reads may return stale data.

**Question 60 - B**
Read Replicas serve read traffic independently of the primary instance. Running reports against a Read Replica eliminates the performance impact on the production database.

**Question 61 - C**
Using CustomerID as the partition key distributes data across many partitions (assuming many customers), while OrderTimestamp as the sort key enables efficient range queries for a customer's orders. A date-based or static partition key creates hot partitions.

**Question 62 - A**
An S3 bucket policy with a VPC endpoint condition (aws:sourceVpce) restricts access to only traffic coming through the specified VPC endpoint, ensuring S3 access is limited to the VPC.

**Question 63 - B**
Write-through caching writes data to the cache and the database simultaneously, ensuring the cache is always up-to-date. This is ideal for write-heavy workloads where cache consistency is critical.

**Question 64 - B**
Aurora Serverless automatically scales compute capacity and can pause during periods of inactivity, charging only for storage. This is ideal for intermittent or unpredictable workloads.

**Question 65 - B**
DynamoDB with a composite primary key (DeviceID as partition key, Timestamp as sort key) handles millions of writes per second with horizontal scaling and supports efficient range queries by time for each device.
