# Secure EKS Microservices Project

This project contains a secure, highly available, and scalable microservices architecture on AWS EKS.

## Architecture

- **Information**: 5 Microservices (Auth, Product, Payment, Order, Notification).
- **Language**: Go (Gin framework).
- **Infrastructure**: AWS EKS (managed via Terraform).
- **Orchestration**: Kubernetes (Helm Charts).
- **Security**: Non-root containers, NetworkPolicies, Read-only file systems.
- **Scalability**: Horizontal Pod Autoscaling (HPA).
- **Availability**: Pod Disruption Budgets (PDB), Multi-AZ Topology Spread.

## Directory Structure

```
├── services/               # Source code for microservices
├── terraform/              # Infrastructure as Code (AWS EKS, VPC)
├── k8s/                    # Kubernetes manifests
│   └── helm/               # Helm charts
│       ├── microservice/   # Generic library chart
│       └── values/         # Service-specific values
```

## Prerequisities

- AWS CLI configured
- Terraform installed
- Docker installed
- kubectl installed
- Helm installed

## Deployment Guide

### 1. Provision Infrastructure

Initialize and apply Terraform configuration to create the EKS cluster and install addons (Metrics Server, NGINX Ingress).

```bash
cd terraform
terraform init
terraform apply
```

Update your kubeconfig:
```bash
aws eks update-kubeconfig --region <region> --name <cluster_name>
```

### 2. Build and Push Images

Iterate through each service to build and push the Docker image to your ECR registry.

```bash
cd services/auth-service
docker build -t <your-repo>/auth-service:latest .
docker push <your-repo>/auth-service:latest
# Repeat for all 5 services
```

### 3. Deploy Microservices

Deploy the services using the generic Helm chart and specific values files.

```bash
cd k8s/helm

# Deploy Auth Service
helm upgrade --install auth-service ./microservice -f values/auth-service.yaml

# Deploy Product Service
helm upgrade --install product-service ./microservice -f values/product-service.yaml

# Deploy Payment Service
helm upgrade --install payment-service ./microservice -f values/payment-service.yaml

# Deploy Order Service
helm upgrade --install order-service ./microservice -f values/order-service.yaml

# Deploy Notification Service
helm upgrade --install notification-service ./microservice -f values/notification-service.yaml
```

## Verification

Check the status of your pods:
```bash
kubectl get pods
```

Check HPA status:
```bash
kubectl get hpa
```

Check ingress address:
```bash
kubectl get svc -n kube-system ingress-nginx-controller
```
