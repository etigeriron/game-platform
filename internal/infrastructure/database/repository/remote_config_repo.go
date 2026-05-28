package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/lagneid/game-platform/ent"
	entremoteconfig "github.com/lagneid/game-platform/ent/remoteconfig"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// RemoteConfigRepo 는 ent 기반 원격 설정 리포지토리 구현체이다.
type RemoteConfigRepo struct {
	client *ent.Client
}

func NewRemoteConfigRepo(client *ent.Client) *RemoteConfigRepo {
	return &RemoteConfigRepo{client: client}
}

// wrapValue 는 entity.RemoteConfig의 interface{} 값을 ent가 다루는 map[string]interface{} 로 감싼다.
func wrapValue(v interface{}) map[string]interface{} {
	return map[string]interface{}{"_v": v}
}

// unwrapValue 는 DB에서 읽어온 map[string]interface{} 에서 실제 값을 꺼낸다.
func unwrapValue(m map[string]interface{}) interface{} {
	if m == nil {
		return nil
	}
	if v, ok := m["_v"]; ok {
		return v
	}
	return m
}

func (r *RemoteConfigRepo) Create(ctx context.Context, cfg *entity.RemoteConfig) (*entity.RemoteConfig, error) {
	create := r.client.RemoteConfig.Create().
		SetGameID(cfg.GameID).
		SetKey(cfg.Key).
		SetValue(wrapValue(cfg.Value)).
		SetValueType(cfg.ValueType).
		SetDescription(cfg.Description).
		SetVersion(cfg.Version).
		SetStatus(entremoteconfig.Status(string(cfg.Status)))
	if cfg.Conditions != nil {
		create.SetConditions(cfg.Conditions)
	}
	created, err := create.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("원격 설정 생성 실패: %w", err)
	}
	return toEntityRemoteConfig(created), nil
}

func (r *RemoteConfigRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.RemoteConfig, error) {
	cfg, err := r.client.RemoteConfig.Query().
		Where(
			entremoteconfig.IDEQ(id),
			entremoteconfig.StatusNEQ(entremoteconfig.StatusDeleted),
		).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("원격 설정 조회 실패: %w", err)
	}
	return toEntityRemoteConfig(cfg), nil
}

func (r *RemoteConfigRepo) FindByKey(ctx context.Context, gameID uuid.UUID, key string) (*entity.RemoteConfig, error) {
	cfg, err := r.client.RemoteConfig.Query().
		Where(
			entremoteconfig.GameIDEQ(gameID),
			entremoteconfig.KeyEQ(key),
			entremoteconfig.StatusNEQ(entremoteconfig.StatusDeleted),
		).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("원격 설정 키 조회 실패: %w", err)
	}
	return toEntityRemoteConfig(cfg), nil
}

func (r *RemoteConfigRepo) Update(ctx context.Context, cfg *entity.RemoteConfig) (*entity.RemoteConfig, error) {
	update := r.client.RemoteConfig.UpdateOneID(cfg.ID).
		SetValue(wrapValue(cfg.Value)).
		SetValueType(cfg.ValueType).
		SetDescription(cfg.Description).
		SetVersion(cfg.Version).
		SetStatus(entremoteconfig.Status(string(cfg.Status)))
	if cfg.Conditions != nil {
		update.SetConditions(cfg.Conditions)
	} else {
		update.ClearConditions()
	}
	updated, err := update.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("원격 설정 수정 실패: %w", err)
	}
	return toEntityRemoteConfig(updated), nil
}

func (r *RemoteConfigRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.client.RemoteConfig.DeleteOneID(id).Exec(ctx)
}

func (r *RemoteConfigRepo) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.RemoteConfig, error) {
	configs, err := r.client.RemoteConfig.Query().
		Where(
			entremoteconfig.GameIDEQ(gameID),
			entremoteconfig.StatusNEQ(entremoteconfig.StatusDeleted),
		).
		Order(ent.Asc(entremoteconfig.FieldKey)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("원격 설정 목록 조회 실패: %w", err)
	}
	return toEntityRemoteConfigs(configs), nil
}

func (r *RemoteConfigRepo) ListActiveByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.RemoteConfig, error) {
	configs, err := r.client.RemoteConfig.Query().
		Where(
			entremoteconfig.GameIDEQ(gameID),
			entremoteconfig.StatusEQ(entremoteconfig.StatusActive),
		).
		Order(ent.Asc(entremoteconfig.FieldKey)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("활성 원격 설정 조회 실패: %w", err)
	}
	return toEntityRemoteConfigs(configs), nil
}

func toEntityRemoteConfig(cfg *ent.RemoteConfig) *entity.RemoteConfig {
	return &entity.RemoteConfig{
		ID:          cfg.ID,
		GameID:      cfg.GameID,
		Key:         cfg.Key,
		Value:       unwrapValue(cfg.Value),
		ValueType:   cfg.ValueType,
		Description: cfg.Description,
		Version:     cfg.Version,
		Conditions:  cfg.Conditions,
		Status:      entity.RemoteConfigStatus(string(cfg.Status)),
		CreatedAt:   cfg.CreatedAt,
		UpdatedAt:   cfg.UpdatedAt,
	}
}

func toEntityRemoteConfigs(configs []*ent.RemoteConfig) []*entity.RemoteConfig {
	result := make([]*entity.RemoteConfig, len(configs))
	for i, cfg := range configs {
		result[i] = toEntityRemoteConfig(cfg)
	}
	return result
}
