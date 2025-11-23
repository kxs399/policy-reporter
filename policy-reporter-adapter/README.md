# Policy Reporter Adapter

A Kubernetes HTTP proxy that enables Policy Reporter to access Kyverno reports stored in the reports server PostgreSQL database.

## Overview

This adapter acts as an in-cluster proxy that:
- Routes policy report requests (`/apis/wgpolicyk8s.io/v1alpha2/`, `/apis/openreports.io/v1alpha1/`, `/apis/reports.kyverno.io/v1/`) to the Kyverno reports server
- Routes all other Kubernetes API requests to the standard Kubernetes API server
- Enables Policy Reporter UI to display reports from PostgreSQL storage

Great question! I think there's a misunderstanding about the traffic flow. Let me clarify the architecture:

## **Current Architecture (What we built):**

```
Policy Reporter → policy-reporter-adapter → reports-server (PostgreSQL)
                                        └→ Kubernetes API
```

## **Traffic Flow:**

1. **Policy Reporter** makes requests to `policy-reporter-adapter`
2. **policy-reporter-adapter** (our proxy) decides where to route:
   - Policy report requests → `kyverno-reports-server`
   - Other API requests → `kubernetes.default.svc.cluster.local`

## **The reports-server DOES NOT route traffic to our adapter**

Instead, **Policy Reporter needs to be configured** to use our adapter as its Kubernetes API endpoint.

## **Configuration Required:**

**Policy Reporter configuration:**
```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: policy-reporter-config
  namespace: policy-reporter
data:
  config.yaml: |
    kubernetesAPI:
      host: "http://policy-reporter-adapter.policy-reporter.svc.cluster.local"
      # Instead of default: "https://kubernetes.default.svc.cluster.local"
```

## **Why this works:**

1. **Policy Reporter** thinks it's talking to the Kubernetes API
2. **Our adapter** intercepts these requests
3. **Policy report requests** get forwarded to reports-server (PostgreSQL data)
4. **Regular Kubernetes requests** get forwarded to the real API server

## **The Problem This Solves:**

Without our adapter:
- Policy Reporter → Kubernetes API → etcd (old data)
- Reports Server → PostgreSQL (new data)
- **Split brain**: Policy Reporter can't see reports stored in PostgreSQL

With our adapter:
- Policy Reporter → Our Adapter → Reports Server → PostgreSQL ✅
- Policy Reporter → Our Adapter → Kubernetes API (for other resources) ✅

## **Implementation:**

You'd need to modify Policy Reporter's deployment to use our adapter as its API endpoint. The reports-server doesn't need any changes - it just continues serving its API as normal.



## Architecture

```
Policy Reporter → Adapter Proxy → Reports Server (PostgreSQL)
                              └→ Kubernetes API Server
```

## Quick Start

### Prerequisites
- Kubernetes cluster with Kyverno reports server deployed
- Docker for building images
- kubectl configured for your cluster

### Build and Deploy

```bash
# Build and deploy everything
make deploy

# Check deployment status
make status

# View logs
make logs
```

### Manual Deployment

```bash
# Build Docker image
make docker-build

# Apply Kubernetes manifests
kubectl apply -f k8s/manifests/

# Wait for deployment
kubectl wait --for=condition=available deployment/policy-reporter-adapter -n policy-reporter
```

## Configuration

Configuration is managed through environment variables via ConfigMap:

| Variable | Default | Description |
|----------|---------|-------------|
| `ADAPTER_PORT` | `8080` | Port for the HTTP server |
| `REPORTS_SERVER_URL` | `https://kyverno-reports-server.reports-server.svc.cluster.local` | Kyverno reports server endpoint |
| `REPORTS_SERVER_SKIP_TLS` | `true` | Skip TLS verification for reports server |
| `KUBERNETES_URL` | `https://kubernetes.default.svc.cluster.local` | Kubernetes API server endpoint |
| `KUBERNETES_SKIP_TLS` | `false` | Skip TLS verification for Kubernetes API |
| `LOG_LEVEL` | `info` | Logging level |

## Usage

### With Policy Reporter

Configure Policy Reporter to use the adapter as its Kubernetes API endpoint:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: policy-reporter-config
data:
  config.yaml: |
    api:
      port: 8080
    kubernetesAPI:
      host: "http://policy-reporter-adapter.policy-reporter.svc.cluster.local"
```

### Testing Locally

```bash
# Port forward for local testing
make port-forward

# Test policy report endpoints
curl http://localhost:8080/apis/wgpolicyk8s.io/v1alpha2/clusterpolicyreports

# Test regular Kubernetes API
curl http://localhost:8080/api/v1/pods
```

## Development

### Project Structure

```
├── cmd/adapter/           # Main application entry point
├── internal/
│   ├── config/           # Configuration management
│   ├── logger/           # Structured logging
│   └── proxy/            # HTTP proxy logic
├── k8s/manifests/        # Kubernetes deployment files
├── Dockerfile            # Container image definition
├── Makefile             # Build and deployment automation
└── go.mod               # Go module definition
```

### Building

```bash
# Build binary
make build

# Run tests
make test

# Build Docker image
make docker-build
```

### Local Development

```bash
# Install dependencies
go mod download

# Run locally
REPORTS_SERVER_URL=https://localhost:9000 \
KUBERNETES_URL=http://localhost:8001 \
go run cmd/adapter/main.go
```

## Troubleshooting

### Common Issues

1. **502 Bad Gateway**: Check if reports server is accessible and port-forward is active
2. **403 Forbidden**: Expected behavior - indicates proxy is working correctly
3. **Port conflicts**: Use different port with `ADAPTER_PORT` environment variable

### Debugging

```bash
# Check pod status
kubectl get pods -n policy-reporter

# View logs
kubectl logs -n policy-reporter deployment/policy-reporter-adapter

# Check service endpoints
kubectl get endpoints -n policy-reporter
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

This project is licensed under the MIT License.