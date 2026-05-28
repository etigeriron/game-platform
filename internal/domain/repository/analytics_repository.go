package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// AnalyticsRepository is the data access interface for analytics.
type AnalyticsRepository interface {
	// CreateBatch inserts multiple analytics events.
	CreateBatch(ctx context.Context, events []*entity.AnalyticsEvent) error

	// GetDAU returns the count of distinct users active on a given date for a game.
	GetDAU(ctx context.Context, gameID uuid.UUID, date time.Time) (int64, error)

	// GetMAU returns the count of distinct users active in the month containing the given date.
	GetMAU(ctx context.Context, gameID uuid.UUID, date time.Time) (int64, error)

	// GetNewUsers returns the count of new user_games registrations on a given date.
	GetNewUsers(ctx context.Context, gameID uuid.UUID, date time.Time) (int64, error)

	// GetDailyStats returns DAU and revenue for each day in the date range.
	GetDailyStats(ctx context.Context, gameID uuid.UUID, startDate, endDate time.Time) ([]entity.DailyStats, error)

	// GetRetentionCohorts calculates D1/D3/D7/D14/D30 retention for cohorts in the date range.
	GetRetentionCohorts(ctx context.Context, gameID uuid.UUID, startDate, endDate time.Time) ([]entity.RetentionCohort, error)

	// GetDailyRevenue returns daily revenue breakdown for the date range.
	GetDailyRevenue(ctx context.Context, gameID uuid.UUID, startDate, endDate time.Time) ([]entity.RevenueDaily, error)

	// GetEventStats returns aggregated event counts for the date range.
	GetEventStats(ctx context.Context, gameID uuid.UUID, startDate, endDate time.Time) ([]entity.EventStats, error)
}
