#!/bin/bash
set -e

echo "Building Docker image..."
docker build -t policy-reporter-adapter:latest .

echo "Applying Kubernetes manifests..."
kubectl apply -f k8s/manifests/

echo "Waiting for deployment to be ready..."
kubectl wait --for=condition=available --timeout=300s deployment/policy-reporter-adapter -n policy-reporter

echo "Deployment complete!"
echo "Service URL: http://policy-reporter-adapter.policy-reporter.svc.cluster.local"