#!/bin/bash
# game-platform 서버 시작 스크립트
# SSH 연결 해제 후에도 서버가 계속 실행됩니다

set -e

PROJECT_DIR="$(cd "$(dirname "$0")" && pwd)"
LOG_DIR="$PROJECT_DIR/logs"
PID_DIR="$PROJECT_DIR/pids"

mkdir -p "$LOG_DIR" "$PID_DIR"

start_infra() {
    echo "[Infra] Docker 인프라 시작 중 (PostgreSQL, Redis, NATS)..."
    docker compose -f "$PROJECT_DIR/deployments/docker-compose.infra.yml" up -d
    echo "[Infra] Docker 인프라 시작됨"
    echo "[Monitoring] Prometheus + Grafana 시작 중..."
    docker compose -f "$PROJECT_DIR/deployments/docker-compose.monitoring.yml" up -d
    echo "[Monitoring] 시작됨"
    echo "[Infra] 헬스체크 대기 중..."
    sleep 5
}

seed_admin() {
    echo "[Seed] 초기 어드민 계정 생성 중..."
    local retries=0
    local max_retries=10
    # API 서버가 DB 마이그레이션 완료할 때까지 대기
    while [ $retries -lt $max_retries ]; do
        if PGPASSWORD=game_platform_dev psql -h localhost -p 51312 -U game_platform -d game_platform -c "SELECT 1 FROM admins LIMIT 1" >/dev/null 2>&1; then
            break
        fi
        retries=$((retries + 1))
        echo "[Seed] DB 테이블 대기 중... ($retries/$max_retries)"
        sleep 3
    done
    bash "$PROJECT_DIR/scripts/seed-admin.sh"
    echo "[Seed] 어드민 계정 생성 완료 (admin@game-platform.dev / admin1234!)"
}

start_api() {
    if [ -f "$PID_DIR/api.pid" ] && kill -0 "$(cat "$PID_DIR/api.pid")" 2>/dev/null; then
        echo "[API] 이미 실행 중 (PID: $(cat "$PID_DIR/api.pid"))"
        return
    fi
    echo "[API] 빌드 중..."
    cd "$PROJECT_DIR" && go build -o bin/api ./cmd/api
    echo "[API] 시작 중... (port: 51311)"
    nohup "$PROJECT_DIR/bin/api" > "$LOG_DIR/api.log" 2>&1 &
    echo $! > "$PID_DIR/api.pid"
    echo "[API] 시작됨 (PID: $!)"
    # API 서버 시작 후 자동으로 어드민 시드
    seed_admin
}

start_admin() {
    if [ -f "$PID_DIR/admin.pid" ] && kill -0 "$(cat "$PID_DIR/admin.pid")" 2>/dev/null; then
        echo "[Admin API] 이미 실행 중 (PID: $(cat "$PID_DIR/admin.pid"))"
        return
    fi
    echo "[Admin API] 빌드 중..."
    cd "$PROJECT_DIR" && go build -o bin/admin ./cmd/admin
    echo "[Admin API] 시작 중... (port: 51310)"
    nohup "$PROJECT_DIR/bin/admin" > "$LOG_DIR/admin.log" 2>&1 &
    echo $! > "$PID_DIR/admin.pid"
    echo "[Admin API] 시작됨 (PID: $!)"
}

start_web() {
    if [ -f "$PID_DIR/web.pid" ] && kill -0 "$(cat "$PID_DIR/web.pid")" 2>/dev/null; then
        echo "[Admin Web] 이미 실행 중 (PID: $(cat "$PID_DIR/web.pid"))"
        return
    fi
    echo "[Admin Web] 빌드 중..."
    cd "$PROJECT_DIR/admin-web" && npm install --silent && npm run build
    echo "[Admin Web] 시작 중... (port: 51320)"
    # setsid로 새 프로세스 그룹 생성 (stop.sh에서 그룹 전체 종료 가능)
    nohup setsid npx vite preview --host 0.0.0.0 --port 51320 > "$LOG_DIR/web.log" 2>&1 &
    echo $! > "$PID_DIR/web.pid"
    echo "[Admin Web] 시작됨 (PID: $!)"
}

case "${1:-all}" in
    infra)  start_infra ;;
    api)    start_api ;;
    admin)  start_admin ;;
    web)    start_web ;;
    all)
        start_infra
        start_api
        start_admin
        start_web
        ;;
    *)
        echo "Usage: $0 {infra|api|admin|web|all}"
        exit 1
        ;;
esac

echo ""
echo "=== 접속 정보 ==="
echo "API 서버:       http://localhost:51311"
echo "Swagger 문서:   http://localhost:51311/swagger/index.html"
echo "Admin API:      http://localhost:51310"
echo "Admin Web:      http://localhost:51320"
echo "gRPC:           localhost:51316"
echo "PostgreSQL:     localhost:51312"
echo "Redis:          localhost:51313"
echo "NATS:           localhost:51314"
echo ""
echo "=== 로그 확인 ==="
echo "API:       tail -f $LOG_DIR/api.log"
echo "Admin API: tail -f $LOG_DIR/admin.log"
echo "Admin Web: tail -f $LOG_DIR/web.log"
