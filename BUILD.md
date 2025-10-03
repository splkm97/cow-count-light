# Docker 이미지 빌드 가이드

이 문서는 x86_64 (amd64) 아키텍처용 Docker 이미지를 빌드하고 푸시하는 방법을 설명합니다.

## 이미지 정보

- **백엔드**: `docker.io/kalee42/cow-count-light-be:latest`
- **프론트엔드**: `docker.io/kalee42/cow-count-light-fe:latest`

## 사전 요구사항

1. Docker Desktop 설치 (buildx 포함)
2. Docker Hub 계정 및 로그인
3. Apple Silicon (M1/M2) 또는 ARM 환경에서 x86 크로스 빌드

### Docker 로그인

```bash
docker login docker.io
# 사용자명: kalee42
# 비밀번호: [Docker Hub 토큰]
```

## 빌드 방법

### 1. 빌드 및 푸시 (프로덕션용)

이미지를 빌드하고 Docker Hub에 푸시합니다:

```bash
# latest 태그로 빌드 및 푸시
./build.sh

# 특정 태그로 빌드 및 푸시
./build.sh v1.0.0
```

**스크립트 실행 내용:**
- Docker buildx 멀티아키텍처 빌더 생성
- linux/amd64 플랫폼으로 빌드
- Docker Hub에 자동 푸시

### 2. 로컬 테스트용 빌드 (푸시 없음)

로컬에서만 테스트하려면:

```bash
# 로컬 빌드 (푸시 안함)
./build-local.sh

# 특정 태그로 로컬 빌드
./build-local.sh v1.0.0
```

### 3. 환경변수 설정

백엔드 URL을 커스터마이징하려면:

```bash
# 환경변수로 백엔드 URL 설정
export REACT_APP_BACKEND_URL="https://api.your-domain.com/api"
./build.sh

# 또는 빌드 시 직접 지정
REACT_APP_BACKEND_URL="http://custom-backend:8081/api" ./build.sh
```

### 4. 수동 빌드

개별 이미지를 수동으로 빌드:

```bash
# 백엔드 빌드
docker buildx build \
  --platform linux/amd64 \
  -t docker.io/kalee42/cow-count-light-be:latest \
  --push \
  backend/

# 프론트엔드 빌드 (환경변수 포함)
docker buildx build \
  --platform linux/amd64 \
  --build-arg REACT_APP_BACKEND_URL="http://cow-count-backend:8081/api" \
  -t docker.io/kalee42/cow-count-light-fe:latest \
  --push \
  frontend/
```

## 빌드 확인

### 로컬에서 이미지 실행

```bash
# 백엔드 실행
docker run -p 8081:8081 docker.io/kalee42/cow-count-light-be:latest

# 프론트엔드 실행
docker run -p 3000:3000 docker.io/kalee42/cow-count-light-fe:latest
```

### 이미지 정보 확인

```bash
# 이미지 목록
docker images | grep cow-count

# 이미지 상세 정보 (아키텍처 확인)
docker inspect docker.io/kalee42/cow-count-light-be:latest | grep Architecture
```

## Docker Buildx 설정

### Buildx 확인

```bash
docker buildx version
```

### 멀티아키텍처 빌더 생성

```bash
# 빌더 생성
docker buildx create --name multiarch --use

# 빌더 부트스트랩
docker buildx inspect --bootstrap

# 빌더 목록 확인
docker buildx ls
```

### 빌더 삭제 (필요시)

```bash
docker buildx rm multiarch
```

## 크로스 플랫폼 빌드 설명

### ARM에서 x86 빌드

Apple Silicon (M1/M2) Mac에서 x86_64 이미지 빌드:

- `--platform linux/amd64`: 타겟 플랫폼을 x86_64로 지정
- `BUILDPLATFORM`: 빌드를 실행하는 플랫폼 (예: darwin/arm64)
- `TARGETPLATFORM`: 최종 이미지의 플랫폼 (예: linux/amd64)

### Dockerfile의 ARG 변수

```dockerfile
FROM --platform=$BUILDPLATFORM golang:1.21-alpine AS builder

ARG TARGETPLATFORM
ARG BUILDPLATFORM
ARG TARGETOS
ARG TARGETARCH

# Go 크로스 컴파일
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build ...
```

## 문제 해결

### buildx를 찾을 수 없음

```bash
# Docker Desktop 재시작 또는
brew install docker-buildx
```

### 빌드 실패 - QEMU 에러

```bash
# QEMU 에뮬레이터 설치
docker run --privileged --rm tonistiigi/bode --install all
```

### 푸시 권한 오류

```bash
# Docker Hub 로그인 확인
docker login docker.io

# 토큰 재생성 필요시 Docker Hub 웹사이트에서 생성
```

### 이미지가 Kubernetes에서 pull 실패

```bash
# 이미지가 public인지 확인
# Docker Hub에서 이미지 visibility를 Public으로 설정

# 또는 imagePullSecrets 추가
kubectl create secret docker-registry dockerhub-secret \
  --docker-server=docker.io \
  --docker-username=kalee42 \
  --docker-password=<token> \
  -n cow-count
```

## Kubernetes 배포

빌드 후 Kubernetes에 배포:

```bash
# 개발 환경 배포
kubectl apply -k manifest/overlays/dev

# 프로덕션 배포
kubectl apply -k manifest/overlays/prod
```

## CI/CD 통합

GitHub Actions 예시:

```yaml
- name: Build and push Docker images
  run: |
    docker login -u ${{ secrets.DOCKER_USERNAME }} -p ${{ secrets.DOCKER_TOKEN }}
    ./build.sh ${{ github.sha }}
```

## 추가 참고사항

- **이미지 크기**: 백엔드 ~20MB, 프론트엔드 ~30MB (Alpine 기반)
- **빌드 시간**: 전체 ~2-5분 (네트워크 속도에 따라 다름)
- **캐싱**: Docker layer 캐싱으로 재빌드 시간 단축

## 관련 파일

- `build.sh` - 프로덕션 빌드 및 푸시 스크립트
- `build-local.sh` - 로컬 테스트용 빌드 스크립트
- `backend/Dockerfile` - 백엔드 이미지 정의
- `frontend/Dockerfile` - 프론트엔드 이미지 정의
- `manifest/base/*.yaml` - Kubernetes 매니페스트
