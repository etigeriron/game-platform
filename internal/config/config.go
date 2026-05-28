// internal/config/config.go
package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config 는 애플리케이션 전체 설정을 담는 최상위 구조체이다.
type Config struct {
	Server        ServerConfig        `mapstructure:"server"`
	GRPC          GRPCConfig          `mapstructure:"grpc"`
	Database      DatabaseConfig      `mapstructure:"database"`
	Redis         RedisConfig         `mapstructure:"redis"`
	NATS          NATSConfig          `mapstructure:"nats"`
	Auth          AuthConfig          `mapstructure:"auth"`
	Admin         AdminConfig         `mapstructure:"admin"`
	Push          PushConfig          `mapstructure:"push"`
	Payment       PaymentConfig       `mapstructure:"payment"`
	Observability ObservabilityConfig `mapstructure:"observability"`
	Security      SecurityConfig      `mapstructure:"security"`
	RateLimit     RateLimitConfig     `mapstructure:"rate_limit"`
}

// SecurityConfig 는 보안 관련 설정이다.
type SecurityConfig struct {
	MaxBodySize        int64    `mapstructure:"max_body_size"`
	CORSAllowedOrigins []string `mapstructure:"cors_allowed_origins"`
}

// RateLimitConfig 는 Rate Limiting 설정이다.
type RateLimitConfig struct {
	RPS             float64       `mapstructure:"rps"`
	Burst           int           `mapstructure:"burst"`
	UserRPS         float64       `mapstructure:"user_rps"`
	UserBurst       int           `mapstructure:"user_burst"`
	CleanupInterval time.Duration `mapstructure:"cleanup_interval"`
}

// ServerConfig 는 HTTP 서버 설정이다.
type ServerConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	Mode            string        `mapstructure:"mode"` // debug | release | test
	ReadTimeout     time.Duration `mapstructure:"read_timeout"`
	WriteTimeout    time.Duration `mapstructure:"write_timeout"`
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
}

// GRPCConfig is the gRPC server configuration.
type GRPCConfig struct {
	Enabled          bool `mapstructure:"enabled"`
	Port             int  `mapstructure:"port"`
	EnableReflection bool `mapstructure:"enable_reflection"`
}

