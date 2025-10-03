# Kubernetes 배포 가이드

이 디렉토리는 소 개체수 관리 시스템을 Kubernetes 클러스터에 배포하기 위한 매니페스트를 포함합니다.

## 📁 디렉토리 구조

```
manifest/
├── base/                           # 기본 Kubernetes 리소스
│   ├── namespace.yaml             # cow-count 네임스페이스
│   ├── backend-deployment.yaml    # 백엔드 Deployment
│   ├── backend-service.yaml       # 백엔드 Service (ClusterIP)
│   ├── frontend-deployment.yaml   # 프론트엔드 Deployment
│   ├── frontend-service.yaml      # 프론트엔드 Service (LoadBalancer)
│   └── kustomization.yaml         # Base Kustomization
│
├── overlays/                      # 환경별 오버레이
│   ├── dev/                       # 개발 환경
│   │   └── kustomization.yaml    # Dev 설정 (1 replica)
│   └── prod/                      # 프로덕션 환경
│       ├── kustomization.yaml    # Prod 설정 (3 replicas)
│       └── ingress.yaml          # Ingress 설정
│
└── README.md                      # 이 문서
```

## 🚀 배포 방법

### 사전 요구사항

1. Kubernetes 클러스터 (v1.20+)
2. kubectl CLI 설치
3. kustomize 설치 (또는 kubectl v1.14+ 사용)
4. Docker 이미지 빌드 및 레지스트리 푸시

### 1. Docker 이미지 빌드

#### 백엔드 이미지 빌드
```bash
cd backend
docker build -t cow-count-backend:latest .
docker tag cow-count-backend:latest <your-registry>/cow-count-backend:latest
docker push <your-registry>/cow-count-backend:latest
```

#### 프론트엔드 이미지 빌드
```bash
cd frontend
docker build -t cow-count-frontend:latest .
docker tag cow-count-frontend:latest <your-registry>/cow-count-frontend:latest
docker push <your-registry>/cow-count-frontend:latest
```

### 2. 매니페스트 배포

#### 개발 환경 배포
```bash
kubectl apply -k manifest/overlays/dev
```

#### 프로덕션 환경 배포
```bash
kubectl apply -k manifest/overlays/prod
```

#### Base만 배포 (커스터마이징 없이)
```bash
kubectl apply -k manifest/base
```

### 3. 배포 확인

```bash
# 네임스페이스 확인
kubectl get namespaces

# Pod 상태 확인
kubectl get pods -n cow-count

# Service 확인
kubectl get svc -n cow-count

# Deployment 상태 확인
kubectl get deployments -n cow-count

# 로그 확인
kubectl logs -n cow-count -l app=cow-count-backend
kubectl logs -n cow-count -l app=cow-count-frontend
```

### 4. 애플리케이션 접속

#### LoadBalancer 사용 (클라우드 환경)
```bash
kubectl get svc cow-count-frontend -n cow-count
# EXTERNAL-IP 확인 후 브라우저로 접속
```

#### Port Forward 사용 (로컬 환경)
```bash
# 프론트엔드 접속
kubectl port-forward -n cow-count svc/cow-count-frontend 3000:80

# 백엔드 직접 접속 (테스트용)
kubectl port-forward -n cow-count svc/cow-count-backend 8081:8081
```

브라우저에서 http://localhost:3000 접속

## 🔧 환경별 설정

### 개발 환경 (dev)
- Replicas: 1 (백엔드, 프론트엔드 각각)
- 리소스: 최소 설정
- 외부 접근: LoadBalancer

### 프로덕션 환경 (prod)
- Replicas: 3 (백엔드, 프론트엔드 각각)
- 리소스: 프로덕션 설정
- 외부 접근: Ingress + TLS
- 도메인: cow-count.example.com (수정 필요)

## 📝 커스터마이징

### 이미지 변경
매니페스트의 이미지 태그를 변경하려면:

```bash
cd manifest/base
kustomize edit set image cow-count-backend:latest=<your-registry>/cow-count-backend:v1.0.0
kustomize edit set image cow-count-frontend:latest=<your-registry>/cow-count-frontend:v1.0.0
```

### Replica 수 조정
```yaml
# overlays/prod/kustomization.yaml
replicas:
  - name: cow-count-backend
    count: 5  # 원하는 수로 변경
```

### Ingress 도메인 변경
```yaml
# overlays/prod/ingress.yaml
spec:
  rules:
  - host: your-domain.com  # 실제 도메인으로 변경
```

## 🗑️ 배포 삭제

```bash
# 개발 환경 삭제
kubectl delete -k manifest/overlays/dev

# 프로덕션 환경 삭제
kubectl delete -k manifest/overlays/prod

# 전체 삭제 (네임스페이스 포함)
kubectl delete namespace cow-count
```

## 🔍 트러블슈팅

### Pod가 ImagePullBackOff 상태
- 이미지가 레지스트리에 푸시되었는지 확인
- imagePullSecrets 설정 필요 여부 확인
- 이미지 태그가 올바른지 확인

### Service에 연결되지 않음
```bash
# Endpoint 확인
kubectl get endpoints -n cow-count

# Service와 Pod의 라벨이 일치하는지 확인
kubectl get pods -n cow-count --show-labels
```

### 백엔드 연결 실패
- 프론트엔드에서 백엔드 Service 이름으로 접근하는지 확인
- 네임스페이스가 동일한지 확인
- Service 포트가 올바른지 확인

## 📊 모니터링

### 리소스 사용량 확인
```bash
kubectl top pods -n cow-count
kubectl top nodes
```

### 이벤트 확인
```bash
kubectl get events -n cow-count --sort-by='.lastTimestamp'
```

## 🔐 보안 고려사항

1. **이미지 보안**: Private registry 사용 권장
2. **네트워크 정책**: NetworkPolicy 추가 고려
3. **Secret 관리**: 환경 변수를 Secret으로 관리
4. **RBAC**: ServiceAccount 및 Role 설정
5. **TLS**: Ingress에 인증서 설정 (Let's Encrypt 등)

## 📚 추가 리소스

- [Kubernetes 공식 문서](https://kubernetes.io/docs/)
- [Kustomize 가이드](https://kustomize.io/)
- [NGINX Ingress Controller](https://kubernetes.github.io/ingress-nginx/)
