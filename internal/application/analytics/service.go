package analytics

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/internal/domain/repository"
	"github.com/lagneid/game-platform/internal/infrastructure/cache"
	"github.com/lagneid/game-platform/pkg/apperror"
)

const dateLayout = "2006-01-02"

// Service provides analytics and statistics operations.
type Service struct {
	analyticsRepo repository.AnalyticsRepository
	statsCache    *cache.StatsCache
	logger        zerolog.Logger
}

// NewService creates a new analytics Service.
func NewService(
	analyticsRepo repository.AnalyticsRepository,
	statsCache *cache.StatsCache,
	logger zerolog.Logger,
) *Service {
	return &Service{
		analyticsRepo: analyticsRepo,
		statsCache:    statsCache,
		logger:        logger,
	}
}

// TrackEvents stores a batch of analytics events from a client.
func (s *Service) TrackEvents(ctx context.Context, userID uuid.UUID, gameID uuid.UUID, req *entity.TrackEventsRequest) error {
	events := make([]*entity.AnalyticsEvent, len(req.Events))
	for i, e := range req.Events {
		events[i] = &entity.AnalyticsEvent{
			GameID:     gameID,
			UserID:     &userID,
			EventName:  e.EventName,
			Properties: e.Properties,
			SessionID:  e.SessionID,
			Platform:   e.Platform,
			AppVersion: e.AppVersion,
		}
	}

	if err := s.analyticsRepo.CreateBatch(ctx, events); err != nil {
		s.logger.Error().Err(err).
			Str("game_id", gameID.String()).
			Int("event_count", len(events)).
			Msg("analytics event batch insert failed")
		return apperror.ErrInternal(err)
	}

	s.logger.Debug().
		Str("game_id", gameID.String()).
		Int("event_count", len(events)).
		Msg("analytics events tracked")

	return nil
}

// parseDateRange parses start/end date strings, defaults to last 30 days.
func parseDateRange(startDateStr, endDateStr string) (time.Time, time.Time, error) {
	now := time.Now()
	endDate := now
	startDate := now.AddDate(0, 0, -30)

	if startDateStr != "" {
		d, err := time.Parse(dateLayout, startDateStr)
		if err != nil {
			return time.Time{}, time.Time{}, apperror.ErrValidation("start_date format must be YYYY-MM-DD", nil)
		}
		startDate = d
	}
	if endDateStr != "" {
		d, err := time.Parse(dateLayout, endDateStr)
		if err != nil {
			return time.Time{}, time.Time{}, apperror.ErrValidation("end_date format must be YYYY-MM-DD", nil)
		}
		endDate = d
	}

	return startDate, endDate, nil
}

// GetOverview returns summary stats (DAU, MAU, revenue) with daily trend.
func (s *Service) GetOverview(ctx context.Context, gameID uuid.UUID, startDateStr, endDateStr string) (*entity.StatsOverviewResponse, error) {
	startDate, endDate, err := parseDateRange(startDateStr, endDateStr)
	if err != nil {
		return nil, err
	}

	// 캐시 조회
	if s.statsCache != nil {
		var cached entity.StatsOverviewResponse
		found, cacheErr := s.statsCache.Get(ctx, gameID, "overview", startDate.Format(dateLayout), endDate.Format(dateLayout), &cached)
		if cacheErr != nil {
			s.logger.Warn().Err(cacheErr).Msg("stats cache get failed, fallback to DB")
		}
		if found {
			return &cached, nil
		}
	}

	today := time.Now()

	dau, err := s.analyticsRepo.GetDAU(ctx, gameID, today)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	mau, err := s.analyticsRepo.GetMAU(ctx, gameID, today)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	newUsers, err := s.analyticsRepo.GetNewUsers(ctx, gameID, today)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	daily, err := s.analyticsRepo.GetDailyStats(ctx, gameID, startDate, endDate)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	// Calculate total revenue from daily data
	var totalRevenue float64
	for _, d := range daily {
		totalRevenue += d.Revenue
	}

	// ARPU (today only for summary)
	var arpu float64
	if dau > 0 {
		todayStr := today.Format(dateLayout)
		for _, d := range daily {
			if d.Date == todayStr {
				arpu = d.Revenue / float64(dau)
				break
			}
		}
	}

	summary := entity.StatsOverview{
		GameID:       gameID.String(),
		Date:         today.Format(dateLayout),
		DAU:          dau,
		MAU:          mau,
		NewUsers:     newUsers,
		TotalRevenue: totalRevenue,
		PayingUsers:  0,
		ARPU:         arpu,
		ARPPU:        0,
	}

	result := &entity.StatsOverviewResponse{
		Summary: summary,
		Daily:   daily,
	}

	// 캐시 저장
	if s.statsCache != nil {
		if cacheErr := s.statsCache.Set(ctx, gameID, "overview", startDate.Format(dateLayout), endDate.Format(dateLayout), result); cacheErr != nil {
			s.logger.Warn().Err(cacheErr).Msg("stats cache set failed")
		}
	}

	return result, nil
}

