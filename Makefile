# Makefile for game-platform

.PHONY: help build build-worker build-admin run run-worker test test-coverage lint generate \
        migrate-up migrate-new migrate-status infra-up infra-down seed seed-admin setup docker-build swagger tidy \
        mock-generate test-unit test-integration test-all test-coverage-html test-coverage-func monitoring-up monitoring-down monitoring-logs \
        docker-build-api docker-build-admin-web docker-build-all ci-local deploy-staging deploy-prod deploy-down deploy-logs deploy-status \
        proto proto-lint sdk-all sdk-go sdk-ts sdk-unity sdk-cpp sdk-kotlin sdk-swift sdk-clean \
        dist-sdk-go dist-sdk-unity dist-all

# --- 변수 ---
APP_NAME := game-platform
API_BIN := bin/api
WORKER_BIN := bin/worker
ADMIN_BIN := bin/admin
DATABASE_URL ?= postgres://game_platform:game_platform_dev@localhost:51312/game_platform?sslmode=disable

help:                    ## 도움말 표시
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

# --- 빌드 ---
build:                   ## API 서버 빌드
	go build -o $(API_BIN) ./cmd/api

build-worker:            ## 워커 빌드
	go build -o $(WORKER_BIN) ./cmd/worker

build-admin:             ## 어드민 API 빌드
	go build -o $(ADMIN_BIN) ./cmd/admin

build-all:               ## 전체 빌드
	$(MAKE) build build-worker build-admin

# --- 실행 ---
run:                     ## API 서버 실행 (개발 모드)
	go run ./cmd/api -config ./configs -env dev

run-worker:              ## 워커 실행
	go run ./cmd/worker

# --- 테스트 ---
test:                    ## 테스트 실행
	go test -v -race -cover ./...

test-coverage:           ## 커버리지 리포트 생성
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "커버리지 리포트: coverage.html"

# --- 코드 품질 ---
lint:                    ## golangci-lint 실행
	golangci-lint run ./...

tidy:                    ## go mod tidy 실행
	go mod tidy

# --- 코드 생성 ---
generate:                ## 코드 생성 (ent, wire, swagger)
	go generate ./ent
	@echo "ent 코드 생성 완료"

ent-new:                 ## 새 ent 스키마 생성 (예: make ent-new name=User)
	go run -mod=mod entgo.io/ent/cmd/ent new --target ent/schema $(name)

ent-generate:            ## ent 코드 생성
	go generate ./ent

# --- DB 마이그레이션 ---
migrate-up:              ## DB 마이그레이션 적용
	atlas migrate apply --dir "file://migrations" --url "$(DATABASE_URL)"

migrate-new:             ## 새 마이그레이션 생성 (예: make migrate-new name=add_users)
	atlas migrate diff $(name) --dir "file://migrations" --to "ent://ent/schema" --dev-url "$(DATABASE_URL)"

migrate-status:          ## 마이그레이션 상태 확인
	atlas migrate status --dir "file://migrations" --url "$(DATABASE_URL)"

# --- 인프라 ---
infra-up:                ## 로컬 인프라 시작 (PostgreSQL, Redis, NATS)
	docker compose -f deployments/docker-compose.infra.yml up -d

infra-down:              ## 로컬 인프라 중지
	docker compose -f deployments/docker-compose.infra.yml down

infra-restart:           ## 로컬 인프라 재시작
	$(MAKE) infra-down infra-up

infra-logs:              ## 로컬 인프라 로그 확인
	docker compose -f deployments/docker-compose.infra.yml logs -f

infra-clean:             ## 로컬 인프라 중지 + 볼륨 삭제 (데이터 초기화)
	docker compose -f deployments/docker-compose.infra.yml down -v

# --- 시드 ---
seed:                    ## 테스트 데이터 시딩
	go run ./scripts/seed.go

seed-admin:              ## 초기 어드민 계정 생성 (admin@game-platform.dev)
	@bash scripts/seed-admin.sh

