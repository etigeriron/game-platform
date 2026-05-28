// 백엔드 API 응답 타입
export interface ApiResponse<T> {
  success: boolean;
  data: T;
  meta?: {
    cursor?: string;
    has_more: boolean;
    total?: number;
  };
}

export interface ApiErrorResponse {
  success: boolean;
  error: {
    code: string;
    message: string;
    details?: unknown;
  };
}

// 관리자
export interface Admin {
  id: string;
  email: string;
  name: string;
  role: "super_admin" | "admin" | "operator" | "viewer";
  game_scopes?: string[];
  status: "active" | "inactive";
  created_at: string;
  updated_at: string;
}

// 게임
export interface Game {
  id: string;
  name: string;
  package_name: string;
  api_key: string;
  api_secret: string;
  status: "active" | "inactive" | "maintenance";
  settings?: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

// 배너
export interface Banner {
  id: string;
  game_id: string;
  title: string;
  image_url: string;
  link_url: string;
  link_type: string;
  position: string;
  platform: string;
  priority: number;
  status: string;
  start_at: string;
  end_at: string;
  created_at: string;
  updated_at: string;
}

// 이벤트
export interface Event {
  id: string;
  game_id: string;
  title: string;
  description: string;
  event_type: string;
  status: string;
  rewards?: Record<string, unknown>;
  conditions?: Record<string, unknown>;
  max_participants?: number;
  start_at: string;
  end_at: string;
  created_at: string;
  updated_at: string;
}

// 푸시 템플릿
export interface PushTemplate {
  id: string;
  game_id: string;
  name: string;
  title: string;
  body: string;
  data?: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

// 푸시 스케줄
export interface PushSchedule {
  id: string;
  game_id: string;
  title: string;
  body: string;
  target_type: string;
  target_value?: unknown;
  scheduled_at: string;
  status: string;
  total_count: number;
  success_count: number;
  fail_count: number;
  created_at: string;
}

// 상품
export interface Product {
  id: string;
  game_id: string;
  name: string;
  description: string;
  product_type: string;
  store_product_id: string;
  price: number;
  currency: string;
  rewards?: Record<string, unknown>;
  is_active: boolean;
  sort_order: number;
  created_at: string;
  updated_at: string;
}

// 결제
export interface Payment {
  id: string;
  user_id: string;
  game_id: string;
  product_id: string;
  store: string;
  transaction_id: string;
  amount: number;
  currency: string;
  status: string;
  refund_reason?: string;
  verified_at?: string;
  created_at: string;
  updated_at: string;
}

// 점검
export interface Maintenance {
  id: string;
  game_id: string;
  title: Record<string, string>;
  message: Record<string, string>;
  status: string;
  start_at: string;
  end_at: string;
  created_at: string;
  updated_at: string;
}

// 앱 버전
export interface AppVersion {
  id: string;
  game_id: string;
  platform: string;
  min_version: string;
  latest_version: string;
  store_url: string;
  force_update: boolean;
  created_at: string;
  updated_at: string;
}

// 감사 로그
export interface AuditLog {
  id: string;
  admin_id: string;
  admin_email: string;
  admin_name: string;
  action: string;
  resource_type: string;
  resource_id?: string;
  details?: Record<string, unknown>;
  ip_address?: string;
  http_method?: string;
  request_path?: string;
  status_code?: number;
  created_at: string;
}

// 로그인 응답
export interface LoginResponse {
  token: {
    access_token: string;
    refresh_token: string;
    expires_in: number;
  };
  admin: Admin;
}

// --- 통계 ---

export interface StatsOverview {
  game_id: string;
  date: string;
  dau: number;
  mau: number;
  new_users: number;
  total_revenue: number;
  paying_users: number;
  arpu: number;
  arppu: number;
}

export interface DailyStats {
  date: string;
  dau: number;
  revenue: number;
}

export interface StatsOverviewResponse {
  summary: StatsOverview;
  daily: DailyStats[];
}

export interface RetentionCohort {
  cohort_date: string;
  cohort_size: number;
  d1: number;
  d3: number;
  d7: number;
  d14: number;
  d30: number;
}

export interface RetentionResponse {
  cohorts: RetentionCohort[];
}

export interface RevenueDaily {
  date: string;
  revenue: number;
  transactions: number;
  paying_users: number;
  arpu: number;
  arppu: number;
}

export interface RevenueResponse {
  daily: RevenueDaily[];
  total_revenue: number;
  avg_arpu: number;
  avg_arppu: number;
}

export interface EventStats {
  event_name: string;
  total_count: number;
  unique_users: number;
}

export interface EventStatsResponse {
  events: EventStats[];
}

// --- 우편 ---

export interface Mail {
  id: string;
  game_id: string;
  sender_type: "system" | "admin";
  target_type: "all" | "segment" | "user";
  target_value?: Record<string, unknown>;
  title: string;
  body: string;
  attachments?: Array<Record<string, unknown>>;
  expires_at?: string;
  created_at: string;
}

export interface MailWithReceipt extends Mail {
  read_at?: string;
  claimed_at?: string;
}

// --- 쿠폰 ---

export interface Coupon {
  id: string;
  game_id: string;
  code: string;
  coupon_type: "single" | "multi";
  rewards: Array<Record<string, unknown>>;
  max_uses: number;
  current_uses: number;
  conditions?: Record<string, unknown>;
  start_at: string;
  end_at: string;
  status: "active" | "inactive" | "expired";
  created_at: string;
  updated_at: string;
}

export interface CouponUsage {
  id: string;
  coupon_id: string;
  user_id: string;
  used_at: string;
}

// --- 리더보드 ---

export interface Leaderboard {
  id: string;
  game_id: string;
  name: string;
  display_name: string;
  sort_order: "desc" | "asc";
  reset_schedule: "none" | "daily" | "weekly" | "monthly" | "season";
  season_start?: string;
  season_end?: string;
  max_entries: number;
  metadata?: Record<string, unknown>;
  status: "active" | "inactive" | "archived";
  created_at: string;
  updated_at: string;
}

export interface LeaderboardEntry {
  user_id: string;
  score: number;
  rank: number;
}

// --- 원격 설정 ---

export interface RemoteConfig {
  id: string;
  game_id: string;
  key: string;
  value: unknown;
  value_type: "string" | "number" | "boolean" | "json";
  description: string;
  version: number;
  conditions?: Record<string, unknown>;
  status: "active" | "inactive";
  created_at: string;
  updated_at: string;
}
