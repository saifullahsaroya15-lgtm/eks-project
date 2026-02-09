# Quick Start Guide

## Repository Size
- **Optimized Size**: ~40 KB (clean, production-ready code)
- **What's Excluded**: Terraform state files, provider binaries, git history

## Initialize Git & Push to GitHub

```powershell
# Initialize new repository
git init
git add .
git commit -m "feat: complete EKS microservices project setup"

# Connect to your GitHub repository
git branch -M main
git remote add origin https://github.com/saifullahsaroya15-lgtm/eks-project.git

# Push to GitHub
git push -u origin main
```

## GitHub Secrets Required

Add these secrets to your GitHub repo (Settings > Secrets and variables > Actions):
- `AWS_ROLE_ARN`: Your AWS IAM Role ARN for OIDC authentication

## Next Steps

1. **Provision Infrastructure**:
   ```bash
   cd terraform
   terraform init
   terraform apply
   ```

2. **Build & Push Images**:
   - The GitHub Actions workflow (`.github/workflows/deploy.yaml`) will automatically build and deploy when you push code to `main`
   
3. **Manual Deploy** (if needed):
   ```bash
   # Build Docker image
   cd services/auth-service
   docker build -t <ecr-repo>/auth-service:latest .
   docker push <ecr-repo>/auth-service:latest
   
   # Deploy with Helm
   cd ../../k8s/helm
   helm upgrade --install auth-service ./microservice \
     -f values/auth-service.yaml \
     --set image.tag=latest
   ```

## Project Structure

```
.
├── .github/workflows/    # CI/CD pipeline
├── services/            # 5 microservices (Go)
├── terraform/           # AWS EKS infrastructure
└── k8s/helm/           # Kubernetes manifests
```

For more details, see [README.md](README.md)
