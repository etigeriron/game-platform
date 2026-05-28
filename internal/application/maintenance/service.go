package maintenance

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
	maintenanceRepo repository.MaintenanceRepository
	appVersionRepo  repository.AppVersionRepository
	logger          zerolog.Logger
}

func NewService(
	maintenanceRepo repository.MaintenanceRepository,
	appVersionRepo repository.AppVersionRepository,
	logger zerolog.Logger,
) *Service {
	return &Service{
		maintenanceRepo: maintenanceRepo,
		appVersionRepo:  appVersionRepo,
		logger:          logger,
	}
}

// CreateMaintenance 는 점검을 생성한다 (어드민).
func (s *Service) CreateMaintenance(ctx context.Context, gameID uuid.UUID, req *entity.CreateMaintenanceRequest) (*entity.Maintenance, error) {
	startAt, err := time.Parse(timeLayout, req.StartAt)
	if err != nil {
		return nil, apperror.ErrValidation("start_at 형식이 잘못되었습니다 (ISO 8601)", nil)
	}
	endAt, err := time.Parse(timeLayout, req.EndAt)
	if err != nil {
		return nil, apperror.ErrValidation("end_at 형식이 잘못되었습니다 (ISO 8601)", nil)
	}

	m := &entity.Maintenance{
		GameID:         gameID,
		Title:          req.Title,
		Message:        req.Message,
		StartAt:        startAt,
		EndAt:          endAt,
		IsEmergency:    req.IsEmergency,
		WhitelistIPs:   req.WhitelistIPs,
		WhitelistUsers: req.WhitelistUsers,
		Status:         entity.MaintenanceStatusScheduled,
	}

	created, err := s.maintenanceRepo.Create(ctx, m)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	s.logger.Info().Str("maintenance_id", created.ID.String()).Msg("점검 생성")
	return created, nil
}

func (s *Service) GetMaintenanceByID(ctx context.Context, id uuid.UUID) (*entity.Maintenance, error) {
	m, err := s.maintenanceRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if m == nil {
		return nil, apperror.ErrNotFound("MAINTENANCE")
	}
	return m, nil
}

func (s *Service) UpdateMaintenance(ctx context.Context, id uuid.UUID, req *entity.UpdateMaintenanceRequest) (*entity.Maintenance, error) {
	existing, err := s.maintenanceRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if existing == nil {
		return nil, apperror.ErrNotFound("MAINTENANCE")
	}

	if req.Title != nil {
		existing.Title = *req.Title
	}
	if req.Message != nil {
		existing.Message = *req.Message
	}
	if req.StartAt != nil {
		t, err := time.Parse(timeLayout, *req.StartAt)
		if err != nil {
			return nil, apperror.ErrValidation("start_at 형식 오류", nil)
		}
		existing.StartAt = t
	}
	if req.EndAt != nil {
		t, err := time.Parse(timeLayout, *req.EndAt)
		if err != nil {
			return nil, apperror.ErrValidation("end_at 형식 오류", nil)
		}
		existing.EndAt = t
	}
	if req.IsEmergency != nil {
		existing.IsEmergency = *req.IsEmergency
	}
	if req.WhitelistIPs != nil {
		existing.WhitelistIPs = *req.WhitelistIPs
	}
	if req.WhitelistUsers != nil {
		existing.WhitelistUsers = *req.WhitelistUsers
	}
	if req.Status != nil {
		existing.Status = entity.MaintenanceStatus(*req.Status)
	}

	updated, err := s.maintenanceRepo.Update(ctx, existing)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return updated, nil
}

func (s *Service) ListMaintenanceByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Maintenance, error) {
	list, err := s.maintenanceRepo.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return list, nil
}

// CreateOrUpdateAppVersion 는 앱 버전을 생성/수정한다 (어드민).
func (s *Service) CreateOrUpdateAppVersion(ctx context.Context, gameID uuid.UUID, req *entity.CreateAppVersionRequest) (*entity.AppVersion, error) {
	v := &entity.AppVersion{
		GameID:      gameID,
		Platform:    req.Platform,
		Version:     req.Version,
		MinVersion:  req.MinVersion,
		StoreURL:    req.StoreURL,
		ReleaseNote: req.ReleaseNote,
	}

	result, err := s.appVersionRepo.CreateOrUpdate(ctx, v)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	s.logger.Info().Str("platform", req.Platform).Str("version", req.Version).Msg("앱 버전 업데이트")
	return result, nil
}

func (s *Service) ListAppVersionsByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.AppVersion, error) {
	versions, err := s.appVersionRepo.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return versions, nil
}

// GameInit 는 클라이언트 게임 초기화 통합 응답을 반환한다.
func (s *Service) GameInit(ctx context.Context, gameID uuid.UUID, platform string) (*entity.GameInitResponse, error) {
	resp := &entity.GameInitResponse{}

	// 활성 점검 조회
	m, err := s.maintenanceRepo.FindActiveByGameID(ctx, gameID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	resp.Maintenance = m

	// 앱 버전 조회
	if platform != "" {
		v, err := s.appVersionRepo.FindByGameAndPlatform(ctx, gameID, platform)
		if err != nil {
			return nil, apperror.ErrInternal(err)
		}
		resp.Version = v
	}

	return resp, nil
}
