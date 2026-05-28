// internal/infrastructure/database/postgres.go
package database

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/rs/zerolog"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/lagneid/game-platform/ent"
	"github.com/lagneid/game-platform/internal/config"

	// PostgreSQL 드라이버
	_ "github.com/lib/pq"
)

// NewEntClient 는 PostgreSQL에 연결된 ent 클라이언트를 생성한다.
// 반환값: ent 클라이언트, 원시 *sql.DB (raw SQL 쿼리용), 에러
func NewEntClient(cfg *config.DatabaseConfig, logger zerolog.Logger) (*ent.Client, *sql.DB, error) {
	drv, err := entsql.Open(dialect.Postgres, cfg.DSN())
	if err != nil {
		return nil, nil, fmt.Errorf("SQL 드라이버 생성 실패: %w", err)
	}

	// 연결 풀 설정
	db := drv.DB()
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	// 연결 확인
	if err := db.PingContext(context.Background()); err != nil {
		db.Close()
		return nil, nil, fmt.Errorf("PostgreSQL 연결 확인 실패: %w", err)
	}

	client := ent.NewClient(ent.Driver(drv))

	logger.Info().
		Str("host", cfg.Host).
		Int("port", cfg.Port).
		Str("database", cfg.Name).
		Msg("PostgreSQL 연결 성공")

	return client, db, nil
}

// AutoMigrate 는 ent 스키마를 기반으로 DB 테이블을 자동 생성/마이그레이션한다.
func AutoMigrate(ctx context.Context, client *ent.Client, logger zerolog.Logger) error {
	if err := client.Schema.Create(ctx); err != nil {
		return fmt.Errorf("auto migration 실패: %w", err)
	}
	logger.Info().Msg("DB auto migration 완료")
	return nil
}

// Close 는 ent 클라이언트를 닫는다.
func Close(client *ent.Client, logger zerolog.Logger) {
	if err := client.Close(); err != nil {
		logger.Error().Err(err).Msg("ent 클라이언트 닫기 실패")
	}
}
