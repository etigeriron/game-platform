#!/bin/bash
# 초기 슈퍼 어드민 계정 생성
# ent ORM auto migration이 완료된 후 실행해야 합니다.
# 서버(make run)를 먼저 시작하여 admins 테이블이 생성된 상태에서 실행하세요.

PGHOST=${PGHOST:-localhost}
PGPORT=${PGPORT:-51312}
PGUSER=${PGUSER:-game_platform}
PGPASSWORD=${PGPASSWORD:-game_platform_dev}
PGDATABASE=${PGDATABASE:-game_platform}

export PGPASSWORD

# psql 경로 탐색 (macOS Homebrew libpq 대응)
PSQL=$(command -v psql 2>/dev/null)
if [ -z "$PSQL" ] && [ -f /opt/homebrew/opt/libpq/bin/psql ]; then
  PSQL=/opt/homebrew/opt/libpq/bin/psql
fi
if [ -z "$PSQL" ]; then
  echo "Error: psql not found. Install postgresql-client (Ubuntu) or libpq (macOS)."
  exit 1
fi

$PSQL -h "$PGHOST" -p "$PGPORT" -U "$PGUSER" -d "$PGDATABASE" -c "
INSERT INTO admins (id, email, password_hash, name, role, status, created_at, updated_at)
VALUES (
  gen_random_uuid(),
  'admin@game-platform.dev',
  '\$2a\$10\$lSo9AYYBW5QRhhmv/sitTOIbIYcl/JTnSneFtNpOVQIiu8gctQRLe',
  'Super Admin',
  'super_admin',
  'active',
  NOW(),
  NOW()
)
ON CONFLICT (email) DO NOTHING;
"

echo "Admin seed complete: admin@game-platform.dev / admin1234!"
