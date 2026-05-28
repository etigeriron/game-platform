================================================================================
 game-platform - 멀티게임 백엔드 플랫폼
================================================================================

Go 1.25 + Gin + ent ORM + PostgreSQL + Redis + NATS 기반 멀티게임 백엔드
React Admin + Vite + TypeScript 어드민 프론트엔드

================================================================================
 Mac (macOS) 개발환경 설치
================================================================================

1. Homebrew 설치
   /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

2. Docker Desktop 설치
   brew install --cask docker
   # 설치 후 Docker Desktop을 실행하여 Docker 데몬을 시작하세요.

3. Go 1.25 설치
   brew install go
   # 버전 확인
   go version

4. Node.js 18+ 설치
   brew install node@18
   # 버전 확인
   node --version
   npm --version

5. 개발 도구 설치
   brew install golangci-lint
   go install github.com/swaggo/swag/cmd/swag@latest
   brew install libpq
   # libpq의 psql 명령어를 PATH에 추가 (seed-admin에 필요)
   echo 'export PATH="/opt/homebrew/opt/libpq/bin:$PATH"' >> ~/.zshrc
   source ~/.zshrc

6. 프로젝트 의존성 설치
   # Go 모듈 다운로드
   go mod download

   # 어드민 프론트엔드 의존성 설치
   cd admin-web && npm install && cd ..

7. 인프라 시작 (PostgreSQL, Redis, NATS)
   make infra-up

   # 인프라 상태 확인
   docker compose -f deployments/docker-compose.infra.yml ps

8. API 서버 실행 (별도 터미널)
   make run
   # 서버 시작 시 ent ORM이 자동으로 DB 마이그레이션을 수행합니다.

9. 초기 어드민 계정 생성 (서버 실행 후 별도 터미널에서)
   make seed-admin
   # 계정: admin@game-platform.dev / admin1234!

10. 어드민 프론트엔드 실행 (별도 터미널)
    cd admin-web && npm run dev

================================================================================
 Ubuntu (Linux) 개발환경 설치
================================================================================

1. 시스템 패키지 업데이트
   sudo apt update && sudo apt upgrade -y

2. Docker + Docker Compose 설치
   # Docker 공식 GPG 키 추가
   sudo apt install -y ca-certificates curl gnupg
   sudo install -m 0755 -d /etc/apt/keyrings
   curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg
   sudo chmod a+r /etc/apt/keyrings/docker.gpg

   # Docker 리포지토리 추가
   echo \
     "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/ubuntu \
     $(. /etc/os-release && echo "$VERSION_CODENAME") stable" | \
     sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

   # Docker 설치
   sudo apt update
   sudo apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

   # 현재 사용자를 docker 그룹에 추가 (sudo 없이 docker 사용)
   sudo usermod -aG docker $USER
   newgrp docker

3. Go 1.25 설치
   wget https://go.dev/dl/go1.25.0.linux-amd64.tar.gz
   sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.25.0.linux-amd64.tar.gz
   echo 'export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin' >> ~/.bashrc
   source ~/.bashrc
   go version

4. Node.js 18+ 설치 (NodeSource)
   curl -fsSL https://deb.nodesource.com/setup_18.x | sudo -E bash -
   sudo apt install -y nodejs
   node --version
   npm --version

5. 개발 도구 설치
   # golangci-lint
   curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin

   # swag (Swagger 문서 생성)
   go install github.com/swaggo/swag/cmd/swag@latest

   # PostgreSQL 클라이언트 (psql - seed-admin에 필요)
   sudo apt install -y postgresql-client

6. 프로젝트 의존성 설치
   go mod download
   cd admin-web && npm install && cd ..

7. 인프라 시작
   make infra-up

8. API 서버 실행 (별도 터미널)
   make run

9. 초기 어드민 계정 생성 (서버 실행 후 별도 터미널에서)
   make seed-admin

10. 어드민 프론트엔드 실행 (별도 터미널)
    cd admin-web && npm run dev

