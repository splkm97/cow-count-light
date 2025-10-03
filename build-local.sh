#!/bin/bash

# 로컬 테스트용 빌드 스크립트 (push 없이)

set -e

REGISTRY="docker.io/kalee42"
BACKEND_IMAGE="${REGISTRY}/cow-count-light-be"
FRONTEND_IMAGE="${REGISTRY}/cow-count-light-fe"
TAG="${1:-latest}"

echo "=== Building Docker images locally (no push) ==="
echo "Backend:  ${BACKEND_IMAGE}:${TAG}"
echo "Frontend: ${FRONTEND_IMAGE}:${TAG}"
echo ""

# 백엔드 이미지 빌드
echo "Building backend image..."
docker buildx build \
    --platform linux/amd64 \
    -t ${BACKEND_IMAGE}:${TAG} \
    --load \
    backend/

echo "✅ Backend image built: ${BACKEND_IMAGE}:${TAG}"

# 프론트엔드 이미지 빌드
echo "Building frontend image..."
BACKEND_URL="${REACT_APP_BACKEND_URL:-http://localhost:8081/api}"
docker buildx build \
    --platform linux/amd64 \
    --build-arg REACT_APP_BACKEND_URL="${BACKEND_URL}" \
    -t ${FRONTEND_IMAGE}:${TAG} \
    --load \
    frontend/

echo "✅ Frontend image built: ${FRONTEND_IMAGE}:${TAG}"

echo ""
echo "=== Build Complete (Local) ==="
echo "Images available locally:"
echo "  - ${BACKEND_IMAGE}:${TAG}"
echo "  - ${FRONTEND_IMAGE}:${TAG}"
echo ""
echo "To run locally:"
echo "  docker run -p 8081:8081 ${BACKEND_IMAGE}:${TAG}"
echo "  docker run -p 3000:3000 ${FRONTEND_IMAGE}:${TAG}"
