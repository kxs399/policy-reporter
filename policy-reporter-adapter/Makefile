.PHONY: build test docker-build deploy clean help

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
BINARY_NAME=policy-adapter
DOCKER_IMAGE=policy-reporter-adapter:latest

# Build the binary
build:
	$(GOBUILD) -o $(BINARY_NAME) cmd/adapter/main.go

# Test the application
test:
	$(GOTEST) -v ./...

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)

# Build Docker image
docker-build:
	docker build -t $(DOCKER_IMAGE) .

# Deploy to Kubernetes
deploy: docker-build
	chmod +x deploy.sh
	./deploy.sh

# Remove from Kubernetes
undeploy:
	kubectl delete -f k8s/manifests/ --ignore-not-found=true

# Check deployment status
status:
	kubectl get all -n policy-reporter

# View logs
logs:
	kubectl logs -n policy-reporter deployment/policy-reporter-adapter -f

# Port forward for local testing
port-forward:
	kubectl port-forward -n policy-reporter svc/policy-reporter-adapter 8080:80

# Help
help:
	@echo "Available targets:"
	@echo "  build         - Build the Go binary"
	@echo "  test          - Run tests"
	@echo "  clean         - Clean build artifacts"
	@echo "  docker-build  - Build Docker image"
	@echo "  deploy        - Build and deploy to Kubernetes"
	@echo "  undeploy      - Remove from Kubernetes"
	@echo "  status        - Check deployment status"
	@echo "  logs          - View application logs"
	@echo "  port-forward  - Port forward for local testing"
