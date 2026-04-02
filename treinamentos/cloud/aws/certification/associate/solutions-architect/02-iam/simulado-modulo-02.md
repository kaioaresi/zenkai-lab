# Module 02 - End-of-Module Exam Simulation (SAA-C03)

## Cumulative Practice Exam - Modules 01 to 02

**Time Allowed:** 130 minutes
**Number of Questions:** 65
**Passing Score:** 720 out of 1000
**Question Format:** Multiple choice and multiple response

**Coverage:** This exam covers all topics from Modules 01 through 02.

**Instructions:**
- Read each question carefully before selecting your answer
- Some questions ask you to select TWO or THREE correct answers
- There is no penalty for guessing - answer every question
- After completing, check your answers against the Answer Key at the end
- Aim to complete within 130 minutes to simulate real conditions

---

## Questions

**Question 1**
A company has an application running on Amazon EC2 that needs to read objects from an S3 bucket and write messages to an SQS queue. A junior developer proposes storing IAM user access keys in the EC2 instance's environment variables. What should the solutions architect recommend instead?

A. Store the access keys in AWS Secrets Manager and retrieve them at runtime
B. Create an IAM role with S3 read and SQS write permissions and attach it to the EC2 instance via an instance profile
C. Embed the access keys in the application source code and encrypt the code repository
D. Create a resource-based policy on both S3 and SQS allowing the EC2 instance's IP address

---

**Question 2**
A multinational corporation operates 50 AWS accounts organized under AWS Organizations. The security team needs to prevent any member account from creating IAM users with console access. The management account should remain unaffected. Which approach meets these requirements?

A. Attach an IAM policy to every IAM user in every member account denying iam:CreateLoginProfile
B. Create an SCP denying iam:CreateLoginProfile and iam:CreateUser and attach it to the root OU
C. Use AWS Config rules across all accounts to detect and delete new IAM users
D. Configure IAM Identity Center to block IAM user creation

---

**Question 3**
According to the AWS Shared Responsibility Model, which of the following is the customer's responsibility when using Amazon RDS?

A. Patching the underlying operating system of the RDS instance
B. Managing the physical security of the data center hosting the RDS instance
C. Configuring security groups to control network access to the RDS instance
D. Maintaining the storage hardware used by the RDS instance

---

**Question 4**
A startup is evaluating the cloud for their new SaaS product. They expect unpredictable traffic patterns with potential spikes of 10x normal load during viral events. Which cloud computing benefit MOST directly addresses this requirement?

A. Benefit from massive economies of scale
B. Increase speed and agility
C. Stop guessing capacity
D. Go global in minutes

---

**Question 5**
An IAM user has an identity-based policy that allows all S3 actions on all resources. The user's account is in an OU with an SCP that only allows s3:GetObject, s3:PutObject, and ec2:*. The user also has a permission boundary that allows s3:GetObject and s3:ListBucket. What S3 actions can the user effectively perform?

A. All S3 actions because the identity-based policy allows s3:*
B. s3:GetObject and s3:PutObject because the SCP allows them
C. Only s3:GetObject because it is the only action allowed by all three policies
D. No S3 actions because the policies conflict

---

**Question 6**
A company wants to deploy a latency-sensitive application serving users in North America, Europe, and Asia Pacific. They need data residency in each region. Which AWS Global Infrastructure components should the architect leverage? (Select TWO.)

A. Deploy the application in three separate AWS Regions (one in each geographic area)
B. Deploy the application in a single Region and use AWS Global Accelerator
C. Use multiple Availability Zones within a single Region for geographic distribution
D. Use Amazon CloudFront Edge Locations to cache dynamic content closer to users
E. Deploy all resources in AWS Local Zones across the three continents

---

**Question 7**
A company uses AWS Organizations with the default SCP strategy. They want to ensure that member accounts cannot disable AWS CloudTrail or delete any trails. Which action should they take?

A. Remove the FullAWSAccess SCP and create a custom allowlist excluding CloudTrail actions
B. Attach an SCP with an explicit Deny for cloudtrail:StopLogging and cloudtrail:DeleteTrail to the root OU
C. Create IAM policies in each member account denying CloudTrail modifications
D. Enable AWS Config rules to detect CloudTrail changes and automatically remediate

---

**Question 8**
A solutions architect is designing an application with the Well-Architected Framework in mind. The team wants to ensure the system can withstand the failure of a single data center without downtime. Which pillar does this requirement align with, and what is the recommended approach?

A. Security - Encrypt all data at rest and in transit
B. Reliability - Deploy resources across multiple Availability Zones
C. Performance Efficiency - Use caching to reduce load on primary systems
D. Cost Optimization - Use Reserved Instances for predictable workloads

---

**Question 9**
A company has 200 developers who need read-only access to an S3 bucket containing shared artifacts. Twenty of those developers also need write access to a separate S3 bucket for deployment packages. What is the MOST efficient way to manage these permissions?

A. Create individual IAM policies for each of the 200 developers
B. Create two IAM groups: one for all developers with read-only S3 access, and one for the 20 developers with write access to the deployment bucket, then add the 20 developers to both groups
C. Create a single IAM role that all 200 developers assume, with conditional logic for write access
D. Attach inline policies to each developer's IAM user based on their needs

---

**Question 10**
Which of the following are characteristics of cloud computing as defined by NIST? (Select TWO.)

A. Fixed monthly pricing regardless of usage
B. On-demand self-service
C. Dedicated physical hardware for each customer
D. Broad network access
E. Manual provisioning by the provider's support team

