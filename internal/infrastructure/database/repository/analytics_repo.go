package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/lagneid/game-platform/ent"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// AnalyticsRepo implements AnalyticsRepository using ent and raw SQL.
type AnalyticsRepo struct {
	client *ent.Client
	db     *sql.DB
}

// NewAnalyticsRepo creates a new AnalyticsRepo.
func NewAnalyticsRepo(client *ent.Client, db *sql.DB) *AnalyticsRepo {
	return &AnalyticsRepo{client: client, db: db}
}

// CreateBatch inserts multiple analytics events in a single transaction.
func (r *AnalyticsRepo) CreateBatch(ctx context.Context, events []*entity.AnalyticsEvent) error {
	bulk := make([]*ent.AnalyticsEventCreate, len(events))
	for i, e := range events {
		create := r.client.AnalyticsEvent.Create().
			SetGameID(e.GameID).
			SetEventName(e.EventName).
			SetSessionID(e.SessionID).
			SetPlatform(e.Platform).
			SetAppVersion(e.AppVersion)
		if e.UserID != nil {
			create.SetUserID(*e.UserID)
		}
		if e.Properties != nil {
			create.SetProperties(e.Properties)
		}
		bulk[i] = create
	}
	_, err := r.client.AnalyticsEvent.CreateBulk(bulk...).Save(ctx)
	if err != nil {
		return fmt.Errorf("analytics event batch insert failed: %w", err)
	}
	return nil
}

// GetDAU returns distinct user count from analytics_events on a given date.
func (r *AnalyticsRepo) GetDAU(ctx context.Context, gameID uuid.UUID, date time.Time) (int64, error) {
	dateStr := date.Format("2006-01-02")
	query := `
		SELECT COUNT(DISTINCT user_id)
		FROM analytics_events
		WHERE game_id = $1
		  AND user_id IS NOT NULL
		  AND created_at >= $2::date
		  AND created_at < ($2::date + INTERVAL '1 day')
	`
	var count int64
	err := r.db.QueryRowContext(ctx, query, gameID, dateStr).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("DAU query failed: %w", err)
	}
	return count, nil
}

// GetMAU returns distinct user count from analytics_events in the month containing date.
func (r *AnalyticsRepo) GetMAU(ctx context.Context, gameID uuid.UUID, date time.Time) (int64, error) {
	monthStart := time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, date.Location())
	monthEnd := monthStart.AddDate(0, 1, 0)

	query := `
		SELECT COUNT(DISTINCT user_id)
		FROM analytics_events
		WHERE game_id = $1
		  AND user_id IS NOT NULL
		  AND created_at >= $2
		  AND created_at < $3
	`
	var count int64
	err := r.db.QueryRowContext(ctx, query, gameID, monthStart, monthEnd).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("MAU query failed: %w", err)
	}
	return count, nil
}

// GetNewUsers returns new user_game registrations on a given date.
func (r *AnalyticsRepo) GetNewUsers(ctx context.Context, gameID uuid.UUID, date time.Time) (int64, error) {
	dateStr := date.Format("2006-01-02")
	query := `
		SELECT COUNT(*)
		FROM user_games
		WHERE game_id = $1
		  AND created_at >= $2::date
		  AND created_at < ($2::date + INTERVAL '1 day')
	`
	var count int64
	err := r.db.QueryRowContext(ctx, query, gameID, dateStr).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("new users query failed: %w", err)
	}
	return count, nil
}

