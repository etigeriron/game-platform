package leaderboard

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/internal/domain/repository"
	"github.com/lagneid/game-platform/pkg/apperror"
)

const timeLayout = "2006-01-02T15:04:05Z07:00"

type Service struct {
	lbRepo      repository.LeaderboardRepository
	rankingRepo repository.LeaderboardRankingRepository
	logger      zerolog.Logger
}

func NewService(
	lbRepo repository.LeaderboardRepository,
	rankingRepo repository.LeaderboardRankingRepository,
	logger zerolog.Logger,
) *Service {
	return &Service{
		lbRepo:      lbRepo,
		rankingRepo: rankingRepo,
		logger:      logger,
	}
}

// --- 어드민 API ---

// Create 는 리더보드를 생성한다.
func (s *Service) Create(ctx context.Context, gameID uuid.UUID, req *entity.CreateLeaderboardRequest) (*entity.Leaderboard, error) {
	existing, err := s.lbRepo.FindByName(ctx, gameID, req.Name)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if existing != nil {
		return nil, apperror.ErrConflict("LEADERBOARD", "이미 존재하는 리더보드 이름입니다")
	}

	lb := &entity.Leaderboard{
		GameID:        gameID,
		Name:          req.Name,
		DisplayName:   req.DisplayName,
		SortOrder:     entity.LeaderboardSortOrder(req.SortOrder),
		ResetSchedule: entity.LeaderboardResetSchedule(req.ResetSchedule),
		MaxEntries:    req.MaxEntries,
		Metadata:      req.Metadata,
		Status:        entity.LeaderboardStatusActive,
	}

	if req.SeasonStart != nil {
		t, err := time.Parse(timeLayout, *req.SeasonStart)
		if err != nil {
			return nil, apperror.ErrValidation("season_start 형식이 잘못되었습니다 (ISO 8601)", nil)
		}
		lb.SeasonStart = &t
	}
	if req.SeasonEnd != nil {
		t, err := time.Parse(timeLayout, *req.SeasonEnd)
		if err != nil {
			return nil, apperror.ErrValidation("season_end 형식이 잘못되었습니다 (ISO 8601)", nil)
		}
		lb.SeasonEnd = &t
	}

	created, err := s.lbRepo.Create(ctx, lb)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	s.logger.Info().Str("leaderboard_id", created.ID.String()).Str("name", created.Name).Msg("리더보드 생성")
	return created, nil
}

// GetByID 는 리더보드 상세를 조회한다.
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*entity.Leaderboard, error) {
	lb, err := s.lbRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if lb == nil {
		return nil, apperror.ErrNotFound("LEADERBOARD")
	}
	return lb, nil
}

// Update 는 리더보드를 수정한다.
func (s *Service) Update(ctx context.Context, id uuid.UUID, req *entity.UpdateLeaderboardRequest) (*entity.Leaderboard, error) {
	existing, err := s.lbRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if existing == nil {
		return nil, apperror.ErrNotFound("LEADERBOARD")
	}

	if req.DisplayName != nil {
		existing.DisplayName = *req.DisplayName
	}
	if req.SortOrder != nil {
		existing.SortOrder = entity.LeaderboardSortOrder(*req.SortOrder)
	}
	if req.ResetSchedule != nil {
		existing.ResetSchedule = entity.LeaderboardResetSchedule(*req.ResetSchedule)
	}
	if req.SeasonStart != nil {
		t, err := time.Parse(timeLayout, *req.SeasonStart)
		if err != nil {
			return nil, apperror.ErrValidation("season_start 형식 오류", nil)
		}
		existing.SeasonStart = &t
	}
	if req.SeasonEnd != nil {
		t, err := time.Parse(timeLayout, *req.SeasonEnd)
		if err != nil {
			return nil, apperror.ErrValidation("season_end 형식 오류", nil)
		}
		existing.SeasonEnd = &t
	}
	if req.MaxEntries != nil {
		existing.MaxEntries = *req.MaxEntries
	}
	if req.Metadata != nil {
		existing.Metadata = *req.Metadata
	}
	if req.Status != nil {
		existing.Status = entity.LeaderboardStatus(*req.Status)
	}

	updated, err := s.lbRepo.Update(ctx, existing)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return updated, nil
}

// Delete 는 리더보드를 삭제한다. Redis 데이터도 함께 삭제.
func (s *Service) Delete(ctx context.Context, gameID, id uuid.UUID) error {
	existing, err := s.lbRepo.FindByID(ctx, id)
	if err != nil {
		return apperror.ErrInternal(err)
	}
	if existing == nil {
		return apperror.ErrNotFound("LEADERBOARD")
	}

	// Redis 랭킹 데이터 삭제
	if err := s.rankingRepo.DeleteLeaderboard(ctx, gameID, id); err != nil {
		s.logger.Error().Err(err).Msg("Redis 리더보드 삭제 실패")
	}

	if err := s.lbRepo.Delete(ctx, id); err != nil {
		return apperror.ErrInternal(err)
	}
	return nil
}