---

**Question 11**
A company has an on-premises Microsoft Active Directory with 3,000 users. They want employees to access the AWS Management Console using their existing AD credentials without replicating any directory data to AWS. They have an AWS Direct Connect connection. Which service should they use?

A. AWS Managed Microsoft AD with a one-way trust
B. AD Connector
C. Simple AD
D. Amazon Cognito User Pools

---

**Question 12**
An IAM policy contains the following statement:

```json
{
  "Effect": "Deny",
  "NotAction": ["iam:*", "organizations:*", "sts:*"],
  "Resource": "*",
  "Condition": {
    "StringNotEquals": {
      "aws:RequestedRegion": ["us-east-1", "eu-west-1"]
    }
  }
}
```

What does this policy accomplish?

A. It denies all actions in us-east-1 and eu-west-1 except IAM, Organizations, and STS
B. It denies all actions outside of us-east-1 and eu-west-1, except IAM, Organizations, and STS actions which remain available in all regions
C. It allows all actions only in us-east-1 and eu-west-1
D. It denies IAM, Organizations, and STS actions in all regions

---

**Question 13**
A solutions architect is reviewing the Well-Architected Framework for a workload running entirely on a single large EC2 instance. The team reports that a recent instance failure caused 4 hours of downtime. Which Well-Architected best practice was MOST clearly violated?

A. Operational Excellence - Make frequent, small, reversible changes
B. Reliability - Scale horizontally to increase aggregate workload availability
C. Performance Efficiency - Democratize advanced technologies
D. Sustainability - Maximize utilization

---

**Question 14**
A company is migrating to AWS and wants to understand the pricing model. Their CTO states that cloud computing uses a pay-as-you-go model. Which of the following statements about AWS pricing is CORRECT?

A. All AWS services are billed per second of usage
B. Data transfer into AWS from the internet is generally free, while data transfer out incurs charges
C. Reserved Instances always require full upfront payment
D. AWS charges the same rate regardless of the volume of usage

---

**Question 15**
A mobile gaming application needs to authenticate users who sign in with Google, Facebook, or Apple accounts and then grant them access to store game progress in DynamoDB. Which architecture provides the SIMPLEST solution?

A. Create individual IAM users for each player and store credentials on the mobile device
B. Use Cognito User Pools with social identity providers for authentication, then Cognito Identity Pools to obtain temporary AWS credentials
C. Build a custom identity broker that validates social tokens and calls STS AssumeRole
D. Use IAM Identity Center with social identity provider integration

---

**Question 16**
A company's SCP allows only s3:*, ec2:*, and rds:* actions. An IAM user in a member account has an identity-based policy allowing s3:*, ec2:*, rds:*, and lambda:*. A resource-based policy on a Lambda function in the same account grants invoke permission to the user. Can the user invoke the Lambda function?

A. Yes, because the resource-based policy grants access
B. No, because the SCP does not allow Lambda actions, and SCPs override resource-based policies for same-account access
C. Yes, because resource-based policies are evaluated before SCPs
D. No, because the identity-based policy conflicts with the SCP

---

**Question 17**
According to the Shared Responsibility Model, when using AWS Lambda, which tasks are the CUSTOMER's responsibility? (Select TWO.)

A. Patching the operating system running the Lambda function
B. Writing secure application code within the Lambda function
C. Managing the compute fleet that runs Lambda functions
D. Configuring IAM execution roles with appropriate permissions
E. Maintaining the physical infrastructure in the Availability Zone

---

**Question 18**
A solutions architect needs to design a disaster recovery strategy that can recover from the loss of an entire AWS Region. Which AWS infrastructure concept is MOST relevant to this design?

A. Availability Zones within a single Region
B. Multiple AWS Regions with cross-Region replication
C. Edge Locations for content caching
D. Local Zones for low-latency access

---

**Question 19**
An IAM role has the following trust policy:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {"Service": "lambda.amazonaws.com"},
      "Action": "sts:AssumeRole"
    }
  ]
}
```

And the following permission policy:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": ["dynamodb:PutItem", "dynamodb:GetItem"],
      "Resource": "arn:aws:dynamodb:us-east-1:123456789012:table/Orders"
    }
  ]
}
```

Which statement is correct about this role?

A. Any IAM user can assume this role to access the Orders DynamoDB table
B. Only the Lambda service can assume this role, and it can read and write items in the Orders table
C. This role allows Lambda to perform any action on any DynamoDB table
D. The trust policy allows both Lambda and EC2 to assume this role

---

**Question 20**
A company is comparing running their workloads on-premises versus on AWS. Which costs are typically included in an on-premises TCO but eliminated when migrating to AWS? (Select TWO.)

A. Application developer salaries
B. Physical data center cooling and power costs
C. Software licensing for the application
D. Hardware procurement and server rack-and-stack labor
E. End-user support desk costs

---

**Question 21**
A financial services company must ensure that all API calls to AWS are made using MFA. They want to deny any action unless the user has authenticated with MFA. Which policy condition key should they use?

A. aws:SecureTransport
B. aws:MultiFactorAuthPresent
C. aws:PrincipalTag
D. aws:SourceIp

---

**Question 22**
A company is running a web application in the us-east-1 Region. Users in Australia report high latency. The application serves mostly static content with some dynamic API calls. What is the MOST cost-effective way to improve the Australian users' experience?