// GetDailyStats returns DAU and revenue per day in the date range.
func (r *AnalyticsRepo) GetDailyStats(ctx context.Context, gameID uuid.UUID, startDate, endDate time.Time) ([]entity.DailyStats, error) {
	query := `
		WITH dates AS (
			SELECT generate_series($2::date, $3::date, '1 day'::interval)::date AS date
		),
		daily_dau AS (
			SELECT created_at::date AS date, COUNT(DISTINCT user_id) AS dau
			FROM analytics_events
			WHERE game_id = $1 AND user_id IS NOT NULL
			  AND created_at >= $2 AND created_at < ($3::date + INTERVAL '1 day')
			GROUP BY created_at::date
		),
		daily_revenue AS (
			SELECT created_at::date AS date, COALESCE(SUM(amount), 0) AS revenue
			FROM payments
			WHERE game_id = $1 AND status = 'completed'
			  AND created_at >= $2 AND created_at < ($3::date + INTERVAL '1 day')
			GROUP BY created_at::date
		)
		SELECT d.date,
			   COALESCE(dd.dau, 0) AS dau,
			   COALESCE(dr.revenue, 0) AS revenue
		FROM dates d
		LEFT JOIN daily_dau dd ON d.date = dd.date
		LEFT JOIN daily_revenue dr ON d.date = dr.date
		ORDER BY d.date
	`

	rows, err := r.db.QueryContext(ctx, query, gameID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("daily stats query failed: %w", err)
	}
	defer rows.Close()

	var result []entity.DailyStats
	for rows.Next() {
		var ds entity.DailyStats
		var date time.Time
		if err := rows.Scan(&date, &ds.DAU, &ds.Revenue); err != nil {
			return nil, fmt.Errorf("daily stats scan failed: %w", err)
		}
		ds.Date = date.Format("2006-01-02")
		result = append(result, ds)
	}
	return result, rows.Err()
}

// GetRetentionCohorts calculates retention for daily cohorts of new users.
func (r *AnalyticsRepo) GetRetentionCohorts(ctx context.Context, gameID uuid.UUID, startDate, endDate time.Time) ([]entity.RetentionCohort, error) {
	query := `
		WITH cohorts AS (
			SELECT user_id, created_at::date AS cohort_date
			FROM user_games
			WHERE game_id = $1
			  AND created_at >= $2 AND created_at < ($3::date + INTERVAL '1 day')
		),
		cohort_sizes AS (
			SELECT cohort_date, COUNT(*) AS cohort_size
			FROM cohorts
			GROUP BY cohort_date
		),
		retention AS (
			SELECT
				c.cohort_date,
				COUNT(DISTINCT CASE WHEN ae.created_at::date = c.cohort_date + 1 THEN ae.user_id END) AS d1,
				COUNT(DISTINCT CASE WHEN ae.created_at::date = c.cohort_date + 3 THEN ae.user_id END) AS d3,
				COUNT(DISTINCT CASE WHEN ae.created_at::date = c.cohort_date + 7 THEN ae.user_id END) AS d7,
				COUNT(DISTINCT CASE WHEN ae.created_at::date = c.cohort_date + 14 THEN ae.user_id END) AS d14,
				COUNT(DISTINCT CASE WHEN ae.created_at::date = c.cohort_date + 30 THEN ae.user_id END) AS d30
			FROM cohorts c
			LEFT JOIN analytics_events ae
				ON ae.user_id = c.user_id
				AND ae.game_id = $1
				AND ae.created_at >= c.cohort_date
				AND ae.created_at < (c.cohort_date + INTERVAL '31 days')
			GROUP BY c.cohort_date
		)
		SELECT cs.cohort_date, cs.cohort_size,
			   CASE WHEN cs.cohort_size > 0 THEN ROUND(r.d1::numeric / cs.cohort_size * 100, 2) ELSE 0 END,
			   CASE WHEN cs.cohort_size > 0 THEN ROUND(r.d3::numeric / cs.cohort_size * 100, 2) ELSE 0 END,
			   CASE WHEN cs.cohort_size > 0 THEN ROUND(r.d7::numeric / cs.cohort_size * 100, 2) ELSE 0 END,
			   CASE WHEN cs.cohort_size > 0 THEN ROUND(r.d14::numeric / cs.cohort_size * 100, 2) ELSE 0 END,
			   CASE WHEN cs.cohort_size > 0 THEN ROUND(r.d30::numeric / cs.cohort_size * 100, 2) ELSE 0 END
		FROM cohort_sizes cs
		JOIN retention r ON cs.cohort_date = r.cohort_date
		ORDER BY cs.cohort_date
	`

	rows, err := r.db.QueryContext(ctx, query, gameID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("retention query failed: %w", err)
	}
	defer rows.Close()

	var result []entity.RetentionCohort
	for rows.Next() {
		var rc entity.RetentionCohort
		var cohortDate time.Time
		if err := rows.Scan(&cohortDate, &rc.CohortSize, &rc.D1, &rc.D3, &rc.D7, &rc.D14, &rc.D30); err != nil {
			return nil, fmt.Errorf("retention scan failed: %w", err)
		}
		rc.CohortDate = cohortDate.Format("2006-01-02")
		result = append(result, rc)
	}
	return result, rows.Err()
}