setup: infra-up          ## 개발환경 전체 세팅 (인프라 + 안내)
	@echo "Waiting for infrastructure..."
	@sleep 3
	@echo "Setup complete! Run 'make run' to start the server, then 'make seed-admin' to create admin account."

# --- Docker ---
docker-build:            ## Docker 이미지 빌드
	docker build -f deployments/docker/Dockerfile -t $(APP_NAME):latest .

docker-build-api:        ## API Docker 이미지 빌드 (버전 태그 포함)
	docker build -f deployments/docker/Dockerfile \
		--build-arg VERSION=$(shell git describe --tags --always) \
		--build-arg COMMIT_SHA=$(shell git rev-parse HEAD) \
		-t $(APP_NAME)-api:$(shell git rev-parse --short HEAD) \
		-t $(APP_NAME)-api:latest .

docker-build-admin-web:  ## Admin Web Docker 이미지 빌드
	docker build -f deployments/docker/Dockerfile.admin-web \
		--build-arg VITE_API_URL=$(VITE_API_URL) \
		-t $(APP_NAME)-admin-web:$(shell git rev-parse --short HEAD) \
		-t $(APP_NAME)-admin-web:latest .

docker-build-all:        ## 전체 Docker 이미지 빌드
	$(MAKE) docker-build-api docker-build-admin-web

ci-local:                ## 로컬 CI 실행 (lint + test + build)
	@echo "=== Go Lint ==="
	golangci-lint run ./...
	@echo "=== Go Test ==="
	go test -v -race -count=1 ./...
	@echo "=== Go Build ==="
	CGO_ENABLED=0 go build -o /dev/null ./cmd/api
	@echo "=== Admin Web Build ==="
	cd admin-web && npm ci && npx tsc -b --noEmit && npm run build
	@echo "=== CI Local Complete ==="

# --- 배포 ---
deploy-staging:          ## 스테이징 환경 배포
	docker compose -f deployments/docker-compose.yml \
		-f deployments/docker-compose.staging.yml up -d

deploy-prod:             ## 프로덕션 환경 배포
	docker compose -f deployments/docker-compose.yml up -d

deploy-down:             ## 배포 환경 중지
	docker compose -f deployments/docker-compose.yml down

deploy-logs:             ## 배포 환경 로그 확인
	docker compose -f deployments/docker-compose.yml logs -f

deploy-status:           ## 배포 환경 상태 확인
	docker compose -f deployments/docker-compose.yml ps

# --- Swagger ---
swagger:                 ## Swagger 문서 생성
	swag init -g cmd/api/main.go -o api/swagger --parseInternal

# --- Mock 생성 ---
mock-generate:           ## mockery로 테스트 mock 생성
	mockery
	@echo "mock 생성 완료: internal/testutil/mock/"

# --- 테스트 (세분화) ---
test-unit:               ## 단위 테스트만 실행 (DB/Redis 불필요)
	go test -v -race -count=1 ./internal/application/... ./internal/delivery/... ./internal/worker/... ./pkg/...

test-integration:        ## 통합 테스트 실행 (인프라 필요)
	go test -v -race -count=1 -tags=integration ./test/...

test-all:                ## 전체 테스트 실행
	go test -v -race -count=1 -cover ./...

test-coverage-html:      ## 커버리지 리포트 생성 (HTML)
	go test -coverprofile=coverage.out -covermode=atomic ./internal/application/... ./internal/delivery/... ./pkg/...
	go tool cover -html=coverage.out -o coverage.html
	@echo "커버리지 리포트: coverage.html"

test-coverage-func:      ## 커버리지 요약 출력 (함수별)
	go test -coverprofile=coverage.out -covermode=atomic ./internal/application/... ./internal/delivery/... ./pkg/...
	go tool cover -func=coverage.out
	@rm -f coverage.out

# --- 모니터링 ---
monitoring-up:           ## 모니터링 스택 시작 (Prometheus + Grafana)
	docker compose -f deployments/docker-compose.monitoring.yml up -d
	@echo "Prometheus: http://localhost:51317"
	@echo "Grafana: http://localhost:51318 (admin/admin)"

