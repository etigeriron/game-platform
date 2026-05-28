# deployments/docker/Dockerfile
# 멀티스테이지 빌드: API 서버

# --- Build Stage ---
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

# 의존성 캐싱 (go.mod/go.sum이 변경되지 않으면 캐시 활용)
COPY go.mod go.sum ./
RUN go mod download

# 소스 코드 복사 및 빌드
COPY . .

# 빌드 인수: 버전 정보 주입 가능
ARG VERSION=dev
ARG COMMIT_SHA=unknown

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w -X main.version=${VERSION} -X main.commitSHA=${COMMIT_SHA}" \
    -o /app/bin/api ./cmd/api

# --- Runtime Stage ---
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata curl

# 비루트 유저 생성
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

WORKDIR /app

# 바이너리 및 설정 복사
COPY --from=builder /app/bin/api /app/api
COPY --from=builder /app/configs /app/configs

# 소유권 설정
RUN chown -R appuser:appgroup /app

# 비루트 유저로 전환
USER appuser

EXPOSE 51311

# 헬스체크 (Gin의 /health 엔드포인트 사용)
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD curl -f http://localhost:51311/health || exit 1

ENTRYPOINT ["/app/api"]
CMD ["-config", "/app/configs", "-env", "prod"]