// GetDailyRevenue returns daily revenue breakdown from the payments table.
func (r *AnalyticsRepo) GetDailyRevenue(ctx context.Context, gameID uuid.UUID, startDate, endDate time.Time) ([]entity.RevenueDaily, error) {
	query := `
		WITH dates AS (
			SELECT generate_series($2::date, $3::date, '1 day'::interval)::date AS date
		),
		daily AS (
			SELECT
				created_at::date AS date,
				COALESCE(SUM(amount), 0) AS revenue,
				COUNT(*) AS transactions,
				COUNT(DISTINCT user_id) AS paying_users
			FROM payments
			WHERE game_id = $1 AND status = 'completed'
			  AND created_at >= $2 AND created_at < ($3::date + INTERVAL '1 day')
			GROUP BY created_at::date
		),
		daily_active AS (
			SELECT created_at::date AS date, COUNT(DISTINCT user_id) AS dau
			FROM analytics_events
			WHERE game_id = $1 AND user_id IS NOT NULL
			  AND created_at >= $2 AND created_at < ($3::date + INTERVAL '1 day')
			GROUP BY created_at::date
		)
		SELECT d.date,
			   COALESCE(dy.revenue, 0),
			   COALESCE(dy.transactions, 0),
			   COALESCE(dy.paying_users, 0),
			   CASE WHEN COALESCE(da.dau, 0) > 0
			        THEN ROUND(COALESCE(dy.revenue, 0)::numeric / da.dau, 2)
			        ELSE 0 END AS arpu,
			   CASE WHEN COALESCE(dy.paying_users, 0) > 0
			        THEN ROUND(COALESCE(dy.revenue, 0)::numeric / dy.paying_users, 2)
			        ELSE 0 END AS arppu
		FROM dates d
		LEFT JOIN daily dy ON d.date = dy.date
		LEFT JOIN daily_active da ON d.date = da.date
		ORDER BY d.date
	`

	rows, err := r.db.QueryContext(ctx, query, gameID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("daily revenue query failed: %w", err)
	}
	defer rows.Close()

	var result []entity.RevenueDaily
	for rows.Next() {
		var rd entity.RevenueDaily
		var date time.Time
		if err := rows.Scan(&date, &rd.Revenue, &rd.Transactions, &rd.PayingUsers, &rd.ARPU, &rd.ARPPU); err != nil {
			return nil, fmt.Errorf("daily revenue scan failed: %w", err)
		}
		rd.Date = date.Format("2006-01-02")
		result = append(result, rd)
	}
	return result, rows.Err()
}

// GetEventStats returns aggregated event counts.
func (r *AnalyticsRepo) GetEventStats(ctx context.Context, gameID uuid.UUID, startDate, endDate time.Time) ([]entity.EventStats, error) {
	query := `
		SELECT event_name,
			   COUNT(*) AS total_count,
			   COUNT(DISTINCT user_id) AS unique_users
		FROM analytics_events
		WHERE game_id = $1
		  AND created_at >= $2 AND created_at < ($3::date + INTERVAL '1 day')
		GROUP BY event_name
		ORDER BY total_count DESC
		LIMIT 50
	`

	rows, err := r.db.QueryContext(ctx, query, gameID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("event stats query failed: %w", err)
	}
	defer rows.Close()

	var result []entity.EventStats
	for rows.Next() {
		var es entity.EventStats
		if err := rows.Scan(&es.EventName, &es.TotalCount, &es.UniqueUsers); err != nil {
			return nil, fmt.Errorf("event stats scan failed: %w", err)
		}
		result = append(result, es)
	}
	return result, rows.Err()
}
