package remoteconfig

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"golang.org/x/sync/singleflight"

	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/internal/domain/repository"
	"github.com/lagneid/game-platform/internal/infrastructure/cache"
	"github.com/lagneid/game-platform/pkg/apperror"
)

type Service struct {
	configRepo repository.RemoteConfigRepository
	cache      *cache.RemoteConfigCache
	logger     zerolog.Logger
	sfGroup    singleflight.Group
}

func NewService(
	configRepo repository.RemoteConfigRepository,
	cache *cache.RemoteConfigCache,
	logger zerolog.Logger,
) *Service {
	return &Service{
		configRepo: configRepo,
		cache:      cache,
		logger:     logger,
	}
}

// --- 어드민 API ---

// Create 는 원격 설정을 생성한다.
func (s *Service) Create(ctx context.Context, gameID uuid.UUID, req *entity.CreateRemoteConfigRequest) (*entity.RemoteConfig, error) {
	existing, err := s.configRepo.FindByKey(ctx, gameID, req.Key)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if existing != nil {
		return nil, apperror.ErrConflict("REMOTE_CONFIG", "이미 존재하는 설정 키입니다")
	}

	cfg := &entity.RemoteConfig{
		GameID:      gameID,
		Key:         req.Key,
		Value:       req.Value,
		ValueType:   req.ValueType,
		Description: req.Description,
		Version:     1,
		Conditions:  req.Conditions,
		Status:      entity.RemoteConfigStatusActive,
	}

	created, err := s.configRepo.Create(ctx, cfg)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	// 캐시 무효화
	_ = s.cache.Invalidate(ctx, gameID)

	s.logger.Info().Str("config_id", created.ID.String()).Str("key", created.Key).Msg("원격 설정 생성")
	return created, nil
}

// GetByID 는 원격 설정 상세를 조회한다.
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*entity.RemoteConfig, error) {
	cfg, err := s.configRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if cfg == nil {
		return nil, apperror.ErrNotFound("REMOTE_CONFIG")
	}
	return cfg, nil
}

// Update 는 원격 설정을 수정한다. 버전을 자동 증가한다.
func (s *Service) Update(ctx context.Context, id uuid.UUID, req *entity.UpdateRemoteConfigRequest) (*entity.RemoteConfig, error) {
	existing, err := s.configRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if existing == nil {
		return nil, apperror.ErrNotFound("REMOTE_CONFIG")
	}

	if req.Value != nil {
		existing.Value = req.Value
		existing.Version++ // 값 변경 시 버전 증가
	}
	if req.ValueType != nil {
		existing.ValueType = *req.ValueType
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.Conditions != nil {
		existing.Conditions = *req.Conditions
	}
	if req.Status != nil {
		existing.Status = entity.RemoteConfigStatus(*req.Status)
	}

	updated, err := s.configRepo.Update(ctx, existing)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	// 캐시 무효화
	_ = s.cache.Invalidate(ctx, existing.GameID)

	return updated, nil
}

// Delete 는 원격 설정을 soft delete 한다.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	existing, err := s.configRepo.FindByID(ctx, id)
	if err != nil {
		return apperror.ErrInternal(err)
	}
	if existing == nil {
		return apperror.ErrNotFound("REMOTE_CONFIG")
	}

	existing.Status = entity.RemoteConfigStatusDeleted
	if _, err := s.configRepo.Update(ctx, existing); err != nil {
		return apperror.ErrInternal(err)
	}

	// 캐시 무효화
	_ = s.cache.Invalidate(ctx, existing.GameID)
	return nil
}

// ListByGameID 는 게임의 원격 설정 목록을 조회한다 (어드민).
func (s *Service) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.RemoteConfig, error) {
	configs, err := s.configRepo.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return configs, nil
}

// --- 클라이언트 API ---

// GetClientConfigs 는 클라이언트에 내려줄 활성 설정 목록을 조회한다 (캐시 우선).
// singleflight로 캐시 미스 시 동일 gameID에 대한 DB 조회를 하나로 합친다 (stampede 방지).
func (s *Service) GetClientConfigs(ctx context.Context, gameID uuid.UUID) (*entity.ClientConfigResponse, error) {
	// 1. 캐시 확인
	cached, err := s.cache.Get(ctx, gameID)
	if err != nil {
		s.logger.Warn().Err(err).Msg("원격 설정 캐시 조회 실패, DB fallback")
	}

	var configs []*entity.RemoteConfig
	if cached != nil {
		configs = cached
	} else {
		// 2. singleflight로 동일 gameID에 대한 동시 DB 조회 방지
		sfKey := fmt.Sprintf("configs:%s", gameID.String())
		result, sfErr, _ := s.sfGroup.Do(sfKey, func() (interface{}, error) {
			// singleflight 내에서 캐시 재확인 (다른 고루틴이 이미 채웠을 수 있음)
			rechecked, _ := s.cache.Get(ctx, gameID)
			if rechecked != nil {
				return rechecked, nil
			}

			dbConfigs, err := s.configRepo.ListActiveByGameID(ctx, gameID)
			if err != nil {
				return nil, err
			}
			// 캐시 저장
			_ = s.cache.Set(ctx, gameID, dbConfigs)
			return dbConfigs, nil
		})
		if sfErr != nil {
			return nil, apperror.ErrInternal(sfErr)
		}
		configs = result.([]*entity.RemoteConfig)
	}

	// 3. 응답 변환
	entries := make([]entity.RemoteConfigEntry, len(configs))
	maxVersion := 0
	for i, cfg := range configs {
		entries[i] = entity.RemoteConfigEntry{
			Key:       cfg.Key,
			Value:     cfg.Value,
			ValueType: cfg.ValueType,
		}
		if cfg.Version > maxVersion {
			maxVersion = cfg.Version
		}
	}

	return &entity.ClientConfigResponse{
		Configs: entries,
		Version: fmt.Sprintf("%d", maxVersion),
	}, nil
}
