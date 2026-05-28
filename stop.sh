#!/bin/bash
# game-platform 서버 중지 스크립트

PROJECT_DIR="$(cd "$(dirname "$0")" && pwd)"
PID_DIR="$PROJECT_DIR/pids"

stop_process() {
    local name="$1"
    local pidfile="$PID_DIR/$2.pid"

    if [ ! -f "$pidfile" ]; then
        echo "[$name] 실행 중이 아님 (PID 파일 없음)"
        return
    fi

    local pid
    pid=$(cat "$pidfile")

    if kill -0 "$pid" 2>/dev/null; then
        # 프로세스 그룹 전체 종료 (자식 프로세스 포함)
        kill -- -"$pid" 2>/dev/null || kill "$pid" 2>/dev/null
        echo "[$name] 종료됨 (PID: $pid)"
    else
        echo "[$name] 이미 종료된 상태"
    fi

    rm -f "$pidfile"
}

# 포트를 점유하고 있는 프로세스 강제 종료
kill_port() {
    local port="$1"
    local pids
    pids=$(lsof -ti :"$port" 2>/dev/null)
    if [ -n "$pids" ]; then
        echo "[Port $port] 잔여 프로세스 강제 종료: $pids"
        echo "$pids" | xargs kill -9 2>/dev/null
    fi
}

stop_infra() {
    echo "[Monitoring] Prometheus + Grafana 중지 중..."
    docker compose -f "$PROJECT_DIR/deployments/docker-compose.monitoring.yml" down
    echo "[Monitoring] 중지됨"
    echo "[Infra] Docker 인프라 중지 중..."
    docker compose -f "$PROJECT_DIR/deployments/docker-compose.infra.yml" down
    echo "[Infra] Docker 인프라 중지됨"
}

case "${1:-all}" in
    infra)  stop_infra ;;
    api)
        stop_process "API" "api"
        kill_port 51311
        ;;
    admin)
        stop_process "Admin API" "admin"
        kill_port 51310
        ;;
    web)
        stop_process "Admin Web" "web"
        kill_port 51320
        ;;
    all)
        stop_process "API" "api"
        stop_process "Admin API" "admin"
        stop_process "Admin Web" "web"
        kill_port 51311
        kill_port 51310
        kill_port 51320
        stop_infra
        echo "[완료] 모든 서비스 중지됨"
        ;;
    *)
        echo "Usage: $0 {infra|api|admin|web|all}"
        exit 1
        ;;
esac
