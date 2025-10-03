#!/bin/bash

# Docker 이미지 빌드 및 푸시 스크립트
# x86_64 (amd64) 아키텍처로 크로스 빌드

set -e

# 레지스트리 정보
REGISTRY="docker.io/kalee42"
BACKEND_IMAGE="${REGISTRY}/cow-count-light-be"
FRONTEND_IMAGE="${REGISTRY}/cow-count-light-fe"
TAG="${1:-latest}"

echo "=== Building Docker images for x86_64/amd64 ==="
echo "Backend:  ${BACKEND_IMAGE}:${TAG}"
echo "Frontend: ${FRONTEND_IMAGE}:${TAG}"
echo ""

# Docker buildx 설정 확인
if ! docker buildx version > /dev/null 2>&1; then
    echo "Error: docker buildx not found. Please install Docker Desktop or buildx plugin."
    exit 1
fi

# Builder 인스턴스 생성 (없으면)
if ! docker buildx inspect multiarch > /dev/null 2>&1; then
    echo "Creating buildx builder instance..."
    docker buildx create --name multiarch --use
    docker buildx inspect --bootstrap
fi

# 백엔드 이미지 빌드
echo "Building backend image..."
docker buildx build \
    --platform linux/amd64 \
    -t ${BACKEND_IMAGE}:${TAG} \
    --push \
    backend/

echo "✅ Backend image built and pushed: ${BACKEND_IMAGE}:${TAG}"

# 프론트엔드 이미지 빌드
echo "Building frontend image..."
BACKEND_URL="${REACT_APP_BACKEND_URL:-http://cow-count-backend:8081/api}"
docker buildx build \
    --platform linux/amd64 \
    --build-arg REACT_APP_BACKEND_URL="${BACKEND_URL}" \
    -t ${FRONTEND_IMAGE}:${TAG} \
    --push \
    frontend/

echo "✅ Frontend image built and pushed: ${FRONTEND_IMAGE}:${TAG}"

echo ""
echo "=== Build Complete ==="
echo "Images pushed to Docker Hub:"
echo "  - ${BACKEND_IMAGE}:${TAG}"
echo "  - ${FRONTEND_IMAGE}:${TAG}"
echo ""
echo "To use these images, update your Kubernetes manifests with:"
echo "  Backend:  ${BACKEND_IMAGE}:${TAG}"
echo "  Frontend: ${FRONTEND_IMAGE}:${TAG}"