// DatabaseConfig 는 PostgreSQL 연결 설정이다.
type DatabaseConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	Name            string        `mapstructure:"name"`
	SSLMode         string        `mapstructure:"ssl_mode"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

// DSN 은 PostgreSQL 연결 문자열을 반환한다.
func (d *DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode,
	)
}

// RedisConfig 는 Redis 연결 설정이다.
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

// Addr 은 Redis 주소를 반환한다.
func (r *RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

// NATSConfig 는 NATS 연결 설정이다.
type NATSConfig struct {
	URL       string `mapstructure:"url"`
	ClusterID string `mapstructure:"cluster_id"`
}

// AuthConfig 는 인증 관련 설정이다.
type AuthConfig struct {
	JWT    JWTConfig    `mapstructure:"jwt"`
	Google GoogleConfig `mapstructure:"google"`
	Apple  AppleConfig  `mapstructure:"apple"`
}

// JWTConfig 는 JWT 토큰 설정이다.
type JWTConfig struct {
	Secret          string        `mapstructure:"secret"`
	AccessTokenTTL  time.Duration `mapstructure:"access_token_ttl"`
	RefreshTokenTTL time.Duration `mapstructure:"refresh_token_ttl"`
}

// GoogleConfig 는 Google OAuth 설정이다.
type GoogleConfig struct {
	ClientID string `mapstructure:"client_id"`
}

// AppleConfig 는 Apple Sign-In 설정이다.
type AppleConfig struct {
	BundleID string `mapstructure:"bundle_id"`
}

// AdminConfig 는 관리자 시스템 설정이다.
type AdminConfig struct {
	JWT JWTConfig `mapstructure:"jwt"`
}

// SchedulerConfig is the push scheduler worker configuration.
type SchedulerConfig struct {
	Enabled  bool          `mapstructure:"enabled"`
	Interval time.Duration `mapstructure:"interval"`
}

// PushConfig 는 푸시 알림 설정이다.
type PushConfig struct {
	FCM       FCMConfig       `mapstructure:"fcm"`
	APNs      APNsConfig      `mapstructure:"apns"`
	Scheduler SchedulerConfig `mapstructure:"scheduler"`
}

// FCMConfig 는 Firebase Cloud Messaging 설정이다.
type FCMConfig struct {
	CredentialsPath string `mapstructure:"credentials_path"`
}

// APNsConfig 는 Apple Push Notification service 설정이다.
type APNsConfig struct {
	KeyPath    string `mapstructure:"key_path"`
	KeyID      string `mapstructure:"key_id"`
	TeamID     string `mapstructure:"team_id"`
	Production bool   `mapstructure:"production"`
}

// PaymentConfig 는 결제 관련 설정이다.
type PaymentConfig struct {
	Apple  ApplePaymentConfig  `mapstructure:"apple"`
	Google GooglePaymentConfig `mapstructure:"google"`
}

// ApplePaymentConfig 는 Apple 인앱 결제 설정이다.
type ApplePaymentConfig struct {
	SharedSecret string `mapstructure:"shared_secret"`
	Sandbox      bool   `mapstructure:"sandbox"`
}

// GooglePaymentConfig 는 Google Play 결제 설정이다.
type GooglePaymentConfig struct {
	CredentialsPath string `mapstructure:"credentials_path"`
}

// ObservabilityConfig 는 로깅/트레이싱/메트릭 설정이다.
type ObservabilityConfig struct {
	Log     LogConfig     `mapstructure:"log"`
	Tracing TracingConfig `mapstructure:"tracing"`
	Metrics MetricsConfig `mapstructure:"metrics"`
}

// LogConfig 는 로깅 설정이다.
type LogConfig struct {
	Level  string `mapstructure:"level"`  // debug | info | warn | error
	Format string `mapstructure:"format"` // json | console
}

// TracingConfig 는 분산 트레이싱 설정이다.
type TracingConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	Endpoint string `mapstructure:"endpoint"`
}

// MetricsConfig 는 메트릭 수집 설정이다.
type MetricsConfig struct {
	Enabled bool `mapstructure:"enabled"`
	Port    int  `mapstructure:"port"`
}

// Load 는 설정 파일과 환경 변수에서 설정을 로딩한다.
func Load(configPath string, env string) (*Config, error) {
	v := viper.New()

	// 기본 설정 파일 로딩
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(configPath)

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("기본 설정 파일 로딩 실패: %w", err)
	}

	// 환경별 설정 파일 머지 (config.dev.yaml 등)
	if env != "" {
		v.SetConfigName(fmt.Sprintf("config.%s", env))
		if err := v.MergeInConfig(); err != nil {
			// 환경별 설정 파일이 없을 수도 있으므로 경고만 출력
			fmt.Printf("[WARN] 환경별 설정 파일(config.%s.yaml) 없음, 기본 설정 사용\n", env)
		}
	}

	// 환경 변수 오버라이드
	v.SetEnvPrefix("GAMEPLATFORM")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// 기본값 설정
	setDefaults(v)

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("설정 언마샬 실패: %w", err)
	}

	return &cfg, nil
}

// setDefaults 는 설정의 기본값을 지정한다.
func setDefaults(v *viper.Viper) {
	// Server
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.port", 51311)
	v.SetDefault("server.mode", "debug")
	v.SetDefault("server.read_timeout", "10s")
	v.SetDefault("server.write_timeout", "30s")
	v.SetDefault("server.shutdown_timeout", "15s")

	// gRPC
	v.SetDefault("grpc.enabled", true)
	v.SetDefault("grpc.port", 51316)
	v.SetDefault("grpc.enable_reflection", true)

	// Database
	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 51312)
	v.SetDefault("database.user", "game_platform")
	v.SetDefault("database.password", "game_platform_dev")
	v.SetDefault("database.name", "game_platform")
	v.SetDefault("database.ssl_mode", "disable")
	v.SetDefault("database.max_open_conns", 50)
	v.SetDefault("database.max_idle_conns", 10)
	v.SetDefault("database.conn_max_lifetime", "30m")

	// Redis
	v.SetDefault("redis.host", "localhost")
	v.SetDefault("redis.port", 51313)
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.db", 0)
	v.SetDefault("redis.pool_size", 50)

	// NATS
	v.SetDefault("nats.url", "nats://localhost:51314")
	v.SetDefault("nats.cluster_id", "game-platform")

	// Auth
	v.SetDefault("auth.jwt.secret", "change-me-in-production")
	v.SetDefault("auth.jwt.access_token_ttl", "1h")
	v.SetDefault("auth.jwt.refresh_token_ttl", "720h")
	v.SetDefault("auth.google.client_id", "")
	v.SetDefault("auth.apple.bundle_id", "")

	// Push
	v.SetDefault("push.fcm.credentials_path", "")
	v.SetDefault("push.apns.key_path", "")
	v.SetDefault("push.apns.key_id", "")
	v.SetDefault("push.apns.team_id", "")
	v.SetDefault("push.apns.production", false)

	// Push Scheduler
	v.SetDefault("push.scheduler.enabled", true)
	v.SetDefault("push.scheduler.interval", "1m")

	// Admin
	v.SetDefault("admin.jwt.secret", "admin-change-me-in-production")
	v.SetDefault("admin.jwt.access_token_ttl", "8h")
	v.SetDefault("admin.jwt.refresh_token_ttl", "720h")

	// Payment
	v.SetDefault("payment.apple.shared_secret", "")
	v.SetDefault("payment.apple.sandbox", true)
	v.SetDefault("payment.google.credentials_path", "")

	// Observability
	v.SetDefault("observability.log.level", "info")
	v.SetDefault("observability.log.format", "json")
	v.SetDefault("observability.tracing.enabled", false)
	v.SetDefault("observability.tracing.endpoint", "http://localhost:51319")
	v.SetDefault("observability.metrics.enabled", false)
	v.SetDefault("observability.metrics.port", 51317)

	// Security
	v.SetDefault("security.max_body_size", 1048576) // 1MB
	v.SetDefault("security.cors_allowed_origins", []string{"https://admin.game-platform.com"})

	// Rate Limit
	v.SetDefault("rate_limit.rps", 100)
	v.SetDefault("rate_limit.burst", 200)
	v.SetDefault("rate_limit.user_rps", 20)
	v.SetDefault("rate_limit.user_burst", 40)
	v.SetDefault("rate_limit.cleanup_interval", "10m")
}