A. Deploy a complete copy of the application in ap-southeast-2
B. Use Amazon CloudFront with Edge Locations to cache content closer to Australian users
C. Migrate the entire application to ap-southeast-2
D. Use AWS Direct Connect from Australia to us-east-1

---

**Question 23**
An administrator creates an SCP that denies ec2:TerminateInstances and attaches it to an OU containing the production account. An IAM administrator in the production account has an IAM policy with full EC2 permissions (ec2:*). Can the IAM administrator terminate EC2 instances?

A. Yes, because the IAM policy explicitly allows all EC2 actions
B. Yes, because IAM administrators are exempt from SCPs
C. No, because the explicit Deny in the SCP overrides the IAM policy Allow
D. No, but only if the SCP is also attached directly to the account

---

**Question 24**
A company is evaluating which cloud deployment model to use. They need to keep sensitive patient health records on their own infrastructure while using AWS for their public-facing website and analytics workloads. Which deployment model is MOST appropriate?

A. Public cloud
B. Private cloud
C. Hybrid cloud
D. Community cloud

---

**Question 25**
A solutions architect needs to grant a third-party security auditor temporary read-only access to all resources in the company's AWS account. The auditor has their own AWS account. What is the MOST secure approach?

A. Create an IAM user with read-only permissions and share the credentials securely
B. Create a cross-account IAM role with read-only permissions and configure the trust policy to allow the auditor's AWS account to assume it
C. Share the root account credentials with the auditor temporarily
D. Create access keys and send them to the auditor via encrypted email

---

**Question 26**
Which Well-Architected pillar recommends implementing the principle of least privilege and enabling traceability?

A. Operational Excellence
B. Security
C. Reliability
D. Performance Efficiency

---

**Question 27**
A company uses IAM Identity Center integrated with AWS Managed Microsoft AD for SSO across 20 AWS accounts. The DevOps team needs PowerUserAccess in development accounts but ReadOnlyAccess in production accounts. How should this be configured?

A. Create two IAM users for each DevOps engineer, one per access level
B. Create two permission sets in IAM Identity Center and assign the DevOps group to the appropriate permission set for each account
C. Attach different IAM policies in each account manually
D. Use SCPs to restrict DevOps access in production accounts

---

**Question 28**
An S3 bucket in Account A has a bucket policy allowing s3:GetObject to an IAM role in Account B. The IAM role in Account B has NO identity-based policy for S3. A user in Account B assumes this role and tries to read an object. What happens?

A. Access is granted because the bucket policy explicitly allows the role
B. Access is denied because cross-account access requires both a resource-based policy AND an identity-based policy
C. Access is granted because resource-based policies always override identity-based policies
D. Access is denied because roles cannot be used for cross-account access

---

**Question 29**
Which of the following are benefits of AWS Organizations? (Select TWO.)

A. Automated code deployment across accounts
B. Consolidated billing with potential volume discounts
C. Automatic patching of EC2 instances in all member accounts
D. Centralized governance using Service Control Policies
E. Free tier benefits multiplied by the number of accounts

---

**Question 30**
A company is designing their infrastructure following the Well-Architected Framework. They want to track all changes to their environment, understand the impact of changes, and be able to roll back quickly if issues arise. Which pillar and design principle should they follow?

A. Security - Apply security at all layers
B. Operational Excellence - Make frequent, small, reversible changes
C. Reliability - Automatically recover from failure
D. Cost Optimization - Adopt a consumption model

---

**Question 31**
A company needs to run Windows-based workloads on AWS that require joining EC2 instances to an Active Directory domain. They need Group Policy Objects (GPOs) and must establish a two-way trust with their on-premises AD. Which AWS service should they use?

A. Simple AD
B. AD Connector
C. AWS Managed Microsoft AD
D. Amazon Cognito

---

**Question 32**
An IAM user has two policies attached. Policy A allows s3:PutObject on bucket-X. Policy B has an explicit Deny on s3:PutObject for bucket-X, but only when the condition aws:SecureTransport is false. The user makes a PutObject request to bucket-X over HTTPS. What is the outcome?

A. Denied, because Policy B has an explicit Deny for PutObject
B. Allowed, because the Deny condition (SecureTransport=false) is NOT met since the request is over HTTPS
C. Denied, because explicit Deny always overrides Allow regardless of conditions
D. Allowed, because Policy A was created before Policy B

---

**Question 33**
Which of the following statements about AWS Availability Zones are correct? (Select TWO.)

A. Each Availability Zone consists of one or more discrete data centers
B. Availability Zones within a Region share the same power source for efficiency
C. Availability Zones are connected with high-bandwidth, low-latency networking
D. An Availability Zone spans multiple AWS Regions
E. AWS Regions always contain exactly two Availability Zones

---

**Question 34**
A company is building a serverless application using API Gateway and Lambda. According to the Shared Responsibility Model, which of the following is AWS's responsibility?

A. Validating input data in the Lambda function code
B. Managing the runtime infrastructure and patching the operating system for Lambda
C. Configuring API Gateway authentication and authorization
D. Defining IAM roles for Lambda function execution

---

**Question 35**
A solutions architect is implementing IAM best practices for a new AWS account. Which actions should they take? (Select TWO.)

A. Use the root account for daily administrative tasks to ensure full access
B. Enable MFA on the root account and all IAM users
C. Create access keys for the root account for programmatic administration
D. Create individual IAM users instead of sharing credentials
E. Attach administrator policies directly to IAM users rather than using groups

---

