# GitHub Secrets Configuration Guide

## Required Secrets for CI/CD Pipeline

### Option 1: OIDC Authentication (Recommended for Production)

If you're using AWS OIDC (OpenID Connect) for GitHub Actions:

**Secret Name**: `AWS_ROLE_ARN`  
**Value**: Your AWS IAM Role ARN  
**Format**: `arn:aws:iam::123456789012:role/GitHubActionsRole`

**How to Get This:**
1. Create an IAM Role in AWS Console
2. Trust relationship: GitHub OIDC provider
3. Policy: Allow ECR, EKS, and S3 access
4. Copy the Role ARN

---

### Option 2: Access Keys (Simpler Setup)

If you prefer using AWS Access Keys (less secure, but easier for testing):

**Secret 1**: `AWS_ACCESS_KEY_ID`  
**Value**: Your AWS access key ID  
**Format**: `AKIAIOSFODNN7EXAMPLE`

**Secret 2**: `AWS_SECRET_ACCESS_KEY`  
**Value**: Your AWS secret access key  
**Format**: `wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY`

**How to Get These:**
1. AWS Console → IAM → Users → Your User
2. Security credentials → Create access key
3. Download the credentials (only shown once!)

**Note**: If using access keys, you need to modify `.github/workflows/deploy.yaml`:
- Remove the OIDC configuration section
- Replace with access key configuration

---

## How to Add Secrets to GitHub

1. Go to: `https://github.com/saifullahsaroya15-lgtm/eks-project/settings/secrets/actions`
2. Click **"New repository secret"**
3. Enter **Name** and **Value**
4. Click **"Add secret"**

---

## Required AWS Permissions

Your IAM Role/User needs these permissions:
- **ECR**: `ecr:GetAuthorizationToken`, `ecr:BatchCheckLayerAvailability`, `ecr:PutImage`, `ecr:InitiateLayerUpload`, `ecr:UploadLayerPart`, `ecr:CompleteLayerUpload`
- **EKS**: `eks:DescribeCluster`, `eks:ListClusters`
- **STS**: `sts:GetCallerIdentity`

---

## Quick Setup for Testing (Access Keys)

If you want to test quickly without OIDC:

1. Create AWS Access Keys
2. Add both secrets to GitHub:
   - `AWS_ACCESS_KEY_ID`
   - `AWS_SECRET_ACCESS_KEY`
3. I can update the workflow file to use access keys instead of OIDC

**Should I update the workflow to use access keys for easier testing?**