================================================================================
 포트 정보
================================================================================

도메인: localhost

서비스              포트      외부 접속 URL
-----------         -----     -------------------------------------------
API 서버 (REST)     51311     http://localhost:51311
Admin API 서버      51310     http://localhost:51310
Admin Web           51320     http://localhost:51320
gRPC 서버           51316     localhost:51316
PostgreSQL          51312     localhost:51312 (내부)
Redis               51313     localhost:51313 (내부)
NATS                51314     localhost:51314 (내부)
NATS Monitor        51315     http://localhost:51315
Prometheus          51317     http://localhost:51317
Grafana             51318     http://localhost:51318
OpenTelemetry       51319     localhost:51319 (내부)

================================================================================
 접속 정보
================================================================================

API 서버:       http://localhost:51311
Swagger 문서:   http://localhost:51311/swagger/index.html
Admin Web:      http://localhost:51320
Grafana:        http://localhost:51318 (admin/admin)
초기 어드민:    admin@game-platform.dev / admin1234!

================================================================================
 유용한 명령어
================================================================================

make help          - 전체 명령어 도움말
make run           - API 서버 실행 (개발 모드)
make infra-up      - 로컬 인프라 시작 (PostgreSQL, Redis, NATS)
make infra-down    - 로컬 인프라 중지
make infra-clean   - 로컬 인프라 중지 + 데이터 초기화
make infra-logs    - 인프라 로그 확인
make seed-admin    - 초기 어드민 계정 생성
make setup         - 개발환경 전체 세팅 (인프라 시작 + 안내)
make test          - 테스트 실행
make lint          - 코드 린트
make generate      - ent 코드 생성
make swagger       - Swagger 문서 생성
make build         - API 서버 빌드
make build-all     - 전체 빌드 (API + 워커 + 어드민)

================================================================================
 gRPC 서버
================================================================================

REST API (Gin)와 별도로 gRPC 서버가 :51316 포트에서 동작합니다.
configs/config.yaml에서 grpc.enabled: true로 활성화됩니다.

