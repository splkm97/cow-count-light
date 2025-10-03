# Frontend - 소 개체수 관리 시스템

React.js 기반 프론트엔드 애플리케이션입니다.

## 환경 변수

### REACT_APP_BACKEND_URL

백엔드 API의 URL을 지정합니다.

**기본값**: `http://${window.location.hostname}:8081/api`

**설정 방법:**

#### 로컬 개발
```bash
# .env 파일 생성
cp .env.example .env

# .env 파일 편집
REACT_APP_BACKEND_URL=http://localhost:8081/api
```

#### Docker 빌드
```bash
# 빌드 시 설정
docker build \
  --build-arg REACT_APP_BACKEND_URL="http://api.example.com/api" \
  -t cow-count-frontend .
```

#### Kubernetes
```yaml
env:
- name: REACT_APP_BACKEND_URL
  value: "http://cow-count-backend:8081/api"
```

## 실행 방법

### 로컬 개발
```bash
npm install
npm start
```

### 프로덕션 빌드
```bash
npm run build
```

### Docker
```bash
docker build -t cow-count-frontend .
docker run -p 3000:3000 cow-count-frontend
```

## API 엔드포인트

모든 API 요청은 `REACT_APP_BACKEND_URL`로 전송됩니다:

- `GET /count` - 현재 개체수 조회
- `POST /count/increase` - 1 증가
- `POST /count/decrease` - 1 감소
- `POST /count/increase-bulk` - 10 증가
- `POST /count/decrease-bulk` - 10 감소
