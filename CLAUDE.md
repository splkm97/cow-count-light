# Claude 개발 가이드

이 문서는 Claude AI가 cow-count-light 프로젝트를 이해하고 효과적으로 작업할 수 있도록 작성되었습니다.

## 프로젝트 개요

**소 개체수 관리 시스템**은 농장주가 소의 개체수를 실시간으로 조회하고 관리할 수 있는 풀스택 웹 애플리케이션입니다.

### 핵심 기능
1. 현재 소 개체수 조회
2. 소 개체수 증가
3. 소 개체수 감소

## 아키텍처

### 백엔드 (Go)
- **프레임워크**: Gorilla Mux
- **포트**: 8080
- **아키텍처 패턴**: 레이어드 아키텍처
  - `cmd/server`: 애플리케이션 진입점
  - `internal/handlers`: HTTP 요청 핸들러
  - `internal/models`: 데이터 모델
  - `internal/db`: 인메모리 데이터 저장소

### 프론트엔드 (React.js)
- **포트**: 3000 (개발 서버)
- **주요 라이브러리**:
  - React 18.x
  - Axios (HTTP 통신)
- **컴포넌트 구조**:
  - `App.js`: 루트 컴포넌트
  - `CowCounter.js`: 메인 카운터 컴포넌트
  - `api.js`: 백엔드 API 통신 서비스

## 데이터 플로우

```
사용자 → React UI → Axios → Go API → In-Memory Store
                              ↓
                        JSON Response
                              ↓
                         React State Update
```

## API 명세

### GET /api/count
현재 소 개체수를 조회합니다.

**응답:**
```json
{
  "success": true,
  "data": {
    "count": 0
  }
}
```

### POST /api/count/increase
소 개체수를 1 증가시킵니다.

**응답:**
```json
{
  "success": true,
  "message": "소 개체수가 증가했습니다",
  "data": {
    "count": 1
  }
}
```

### POST /api/count/decrease
소 개체수를 1 감소시킵니다 (0 이하로는 감소하지 않음).

**응답:**
```json
{
  "success": true,
  "message": "소 개체수가 감소했습니다",
  "data": {
    "count": 0
  }
}
```

## 파일별 역할

### 백엔드

- **`backend/cmd/server/main.go`**:
  - HTTP 서버 초기화
  - 라우팅 설정
  - CORS 미들웨어

- **`backend/internal/handlers/count.go`**:
  - API 핸들러 함수
  - 요청 처리 및 응답 생성

- **`backend/internal/models/cow.go`**:
  - 데이터 구조 정의 (CowCount, Response)

- **`backend/internal/db/store.go`**:
  - 인메모리 카운트 저장
  - 동시성 제어 (mutex)

### 프론트엔드

- **`frontend/src/App.js`**:
  - 메인 레이아웃
  - CowCounter 컴포넌트 렌더링

- **`frontend/src/components/CowCounter.js`**:
  - 카운터 UI 로직
  - 상태 관리 (useState, useEffect)
  - API 호출

- **`frontend/src/services/api.js`**:
  - Axios 기반 API 클라이언트
  - 백엔드 통신 추상화

## 개발 시 주의사항

### 백엔드 개발
1. **CORS 설정**: 프론트엔드(localhost:3000)에서 접근 가능하도록 설정됨
2. **동시성**: store.go의 mutex를 통해 race condition 방지
3. **에러 핸들링**: 현재는 기본적인 수준, 필요시 확장 가능

### 프론트엔드 개발
1. **프록시 설정**: package.json에 `"proxy": "http://localhost:8080"` 설정됨
2. **상태 관리**: 현재는 useState 사용, 복잡해지면 Context API 또는 Redux 고려
3. **에러 처리**: try-catch로 API 에러 처리, 사용자에게 메시지 표시

## 확장 가능성

### 데이터베이스 추가
현재는 인메모리 저장소를 사용하지만, 향후 다음과 같이 확장 가능:
- PostgreSQL, MySQL 등의 관계형 DB
- MongoDB 등의 NoSQL DB
- `backend/internal/db/store.go`를 DB 인터페이스로 변경

### 인증/인가
사용자 인증이 필요한 경우:
- JWT 토큰 기반 인증
- 백엔드: middleware 추가
- 프론트엔드: Axios interceptor로 토큰 관리

### 실시간 업데이트
WebSocket 또는 Server-Sent Events로 실시간 동기화 구현 가능

## 테스트

### 백엔드 테스트
```bash
cd backend
go test ./...
```

### 프론트엔드 테스트
```bash
cd frontend
npm test
```

## 배포

### 백엔드 빌드
```bash
cd backend
go build -o server cmd/server/main.go
./server
```

### 프론트엔드 빌드
```bash
cd frontend
npm run build
# build 폴더를 정적 파일 서버로 서빙
```

## 문제 해결

### 일반적인 이슈

1. **CORS 에러**:
   - 백엔드 서버가 실행 중인지 확인
   - CORS 미들웨어 설정 확인

2. **연결 거부**:
   - 백엔드 포트 8080 사용 중인지 확인
   - 프론트엔드에서 올바른 API URL 사용 확인

3. **의존성 문제**:
   - Go: `go mod tidy` 실행
   - React: `npm install` 재실행

## AI 작업 시 참고사항

1. **코드 스타일**:
   - Go: 표준 Go 포맷팅 (gofmt)
   - React: 함수형 컴포넌트와 Hooks 사용

2. **컨벤션**:
   - 변수명: camelCase (JS), camelCase (Go)
   - 파일명: kebab-case (CSS), PascalCase (React 컴포넌트)

3. **우선순위**:
   - 코드 간결성과 가독성
   - 에러 처리
   - 사용자 경험

## 버전 정보

- Go: 1.19+
- Node.js: 16.x+
- React: 18.2.0
- Gorilla Mux: 1.8.1