**Question 36**
A company has a web application that experiences seasonal traffic patterns: very high traffic during November and December, and low traffic during the rest of the year. They currently maintain enough on-premises servers to handle peak load year-round. Which cloud computing advantage would MOST help reduce their costs?

A. Trade fixed expense for variable expense
B. Go global in minutes
C. Increase speed and agility
D. Benefit from massive economies of scale

---

**Question 37**
A company is using AWS Control Tower to manage their multi-account environment. Which statement BEST describes AWS Control Tower's functionality?

A. Control Tower replaces AWS Organizations and provides its own account management
B. Control Tower automates the setup of a multi-account environment with pre-configured guardrails using SCPs and AWS Config
C. Control Tower only provides detective controls and cannot prevent non-compliant actions
D. Control Tower is only available for accounts created outside of AWS Organizations

---

**Question 38**
A solutions architect needs to restrict an IAM role so that it can only make API calls from within a specific VPC. Which IAM policy condition keys should they use? (Select TWO.)

A. aws:SourceIp
B. aws:SourceVpce
C. aws:SourceVpc
D. aws:SecureTransport
E. aws:CalledVia

---

**Question 39**
A company is considering whether to use a single AWS account or multiple accounts. Which of the following is an advantage of using multiple AWS accounts?

A. Simplified billing management with a single invoice
B. Stronger blast radius isolation between workloads
C. Reduced need for IAM policies
D. Automatic data replication between accounts

---

**Question 40**
Which of the following statements about the AWS Shared Responsibility Model is CORRECT?

A. AWS is responsible for encrypting all customer data by default
B. The division of responsibility changes depending on the service type (IaaS, PaaS, SaaS)
C. Customers are always responsible for patching the operating system regardless of the service
D. AWS is responsible for configuring security groups and NACLs

---

**Question 41**
A web application hosted on EC2 needs to allow users to log in with their Google or Facebook accounts and then upload files to S3. The application should not manage user credentials directly. Which combination of services should the architect use?

A. IAM users with federated access and S3 bucket policies
B. Cognito User Pools for social sign-in and Cognito Identity Pools for temporary AWS credentials to access S3
C. IAM Identity Center with Google and Facebook as external identity providers
D. Custom SAML 2.0 federation with Google and Facebook

---

**Question 42**
A developer creates an IAM policy with the following statement:

```json
{
  "Effect": "Allow",
  "Action": "s3:*",
  "Resource": "arn:aws:s3:::my-bucket"
}
```

The developer can list objects in my-bucket but cannot download any objects. What is the MOST likely cause?

