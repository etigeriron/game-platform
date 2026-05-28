// internal/worker/push_scheduler.go
package worker

import (
	"context"
	"time"

	"github.com/rs/zerolog"

	pushapp "github.com/lagneid/game-platform/internal/application/push"
	"github.com/lagneid/game-platform/internal/domain/repository"
)

// PushScheduler is a background worker that polls for pending push schedules
// and executes them via the push service.
type PushScheduler struct {
	scheduleRepo repository.PushScheduleRepository
	pushService  *pushapp.Service
	logger       zerolog.Logger
	interval     time.Duration
}

// NewPushScheduler creates a new PushScheduler.
func NewPushScheduler(
	scheduleRepo repository.PushScheduleRepository,
	pushService *pushapp.Service,
	logger zerolog.Logger,
	interval time.Duration,
) *PushScheduler {
	return &PushScheduler{
		scheduleRepo: scheduleRepo,
		pushService:  pushService,
		logger:       logger,
		interval:     interval,
	}
}

// Run starts the scheduler loop. It blocks until the context is cancelled.
func (w *PushScheduler) Run(ctx context.Context) {
	w.logger.Info().
		Dur("interval", w.interval).
		Msg("push scheduler worker started")

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	// Run once immediately on startup
	w.processPendingSchedules(ctx)

	for {
		select {
		case <-ctx.Done():
			w.logger.Info().Msg("push scheduler worker stopped")
			return
		case <-ticker.C:
			w.processPendingSchedules(ctx)
		}
	}
}

// processPendingSchedules finds and executes all pending schedules whose scheduled_at has passed.
func (w *PushScheduler) processPendingSchedules(ctx context.Context) {
	schedules, err := w.scheduleRepo.FindPendingSchedules(ctx)
	if err != nil {
		w.logger.Error().Err(err).Msg("failed to query pending schedules")
		return
	}

	if len(schedules) == 0 {
		return
	}

	w.logger.Info().
		Int("count", len(schedules)).
		Msg("found pending push schedules to process")

	for _, schedule := range schedules {
		if ctx.Err() != nil {
			w.logger.Warn().Msg("context cancelled, stopping schedule processing")
			return
		}

		if err := w.pushService.ExecuteSchedule(ctx, schedule); err != nil {
			w.logger.Error().
				Err(err).
				Str("schedule_id", schedule.ID.String()).
				Msg("failed to execute scheduled push")
		}
	}
}
