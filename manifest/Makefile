# Makefile for Kubernetes deployment

.PHONY: help build-backend build-frontend build-all push-backend push-frontend push-all deploy-dev deploy-prod delete-dev delete-prod logs-backend logs-frontend

# Variables
REGISTRY ?= docker.io/your-username
BACKEND_IMAGE = $(REGISTRY)/cow-count-backend
FRONTEND_IMAGE = $(REGISTRY)/cow-count-frontend
TAG ?= latest

help:
	@echo "Available targets:"
	@echo "  build-backend     - Build backend Docker image"
	@echo "  build-frontend    - Build frontend Docker image"
	@echo "  build-all         - Build all Docker images"
	@echo "  push-backend      - Push backend image to registry"
	@echo "  push-frontend     - Push frontend image to registry"
	@echo "  push-all          - Push all images to registry"
	@echo "  deploy-dev        - Deploy to dev environment"
	@echo "  deploy-prod       - Deploy to prod environment"
	@echo "  delete-dev        - Delete dev deployment"
	@echo "  delete-prod       - Delete prod deployment"
	@echo "  logs-backend      - Show backend logs"
	@echo "  logs-frontend     - Show frontend logs"
	@echo ""
	@echo "Usage: make [target] REGISTRY=your-registry TAG=v1.0.0"

build-backend:
	cd ../backend && docker build -t $(BACKEND_IMAGE):$(TAG) .

build-frontend:
	cd ../frontend && docker build -t $(FRONTEND_IMAGE):$(TAG) .

build-all: build-backend build-frontend

push-backend:
	docker push $(BACKEND_IMAGE):$(TAG)

push-frontend:
	docker push $(FRONTEND_IMAGE):$(TAG)

push-all: push-backend push-frontend

deploy-dev:
	kubectl apply -k overlays/dev

deploy-prod:
	kubectl apply -k overlays/prod

delete-dev:
	kubectl delete -k overlays/dev

delete-prod:
	kubectl delete -k overlays/prod

logs-backend:
	kubectl logs -n cow-count -l app=cow-count-backend --tail=100 -f

logs-frontend:
	kubectl logs -n cow-count -l app=cow-count-frontend --tail=100 -f

status:
	@echo "=== Namespace ==="
	kubectl get namespace cow-count
	@echo ""
	@echo "=== Deployments ==="
	kubectl get deployments -n cow-count
	@echo ""
	@echo "=== Pods ==="
	kubectl get pods -n cow-count
	@echo ""
	@echo "=== Services ==="
	kubectl get svc -n cow-count