monitoring-down:         ## 모니터링 스택 중지
	docker compose -f deployments/docker-compose.monitoring.yml down

monitoring-logs:         ## 모니터링 스택 로그 확인
	docker compose -f deployments/docker-compose.monitoring.yml logs -f

# --- gRPC / Proto ---
proto:                   ## Proto 파일에서 Go 코드 생성 (buf generate)
	@echo "=== Generating Go code from proto files ==="
	cd proto && buf generate
	@echo "Proto 코드 생성 완료: gen/go/"

proto-lint:              ## Proto 파일 린트 검사
	cd proto && buf lint

# --- SDK Generation ---
sdk-all: sdk-go sdk-ts sdk-unity sdk-cpp sdk-kotlin sdk-swift  ## 모든 클라이언트 SDK 생성
	@echo "=== All SDKs generated ==="

sdk-go:                  ## Go SDK 생성 (gen/go/ 를 replace directive로 재사용)
	@echo "=== Go SDK uses gen/go/ via replace directive ==="
	@echo "Run 'make proto' to regenerate Go gRPC stubs if needed."

sdk-ts:                  ## TypeScript SDK 생성
	@echo "=== Generating TypeScript SDK ==="
	@mkdir -p sdk/typescript/src/generated
	cd proto && buf generate --template ../sdk/typescript/buf.gen.yaml
	@echo "TypeScript SDK 생성 완료: sdk/typescript/src/generated/"

sdk-unity:               ## Unity (C#) SDK 생성
	@echo "=== Generating Unity SDK ==="
	@mkdir -p sdk/unity/generated
	cd proto && buf generate --template ../sdk/unity/buf.gen.yaml
	@echo "Unity SDK 생성 완료: sdk/unity/generated/"

sdk-cpp:                 ## C++ (Unreal) SDK 생성
	@echo "=== Generating C++ SDK ==="
	@mkdir -p sdk/cpp/generated
	cd proto && buf generate --template ../sdk/cpp/buf.gen.yaml
	@echo "C++ SDK 생성 완료: sdk/cpp/generated/"

sdk-kotlin:              ## Kotlin (Android) SDK 생성
	@echo "=== Generating Kotlin SDK ==="
	@mkdir -p sdk/kotlin/src/main/java sdk/kotlin/src/main/kotlin
	cd proto && buf generate --template ../sdk/kotlin/buf.gen.yaml
	@echo "Kotlin SDK 생성 완료: sdk/kotlin/src/main/"

sdk-swift:               ## Swift (iOS) SDK 생성
	@echo "=== Generating Swift SDK ==="
	@mkdir -p sdk/swift/Sources/Generated
	cd proto && buf generate --template ../sdk/swift/buf.gen.yaml
	@echo "Swift SDK 생성 완료: sdk/swift/Sources/Generated/"

sdk-clean:               ## 모든 SDK 생성 코드 삭제
	rm -rf sdk/go/generated sdk/typescript/src/generated sdk/unity/generated
	rm -rf sdk/cpp/generated sdk/kotlin/src/main/java sdk/kotlin/src/main/kotlin/game sdk/kotlin/src/main/kotlin/auth sdk/kotlin/src/main/kotlin/admin
	rm -rf sdk/swift/Sources/Generated
	@echo "SDK 생성 코드 삭제 완료"

# --- Distributable SDK Packages ---
SDK_VERSION ?= v0.0.0-dev

dist-sdk-go:             ## Go SDK 배포 패키지 빌드
	@chmod +x scripts/build-sdk-go.sh
	@bash scripts/build-sdk-go.sh $(SDK_VERSION)

dist-sdk-unity:          ## Unity SDK 배포 패키지 빌드
	@chmod +x scripts/build-sdk-unity.sh
	@bash scripts/build-sdk-unity.sh $(SDK_VERSION)

dist-all: dist-sdk-go dist-sdk-unity  ## 모든 SDK 배포 패키지 빌드
	@echo "=== All distributable SDK packages built ==="
	@echo "Output: dist/"
	@ls -la dist/
