# 소 개체수 관리 시스템 (Cow Count Management System)

대한민국 농장의 소 개체수를 조회하고 관리하는 웹 애플리케이션입니다.

## 기능 (Features)

- **소 개체수 조회**: 현재 농장의 총 소 개체수를 확인할 수 있습니다
- **개체수 증가**: 농장주가 소의 수를 늘릴 수 있습니다
- **개체수 감소**: 농장주가 소의 수를 줄일 수 있습니다

## 프로젝트 개요 (Project Overview)

이 프로젝트는 농장주가 간편하게 소의 개체수를 실시간으로 관리할 수 있도록 돕는 웹 기반 시스템입니다.

## 프로젝트 동기 (Motivation)

본 프로젝트의 동기는 농장주의 아들인 개발자가 매번 "아버지 소의 수가 몇마리나 되지?" 라는 의문을 가짐으로 시작되었다.

## 기술 스택 (Tech Stack)

### 백엔드 (Backend)
- **Go 1.x**: 고성능 백엔드 서버
- **Gorilla Mux**: HTTP 라우팅

### 프론트엔드 (Frontend)
- **React.js 18.x**: 사용자 인터페이스
- **Axios**: HTTP 클라이언트
- **CSS3**: 스타일링

## 프로젝트 구조 (Project Structure)

```
cow-count-light/
├── backend/                 # Go 백엔드
│   ├── cmd/
│   │   └── server/
│   │       └── main.go     # 서버 진입점
│   ├── internal/
│   │   ├── handlers/       # HTTP 핸들러
│   │   │   └── count.go
│   │   ├── models/         # 데이터 모델
│   │   │   └── cow.go
│   │   └── db/            # 데이터 저장소
│   │       └── store.go
│   ├── pkg/               # 공용 패키지
│   ├── go.mod
│   └── go.sum
│
├── frontend/              # React.js 프론트엔드
│   ├── public/
│   │   └── index.html
│   ├── src/
│   │   ├── components/    # React 컴포넌트
│   │   │   ├── CowCounter.js
│   │   │   └── CowCounter.css
│   │   ├── services/      # API 서비스
│   │   │   └── api.js
│   │   ├── App.js
│   │   ├── App.css
│   │   ├── index.js
│   │   └── index.css
│   └── package.json
│
└── README.md
```

## API 엔드포인트 (API Endpoints)

| 메서드 | 엔드포인트 | 설명 |
|--------|-----------|------|
| GET | `/api/count` | 현재 소 개체수 조회 |
| POST | `/api/count/increase` | 소 개체수 증가 |
| POST | `/api/count/decrease` | 소 개체수 감소 |

## 실행 방법 (How to Run)

### 백엔드 실행

```bash
cd backend
go run cmd/server/main.go
```

서버는 `http://localhost:8080`에서 실행됩니다.

### 프론트엔드 실행

```bash
cd frontend
npm install
npm start
```

프론트엔드는 `http://localhost:3000`에서 실행됩니다.

## 개발 환경 (Development Environment)

- Go 1.19 이상
- Node.js 16.x 이상
- npm 또는 yarn

## 라이센스 (License)

MIT License