// GetRetention returns cohort retention data.
func (s *Service) GetRetention(ctx context.Context, gameID uuid.UUID, startDateStr, endDateStr string) (*entity.RetentionResponse, error) {
	startDate, endDate, err := parseDateRange(startDateStr, endDateStr)
	if err != nil {
		return nil, err
	}

	// 캐시 조회
	if s.statsCache != nil {
		var cached entity.RetentionResponse
		found, cacheErr := s.statsCache.Get(ctx, gameID, "retention", startDate.Format(dateLayout), endDate.Format(dateLayout), &cached)
		if cacheErr != nil {
			s.logger.Warn().Err(cacheErr).Msg("stats cache get failed, fallback to DB")
		}
		if found {
			return &cached, nil
		}
	}

	cohorts, err := s.analyticsRepo.GetRetentionCohorts(ctx, gameID, startDate, endDate)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	result := &entity.RetentionResponse{Cohorts: cohorts}

	// 캐시 저장
	if s.statsCache != nil {
		if cacheErr := s.statsCache.Set(ctx, gameID, "retention", startDate.Format(dateLayout), endDate.Format(dateLayout), result); cacheErr != nil {
			s.logger.Warn().Err(cacheErr).Msg("stats cache set failed")
		}
	}

	return result, nil
}

// GetRevenue returns daily revenue breakdown.
func (s *Service) GetRevenue(ctx context.Context, gameID uuid.UUID, startDateStr, endDateStr string) (*entity.RevenueResponse, error) {
	startDate, endDate, err := parseDateRange(startDateStr, endDateStr)
	if err != nil {
		return nil, err
	}

	// 캐시 조회
	if s.statsCache != nil {
		var cached entity.RevenueResponse
		found, cacheErr := s.statsCache.Get(ctx, gameID, "revenue", startDate.Format(dateLayout), endDate.Format(dateLayout), &cached)
		if cacheErr != nil {
			s.logger.Warn().Err(cacheErr).Msg("stats cache get failed, fallback to DB")
		}
		if found {
			return &cached, nil
		}
	}

	daily, err := s.analyticsRepo.GetDailyRevenue(ctx, gameID, startDate, endDate)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	var totalRevenue float64
	var totalARPU, totalARPPU float64
	var arpuDays, arppuDays int
	for _, d := range daily {
		totalRevenue += d.Revenue
		if d.ARPU > 0 {
			totalARPU += d.ARPU
			arpuDays++
		}
		if d.ARPPU > 0 {
			totalARPPU += d.ARPPU
			arppuDays++
		}
	}

	var avgARPU, avgARPPU float64
	if arpuDays > 0 {
		avgARPU = totalARPU / float64(arpuDays)
	}
	if arppuDays > 0 {
		avgARPPU = totalARPPU / float64(arppuDays)
	}

	result := &entity.RevenueResponse{
		Daily:        daily,
		TotalRevenue: totalRevenue,
		AvgARPU:      avgARPU,
		AvgARPPU:     avgARPPU,
	}

	// 캐시 저장
	if s.statsCache != nil {
		if cacheErr := s.statsCache.Set(ctx, gameID, "revenue", startDate.Format(dateLayout), endDate.Format(dateLayout), result); cacheErr != nil {
			s.logger.Warn().Err(cacheErr).Msg("stats cache set failed")
		}
	}

	return result, nil
}

// GetEventStats returns aggregated event statistics.
func (s *Service) GetEventStats(ctx context.Context, gameID uuid.UUID, startDateStr, endDateStr string) (*entity.EventStatsResponse, error) {
	startDate, endDate, err := parseDateRange(startDateStr, endDateStr)
	if err != nil {
		return nil, err
	}

	// 캐시 조회
	if s.statsCache != nil {
		var cached entity.EventStatsResponse
		found, cacheErr := s.statsCache.Get(ctx, gameID, "events", startDate.Format(dateLayout), endDate.Format(dateLayout), &cached)
		if cacheErr != nil {
			s.logger.Warn().Err(cacheErr).Msg("stats cache get failed, fallback to DB")
		}
		if found {
			return &cached, nil
		}
	}

	events, err := s.analyticsRepo.GetEventStats(ctx, gameID, startDate, endDate)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	result := &entity.EventStatsResponse{Events: events}

	// 캐시 저장
	if s.statsCache != nil {
		if cacheErr := s.statsCache.Set(ctx, gameID, "events", startDate.Format(dateLayout), endDate.Format(dateLayout), result); cacheErr != nil {
			s.logger.Warn().Err(cacheErr).Msg("stats cache set failed")
		}
	}

	return result, nil
}