프로토콜별 접속 정보:
  gRPC (네이티브)    localhost:51316   모바일, 서버 간 통신
  REST (Gin)         localhost:51311   기존 HTTP 클라이언트
  gRPC-Gateway       localhost:51311   /grpc/* 경로로 REST→gRPC 자동 변환

Proto 파일 위치:
  proto/auth/v1/auth.proto     인증 서비스
  proto/game/v1/game.proto     게임 서비스 (클라이언트용)
  proto/admin/v1/admin.proto   어드민 서비스 (관리자용)

Proto 코드 재생성:
  make proto                   Go 서버 코드 재생성
  make proto-lint              Proto 파일 린트 검사

================================================================================
 게임사 SDK 배포
================================================================================

게임사에 전달할 SDK를 빌드하는 방법입니다.
빌드 결과물은 dist/ 디렉토리에 생성됩니다.

--- SDK 빌드 명령어 ---

  make dist-sdk-go SDK_VERSION=v1.0.0       Go SDK 빌드
  make dist-sdk-unity SDK_VERSION=v1.0.0    Unity SDK 빌드
  make dist-all SDK_VERSION=v1.0.0          전체 SDK 빌드

--- Go SDK (서버 개발팀용) ---

빌드 결과:
  dist/game-platform-sdk-go-v1.0.0/           독립 Go 모듈 디렉토리
  dist/game-platform-sdk-go-v1.0.0.tar.gz     배포용 압축 파일

전달물: game-platform-sdk-go-v1.0.0.tar.gz (약 63KB)

게임사 사용법:
  1. tarball 압축 해제
     tar xzf game-platform-sdk-go-v1.0.0.tar.gz

  2. go.mod에 의존성 추가
     require github.com/lagneid/game-platform/sdk/go v1.0.0
     replace github.com/lagneid/game-platform/sdk/go => ./path/to/game-platform-sdk-go-v1.0.0

  3. 코드에서 사용
     package main

     import (
         "context"
         gameplatform "github.com/lagneid/game-platform/sdk/go"
     )

     func main() {
         // 클라이언트 생성
         client := gameplatform.NewClient("서버주소:51316",
             gameplatform.WithDebug(true),
             gameplatform.WithRetry(3),
         )
         defer client.Close()

         ctx := context.Background()

         // 게스트 로그인
         tokens, _ := client.Auth().GuestLogin(ctx, "device-id-123")
         // -> 토큰이 자동 저장되어 이후 모든 API 호출에 자동 첨부

         // 배너 목록 조회
         banners, _ := client.Game().ListActiveBanners(ctx, "game-uuid")

         // 리더보드 점수 제출
         client.Game().SubmitScore(ctx, "game-uuid", "leaderboard-uuid", 9999)
     }

Go SDK에 포함된 파일:
  auth.go           인증 서비스 (로그인, 토큰 갱신, 로그아웃)
  game.go           게임 서비스 (배너, 이벤트, 결제, 리더보드 등 21개 API)
  gameplatform.go           클라이언트 (연결 관리, 옵션 설정)
  interceptor.go    인터셉터 (Bearer 토큰 자동 첨부)
  errors.go         에러 처리 (gRPC 상태코드 → Go 에러 변환)
  retry.go          재시도 로직 (지수 백오프 + 지터)
  proto/            자동생성된 gRPC 클라이언트 코드
  example/main.go   전체 API 사용 예제

--- Unity SDK (클라이언트 개발팀용) ---

빌드 결과:
  dist/GamePlatformSDK-Unity-v1.0.0/        Unity 패키지 디렉토리

전달물: GamePlatformSDK-Unity-v1.0.0/ 폴더 전체 (18개 파일)

게임사 사용법:
  1. GamePlatformSDK-Unity-v1.0.0/ 폴더를 Unity 프로젝트의
     Assets/Plugins/GamePlatformSDK/ 에 복사

  2. NuGet 패키지 설치 (DEPENDENCIES.md 참고)
     - Grpc.Net.Client (2.60.0+)
     - Google.Protobuf (3.25.0+)
     - Grpc.Core.Api (2.60.0+)

     NuGetForUnity 사용 시:
       Unity Package Manager > Add package from git URL
       https://github.com/GlitchEnzo/NuGetForUnity.git?path=/src/NuGetForUnity
       이후 NuGet > Manage NuGet Packages에서 위 패키지 설치

  3. 코드에서 사용
     using GamePlatform.SDK;

     public class GameManager : MonoBehaviour
     {
         private GamePlatformClient _client;

         async void Start()
         {
             // 클라이언트 생성
             _client = new GamePlatformClient("http://서버주소:51316", new GamePlatformClientOptions
             {
                 Debug = true,
                 MaxRetries = 3,
             });

             // 게스트 로그인
             var tokens = await _client.Auth.GuestLoginAsync("device-id-123");
             // -> 토큰이 자동 저장되어 이후 모든 API 호출에 자동 첨부

             // 배너 목록 조회
             var banners = await _client.Game.ListActiveBannersAsync("game-uuid");

             // 리더보드 점수 제출
             await _client.Game.SubmitScoreAsync("game-uuid", "lb-uuid", 9999);
         }

         void OnDestroy()
         {
             _client?.Dispose();
         }
     }

Unity SDK에 포함된 파일:
  Runtime/
    GamePlatformClient.cs       클라이언트 (연결 관리, GrpcChannel)
    AuthService.cs      인증 서비스 (로그인, 토큰 갱신, 로그아웃)
    GameService.cs      게임 서비스 (배너, 이벤트, 결제, 리더보드 등 21개 API)
    GamePlatformInterceptor.cs  인터셉터 (Bearer 토큰 자동 첨부 + 401 시 토큰 갱신)
    GamePlatformError.cs        에러 처리 (gRPC 상태코드 → C# 예외 변환)
    RetryPolicy.cs      재시도 로직 (지수 백오프 + 지터)
    Generated/          자동생성된 C# gRPC 클라이언트 코드
  Example/Example.cs    전체 API 사용 예제
  GamePlatformSDK.asmdef        Unity 어셈블리 정의
  package.json          Unity 패키지 매니페스트
  link.xml              IL2CPP 빌드 시 코드 스트리핑 방지
  DEPENDENCIES.md       NuGet 의존성 설치 가이드

--- 플랫폼별 주의사항 ---

Unity Android:
  AndroidManifest.xml에 cleartext 허용 추가 (개발 서버가 HTTP인 경우)
  <application android:usesCleartextTraffic="true" ... />

Unity iOS:
  ATS(App Transport Security) 설정 필요
  또는 gRPC는 HTTP/2 기반이므로 TLS(https) 사용 권장

Unity WebGL:
  WebGL에서는 네이티브 gRPC를 사용할 수 없음
  gRPC-Web 트랜스포트 사용 필요 (별도 설정)

--- SDK API 카테고리 ---

두 SDK 모두 동일한 API를 제공합니다:

  인증         GuestLogin, SocialLogin, RefreshToken, Logout
  게임 초기화  GameInit (점검, 버전, 설정 정보)
  배너         ListActiveBanners, RecordBannerClick
  이벤트       ListActiveEvents, ParticipateEvent, ClaimEventReward
  푸시         RegisterPushToken, UnregisterPushToken
  상품/결제    ListProducts, VerifyReceipt, PaymentHistory
  분석         TrackEvents (커스텀 이벤트 전송)
  우편         ListMailbox, ReadMail, ClaimMail
  쿠폰         RedeemCoupon
  리더보드     SubmitScore, GetRankings, GetMyRank
  리모트설정   GetClientConfigs

================================================================================
 유용한 명령어
================================================================================

make help          - 전체 명령어 도움말
make run           - API 서버 실행 (개발 모드)
make infra-up      - 로컬 인프라 시작 (PostgreSQL, Redis, NATS)
make infra-down    - 로컬 인프라 중지
make infra-clean   - 로컬 인프라 중지 + 데이터 초기화
make infra-logs    - 인프라 로그 확인
make seed-admin    - 초기 어드민 계정 생성
make setup         - 개발환경 전체 세팅 (인프라 시작 + 안내)
make test          - 테스트 실행
make lint          - 코드 린트
make generate      - ent 코드 생성
make swagger       - Swagger 문서 생성
make build         - API 서버 빌드
make build-all     - 전체 빌드 (API + 워커 + 어드민)
make proto         - Proto 코드 생성
make sdk-all       - 모든 SDK 스텁 생성
make dist-all      - 배포용 SDK 패키지 빌드

================================================================================
 주의사항
================================================================================

- make seed-admin은 API 서버(make run)가 한 번 이상 실행된 후에 사용해야 합니다.
  ent ORM의 auto migration이 서버 시작 시 admins 테이블을 생성하기 때문입니다.

- docker-compose의 docker-entrypoint-initdb.d는 PostgreSQL 볼륨이 최초 생성될 때만
  실행됩니다. 이미 pgdata 볼륨이 존재하면 initdb 스크립트가 실행되지 않습니다.
  볼륨을 초기화하려면 make infra-clean을 사용하세요.

- 환경변수로 DB 접속 정보를 커스텀할 수 있습니다:
  PGHOST, PGPORT, PGUSER, PGPASSWORD, PGDATABASE

- SDK를 빌드하려면 buf CLI가 필요합니다:
  go install github.com/bufbuild/buf/cmd/buf@latest

- Unity SDK 빌드 시 grpc_csharp_plugin이 자동 다운로드됩니다.
  Apple Silicon(M1/M2)에서는 Rosetta 2를 통해 x64 버전이 사용됩니다.

================================================================================