A. The developer needs to also have ec2:* permissions
B. The resource ARN only covers the bucket itself, not the objects within it; a second resource entry arn:aws:s3:::my-bucket/* is needed
C. S3 GetObject requires a separate managed policy
D. The policy version is incorrect

---

**Question 43**
Which Well-Architected pillar recommends selecting the right resource types and sizes based on workload requirements, and continuously monitoring performance to ensure resources are right-sized?

A. Operational Excellence
B. Security
C. Performance Efficiency
D. Cost Optimization

---

**Question 44**
A company has an SCP attached to a production OU that denies all actions on iam:CreateUser and iam:DeleteUser. The root user of a member account within this OU attempts to create a new IAM user. What happens?

A. The action succeeds because the root user of a member account is not subject to SCPs
B. The action is denied because SCPs affect all principals in member accounts, including the root user
C. The action succeeds because root users can override SCPs
D. The action is denied but only if the SCP is also attached directly to the account

---

**Question 45**
A solutions architect is evaluating AWS Edge Locations. Which statement about Edge Locations is correct?

A. Edge Locations are the same as Availability Zones
B. Edge Locations are used by CloudFront to cache content closer to end users
C. Edge Locations can host EC2 instances for computation
D. Each AWS Region contains exactly one Edge Location

---

**Question 46**
A company wants to use their existing on-premises Active Directory to authenticate AWS WorkSpaces users. They do NOT want to replicate directory data to AWS but need the solution to be resilient to brief network interruptions. Which approach should the architect recommend?

A. AD Connector, which proxies authentication requests to the on-premises AD
B. AWS Managed Microsoft AD with a trust relationship to on-premises AD
C. Simple AD as a standalone directory in AWS
D. IAM Identity Center with built-in identity store

---

**Question 47**
A company runs workloads in three AWS Regions. They want to implement a policy that ensures IAM users across all accounts can only launch EC2 instances using approved AMI IDs. Which approach is MOST effective across the organization?

A. Create IAM policies in each account restricting ec2:RunInstances to specific AMIs
B. Use an SCP with a condition key restricting ec2:RunInstances to approved AMI ARNs and attach it to the root OU
C. Configure AWS Config rules to detect non-compliant instances
D. Use AWS Systems Manager to restrict AMI usage

---

**Question 48**
According to the Well-Architected Framework, which design principle helps achieve Operational Excellence?

A. Perform operations manually to maintain control
B. Annotate documentation - after a build, automatically generate documentation of the workload
C. Make large, infrequent changes to reduce the number of deployments
D. Anticipate and plan for every possible failure scenario before launching

---

**Question 49**
A solutions architect needs to configure an IAM policy that allows a user to manage their own MFA device and password but nothing else. Which policy approach is MOST appropriate?

A. Attach the AWS managed AdministratorAccess policy with a condition restricting to IAM self-service actions
B. Create a customer managed policy that allows specific iam: actions with a condition using aws:username variable to restrict to the user's own resources
C. Use a permission boundary to restrict the user to only MFA actions
D. Create an inline policy allowing iam:* on all resources

---

**Question 50**
A company has deployed their application in the us-west-2 Region using two Availability Zones. A natural disaster destroys one of the Availability Zones. Which statement is correct?

A. The entire Region will become unavailable because Availability Zones depend on each other
B. The application should continue running in the unaffected Availability Zone because AZs are physically separate facilities
C. AWS will automatically migrate all resources to a different Region
D. The application data will be lost because EBS volumes are shared across Availability Zones

---

**Question 51**
An application running in Account A needs to write to an SQS queue in Account B. The SQS queue has a resource-based policy granting sqs:SendMessage to Account A's application role ARN. The application role in Account A also has an identity-based policy allowing sqs:SendMessage on the queue ARN. Will the application be able to send messages?

A. No, because SQS does not support cross-account access
B. Yes, because for cross-account access with a resource-based policy that specifies the role ARN as principal, the resource-based policy alone can be sufficient
C. No, because both the SCP and IAM policy must allow the action
D. Yes, but only if both accounts are in the same AWS Organization

---

**Question 52**
Which cloud computing service model gives the customer the MOST control over the underlying infrastructure?

A. Software as a Service (SaaS)
B. Platform as a Service (PaaS)
C. Infrastructure as a Service (IaaS)
D. Function as a Service (FaaS)

---

**Question 53**
A company's security policy requires that all S3 bucket access be exclusively through HTTPS. Which IAM policy element and condition key combination enforces this requirement?

A. Effect: Allow, Condition: aws:SecureTransport equals true
B. Effect: Deny, Condition: Bool aws:SecureTransport equals false
C. Effect: Deny, Condition: aws:SourceIp not in company IP range
D. Effect: Allow, Condition: aws:MultiFactorAuthPresent equals true

---

**Question 54**
A company has deployed a three-tier web application on AWS. During a Well-Architected Review, the architect finds that the application has no monitoring or alerting configured, and the team responds to issues only when customers report them. Which Well-Architected pillar is MOST violated?

A. Security
B. Reliability
C. Operational Excellence
D. Cost Optimization

---

**Question 55**
A company uses IAM Identity Center for SSO. They need developers to have different levels of access to different AWS accounts (full access to dev, read-only to staging, no access to production). How should this be configured?

A. Create three separate IAM users for each developer in each account
B. Create permission sets for each access level and assign the developer group to the appropriate permission set for each account
C. Use a single permission set with conditional access based on account tags
D. Configure SCPs to limit developer access in staging and production

---

**Question 56**
Which of the following describes the relationship between AWS Regions and Availability Zones?

A. Each Region contains one Availability Zone, and each Availability Zone contains multiple data centers
B. Each Region contains two or more Availability Zones, and each AZ consists of one or more discrete data centers
C. Regions and Availability Zones are the same thing with different names
D. Availability Zones span multiple Regions for high availability

---

**Question 57**
A newly hired security engineer discovers that an IAM role used by a production application has the AdministratorAccess managed policy attached. The application only needs to read from a specific DynamoDB table and write to a specific S3 bucket. Which IAM best practice should the engineer apply?

A. Add a permission boundary that allows only DynamoDB and S3 actions
B. Replace the AdministratorAccess policy with a customer managed policy granting only the specific DynamoDB read and S3 write permissions needed
C. Create an SCP to restrict the role's permissions
D. Add an explicit Deny policy for all services except DynamoDB and S3

---

**Question 58**
A company with 500 employees is setting up their first AWS Organization. They plan to have separate accounts for production, development, and shared services. Which feature of AWS Organizations provides a single bill for all accounts?

A. Service Control Policies
B. Tag Policies
C. Consolidated Billing
D. AWS Resource Access Manager

---

**Question 59**
A solutions architect is reviewing a policy evaluation scenario. An IAM user has an Allow for s3:GetObject. A resource-based policy (bucket policy) in the same account has an explicit Deny for the user on s3:GetObject. What is the result?

A. Access is allowed because identity-based policies take precedence over resource-based policies
B. Access is allowed because for same-account access the union of policies applies
C. Access is denied because an explicit Deny in ANY policy always takes precedence
D. The outcome depends on which policy was created first

---

**Question 60**
A company is evaluating the Sustainability pillar of the Well-Architected Framework. Which practice aligns with this pillar?

A. Deploying in every AWS Region for maximum availability
B. Right-sizing workloads and maximizing utilization of provisioned resources
C. Using the largest available EC2 instance types to reduce the number of instances
D. Keeping idle resources running to reduce startup latency

---

**Question 61**
A small startup with 50 employees needs a basic directory service for user management and EC2 domain joining. They have no existing on-premises Active Directory and do not need trust relationships. What is the MOST cost-effective solution?

A. AWS Managed Microsoft AD
B. AD Connector
C. Simple AD
D. Deploy Microsoft Active Directory on an EC2 instance

---

**Question 62**
An organization wants to allow contractors to create and manage IAM roles for their team members, but they need to ensure the contractors cannot create roles with more permissions than a defined maximum. Which IAM feature should be used?

A. Service Control Policies
B. Permission Boundaries
C. Resource-based policies
D. Session policies

---

**Question 63**
Which of the following is a design principle of the Reliability pillar of the Well-Architected Framework?

A. Go global in minutes for better performance
B. Test recovery procedures regularly
C. Use the most expensive instance types for reliability
D. Grant everyone full access to ensure no permission-related outages

---

**Question 64**
A company is using SAML 2.0 federation with their on-premises ADFS to allow employees to access the AWS Management Console. Which STS API call is used during this process?

A. AssumeRole
B. AssumeRoleWithWebIdentity
C. AssumeRoleWithSAML
D. GetFederationToken

---

**Question 65**
A media company operates in the eu-west-1 Region. Their compliance team requires that EC2 instances and S3 buckets cannot be created in any other Region. The company has 10 accounts in AWS Organizations. What is the MOST efficient way to enforce this?

A. Create IAM policies in each account restricting the aws:RequestedRegion condition
B. Attach an SCP to the root OU that denies ec2:RunInstances and s3:CreateBucket when aws:RequestedRegion is not eu-west-1
C. Use AWS Config rules to detect and delete resources in non-compliant Regions
D. Manually monitor each account through CloudTrail logs

---

## Answer Key

**Question 1 - B**
IAM roles attached to EC2 instances via instance profiles provide temporary credentials that are automatically rotated by STS. This follows the best practice of never storing long-term access keys on EC2 instances. Secrets Manager would still involve retrieving credentials rather than using the native IAM role mechanism.

**Question 2 - B**
An SCP with explicit Deny for iam:CreateLoginProfile and iam:CreateUser attached to the root OU prevents all member accounts from creating IAM users with console access. SCPs do not affect the management account, satisfying the requirement. Individual IAM policies in each account would be far more difficult to manage.

**Question 3 - C**
With managed services like RDS, AWS handles OS patching, hardware maintenance, and physical security. The customer is responsible for configuring security groups, managing database access, setting up encryption options, and managing backups retention policies.

**Question 4 - C**
"Stop guessing capacity" directly addresses unpredictable traffic patterns. With AWS, the company can scale up during viral events and scale down during normal periods, eliminating the need to pre-provision for peak load.

**Question 5 - C**
The effective permission is the intersection of all three: identity-based policy (s3:*), SCP (s3:GetObject, s3:PutObject), and permission boundary (s3:GetObject, s3:ListBucket). The only S3 action that appears in all three is s3:GetObject.

**Question 6 - A, D**
Deploying in three separate Regions satisfies data residency requirements and reduces latency for each geographic area. CloudFront Edge Locations cache content closer to users, further reducing latency. Multiple AZs within a single Region do not address geographic distribution across continents.

**Question 7 - B**
With the default denylist strategy (FullAWSAccess SCP in place), adding an SCP with explicit Deny for cloudtrail:StopLogging and cloudtrail:DeleteTrail is the most efficient approach. The explicit Deny overrides any Allow in IAM policies within member accounts.

**Question 8 - B**
The Reliability pillar focuses on the ability of a workload to recover from failures and meet demand. Deploying across multiple Availability Zones ensures that the failure of a single data center does not cause downtime, as AZs are physically separate facilities.

**Question 9 - B**
Creating two IAM groups is the most efficient approach. All 200 developers join the read-only group. The 20 developers who need write access are added to both groups. This follows the best practice of managing permissions through groups rather than individual user policies.

**Question 10 - B, D**
On-demand self-service and broad network access are two of the five essential characteristics of cloud computing defined by NIST. The others are resource pooling, rapid elasticity, and measured service. Cloud computing is not fixed pricing and does not require dedicated hardware or manual provisioning.

**Question 11 - B**
AD Connector is a proxy that redirects authentication requests to the on-premises Active Directory without caching or replicating any data in AWS. It requires VPN or Direct Connect connectivity, which the company already has. AWS Managed Microsoft AD would replicate directory data to AWS.

**Question 12 - B**
The policy uses NotAction to exclude IAM, Organizations, and STS from the Deny effect. The condition StringNotEquals on aws:RequestedRegion means the Deny applies when the requested region is NOT us-east-1 or eu-west-1. So all actions except IAM/Organizations/STS are denied outside those two regions, while IAM/Organizations/STS remain available globally (since they are global services).

**Question 13 - B**
Running on a single large instance violates the Reliability principle of scaling horizontally. A single instance is a single point of failure. The Well-Architected Framework recommends distributing workloads across multiple smaller resources to increase aggregate availability.

**Question 14 - B**
Data transfer into AWS (ingress) is generally free, while data transfer out (egress) incurs charges. Not all services bill per second (some bill per hour, per request, or per GB). Reserved Instances offer partial upfront and no upfront options. AWS offers volume discounts for higher usage.

**Question 15 - B**
Cognito User Pools handle authentication with social identity providers (Google, Facebook, Apple). Cognito Identity Pools exchange the authentication tokens for temporary AWS credentials, allowing the mobile app to write directly to DynamoDB. This is the simplest and AWS-recommended architecture.

**Question 16 - B**
SCPs define the maximum permissions for all actions in member accounts. Even though the resource-based policy on the Lambda function grants access, SCPs restrict what actions can be performed in the account. Since the SCP does not include Lambda actions, the invocation is denied.

**Question 17 - B, D**
With Lambda (a fully managed serverless service), AWS manages the OS, runtime, compute fleet, and physical infrastructure. The customer is responsible for writing secure function code and configuring IAM execution roles with appropriate permissions following least privilege.

**Question 18 - B**
To recover from the loss of an entire Region, the architect must design across multiple Regions with cross-Region replication. Availability Zones protect against single data center failures within a Region but not Region-level failures.

**Question 19 - B**
The trust policy only allows the Lambda service (lambda.amazonaws.com) to assume this role. The permission policy grants only dynamodb:PutItem and dynamodb:GetItem on the specific Orders table. IAM users and EC2 instances cannot assume this role.

**Question 20 - B, D**
Physical data center costs (cooling, power, space) and hardware procurement/rack-and-stack labor are eliminated when migrating to AWS. Application developer salaries, software licensing, and end-user support remain customer costs regardless of where workloads run.

**Question 21 - B**
The aws:MultiFactorAuthPresent condition key checks whether the user authenticated with MFA. It can be used in a Deny statement with condition BoolIfExists: aws:MultiFactorAuthPresent equals false to deny actions when MFA is not used.

**Question 22 - B**
CloudFront with Edge Locations caches content at locations closer to Australian users, significantly reducing latency for static content and improving dynamic content delivery. This is more cost-effective than deploying a complete application copy in another Region.

**Question 23 - C**
An explicit Deny in an SCP always overrides any Allow in IAM policies for member accounts. Even though the IAM policy allows ec2:*, the SCP Deny on ec2:TerminateInstances prevents the action. The IAM administrator in a member account is subject to SCPs.

**Question 24 - C**
Hybrid cloud combines on-premises infrastructure with public cloud services. Keeping sensitive health records on-premises while using AWS for public-facing workloads is a classic hybrid cloud scenario, common in healthcare due to regulatory requirements.

**Question 25 - B**
A cross-account IAM role with read-only permissions is the most secure approach. The trust policy specifies the auditor's AWS account. No permanent credentials are shared, access can be time-limited, and the role can be easily revoked. This follows AWS best practices for third-party access.

**Question 26 - B**
The Security pillar focuses on protecting information and systems. Its design principles include implementing the principle of least privilege, enabling traceability through logging and monitoring, automating security best practices, and protecting data in transit and at rest.

**Question 27 - B**
IAM Identity Center permission sets allow defining different access levels per account. Creating a PowerUserAccess permission set assigned to the DevOps group for dev accounts and a ReadOnlyAccess permission set for staging accounts provides the required granular access control.

**Question 28 - A**
When a resource-based policy specifies the IAM role's ARN as the principal (not just the account), the resource-based policy can grant cross-account access on its own. This is an important exception to the general cross-account intersection rule.

**Question 29 - B, D**
Consolidated billing provides a single invoice for all accounts and enables volume discounts through aggregated usage. Centralized governance through SCPs allows enforcing security and compliance policies across all member accounts.

**Question 30 - B**
Operational Excellence includes the design principle of making frequent, small, reversible changes. This enables tracking the impact of changes, understanding what changed when issues occur, and rolling back quickly. This reduces the risk of large-scale failures.

**Question 31 - C**
AWS Managed Microsoft AD is a real Microsoft Active Directory on AWS that supports trust relationships with on-premises AD, GPOs, domain joining, and all standard AD features. Simple AD does not support trusts, and AD Connector is only a proxy.

**Question 32 - B**
The Deny in Policy B has a condition: it only applies when aws:SecureTransport is false (non-HTTPS). Since the request is made over HTTPS, aws:SecureTransport is true, so the Deny condition is NOT met. Policy A's Allow for PutObject applies, and the request succeeds.

**Question 33 - A, C**
Each AZ consists of one or more discrete data centers with redundant power, networking, and connectivity. AZs within a Region are connected by high-bandwidth, low-latency networking. They do NOT share power sources, do not span Regions, and Regions typically have three or more AZs.

**Question 34 - B**
For serverless services like Lambda, AWS manages the runtime infrastructure, including OS patching, capacity management, and server fleet maintenance. Input validation, authentication configuration, and IAM role configuration are customer responsibilities.

**Question 35 - B, D**
Enabling MFA on all accounts (especially root) and creating individual IAM users are fundamental IAM best practices. The root account should NOT be used for daily tasks, root access keys should be deleted, and permissions should be managed through groups rather than attached directly to users.

**Question 36 - A**
"Trade fixed expense for variable expense" means the company only pays for what they use. Instead of maintaining peak-capacity servers year-round (fixed cost), they can scale up during November-December and scale down for the rest of the year, paying only for actual usage.

**Question 37 - B**
AWS Control Tower automates the setup of a multi-account environment on top of AWS Organizations. It provides both preventive guardrails (via SCPs) and detective guardrails (via AWS Config rules), along with a Landing Zone with pre-configured logging and audit accounts.

**Question 38 - B, C**
aws:SourceVpce restricts access to requests from a specific VPC endpoint ID, and aws:SourceVpc restricts to a specific VPC ID. aws:SourceIp does not work reliably with VPC endpoints, and aws:SecureTransport is for HTTPS enforcement.

**Question 39 - B**
Multiple accounts provide stronger blast radius isolation. A security incident or misconfiguration in one account does not affect resources in other accounts. This is a key reason AWS recommends multi-account strategies for different workloads and environments.

**Question 40 - B**
The Shared Responsibility Model shifts based on the service type. With IaaS (EC2), the customer manages the OS. With managed services (RDS), AWS handles OS patching. With serverless (Lambda), AWS manages nearly all infrastructure. The responsibility boundary changes per service.

**Question 41 - B**
Cognito User Pools support social identity providers (Google, Facebook) for authentication. Cognito Identity Pools exchange the authentication tokens for temporary AWS credentials, allowing the application to upload files to S3 without managing credentials directly.

**Question 42 - B**
The ARN arn:aws:s3:::my-bucket refers to the bucket itself (for actions like ListBucket). To perform actions on objects within the bucket (like GetObject), the ARN must include /* at the end: arn:aws:s3:::my-bucket/*. Both resource ARNs are needed for full bucket access.

**Question 43 - C**
The Performance Efficiency pillar focuses on using computing resources efficiently, selecting the right resource types and sizes, monitoring performance, and making informed decisions to maintain efficiency as business needs evolve.

**Question 44 - B**
SCPs affect ALL principals in member accounts, including the root user of those accounts. Only the management account is exempt from SCPs. The root user of a member account is subject to the same SCP restrictions as any other principal in that account.

**Question 45 - B**
Edge Locations are sites used by CloudFront (and other services like Route 53 and AWS WAF) to cache content closer to end users. They are separate from Availability Zones and Regions. There are far more Edge Locations than Regions globally.

**Question 46 - B**
While AD Connector (option A) works for proxying to on-premises AD, it does NOT cache credentials and will fail during network interruptions. AWS Managed Microsoft AD with a trust relationship maintains its own copy of the directory in AWS and can continue to authenticate users during brief network outages to the on-premises AD.

**Question 47 - B**
An SCP with a condition restricting ec2:RunInstances to approved AMI ARNs, attached to the root OU, enforces this across all member accounts centrally. This is more efficient and reliable than creating individual IAM policies in each account.

**Question 48 - B**
Annotating documentation (automatically generating and updating documentation after builds) is a design principle of Operational Excellence. Other OE principles include performing operations as code, making small reversible changes, refining procedures frequently, and anticipating failure.

**Question 49 - B**
A customer managed policy using the ${aws:username} policy variable allows each user to manage only their own MFA device and password. This is the standard pattern for IAM self-service, scoping actions to the user's own resources without granting broader permissions.

**Question 50 - B**
Availability Zones are physically separate facilities with independent power, cooling, and networking. If one AZ fails, resources in other AZs continue operating. This is the fundamental design principle behind multi-AZ deployments for high availability.

**Question 51 - B**
When a resource-based policy explicitly specifies the role ARN as the principal (rather than just the account number), the resource-based policy can be sufficient to grant cross-account access. Additionally, the identity-based policy also allows the action, so access is doubly ensured.

**Question 52 - C**
Infrastructure as a Service (IaaS) gives the customer the most control. The customer manages the OS, applications, middleware, and data, while the provider manages the physical hardware and virtualization. Examples include EC2 instances.

**Question 53 - B**
A Deny statement with the condition aws:SecureTransport equals false denies all access when the request is not over HTTPS. This is the standard pattern to enforce HTTPS-only access. An Allow with SecureTransport=true would not deny HTTP requests, only allow HTTPS ones, which is insufficient without a corresponding deny.

**Question 54 - C**
Operational Excellence focuses on running and monitoring systems to deliver business value and continually improving processes. Having no monitoring, alerting, or proactive issue detection is a fundamental violation of this pillar, which emphasizes observability and responding to events.

**Question 55 - B**
IAM Identity Center permission sets can be assigned to groups per account. Creating separate permission sets (FullAccess, ReadOnly) and assigning the developer group to the appropriate one for each account type provides the required differentiated access.

**Question 56 - B**
Each AWS Region contains two or more (typically three or more) Availability Zones. Each Availability Zone consists of one or more discrete data centers with redundant power, networking, and connectivity. AZs do not span Regions.

**Question 57 - B**
Replacing the overly permissive AdministratorAccess policy with a customer managed policy that grants only the specific needed permissions follows the principle of least privilege. This directly addresses the security risk without adding complexity through permission boundaries or additional policies.

**Question 58 - C**
Consolidated Billing is the AWS Organizations feature that provides a single bill for all accounts in the organization. It also enables volume discounts by aggregating usage across all accounts.

**Question 59 - C**
An explicit Deny in ANY policy (identity-based, resource-based, SCP, or permission boundary) always takes precedence over any Allow. This is a fundamental rule of IAM policy evaluation that applies regardless of the policy type or account context.

**Question 60 - B**
The Sustainability pillar focuses on reducing the environmental impact of cloud workloads. Right-sizing workloads and maximizing utilization ensures that provisioned resources are used efficiently, minimizing waste and environmental impact.

**Question 61 - C**
Simple AD is the most cost-effective option for basic AD needs without an existing on-premises AD. It supports user management, group management, and EC2 domain joining. AD Connector requires an existing on-premises AD, and AWS Managed Microsoft AD is more expensive for this simple use case.

**Question 62 - B**
Permission Boundaries are designed for this delegation use case. By requiring that all roles created by the contractor include a specific permission boundary, the company ensures that no created role can exceed the defined maximum permissions.

**Question 63 - B**
Testing recovery procedures is a design principle of the Reliability pillar. It recommends using automation to simulate different failures and verifying recovery procedures. This ensures the workload can recover from failures when they occur in production.

**Question 64 - C**
AssumeRoleWithSAML is the STS API call used in SAML 2.0 federation. The ADFS server provides a SAML assertion to the user, which is then passed to STS via AssumeRoleWithSAML to obtain temporary AWS credentials for console access.

**Question 65 - B**
An SCP attached to the root OU that denies ec2:RunInstances and s3:CreateBucket when aws:RequestedRegion is not eu-west-1 enforces the Region restriction across all member accounts efficiently. This is a centralized, preventive control that is easier to manage than per-account IAM policies.