// ListByGameID 는 게임의 리더보드 목록을 조회한다.
func (s *Service) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Leaderboard, error) {
	lbs, err := s.lbRepo.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return lbs, nil
}

// ResetLeaderboard 는 리더보드의 랭킹 데이터를 초기화한다 (어드민).
func (s *Service) ResetLeaderboard(ctx context.Context, gameID, id uuid.UUID) error {
	existing, err := s.lbRepo.FindByID(ctx, id)
	if err != nil {
		return apperror.ErrInternal(err)
	}
	if existing == nil {
		return apperror.ErrNotFound("LEADERBOARD")
	}

	if err := s.rankingRepo.DeleteLeaderboard(ctx, gameID, id); err != nil {
		return apperror.ErrInternal(err)
	}

	s.logger.Info().
		Str("leaderboard_id", id.String()).
		Msg("리더보드 랭킹 초기화")
	return nil
}

// --- 클라이언트 API ---

// SubmitScore 는 유저의 점수를 등록/갱신한다.
func (s *Service) SubmitScore(ctx context.Context, gameID, leaderboardID uuid.UUID, userID string, score float64) (*entity.SubmitScoreResponse, error) {
	lb, err := s.lbRepo.FindByID(ctx, leaderboardID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if lb == nil {
		return nil, apperror.ErrNotFound("LEADERBOARD")
	}
	if lb.GameID != gameID {
		return nil, apperror.ErrNotFound("LEADERBOARD")
	}
	if lb.Status != entity.LeaderboardStatusActive {
		return nil, apperror.ErrBadRequest("비활성화된 리더보드입니다")
	}

	// 점수 등록 (sort_order에 따라 최고/최저 점수만 유지)
	if err := s.rankingRepo.SetScore(ctx, gameID, leaderboardID, userID, score, lb.SortOrder); err != nil {
		return nil, apperror.ErrInternal(err)
	}

	// GT/LT 옵션으로 인해 실제 저장된 점수가 다를 수 있으므로 Redis에서 현재 점수를 조회
	currentScore, _, err := s.rankingRepo.GetScore(ctx, gameID, leaderboardID, userID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	// 순위 조회
	rank, err := s.rankingRepo.GetRank(ctx, gameID, leaderboardID, userID, lb.SortOrder)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	return &entity.SubmitScoreResponse{
		UserID: userID,
		Score:  currentScore,
		Rank:   rank + 1, // 1-based rank
	}, nil
}

// GetRankings 는 랭킹 목록을 조회한다.
func (s *Service) GetRankings(ctx context.Context, gameID, leaderboardID uuid.UUID, offset, limit int64) (*entity.GetRankingsResponse, error) {
	lb, err := s.lbRepo.FindByID(ctx, leaderboardID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if lb == nil {
		return nil, apperror.ErrNotFound("LEADERBOARD")
	}
	if lb.GameID != gameID {
		return nil, apperror.ErrNotFound("LEADERBOARD")
	}

	entries, err := s.rankingRepo.GetRankings(ctx, gameID, leaderboardID, lb.SortOrder, offset, limit)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	total, err := s.rankingRepo.GetTotalCount(ctx, gameID, leaderboardID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	// 1-based rank 변환
	for _, e := range entries {
		e.Rank = e.Rank + 1
	}

	return &entity.GetRankingsResponse{
		LeaderboardID: leaderboardID.String(),
		Entries:       entries,
		Total:         total,
	}, nil
}

// GetMyRank 는 현재 유저의 순위와 점수를 조회한다.
func (s *Service) GetMyRank(ctx context.Context, gameID, leaderboardID uuid.UUID, userID string) (*entity.GetMyRankResponse, error) {
	lb, err := s.lbRepo.FindByID(ctx, leaderboardID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if lb == nil {
		return nil, apperror.ErrNotFound("LEADERBOARD")
	}
	if lb.GameID != gameID {
		return nil, apperror.ErrNotFound("LEADERBOARD")
	}

	score, exists, err := s.rankingRepo.GetScore(ctx, gameID, leaderboardID, userID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if !exists {
		return &entity.GetMyRankResponse{
			UserID: userID,
			Score:  0,
			Rank:   -1, // 랭킹 미등록
		}, nil
	}

	rank, err := s.rankingRepo.GetRank(ctx, gameID, leaderboardID, userID, lb.SortOrder)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	return &entity.GetMyRankResponse{
		UserID: userID,
		Score:  score,
		Rank:   rank + 1, // 1-based rank
	}, nil
}
