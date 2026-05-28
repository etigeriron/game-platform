# game-platform - 게임 백엔드 플랫폼 기획서

> **프로젝트명**: game-platform
> **프로젝트 종류**: 멀티게임 백엔드 플랫폼 (Game Backend Platform)
> **언어**: Go 1.24
> **작성일**: 2026-03-03
> **버전**: v1.0

---

## 목차

1. [유사 프로젝트 분석](#1-유사-프로젝트-분석)
2. [전체 기능 명세](#2-전체-기능-명세)
3. [기술 스택 추천](#3-기술-스택-추천)
4. [시스템 아키텍처 설계](#4-시스템-아키텍처-설계)
5. [데이터 모델 설계](#5-데이터-모델-설계)
6. [API 설계](#6-api-설계)
7. [프로젝트 폴더 구조](#7-프로젝트-폴더-구조)
8. [구현 로드맵](#8-구현-로드맵)
9. [환경 설정](#9-환경-설정)
10. [리스크 평가](#10-리스크-평가)

---

## 1. 유사 프로젝트 분석

### 1.1 오픈소스 프로젝트

| 프로젝트 | 언어 | GitHub Stars | 주요 특징 | 장점 | 단점 |
|----------|------|-------------|-----------|------|------|
| **Nakama** (Heroic Labs) | Go | 9k+ | 분산 소셜/리얼타임 게임 서버 | Go/Lua/TS 확장, 매치메이킹, 리더보드, 인앱결제, 10M+ MAU 검증 | 플랫폼 운영 기능(배너/이벤트/점검 등) 부족 |
| **Agones** (Google) | Go | 6k+ | K8s 기반 게임서버 호스팅/스케일링 | 자동 스케일링, 멀티클러스터 | 게임 서버 오케스트레이션에 특화, BaaS 기능 없음 |
| **nano** (lonng) | Go | 2.5k+ | 경량 고성능 게임 서버 프레임워크 | 빠른 프로토타이핑, 경량 | 생태계 작음, 운영 도구 없음 |
| **go-saas** | Go | 500+ | SaaS 멀티테넌시 프레임워크 | 멀티테넌트 패턴 구현체 | 게임 특화 기능 없음 |

### 1.2 상용 플랫폼

| 플랫폼 | 주요 특징 | 배치 모델 | 가격 정책 |
|--------|-----------|-----------|-----------|
| **PlayFab** (Microsoft) | 플레이어 관리, 게임 이코노미, 매치메이킹, LiveOps, 분석 | SaaS (멀티테넌트) | API 호출 + 스토리지 + 이벤트 복합 과금 |
| **AccelByte** | 로비, 매치메이킹, 시즌패스, 런처, 크로스플랫폼 | 싱글테넌트 (전용 환경) | Peak CCU 기반 과금 |
| **Metaplay** | LiveOps, 게임 이코노미, 분석, A/B 테스트, 원격 설정 | 하이브리드 | 커스텀 |
| **BACKND** (한국) | 서버리스 게임 백엔드, 쿠폰, 랭킹, 우편함, 결제 | SaaS | 트래픽 기반 |
| **Beamable** | 인벤토리, 통화, 리더보드, 토너먼트, 소셜 | SaaS | 티어별 |

### 1.3 분석 결론

- **Nakama**가 가장 가까운 오픈소스 참조 모델이지만, **플랫폼 운영 기능**(배너, 이벤트, 점검, 쿠폰, 어드민)은 직접 구축 필요
- **AccelByte**의 싱글테넌트 + 커스터마이징 레이어 구조가 멀티게임 아키텍처의 좋은 참조
- **BACKND**의 한국 시장 특화 기능(쿠폰, 우편함, 랭킹)이 game-platform이 채워야 할 기능 리스트의 좋은 참조
- 상용 플랫폼들의 공통 패턴: **Core Services** (80%) + **Customization Layer** (20%)

---

## 2. 전체 기능 명세

### 2.1 MVP (Phase 1-3, 약 12주)

#### 2.1.1 인증/계정 시스템
- 소셜 로그인 (Google, Apple, Facebook, Kakao)
- 게스트 로그인 (디바이스 ID 기반)
- JWT 기반 토큰 인증 (Access Token + Refresh Token)
- 계정 연동 (게스트 -> 소셜 계정 바인딩)
- 다중 디바이스 로그인 관리
- 이용약관 동의 관리

#### 2.1.2 게임 관리 (멀티게임)
- 게임(앱) 등록/관리 (Game ID, API Key 발급)
- 게임별 독립된 설정 관리
- 게임별 클라이언트 버전 관리
- 강제 업데이트 / 권장 업데이트 설정
- 게임별 API Rate Limiting

#### 2.1.3 배너 관리
- 배너 CRUD (이미지, 링크, 노출 기간)
- 롤링 배너 (순환 노출, 노출 순서/가중치 설정)
- 배너 타겟팅 (게임별, 플랫폼별, 지역별)
- 배너 스케줄링 (시작/종료 시간)
- 배너 클릭 통계

#### 2.1.4 이벤트 관리
- 이벤트 CRUD (제목, 내용, 기간, 보상)
- 이벤트 스케줄링
- 이벤트 참여 조건 설정
- 이벤트 보상 지급
- 이벤트 참여 이력 관리

#### 2.1.5 푸시 알림
- FCM (Android) / APNs (iOS) 통합
- 스케줄 푸시 (예약 발송)
- 타겟 푸시 (세그먼트별, 개인별)
- 토픽 기반 푸시
- 푸시 발송 이력/통계
- 푸시 템플릿 관리

#### 2.1.6 상품/결제 시스템
- 상품 등록/관리 (인앱 상품, 패키지)
- Apple App Store / Google Play Store 영수증 검증
- 결제 이력 관리
- 환불 처리
- 결제 Webhook 처리
- 상품 가격 정책 (지역별, 프로모션)

#### 2.1.7 점검 모드
- 게임별 점검 ON/OFF
- 점검 스케줄링
- 점검 공지 메시지 설정 (다국어)
- 화이트리스트 (특정 IP/계정 접속 허용)
- 긴급 점검 모드

#### 2.1.8 어드민 (운영 툴)
- 관리자 계정/권한 관리 (RBAC)
- 게임 관리 대시보드
- 유저 조회/관리 (밴/언밴, 데이터 조회)
- 각 기능별 관리 화면 (배너, 이벤트, 푸시, 상품 등)
- 운영 로그 (감사 로그)
- 기본 통계 대시보드

### 2.2 V2 (Phase 4-5, 약 8주)

#### 2.2.1 게임 통계/분석
- DAU / MAU / CCU 트래킹
- 리텐션 분석 (D1, D3, D7, D14, D30)
- 매출 분석 (ARPU, ARPPU, LTV)
- 퍼널 분석
- 커스텀 이벤트 트래킹
- 실시간 대시보드

#### 2.2.2 인게임 우편함
- 개인 우편 발송
- 전체 우편 발송 (브로드캐스트)
- 우편 첨부 아이템/통화
- 우편 만료 처리
- 우편 수신/열람 이력

#### 2.2.3 쿠폰 시스템
- 쿠폰 생성 (일회용, 다회용, 시리얼)
- 쿠폰 사용 조건 (기간, 횟수, 대상)
- 쿠폰 보상 지급
- 쿠폰 사용 이력/통계

#### 2.2.4 리더보드/랭킹
- 글로벌/게임별 리더보드
- 시즌별 리더보드 (주간, 월간, 시즌)
- 친구 랭킹
- 길드 랭킹
- 리더보드 초기화 스케줄

#### 2.2.5 Remote Config (원격 설정)
- 게임별 Key-Value 설정 관리
- 설정 버전 관리 / 롤백
- 조건부 설정 (유저 세그먼트별)
- A/B 테스트 연동

### 2.3 V3 (Phase 6+, 추가 로드맵)

#### 2.3.1 소셜 기능
- 친구 시스템 (추가, 삭제, 차단)
- 길드/클랜 시스템
- 채팅 (1:1, 그룹, 글로벌)
- 소셜 피드

#### 2.3.2 매치메이킹
- 스킬 기반 매칭 (ELO/Glicko)
- 방 기반 매칭
- 커스텀 매칭 규칙
- 매칭 대기열 관리

#### 2.3.3 시즌/배틀패스
- 시즌 관리 (기간, 보상 테이블)
- 무료/유료 패스
- 보상 잠금/해제 로직
- 시즌 히스토리

#### 2.3.4 A/B 테스트
- 실험 설정 (변형, 비율, 대상)
- 지표 트래킹
- 통계적 유의성 판정
- Feature Flag 연동

#### 2.3.5 고급 운영 기능
- CS 도구 (고객 상담 지원)
- 치트 감지/차단
- 자동화 규칙 엔진 (이벤트 트리거 기반 자동 동작)
- 다국어(i18n) 관리
- CDN 연동 (게임 리소스 배포)
- 공지사항 시스템

---

## 3. 기술 스택 추천

### 3.1 핵심 기술 스택

| 카테고리 | 선택 | 대안 | 선택 이유 |
|----------|------|------|-----------|
| **언어** | Go 1.24 | - | 요구사항. 고성능 동시성, 컴파일 바이너리, 클라우드 네이티브 생태계 |
| **HTTP 프레임워크** | **Gin** | Echo, Fiber | 81k+ Stars, Go 개발자 48% 사용. net/http 호환. 성능 차이 미미(34k vs 36k rps)하나 생태계/미들웨어 압도적 |
| **ORM** | **ent** | GORM, sqlc | 코드 생성 기반으로 리플렉션 없이 빠름. 복잡한 관계 모델링에 강점. Facebook 개발. 타입 세이프 |
| **DB** | **PostgreSQL** | MySQL | JSON 지원, 파티셔닝, Row-Level Security(멀티테넌시), 고급 인덱싱 |
| **캐시** | **Redis** (go-redis/redis) | Memcached | 다양한 자료구조, Pub/Sub, Sorted Set(리더보드), TTL, Lua 스크립팅 |
| **메시지 큐** | **NATS** | RabbitMQ, Kafka | Go 네이티브, 경량, 저지연, 설치/운영 간편. JetStream으로 영속성 지원 |
| **인증 (OAuth)** | **Goth** + golang.org/x/oauth2 | go-pkgz/auth | Google/Apple/Facebook/Kakao 등 30+ 프로바이더. 활발한 유지보수 |
| **JWT** | **golang-jwt/jwt** | auth0/go-jwt-middleware | Go 커뮤니티 표준. v5 안정화 |
| **권한 관리** | **Casbin** | 자체 구현 | ACL/RBAC/ABAC 모델 지원. Echo/Gin 미들웨어 제공. 정책 파일 기반 유연한 관리 |
| **푸시 알림** | **appleboy/gorush** + go-fcm | Firebase Admin SDK | Go 전용 푸시 서버. FCM + APNs 동시 지원. 대량 발송에 최적화 |
| **결제 검증** | 자체 구현 + **stripe-go** | - | App Store/Play Store 서버사이드 영수증 검증 직접 구현 + 웹 결제용 Stripe |
| **DI** | **Wire** (Google) | Uber Fx | 컴파일 타임 코드 생성. 런타임 오버헤드 없음. 명시적이고 디버깅 쉬움 |
| **DB 마이그레이션** | **Atlas** + goose | golang-migrate | 선언적 스키마 관리("Terraform for DB"). goose 포맷 호환 |
| **API 문서** | **swaggo/swag** | go-swagger | Gin 네이티브 통합. 어노테이션 기반 자동 생성. Go 개발자 70%+ 채택 |
| **로깅** | **zerolog** | zap, logrus | 제로 할당 JSON 구조화 로깅. 가장 빠른 성능 |
| **모니터링** | **OpenTelemetry** + Prometheus + Grafana | Datadog, NewRelic | 오픈소스 표준. 트레이싱/메트릭/로깅 통합. 벤더 락인 없음 |
| **태스크 스케줄러** | **robfig/cron** | go-co-op/gocron | 크론 표현식 지원. 스케줄 푸시/이벤트/배너 스케줄링에 사용 |
| **설정 관리** | **Viper** | envconfig | 다양한 포맷 지원 (YAML, ENV, JSON). 핫 리로딩 지원 |
| **검증** | **go-playground/validator** | ozzo-validation | 태그 기반 구조체 검증. Gin 기본 내장 |
| **테스트** | **testify** + gomock | goconvey | assertion + mock 표준. 학습 곡선 낮음 |
| **린터** | **golangci-lint** | - | 50+ 린터 통합. CI/CD 필수 도구 |
| **컨테이너** | **Docker** + Docker Compose | Podman | 개발/배포 표준. K8s 호환 |
| **CI/CD** | **GitHub Actions** | GitLab CI, Jenkins | GitHub 생태계 통합. 무료 러너 |

### 3.2 어드민 프론트엔드

| 카테고리 | 선택 | 선택 이유 |
|----------|------|-----------|
| **프레임워크** | React + TypeScript | 생태계 최대, 컴포넌트 재사용성 |
| **어드민 UI** | React Admin | 관리자 패널 특화. CRUD 자동 생성. REST/GraphQL 지원 |
| **차트** | Recharts 또는 Apache ECharts | 통계 대시보드용. 커스터마이징 유연 |

### 3.3 기술 선택 비교 상세

#### HTTP 프레임워크: Gin vs Echo vs Fiber

| 항목 | Gin | Echo | Fiber |
|------|-----|------|-------|
| Stars | 81k+ | 30k+ | 35k+ |
| 기반 | net/http | net/http | fasthttp |
| 성능 (rps) | ~34k | ~34k | ~36k |
| 미들웨어 생태계 | 매우 풍부 | 풍부 | 보통 |
| net/http 호환 | 완전 호환 | 완전 호환 | 비호환 (fasthttp) |
| 학습 곡선 | 낮음 | 낮음 | 낮음 (Express.js 유사) |
| 엔터프라이즈 검증 | 매우 높음 | 높음 | 보통 |

**결론**: Gin 선택. 성능 차이가 미미한 상황에서 생태계, 호환성, 검증 수준이 가장 높음. Fiber는 fasthttp 기반이라 표준 Go 생태계 라이브러리와 호환 문제가 있을 수 있음.

#### ORM: ent vs GORM vs sqlc

| 항목 | ent | GORM | sqlc |
|------|-----|------|------|
| 접근 방식 | 코드 생성 (스키마 정의) | 리플렉션 기반 ORM | SQL -> Go 코드 생성 |
| 타입 안전성 | 매우 높음 | 보통 (interface{}) | 높음 |
| 성능 | 빠름 (리플렉션 없음) | 보통 | 매우 빠름 (raw SQL급) |
| 관계 모델링 | 매우 강력 (그래프 기반) | 보통 | 수동 |
| 마이그레이션 | Atlas 통합 | 내장 | 외부 도구 필요 |
| 학습 곡선 | 중간 | 낮음 | 낮음 (SQL 필요) |

**결론**: ent 선택. 게임 플랫폼의 복잡한 관계(유저-게임-상품-결제-이벤트 등)를 타입 세이프하게 모델링. Atlas 마이그레이션과 자연스러운 통합. 코드 생성으로 런타임 오버헤드 없음.

---

## 4. 시스템 아키텍처 설계

### 4.1 전체 아키텍처 개요

```
                        ┌──────────────────────────────────────────┐
                        │            클라이언트 (게임앱)              │
                        │   Game A  │  Game B  │  Game C  │  ...   │
                        └──────────────┬───────────────────────────┘
                                       │
                                       ▼
                        ┌──────────────────────────────────────────┐
                        │           API Gateway / Load Balancer     │
                        │      (Nginx / Traefik / Cloud LB)        │
                        └──────────────┬───────────────────────────┘
                                       │
                    ┌──────────────────┼──────────────────┐
                    ▼                  ▼                  ▼
            ┌──────────────┐  ┌──────────────┐  ┌──────────────┐
            │  Platform    │  │   Game       │  │   Admin      │
            │  API Server  │  │  API Server  │  │  API Server  │
            │  (공통 기능)  │  │ (게임별 로직) │  │  (운영 툴)    │
            └──────┬───────┘  └──────┬───────┘  └──────┬───────┘
                   │                 │                  │
                   └─────────────────┼──────────────────┘
                                     │
                    ┌────────────────┼────────────────────┐
                    ▼                ▼                    ▼
            ┌──────────────┐  ┌──────────────┐  ┌──────────────┐
            │   Service    │  │   Service    │  │   Service    │
            │    Layer     │  │    Layer     │  │    Layer     │
            │ (비즈니스)    │  │ (비즈니스)    │  │ (비즈니스)    │
            └──────┬───────┘  └──────┬───────┘  └──────┬───────┘
                   │                 │                  │
                   └─────────────────┼──────────────────┘
                                     │
              ┌──────────────────────┼──────────────────────┐
              ▼                      ▼                      ▼
      ┌──────────────┐      ┌──────────────┐      ┌──────────────┐
      │  PostgreSQL   │      │    Redis     │      │    NATS      │
      │  (메인 DB)    │      │   (캐시/큐)   │      │  (메시지 브로커) │
      └──────────────┘      └──────────────┘      └──────────────┘
```

### 4.2 멀티게임 아키텍처 패턴

**Shared Platform + Per-Game Isolation** 패턴을 채택한다.

```
┌─────────────────────────────────────────────────────────────┐
│                    game-platform                              │
│                                                               │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │                 Shared Platform Core                      │ │
│  │  ┌───────┐ ┌───────┐ ┌───────┐ ┌───────┐ ┌───────────┐ │ │
│  │  │ Auth  │ │ Push  │ │ Pay   │ │ Admin │ │ Analytics │ │ │
│  │  └───────┘ └───────┘ └───────┘ └───────┘ └───────────┘ │ │
│  └─────────────────────────────────────────────────────────┘ │
│                                                               │
│  ┌──────────────┐ ┌──────────────┐ ┌──────────────┐         │
│  │  Game A       │ │  Game B       │ │  Game C       │         │
│  │  ┌──────────┐ │ │  ┌──────────┐ │ │  ┌──────────┐ │         │
│  │  │ Banner   │ │ │  │ Banner   │ │ │  │ Banner   │ │         │
│  │  │ Event    │ │ │  │ Event    │ │ │  │ Event    │ │         │
│  │  │ Config   │ │ │  │ Config   │ │ │  │ Config   │ │         │
│  │  │ Leaderbd │ │ │  │ Leaderbd │ │ │  │ Leaderbd │ │         │
│  │  └──────────┘ │ │  └──────────┘ │ │  └──────────┘ │         │
│  └──────────────┘ └──────────────┘ └──────────────┘         │
└─────────────────────────────────────────────────────────────┘
```

#### 격리 전략

| 구분 | 전략 | 설명 |
|------|------|------|
| **데이터 격리** | Schema-per-game + 공유 스키마 | 공통 테이블(users, payments)은 공유. 게임별 데이터(banners, events, configs)는 `game_id` 컬럼으로 논리 격리 |
| **API 격리** | Header 기반 라우팅 | `X-Game-ID` 헤더 또는 URL prefix (`/v1/games/{game_id}/...`)로 게임 식별 |
| **캐시 격리** | Key prefix | Redis key에 `game:{game_id}:` prefix 적용 |
| **설정 격리** | 게임별 설정 테이블 | 각 게임마다 독립적인 Remote Config |
| **권한 격리** | RBAC + 게임 스코프 | 관리자 권한에 게임 스코프 추가. 특정 게임만 관리 가능 |

#### 왜 이 패턴인가?

1. **성능**: 데이터베이스를 분리하지 않으므로 연결 풀 오버헤드 없음. 인덱스로 충분히 빠른 조회 가능
2. **운영 편의**: 단일 배포 단위로 모든 게임 서비스. 인프라 관리 비용 최소화
3. **확장성**: 게임 수 증가 시 Read Replica 추가 또는 DB 샤딩으로 대응 가능
4. **격리**: PostgreSQL Row-Level Security로 데이터 격리 보장 가능

### 4.3 내부 아키텍처 (Clean Architecture 기반)

```
┌──────────────────────────────────────────────────────┐
│                    Delivery Layer                      │
│  ┌─────────┐  ┌─────────┐  ┌─────────┐              │
│  │   HTTP   │  │  gRPC   │  │  NATS   │              │
│  │ Handler  │  │ Handler │  │ Consumer│              │
│  └────┬─────┘  └────┬────┘  └────┬────┘              │
│       │              │            │                    │
│       └──────────────┼────────────┘                    │
│                      ▼                                 │
│  ┌──────────────────────────────────────────────────┐ │
│  │              Application Layer                     │ │
│  │          (Use Cases / Services)                    │ │
│  │                                                    │ │
│  │  AuthService, BannerService, EventService,        │ │
│  │  PushService, PaymentService, AdminService, ...   │ │
│  └──────────────────┬───────────────────────────────┘ │
│                     │                                  │
│                     ▼                                  │
│  ┌──────────────────────────────────────────────────┐ │
│  │               Domain Layer                         │ │
│  │       (Entities, Value Objects, Interfaces)        │ │
│  │                                                    │ │
│  │  User, Game, Banner, Event, Product, Payment, ... │ │
│  │  Repository Interfaces, Service Interfaces        │ │
│  └──────────────────────────────────────────────────┘ │
│                                                        │
│  ┌──────────────────────────────────────────────────┐ │
│  │            Infrastructure Layer                    │ │
│  │  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐    │ │
│  │  │ DB Repo│ │ Cache  │ │ FCM/   │ │ Store  │    │ │
│  │  │ (ent)  │ │ (Redis)│ │ APNs   │ │ Verify │    │ │
│  │  └────────┘ └────────┘ └────────┘ └────────┘    │ │
│  └──────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────┘
```

### 4.4 미들웨어 체인

```
Request
  │
  ├─ RequestID Middleware (요청 추적)
  ├─ Logger Middleware (요청 로깅)
  ├─ Recovery Middleware (패닉 복구)
  ├─ CORS Middleware
  ├─ RateLimit Middleware (게임별 Rate Limiting)
  ├─ GameContext Middleware (X-Game-ID 파싱 및 검증)
  ├─ Auth Middleware (JWT 검증)
  ├─ Permission Middleware (Casbin RBAC 확인)
  │
  ▼
Handler → Service → Repository → DB
```

---

## 5. 데이터 모델 설계

### 5.1 핵심 엔티티

#### 공통 (Shared)

```
[Game] - 게임/앱 등록 정보
├── id              UUID (PK)
├── name            string
├── package_name    string (번들 ID)
├── api_key         string (API 인증용)
├── api_secret      string (서버간 통신용)
├── status          enum (active, inactive, maintenance)
├── settings        jsonb (게임별 설정)
├── created_at      timestamp
└── updated_at      timestamp

[User] - 유저 계정
├── id              UUID (PK)
├── status          enum (active, banned, withdrawn)
├── last_login_at   timestamp
├── created_at      timestamp
└── updated_at      timestamp

[UserAuth] - 소셜 인증 정보 (1:N with User)
├── id              UUID (PK)
├── user_id         UUID (FK -> User)
├── provider        enum (google, apple, facebook, kakao, guest)
├── provider_id     string (소셜 프로바이더에서의 유저 ID)
├── email           string (nullable)
├── created_at      timestamp
└── updated_at      timestamp

[UserGame] - 유저-게임 매핑 (M:N)
├── id              UUID (PK)
├── user_id         UUID (FK -> User)
├── game_id         UUID (FK -> Game)
├── nickname        string
├── level           int
├── data            jsonb (게임별 유저 데이터)
├── created_at      timestamp
└── updated_at      timestamp

[Admin] - 관리자 계정
├── id              UUID (PK)
├── email           string (unique)
├── password_hash   string
├── name            string
├── role            enum (super_admin, admin, operator, viewer)
├── game_scopes     UUID[] (관리 가능한 게임 ID 목록)
├── status          enum (active, inactive)
├── created_at      timestamp
└── updated_at      timestamp
```

#### 배너/이벤트 (게임별)

```
[Banner] - 배너
├── id              UUID (PK)
├── game_id         UUID (FK -> Game)
├── title           string
├── image_url       string
├── link_url        string (nullable)
├── link_type       enum (internal, external, webview)
├── position        enum (main, popup, bottom, etc.)
├── priority        int (정렬 순서)
├── is_rolling      boolean
├── platform        enum (all, ios, android)
├── start_at        timestamp
├── end_at          timestamp
├── status          enum (draft, active, inactive)
├── click_count     bigint (default 0)
├── created_at      timestamp
└── updated_at      timestamp

[Event] - 이벤트
├── id              UUID (PK)
├── game_id         UUID (FK -> Game)
├── title           string
├── description     text
├── event_type      enum (attendance, mission, collect, etc.)
├── image_url       string (nullable)
├── rewards         jsonb (보상 정보)
├── conditions      jsonb (참여 조건)
├── max_participants int (nullable, 최대 참여자수)
├── start_at        timestamp
├── end_at          timestamp
├── status          enum (draft, active, ended, inactive)
├── created_at      timestamp
└── updated_at      timestamp

[EventParticipation] - 이벤트 참여 이력
├── id              UUID (PK)
├── event_id        UUID (FK -> Event)
├── user_id         UUID (FK -> User)
├── game_id         UUID (FK -> Game)
├── progress        jsonb (진행 상황)
├── rewarded        boolean
├── rewarded_at     timestamp (nullable)
├── created_at      timestamp
└── updated_at      timestamp
```

#### 푸시 알림

```
[PushToken] - 디바이스 푸시 토큰
├── id              UUID (PK)
├── user_id         UUID (FK -> User)
├── game_id         UUID (FK -> Game)
├── platform        enum (ios, android)
├── token           string
├── is_active       boolean
├── created_at      timestamp
└── updated_at      timestamp

[PushTemplate] - 푸시 템플릿
├── id              UUID (PK)
├── game_id         UUID (FK -> Game)
├── name            string
├── title           string
├── body            string
├── data            jsonb (커스텀 데이터)
├── created_at      timestamp
└── updated_at      timestamp

[PushSchedule] - 스케줄 푸시
├── id              UUID (PK)
├── game_id         UUID (FK -> Game)
├── template_id     UUID (FK -> PushTemplate, nullable)
├── title           string
├── body            string
├── target_type     enum (all, segment, user_list, topic)
├── target_value    jsonb (대상 정보)
├── scheduled_at    timestamp
├── sent_at         timestamp (nullable)
├── status          enum (pending, sending, sent, failed, cancelled)
├── total_count     bigint
├── success_count   bigint
├── fail_count      bigint
├── created_at      timestamp
└── updated_at      timestamp
```

#### 상품/결제

```
[Product] - 상품
├── id              UUID (PK)
├── game_id         UUID (FK -> Game)
├── name            string
├── description     text
├── product_type    enum (consumable, non_consumable, subscription)
├── store_product_id string (스토어 상품 ID)
├── price           decimal
├── currency        string (KRW, USD, etc.)
├── rewards         jsonb (지급 아이템/통화 정보)
├── is_active       boolean
├── sort_order      int
├── created_at      timestamp
└── updated_at      timestamp

[Payment] - 결제 이력
├── id              UUID (PK)
├── user_id         UUID (FK -> User)
├── game_id         UUID (FK -> Game)
├── product_id      UUID (FK -> Product)
├── store           enum (apple, google, stripe)
├── transaction_id  string (스토어 트랜잭션 ID)
├── receipt         text (영수증 원본)
├── amount          decimal
├── currency        string
├── status          enum (pending, completed, refunded, failed)
├── refund_reason   text (nullable)
├── verified_at     timestamp (nullable)
├── created_at      timestamp
└── updated_at      timestamp
```

#### 점검/버전

```
[Maintenance] - 점검 정보
├── id              UUID (PK)
├── game_id         UUID (FK -> Game)
├── title           jsonb (다국어: {"ko":"...", "en":"...", "ja":"..."})
├── message         jsonb (다국어)
├── start_at        timestamp
├── end_at          timestamp
├── is_emergency    boolean
├── whitelist_ips   text[] (허용 IP 목록)
├── whitelist_users UUID[] (허용 유저 목록)
├── status          enum (scheduled, active, ended)
├── created_at      timestamp
└── updated_at      timestamp

[AppVersion] - 앱 버전 관리
├── id              UUID (PK)
├── game_id         UUID (FK -> Game)
├── platform        enum (ios, android)
├── version         string (1.2.3)
├── min_version     string (강제 업데이트 최소 버전)
├── store_url       string (스토어 링크)
├── release_note    text
├── created_at      timestamp
└── updated_at      timestamp
```

### 5.2 V2 추가 엔티티

```
[Mail] - 인게임 우편
├── id, game_id, sender_type (system/admin),
├── target_type (all/segment/user), target_value
├── title, body, attachments (jsonb),
├── expires_at, created_at

[MailReceipt] - 우편 수신 이력
├── id, mail_id, user_id, read_at, claimed_at

[Coupon] - 쿠폰
├── id, game_id, code, coupon_type (single/serial)
├── rewards (jsonb), max_uses, current_uses
├── conditions (jsonb), start_at, end_at, status

[CouponUsage] - 쿠폰 사용 이력
├── id, coupon_id, user_id, used_at

[Leaderboard] - 리더보드 정의
├── id, game_id, name, reset_schedule, sort_order (asc/desc)
├── season_start, season_end, status

[LeaderboardEntry] - 리더보드 엔트리
├── id, leaderboard_id, user_id, score, rank, metadata (jsonb)
├── updated_at

[RemoteConfig] - 원격 설정
├── id, game_id, key, value (jsonb), version
├── conditions (jsonb), status, created_at, updated_at

[AnalyticsEvent] - 분석 이벤트 (시계열 데이터)
├── id, game_id, user_id, event_name, properties (jsonb)
├── session_id, platform, app_version, created_at
```

### 5.3 인덱스 전략

| 테이블 | 인덱스 | 용도 |
|--------|--------|------|
| user_auth | (provider, provider_id) UNIQUE | 소셜 로그인 조회 |
| user_game | (user_id, game_id) UNIQUE | 유저-게임 매핑 조회 |
| banner | (game_id, status, start_at, end_at) | 활성 배너 조회 |
| event | (game_id, status, start_at, end_at) | 활성 이벤트 조회 |
| push_token | (user_id, game_id, platform) | 푸시 토큰 조회 |
| payment | (user_id, game_id, created_at) | 결제 이력 조회 |
| payment | (transaction_id, store) UNIQUE | 중복 결제 방지 |
| maintenance | (game_id, status) | 점검 상태 조회 |
| analytics_event | (game_id, event_name, created_at) | 이벤트 분석 조회 |

---

## 6. API 설계

### 6.1 API 규칙

- **Base URL**: `https://api.game-platform.com/v1`
- **인증**: `Authorization: Bearer {jwt_token}`
- **게임 식별**: `X-Game-ID: {game_uuid}` 또는 URL path `/v1/games/{game_id}/...`
- **응답 형식**: JSON
- **페이지네이션**: cursor 기반 (`?cursor=xxx&limit=20`)
- **에러 응답**: 표준화된 에러 코드 체계

#### 공통 응답 포맷

```json
// 성공
{
  "success": true,
  "data": { ... },
  "meta": {
    "cursor": "next_cursor_value",
    "has_more": true
  }
}

// 에러
{
  "success": false,
  "error": {
    "code": "AUTH_TOKEN_EXPIRED",
    "message": "Access token has expired",
    "details": { ... }
  }
}
```

#### 에러 코드 체계

| 코드 | HTTP Status | 설명 |
|------|-------------|------|
| AUTH_* | 401 | 인증 관련 (TOKEN_EXPIRED, INVALID_TOKEN, ...) |
| PERM_* | 403 | 권한 관련 (INSUFFICIENT_PERMISSION, ...) |
| NOT_FOUND_* | 404 | 리소스 없음 |
| VALIDATION_* | 400 | 입력값 검증 실패 |
| CONFLICT_* | 409 | 충돌 (중복 등) |
| RATE_LIMIT_* | 429 | 요청 제한 초과 |
| MAINTENANCE_* | 503 | 점검 중 |
| INTERNAL_* | 500 | 서버 내부 오류 |

### 6.2 클라이언트 API (게임앱에서 호출)

#### 인증

| Method | Path | 설명 |
|--------|------|------|
| POST | `/v1/auth/login/social` | 소셜 로그인 |
| POST | `/v1/auth/login/guest` | 게스트 로그인 |
| POST | `/v1/auth/refresh` | 토큰 갱신 |
| POST | `/v1/auth/link` | 계정 연동 (게스트 -> 소셜) |
| POST | `/v1/auth/logout` | 로그아웃 |
| DELETE | `/v1/auth/withdraw` | 회원 탈퇴 |

#### 게임 정보

| Method | Path | 설명 |
|--------|------|------|
| GET | `/v1/games/{game_id}/init` | 게임 초기 데이터 (점검, 버전, 설정 등 통합) |
| GET | `/v1/games/{game_id}/version` | 앱 버전 확인 |
| GET | `/v1/games/{game_id}/maintenance` | 점검 상태 확인 |
| GET | `/v1/games/{game_id}/config` | Remote Config 조회 |

#### 배너

| Method | Path | 설명 |
|--------|------|------|
| GET | `/v1/games/{game_id}/banners` | 활성 배너 목록 |
| POST | `/v1/games/{game_id}/banners/{id}/click` | 배너 클릭 기록 |

#### 이벤트

| Method | Path | 설명 |
|--------|------|------|
| GET | `/v1/games/{game_id}/events` | 활성 이벤트 목록 |
| GET | `/v1/games/{game_id}/events/{id}` | 이벤트 상세 |
| POST | `/v1/games/{game_id}/events/{id}/participate` | 이벤트 참여 |
| POST | `/v1/games/{game_id}/events/{id}/claim` | 보상 수령 |

#### 상품/결제

| Method | Path | 설명 |
|--------|------|------|
| GET | `/v1/games/{game_id}/products` | 상품 목록 |
| POST | `/v1/games/{game_id}/payments/verify` | 영수증 검증 |
| GET | `/v1/games/{game_id}/payments/history` | 결제 이력 |

#### 푸시

| Method | Path | 설명 |
|--------|------|------|
| POST | `/v1/games/{game_id}/push/token` | 푸시 토큰 등록/갱신 |
| DELETE | `/v1/games/{game_id}/push/token` | 푸시 토큰 삭제 |

#### 유저

| Method | Path | 설명 |
|--------|------|------|
| GET | `/v1/users/me` | 내 정보 조회 |
| PATCH | `/v1/users/me` | 내 정보 수정 |
| GET | `/v1/games/{game_id}/users/me` | 게임 내 내 정보 |
| PATCH | `/v1/games/{game_id}/users/me` | 게임 내 내 정보 수정 |

### 6.3 어드민 API (운영 툴에서 호출)

#### 인증/관리자

| Method | Path | 설명 |
|--------|------|------|
| POST | `/v1/admin/auth/login` | 관리자 로그인 |
| GET | `/v1/admin/admins` | 관리자 목록 |
| POST | `/v1/admin/admins` | 관리자 생성 |
| PATCH | `/v1/admin/admins/{id}` | 관리자 수정 |
| DELETE | `/v1/admin/admins/{id}` | 관리자 삭제 |

#### 게임 관리

| Method | Path | 설명 |
|--------|------|------|
| GET | `/v1/admin/games` | 게임 목록 |
| POST | `/v1/admin/games` | 게임 등록 |
| GET | `/v1/admin/games/{id}` | 게임 상세 |
| PATCH | `/v1/admin/games/{id}` | 게임 수정 |

#### 유저 관리

| Method | Path | 설명 |
|--------|------|------|
| GET | `/v1/admin/games/{game_id}/users` | 유저 목록 (검색, 필터) |
| GET | `/v1/admin/games/{game_id}/users/{id}` | 유저 상세 |
| POST | `/v1/admin/games/{game_id}/users/{id}/ban` | 유저 밴 |
| POST | `/v1/admin/games/{game_id}/users/{id}/unban` | 유저 언밴 |

#### 배너 관리

| Method | Path | 설명 |
|--------|------|------|
| GET | `/v1/admin/games/{game_id}/banners` | 배너 목록 |
| POST | `/v1/admin/games/{game_id}/banners` | 배너 생성 |
| GET | `/v1/admin/games/{game_id}/banners/{id}` | 배너 상세 |
| PATCH | `/v1/admin/games/{game_id}/banners/{id}` | 배너 수정 |
| DELETE | `/v1/admin/games/{game_id}/banners/{id}` | 배너 삭제 |

#### 이벤트 관리

| Method | Path | 설명 |
|--------|------|------|
| GET | `/v1/admin/games/{game_id}/events` | 이벤트 목록 |
| POST | `/v1/admin/games/{game_id}/events` | 이벤트 생성 |
| PATCH | `/v1/admin/games/{game_id}/events/{id}` | 이벤트 수정 |
| DELETE | `/v1/admin/games/{game_id}/events/{id}` | 이벤트 삭제 |

#### 푸시 관리

| Method | Path | 설명 |
|--------|------|------|
| GET | `/v1/admin/games/{game_id}/push/schedules` | 스케줄 푸시 목록 |
| POST | `/v1/admin/games/{game_id}/push/schedules` | 스케줄 푸시 생성 |
| POST | `/v1/admin/games/{game_id}/push/send` | 즉시 푸시 발송 |
| GET | `/v1/admin/games/{game_id}/push/templates` | 템플릿 목록 |
| POST | `/v1/admin/games/{game_id}/push/templates` | 템플릿 생성 |

#### 상품/결제 관리

| Method | Path | 설명 |
|--------|------|------|
| GET | `/v1/admin/games/{game_id}/products` | 상품 목록 |
| POST | `/v1/admin/games/{game_id}/products` | 상품 등록 |
| PATCH | `/v1/admin/games/{game_id}/products/{id}` | 상품 수정 |
| GET | `/v1/admin/games/{game_id}/payments` | 결제 이력 |
| POST | `/v1/admin/games/{game_id}/payments/{id}/refund` | 환불 처리 |

#### 점검/버전 관리

| Method | Path | 설명 |
|--------|------|------|
| GET | `/v1/admin/games/{game_id}/maintenance` | 점검 목록 |
| POST | `/v1/admin/games/{game_id}/maintenance` | 점검 등록 |
| PATCH | `/v1/admin/games/{game_id}/maintenance/{id}` | 점검 수정 |
| POST | `/v1/admin/games/{game_id}/maintenance/emergency` | 긴급 점검 |
| GET | `/v1/admin/games/{game_id}/versions` | 버전 목록 |
| POST | `/v1/admin/games/{game_id}/versions` | 버전 등록 |

#### 통계

| Method | Path | 설명 |
|--------|------|------|
| GET | `/v1/admin/games/{game_id}/stats/overview` | 통계 요약 (DAU, MAU, 매출) |
| GET | `/v1/admin/games/{game_id}/stats/retention` | 리텐션 데이터 |
| GET | `/v1/admin/games/{game_id}/stats/revenue` | 매출 데이터 |
| GET | `/v1/admin/games/{game_id}/stats/events` | 커스텀 이벤트 데이터 |

#### 감사 로그

| Method | Path | 설명 |
|--------|------|------|
| GET | `/v1/admin/audit-logs` | 운영 로그 조회 |

---

## 7. 프로젝트 폴더 구조

```
game-platform/
├── cmd/                          # 실행 파일 엔트리포인트
│   ├── api/                      # 메인 API 서버
│   │   └── main.go
│   ├── admin/                    # 어드민 API 서버 (분리 배포 가능)
│   │   └── main.go
│   ├── worker/                   # 백그라운드 워커 (스케줄 푸시, 이벤트 처리)
│   │   └── main.go
│   └── migrate/                  # DB 마이그레이션 CLI
│       └── main.go
│
├── internal/                     # 비공개 패키지 (외부 import 불가)
│   ├── domain/                   # 도메인 레이어 (엔티티, 인터페이스)
│   │   ├── entity/               # 엔티티 정의
│   │   │   ├── user.go
│   │   │   ├── game.go
│   │   │   ├── banner.go
│   │   │   ├── event.go
│   │   │   ├── product.go
│   │   │   ├── payment.go
│   │   │   ├── push.go
│   │   │   ├── maintenance.go
│   │   │   └── admin.go
│   │   ├── repository/           # 리포지토리 인터페이스
│   │   │   ├── user_repository.go
│   │   │   ├── game_repository.go
│   │   │   ├── banner_repository.go
│   │   │   ├── event_repository.go
│   │   │   ├── product_repository.go
│   │   │   ├── payment_repository.go
│   │   │   ├── push_repository.go
│   │   │   └── maintenance_repository.go
│   │   └── service/              # 서비스 인터페이스
│   │       ├── auth_service.go
│   │       ├── banner_service.go
│   │       ├── event_service.go
│   │       ├── push_service.go
│   │       ├── payment_service.go
│   │       └── maintenance_service.go
│   │
│   ├── application/              # 애플리케이션 레이어 (유스케이스, 서비스 구현)
│   │   ├── auth/
│   │   │   ├── service.go        # AuthService 구현
│   │   │   ├── social_login.go   # 소셜 로그인 로직
│   │   │   └── token.go          # JWT 토큰 관리
│   │   ├── banner/
│   │   │   └── service.go
│   │   ├── event/
│   │   │   └── service.go
│   │   ├── push/
│   │   │   ├── service.go
│   │   │   └── scheduler.go     # 스케줄 푸시 로직
│   │   ├── payment/
│   │   │   ├── service.go
│   │   │   ├── apple_verifier.go
│   │   │   └── google_verifier.go
│   │   ├── product/
│   │   │   └── service.go
│   │   ├── maintenance/
│   │   │   └── service.go
│   │   ├── game/
│   │   │   └── service.go
│   │   ├── user/
│   │   │   └── service.go
│   │   └── admin/
│   │       └── service.go
│   │
│   ├── infrastructure/           # 인프라스트럭처 레이어 (외부 시스템 연동)
│   │   ├── database/
│   │   │   ├── postgres.go       # PostgreSQL 연결 설정
│   │   │   └── repository/       # 리포지토리 구현 (ent 기반)
│   │   │       ├── user_repo.go
│   │   │       ├── game_repo.go
│   │   │       ├── banner_repo.go
│   │   │       ├── event_repo.go
│   │   │       ├── product_repo.go
│   │   │       ├── payment_repo.go
│   │   │       ├── push_repo.go
│   │   │       └── maintenance_repo.go
│   │   ├── cache/
│   │   │   └── redis.go          # Redis 캐시 래퍼
│   │   ├── messaging/
│   │   │   └── nats.go           # NATS 연결 및 발행/구독
│   │   ├── push/
│   │   │   ├── fcm.go            # FCM 클라이언트
│   │   │   └── apns.go           # APNs 클라이언트
│   │   ├── storage/
│   │   │   └── s3.go             # S3/MinIO 파일 업로드
│   │   ├── payment/
│   │   │   ├── apple.go          # Apple 영수증 검증
│   │   │   ├── google.go         # Google 영수증 검증
│   │   │   └── stripe.go         # Stripe 결제
│   │   └── auth/
│   │       ├── google.go         # Google OAuth
│   │       ├── apple.go          # Apple OAuth
│   │       ├── facebook.go       # Facebook OAuth
│   │       └── kakao.go          # Kakao OAuth
│   │
│   ├── delivery/                 # 전달 레이어 (HTTP 핸들러)
│   │   ├── http/
│   │   │   ├── router.go         # 라우터 설정
│   │   │   ├── middleware/
│   │   │   │   ├── auth.go       # JWT 인증 미들웨어
│   │   │   │   ├── game_context.go # 게임 컨텍스트 미들웨어
│   │   │   │   ├── rate_limit.go # Rate Limiting
│   │   │   │   ├── cors.go
│   │   │   │   ├── logger.go
│   │   │   │   ├── recovery.go
│   │   │   │   └── permission.go # Casbin 권한 체크
│   │   │   ├── handler/          # HTTP 핸들러
│   │   │   │   ├── auth_handler.go
│   │   │   │   ├── banner_handler.go
│   │   │   │   ├── event_handler.go
│   │   │   │   ├── push_handler.go
│   │   │   │   ├── payment_handler.go
│   │   │   │   ├── product_handler.go
│   │   │   │   ├── maintenance_handler.go
│   │   │   │   ├── game_handler.go
│   │   │   │   ├── user_handler.go
│   │   │   │   └── admin_handler.go
│   │   │   ├── request/          # 요청 DTO
│   │   │   │   ├── auth.go
│   │   │   │   ├── banner.go
│   │   │   │   ├── event.go
│   │   │   │   └── ...
│   │   │   └── response/         # 응답 DTO
│   │   │       ├── common.go     # 공통 응답 포맷
│   │   │       ├── auth.go
│   │   │       ├── banner.go
│   │   │       └── ...
│   │   └── worker/               # 워커 핸들러
│   │       ├── push_worker.go
│   │       ├── event_worker.go
│   │       └── scheduler.go
│   │
│   └── config/                   # 설정
│       └── config.go             # Viper 기반 설정 로딩
│
├── ent/                          # ent ORM 스키마 (코드 생성)
│   ├── schema/
│   │   ├── user.go
│   │   ├── game.go
│   │   ├── banner.go
│   │   ├── event.go
│   │   ├── product.go
│   │   ├── payment.go
│   │   ├── push_token.go
│   │   ├── push_schedule.go
│   │   ├── maintenance.go
│   │   ├── app_version.go
│   │   └── admin.go
│   └── generate.go               # go generate 설정
│
├── migrations/                   # DB 마이그레이션 파일 (Atlas/goose)
│   ├── 20260303000001_init.sql
│   └── atlas.hcl
│
├── api/                          # API 스펙
│   ├── swagger/                  # Swagger 문서 (자동 생성)
│   │   ├── docs.go
│   │   ├── swagger.json
│   │   └── swagger.yaml
│   └── proto/                    # (향후) gRPC proto 파일
│
├── pkg/                          # 공개 유틸리티 패키지
│   ├── apperror/                 # 에러 코드 정의
│   │   └── errors.go
│   ├── response/                 # 공통 응답 헬퍼
│   │   └── response.go
│   ├── pagination/               # 페이지네이션 유틸
│   │   └── cursor.go
│   ├── validator/                # 커스텀 검증 규칙
│   │   └── validator.go
│   └── crypto/                   # 암호화 유틸
│       └── crypto.go
│
├── configs/                      # 설정 파일
│   ├── config.yaml               # 기본 설정
│   ├── config.dev.yaml           # 개발 환경
│   ├── config.staging.yaml       # 스테이징 환경
│   └── config.prod.yaml          # 운영 환경
│
├── deployments/                  # 배포 관련
│   ├── docker/
│   │   ├── Dockerfile            # API 서버
│   │   ├── Dockerfile.worker     # 워커
│   │   └── Dockerfile.admin      # 어드민
│   ├── docker-compose.yml        # 로컬 개발용
│   ├── docker-compose.infra.yml  # 인프라 (DB, Redis, NATS)
│   └── k8s/                      # (향후) Kubernetes 매니페스트
│
├── scripts/                      # 유틸리티 스크립트
│   ├── setup.sh                  # 초기 설정
│   ├── generate.sh               # 코드 생성 (ent, swagger, wire)
│   └── seed.sh                   # 테스트 데이터 시딩
│
├── test/                         # 통합 테스트
│   ├── integration/
│   └── e2e/
│
├── admin-web/                    # 어드민 프론트엔드 (React Admin)
│   ├── package.json
│   ├── src/
│   └── ...
│
├── docs/                         # 프로젝트 문서
│
├── .github/                      # GitHub Actions CI/CD
│   └── workflows/
│       ├── ci.yml
│       └── deploy.yml
│
├── .golangci.yml                 # golangci-lint 설정
├── .env.example                  # 환경 변수 예시
├── go.mod
├── go.sum
├── Makefile                      # 빌드/개발 명령어
└── plan.md                       # 이 문서
```

---

## 8. 구현 로드맵

### Phase 1: 프로젝트 기반 구축 (2주)

> **목표**: 프로젝트 골격을 만들고, 개발 환경을 세팅하고, 핵심 인프라를 구성한다.

#### Week 1: 프로젝트 초기화

| 작업 | 상세 | 산출물 |
|------|------|--------|
| Go 모듈 초기화 | `go mod init`, 기본 폴더 구조 생성 | go.mod, 폴더 구조 |
| Docker Compose 설정 | PostgreSQL, Redis, NATS 로컬 환경 | docker-compose.infra.yml |
| 설정 관리 구축 | Viper 기반 config 로딩, 환경별 분리 | internal/config/ |
| DB 연결 | ent 초기화, PostgreSQL 연결 | ent/schema/, internal/infrastructure/database/ |
| 기본 HTTP 서버 | Gin 라우터, 미들웨어 체인 (Logger, Recovery, CORS, RequestID) | cmd/api/main.go, internal/delivery/http/ |
| 공통 유틸 | 응답 포맷, 에러 코드, 페이지네이션 | pkg/ |
| Makefile | build, run, test, generate, lint, migrate 명령어 | Makefile |

#### Week 2: 인증 시스템

| 작업 | 상세 | 산출물 |
|------|------|--------|
| User, UserAuth ent 스키마 | 유저/인증 테이블 정의 | ent/schema/user.go, user_auth.go |
| 마이그레이션 | Atlas 초기 마이그레이션 생성/적용 | migrations/ |
| JWT 토큰 관리 | Access/Refresh 토큰 발급/검증 | internal/application/auth/token.go |
| 게스트 로그인 | 디바이스 ID 기반 게스트 계정 생성 | internal/application/auth/service.go |
| Google 소셜 로그인 | Goth + OAuth2로 Google 로그인 | internal/infrastructure/auth/google.go |
| Apple 소셜 로그인 | Apple Sign-In 구현 | internal/infrastructure/auth/apple.go |
| Auth 미들웨어 | JWT 검증 미들웨어 | internal/delivery/http/middleware/auth.go |
| Auth API 핸들러 | 로그인/토큰갱신/로그아웃 API | internal/delivery/http/handler/auth_handler.go |
| Wire DI 설정 | 의존성 주입 초기 구성 | wire_gen.go |
| Swagger 설정 | swaggo/swag 초기화, Gin 라우터에 Swagger UI 연동, 인증 API 어노테이션 작성 | api/swagger/, internal/delivery/http/router.go |
| 단위 테스트 | Auth 서비스 테스트 | *_test.go |

### Phase 2: 핵심 게임 관리 기능 (3주)

> **목표**: 멀티게임 구조와 핵심 운영 기능을 구현한다.

#### Week 3: 멀티게임 구조 + 배너

| 작업 | 상세 | 산출물 |
|------|------|--------|
| Game 엔티티 | 게임 등록, API Key 발급 | ent/schema/game.go |
| GameContext 미들웨어 | X-Game-ID 파싱, 게임 존재 여부 검증 | middleware/game_context.go |
| Rate Limiting | 게임별 API Rate Limit | middleware/rate_limit.go |
| UserGame 엔티티 | 유저-게임 매핑 | ent/schema/user_game.go |
| Banner 엔티티 | 배너 테이블 정의 | ent/schema/banner.go |
| Banner 서비스 | 배너 CRUD, 롤링 배너 로직, 스케줄링 | internal/application/banner/ |
| Banner API | 클라이언트/어드민 배너 API | handler/banner_handler.go |
| Redis 캐시 | 배너 캐싱 (게임별) | internal/infrastructure/cache/ |

#### Week 4: 이벤트 + 점검 + 버전

| 작업 | 상세 | 산출물 |
|------|------|--------|
| Event 엔티티 | 이벤트 테이블 + 참여 이력 | ent/schema/event.go |
| Event 서비스 | 이벤트 CRUD, 참여/보상 로직 | internal/application/event/ |
| Event API | 클라이언트/어드민 이벤트 API | handler/event_handler.go |
| Maintenance 엔티티 | 점검 테이블 | ent/schema/maintenance.go |
| Maintenance 서비스 | 점검 ON/OFF, 화이트리스트, 긴급 점검 | internal/application/maintenance/ |
| Maintenance 미들웨어 | 점검 시 API 차단 (503 응답) | middleware/maintenance.go |
| AppVersion 엔티티 | 버전 관리 테이블 | ent/schema/app_version.go |
| Game Init API | 게임 초기 데이터 통합 API (점검+버전+설정) | handler/game_handler.go |

#### Week 5: 푸시 알림

| 작업 | 상세 | 산출물 |
|------|------|--------|
| PushToken 엔티티 | 푸시 토큰 테이블 | ent/schema/push_token.go |
| PushSchedule 엔티티 | 스케줄 푸시 테이블 | ent/schema/push_schedule.go |
| PushTemplate 엔티티 | 푸시 템플릿 테이블 | ent/schema/push_template.go |
| FCM 연동 | go-fcm 기반 Android 푸시 | internal/infrastructure/push/fcm.go |
| APNs 연동 | APNs 기반 iOS 푸시 | internal/infrastructure/push/apns.go |
| Push 서비스 | 즉시 발송, 타겟 발송 | internal/application/push/service.go |
| 스케줄 푸시 워커 | cron 기반 예약 발송 워커 | cmd/worker/, internal/delivery/worker/ |
| Push API | 토큰 등록, 어드민 발송/스케줄 API | handler/push_handler.go |

### Phase 3: 상품/결제 + 어드민 (4주)

> **목표**: 결제 시스템과 운영 관리 툴을 완성한다.

#### Week 6: 상품/결제

| 작업 | 상세 | 산출물 |
|------|------|--------|
| Product 엔티티 | 상품 테이블 | ent/schema/product.go |
| Payment 엔티티 | 결제 이력 테이블 | ent/schema/payment.go |
| Apple 영수증 검증 | App Store Server API v2 연동 | internal/infrastructure/payment/apple.go |
| Google 영수증 검증 | Google Play Developer API 연동 | internal/infrastructure/payment/google.go |
| Payment 서비스 | 결제 검증, 보상 지급, 환불 처리 | internal/application/payment/service.go |
| Product API | 상품 목록 조회 | handler/product_handler.go |
| Payment API | 영수증 검증, 결제 이력, 환불 | handler/payment_handler.go |
| 결제 Webhook | 스토어 서버 알림 수신 처리 | handler/webhook_handler.go |

#### Week 7: 어드민 백엔드

| 작업 | 상세 | 산출물 |
|------|------|--------|
| Admin 엔티티 | 관리자 계정 테이블 | ent/schema/admin.go |
| Casbin 설정 | RBAC 모델/정책 파일 | configs/casbin_model.conf, casbin_policy.csv |
| Permission 미들웨어 | Casbin 기반 권한 검증 | middleware/permission.go |
| Admin Auth | 관리자 로그인 (이메일/비밀번호) | handler/admin_handler.go |
| 감사 로그 | 관리자 행동 기록 | internal/application/admin/audit.go |
| 어드민 API 통합 | 모든 관리 API에 권한 체크 적용 | |
| Swagger 문서 생성 | swaggo 어노테이션 + 문서 생성 | api/swagger/ |

#### Week 8-9: 어드민 프론트엔드

| 작업 | 상세 | 산출물 |
|------|------|--------|
| React Admin 프로젝트 초기화 | CRA + React Admin + TypeScript | admin-web/ |
| 인증 화면 | 관리자 로그인 | |
| 대시보드 | 게임 목록, 기본 통계 | |
| 유저 관리 | 유저 검색, 상세 조회, 밴/언밴 | |
| 배너 관리 | 배너 CRUD, 이미지 업로드, 프리뷰 | |
| 이벤트 관리 | 이벤트 CRUD, 보상 설정 | |
| 푸시 관리 | 템플릿 관리, 스케줄 발송, 발송 이력 | |
| 상품/결제 관리 | 상품 등록, 결제 이력 조회, 환불 처리 | |
| 점검/버전 관리 | 점검 설정, 버전 등록 | |
| 감사 로그 뷰 | 운영 로그 조회 | |

### Phase 4: 통계/분석 + V2 기능 (4주)

> **목표**: 게임 분석, 인게임 우편, 쿠폰, 리더보드를 구현한다.

#### Week 10: 푸시 스케줄러 + 통계/분석

| 작업 | 상세 | 산출물 |
|------|------|--------|
| 푸시 스케줄러 워커 | 백그라운드 고루틴, 매분 pending 스케줄 체크 → 발송 | internal/worker/push_scheduler.go |
| 스케줄러 서버 통합 | main.go에서 워커 시작/종료 (graceful shutdown) | cmd/api/main.go |
| AnalyticsEvent 엔티티 | 분석 이벤트 시계열 테이블 | ent/schema/analytics_event.go |
| 이벤트 수집 API | 클라이언트에서 이벤트 전송 | handler/analytics_handler.go |
| DAU/MAU/CCU 집계 | Redis HyperLogLog + 일/월 집계 배치 | |
| 리텐션 분석 | D1~D30 코호트 분석 로직 | |
| 매출 분석 | ARPU, ARPPU, LTV 계산 | |
| 통계 대시보드 API | 어드민용 통계 조회 API | |
| 어드민 통계 화면 | 차트 대시보드 (Recharts) | admin-web/ |

#### Week 11: 인게임 우편 + 쿠폰

| 작업 | 상세 | 산출물 |
|------|------|--------|
| Mail 엔티티 | 우편/수신 이력 테이블 | ent/schema/mail.go |
| Mail 서비스 | 개인/전체 우편, 첨부 아이템, 만료 처리 | internal/application/mail/ |
| Mail API | 클라이언트: 수신함 조회/수령, 어드민: 발송 | |
| Coupon 엔티티 | 쿠폰/사용 이력 테이블 | ent/schema/coupon.go |
| Coupon 서비스 | 쿠폰 생성, 검증, 보상 지급 | internal/application/coupon/ |
| Coupon API | 클라이언트: 쿠폰 사용, 어드민: 쿠폰 관리 | |
| 어드민 화면 추가 | 우편 발송, 쿠폰 관리 화면 | admin-web/ |

#### Week 12-13: 리더보드 + Remote Config

| 작업 | 상세 | 산출물 |
|------|------|--------|
| Leaderboard 엔티티 | 리더보드 정의 + 엔트리 테이블 | ent/schema/leaderboard.go |
| Redis Sorted Set 활용 | 실시간 랭킹 (ZADD, ZRANK, ZRANGE) | |
| Leaderboard 서비스 | 점수 등록, 랭킹 조회, 시즌 초기화 | internal/application/leaderboard/ |
| Leaderboard API | 클라이언트: 랭킹 조회, 어드민: 리더보드 관리 | |
| RemoteConfig 엔티티 | 원격 설정 테이블 | ent/schema/remote_config.go |
| RemoteConfig 서비스 | 설정 CRUD, 버전 관리, 조건부 배포 | internal/application/config/ |
| RemoteConfig API | 클라이언트: 설정 조회, 어드민: 설정 관리 | |
| 어드민 화면 추가 | 리더보드, Remote Config 관리 화면 | admin-web/ |

### Phase 5: 안정화 + 배포 (3주)

> **목표**: 테스트, 모니터링, CI/CD, 배포 파이프라인을 구축한다.

#### Week 14: 테스트 + 모니터링

| 작업 | 상세 | 산출물 |
|------|------|--------|
| 단위 테스트 보강 | 커버리지 80% 이상 목표 | *_test.go |
| 통합 테스트 | 주요 API 흐름 통합 테스트 | test/integration/ |
| E2E 테스트 | 핵심 시나리오 E2E 테스트 | test/e2e/ |
| OpenTelemetry 연동 | 트레이싱, 메트릭 수집 | |
| Prometheus + Grafana | 메트릭 대시보드 구축 | deployments/ |
| 로그 집중화 | 구조화 로그 + 로그 수집 | |
| 알림 설정 | 에러율, 레이턴시 알림 | |

#### Week 15: 보안 + 성능

| 작업 | 상세 | 산출물 |
|------|------|--------|
| 보안 점검 | SQL Injection, XSS, CSRF 방어 확인 | |
| API Rate Limiting 검증 | 게임별/유저별 Rate Limit 동작 확인 | |
| 부하 테스트 | k6 또는 vegeta로 부하 테스트 | scripts/loadtest/ |
| DB 쿼리 최적화 | 슬로우 쿼리 분석 및 인덱스 최적화 | |
| 캐시 전략 검증 | 캐시 히트율 측정 및 최적화 | |
| 민감 데이터 암호화 | PII 데이터 암호화 확인 | |

#### Week 16: CI/CD + 배포

| 작업 | 상세 | 산출물 |
|------|------|--------|
| GitHub Actions CI | lint, test, build 자동화 | .github/workflows/ci.yml |
| Docker 이미지 빌드 | 멀티스테이지 빌드 최적화 | deployments/docker/ |
| 스테이징 배포 | 스테이징 환경 구축 및 배포 | |
| 프로덕션 배포 | 프로덕션 배포 파이프라인 | .github/workflows/deploy.yml |
| 운영 문서 | 배포 가이드, 운영 매뉴얼 | docs/ |

### Phase 6+: 확장 기능 (이후)

| 기능 | 예상 기간 | 우선순위 |
|------|-----------|----------|
| 소셜 (친구, 길드, 채팅) | 4주 | 높음 |
| 매치메이킹 | 3주 | 중간 |
| 시즌/배틀패스 | 2주 | 중간 |
| A/B 테스트 | 2주 | 중간 |
| CS 도구 | 2주 | 높음 |
| 치트 감지 | 3주 | 높음 |
| 다국어(i18n) 관리 | 1주 | 중간 |
| CDN 연동 | 1주 | 낮음 |
| gRPC 지원 | 2주 | 낮음 |

---

## 9. 환경 설정

### 9.1 개발 환경 요구사항

| 도구 | 버전 | 용도 |
|------|------|------|
| Go | 1.24+ | 메인 언어 |
| Docker | 24.0+ | 컨테이너 런타임 |
| Docker Compose | v2.20+ | 로컬 인프라 |
| PostgreSQL | 16+ | 메인 데이터베이스 |
| Redis | 7+ | 캐시, 리더보드 |
| NATS | 2.10+ | 메시지 브로커 |
| Node.js | 20+ LTS | 어드민 프론트엔드 |
| golangci-lint | 1.56+ | 코드 린팅 |
| Atlas | 0.20+ | DB 마이그레이션 |

### 9.2 설정 파일 구조 (config.yaml)

```yaml
server:
  host: "0.0.0.0"
  port: 51311
  mode: "debug"  # debug | release | test
  read_timeout: 10s
  write_timeout: 30s
  shutdown_timeout: 15s

database:
  host: "localhost"
  port: 51312
  user: "game_platform"
  password: "${DB_PASSWORD}"
  name: "game_platform"
  ssl_mode: "disable"
  max_open_conns: 50
  max_idle_conns: 10
  conn_max_lifetime: 30m

redis:
  host: "localhost"
  port: 51313
  password: "${REDIS_PASSWORD}"
  db: 0
  pool_size: 50

nats:
  url: "nats://localhost:51314"
  cluster_id: "game-platform"

auth:
  jwt:
    secret: "${JWT_SECRET}"
    access_token_ttl: 1h
    refresh_token_ttl: 720h  # 30 days
  google:
    client_id: "${GOOGLE_CLIENT_ID}"
    client_secret: "${GOOGLE_CLIENT_SECRET}"
  apple:
    team_id: "${APPLE_TEAM_ID}"
    key_id: "${APPLE_KEY_ID}"
    private_key_path: "${APPLE_PRIVATE_KEY_PATH}"
  facebook:
    app_id: "${FACEBOOK_APP_ID}"
    app_secret: "${FACEBOOK_APP_SECRET}"
  kakao:
    client_id: "${KAKAO_CLIENT_ID}"
    client_secret: "${KAKAO_CLIENT_SECRET}"

push:
  fcm:
    credentials_path: "${FCM_CREDENTIALS_PATH}"
  apns:
    key_path: "${APNS_KEY_PATH}"
    key_id: "${APNS_KEY_ID}"
    team_id: "${APNS_TEAM_ID}"
    production: false

payment:
  apple:
    shared_secret: "${APPLE_SHARED_SECRET}"
    sandbox: true
  google:
    credentials_path: "${GOOGLE_PLAY_CREDENTIALS_PATH}"
  stripe:
    secret_key: "${STRIPE_SECRET_KEY}"
    webhook_secret: "${STRIPE_WEBHOOK_SECRET}"

storage:
  type: "s3"  # s3 | local
  s3:
    bucket: "game-platform"
    region: "ap-northeast-2"
    access_key: "${AWS_ACCESS_KEY}"
    secret_key: "${AWS_SECRET_KEY}"

observability:
  log:
    level: "info"   # debug | info | warn | error
    format: "json"  # json | console
  tracing:
    enabled: true
    endpoint: "http://localhost:51319"
  metrics:
    enabled: true
    port: 51317
```

### 9.3 Docker Compose (로컬 개발)

```yaml
# docker-compose.infra.yml
version: "3.8"

services:
  postgres:
    image: postgres:16-alpine
    ports:
      - "51312:5432"
    environment:
      POSTGRES_USER: game_platform
      POSTGRES_PASSWORD: game_platform_dev
      POSTGRES_DB: game_platform
    volumes:
      - pgdata:/var/lib/postgresql/data

  redis:
    image: redis:7-alpine
    ports:
      - "51313:6379"
    command: redis-server --appendonly yes

  nats:
    image: nats:2.10-alpine
    ports:
      - "51314:4222"
      - "51315:8222"  # monitoring
    command: "--jetstream --store_dir /data"
    volumes:
      - natsdata:/data

volumes:
  pgdata:
  natsdata:
```

### 9.4 Makefile

```makefile
.PHONY: help build run test lint generate migrate

help:                    ## 도움말
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build:                   ## API 서버 빌드
	go build -o bin/api ./cmd/api

build-worker:            ## 워커 빌드
	go build -o bin/worker ./cmd/worker

build-admin:             ## 어드민 API 빌드
	go build -o bin/admin ./cmd/admin

run:                     ## API 서버 실행
	go run ./cmd/api

run-worker:              ## 워커 실행
	go run ./cmd/worker

test:                    ## 테스트 실행
	go test -v -race -cover ./...

test-coverage:           ## 커버리지 리포트
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint:                    ## 린트 실행
	golangci-lint run ./...

generate:                ## 코드 생성 (ent, wire, swagger)
	go generate ./ent
	wire ./internal/...
	swag init -g cmd/api/main.go -o api/swagger

migrate-up:              ## DB 마이그레이션 적용
	atlas migrate apply --dir "file://migrations" --url "$(DATABASE_URL)"

migrate-new:             ## 새 마이그레이션 생성
	atlas migrate diff $(name) --dir "file://migrations" --to "ent://ent/schema"

migrate-status:          ## 마이그레이션 상태 확인
	atlas migrate status --dir "file://migrations" --url "$(DATABASE_URL)"

infra-up:                ## 로컬 인프라 시작
	docker compose -f docker-compose.infra.yml up -d

infra-down:              ## 로컬 인프라 중지
	docker compose -f docker-compose.infra.yml down

seed:                    ## 테스트 데이터 시딩
	go run ./scripts/seed.go

docker-build:            ## Docker 이미지 빌드
	docker build -f deployments/docker/Dockerfile -t game-platform:latest .

swagger:                 ## Swagger 문서 생성
	swag init -g cmd/api/main.go -o api/swagger --parseInternal
```

---

## 10. 리스크 평가

### 10.1 기술 리스크

| 리스크 | 영향도 | 발생 확률 | 대응 방안 |
|--------|--------|-----------|-----------|
| **ent ORM 학습 곡선** | 중간 | 높음 | GORM 대비 학습 자료 적음. 초기 러닝 타임에 공식 문서 + 예제 프로젝트 확보. 필요 시 GORM으로 폴백 가능 (인터페이스 기반 설계) |
| **멀티게임 데이터 격리 누수** | 높음 | 중간 | 모든 쿼리에 game_id 필터 강제 적용. ent Interceptor로 자동 필터링. 통합 테스트로 격리 검증 |
| **푸시 대량 발송 성능** | 중간 | 중간 | NATS 큐를 통한 비동기 처리. 배치 전송 (500건 단위). gorush 도입 검토 |
| **결제 영수증 검증 실패** | 높음 | 중간 | 재시도 로직 (exponential backoff). 실패 건 별도 큐 관리. 스토어 API 변경 모니터링 |
| **Redis 단일 장애점** | 높음 | 낮음 | Redis Sentinel 또는 Redis Cluster 구성. 캐시 미스 시 DB 폴백 보장 |
| **NATS 메시지 유실** | 중간 | 낮음 | JetStream 영속성 모드 사용. At-least-once 보장. 멱등성 처리 |

### 10.2 운영 리스크

| 리스크 | 영향도 | 발생 확률 | 대응 방안 |
|--------|--------|-----------|-----------|
| **게임 추가 시 성능 저하** | 높음 | 중간 | 인덱스 최적화, 쿼리 성능 모니터링, Read Replica 준비, 캐시 전략 강화 |
| **트래픽 급증 (이벤트/출시)** | 높음 | 높음 | Auto-scaling 설정 (K8s HPA), Rate Limiting, 캐시 워밍, CDN 활용 |
| **데이터베이스 마이그레이션 실패** | 높음 | 낮음 | Atlas의 선언적 마이그레이션 + 롤백 계획 수립. 스테이징 먼저 적용 |
| **서드파티 API 장애** | 중간 | 중간 | Circuit Breaker 패턴 적용. 폴백 로직. 서드파티 상태 모니터링 |
| **보안 취약점** | 높음 | 중간 | 정기 보안 감사, 의존성 취약점 스캔 (dependabot), OWASP 체크리스트 |

### 10.3 프로젝트 리스크

| 리스크 | 영향도 | 발생 확률 | 대응 방안 |
|--------|--------|-----------|-----------|
| **일정 지연** | 중간 | 높음 | MVP 범위를 명확히 한정. Phase별 독립적으로 배포 가능하게 설계. 우선순위 재조정 유연성 확보 |
| **요구사항 변경** | 중간 | 높음 | Clean Architecture로 변경 영향 최소화. 인터페이스 기반 설계로 교체 용이 |
| **테스트 부족** | 높음 | 중간 | CI에 테스트 게이트 필수. 커버리지 최소 기준 설정 (80%). Phase 5에서 집중 보강 |

### 10.4 완화 전략 요약

1. **인터페이스 기반 설계**: 모든 외부 의존성을 인터페이스로 추상화하여 교체 용이하게
2. **Feature Flag**: 새 기능 배포 시 점진적 롤아웃 가능하도록
3. **모니터링 우선**: Phase 5 이전에도 핵심 메트릭은 조기에 수집
4. **문서화**: API 문서 (Swagger)는 코드와 동시에 유지
5. **자동화**: CI/CD, 테스트, 린트를 초기부터 구축

---

## 부록: 용어 정의

| 용어 | 설명 |
|------|------|
| CCU | Concurrent Users (동시 접속자) |
| DAU | Daily Active Users (일간 활성 사용자) |
| MAU | Monthly Active Users (월간 활성 사용자) |
| ARPU | Average Revenue Per User (유저당 평균 매출) |
| ARPPU | Average Revenue Per Paying User (결제 유저당 평균 매출) |
| LTV | Lifetime Value (유저 생애 가치) |
| LiveOps | Live Operations (라이브 운영) |
| BaaS | Backend as a Service |
| RBAC | Role-Based Access Control (역할 기반 접근 제어) |
| MVP | Minimum Viable Product (최소 기능 제품) |
