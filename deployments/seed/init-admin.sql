-- deployments/seed/init-admin.sql
-- 초기 슈퍼 어드민 계정 생성
-- 이 스크립트는 앱의 auto migration이 완료된 후 실행해야 합니다.
-- 사용법: make seed-admin

INSERT INTO admins (id, email, password_hash, name, role, status, created_at, updated_at)
VALUES (
  gen_random_uuid(),
  'admin@game-platform.dev',
  '$2a$10$lSo9AYYBW5QRhhmv/sitTOIbIYcl/JTnSneFtNpOVQIiu8gctQRLe',
  'Super Admin',
  'super_admin',
  'active',
  NOW(),
  NOW()
)
ON CONFLICT (email) DO NOTHING;
