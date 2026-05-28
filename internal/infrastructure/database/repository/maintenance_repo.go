package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/lagneid/game-platform/ent"
	entappversion "github.com/lagneid/game-platform/ent/appversion"
	entmaintenance "github.com/lagneid/game-platform/ent/maintenance"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// MaintenanceRepo 는 ent 기반 점검 리포지토리이다.
type MaintenanceRepo struct {
	client *ent.Client
}

func NewMaintenanceRepo(client *ent.Client) *MaintenanceRepo {
	return &MaintenanceRepo{client: client}
}

func (r *MaintenanceRepo) Create(ctx context.Context, m *entity.Maintenance) (*entity.Maintenance, error) {
	created, err := r.client.Maintenance.Create().
		SetGameID(m.GameID).
		SetTitle(m.Title).
		SetMessage(m.Message).
		SetStartAt(m.StartAt).
		SetEndAt(m.EndAt).
		SetIsEmergency(m.IsEmergency).
		SetWhitelistIps(m.WhitelistIPs).
		SetWhitelistUsers(m.WhitelistUsers).
		SetStatus(entmaintenance.Status(string(m.Status))).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("점검 생성 실패: %w", err)
	}
	return toEntityMaintenance(created), nil
}

func (r *MaintenanceRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Maintenance, error) {
	m, err := r.client.Maintenance.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("점검 조회 실패: %w", err)
	}
	return toEntityMaintenance(m), nil
}

func (r *MaintenanceRepo) Update(ctx context.Context, m *entity.Maintenance) (*entity.Maintenance, error) {
	updated, err := r.client.Maintenance.UpdateOneID(m.ID).
		SetTitle(m.Title).
		SetMessage(m.Message).
		SetStartAt(m.StartAt).
		SetEndAt(m.EndAt).
		SetIsEmergency(m.IsEmergency).
		SetWhitelistIps(m.WhitelistIPs).
		SetWhitelistUsers(m.WhitelistUsers).
		SetStatus(entmaintenance.Status(string(m.Status))).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("점검 수정 실패: %w", err)
	}
	return toEntityMaintenance(updated), nil
}

func (r *MaintenanceRepo) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Maintenance, error) {
	list, err := r.client.Maintenance.Query().
		Where(entmaintenance.GameIDEQ(gameID)).
		Order(ent.Desc(entmaintenance.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("점검 목록 조회 실패: %w", err)
	}
	result := make([]*entity.Maintenance, len(list))
	for i, m := range list {
		result[i] = toEntityMaintenance(m)
	}
	return result, nil
}

func (r *MaintenanceRepo) FindActiveByGameID(ctx context.Context, gameID uuid.UUID) (*entity.Maintenance, error) {
	now := time.Now()
	m, err := r.client.Maintenance.Query().
		Where(
			entmaintenance.GameIDEQ(gameID),
			entmaintenance.StatusEQ(entmaintenance.StatusActive),
			entmaintenance.StartAtLTE(now),
			entmaintenance.EndAtGTE(now),
		).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("활성 점검 조회 실패: %w", err)
	}
	return toEntityMaintenance(m), nil
}

func toEntityMaintenance(m *ent.Maintenance) *entity.Maintenance {
	return &entity.Maintenance{
		ID:             m.ID,
		GameID:         m.GameID,
		Title:          m.Title,
		Message:        m.Message,
		StartAt:        m.StartAt,
		EndAt:          m.EndAt,
		IsEmergency:    m.IsEmergency,
		WhitelistIPs:   m.WhitelistIps,
		WhitelistUsers: m.WhitelistUsers,
		Status:         entity.MaintenanceStatus(string(m.Status)),
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}

// AppVersionRepo 는 ent 기반 앱 버전 리포지토리이다.
type AppVersionRepo struct {
	client *ent.Client
}

func NewAppVersionRepo(client *ent.Client) *AppVersionRepo {
	return &AppVersionRepo{client: client}
}

func (r *AppVersionRepo) CreateOrUpdate(ctx context.Context, v *entity.AppVersion) (*entity.AppVersion, error) {
	// Upsert: game_id + platform 기준
	existing, err := r.client.AppVersion.Query().
		Where(
			entappversion.GameIDEQ(v.GameID),
			entappversion.PlatformEQ(entappversion.Platform(v.Platform)),
		).Only(ctx)

	if err != nil && !ent.IsNotFound(err) {
		return nil, fmt.Errorf("앱 버전 조회 실패: %w", err)
	}

	if existing != nil {
		updated, err := r.client.AppVersion.UpdateOneID(existing.ID).
			SetVersion(v.Version).
			SetMinVersion(v.MinVersion).
			SetStoreURL(v.StoreURL).
			SetReleaseNote(v.ReleaseNote).
			Save(ctx)
		if err != nil {
			return nil, fmt.Errorf("앱 버전 수정 실패: %w", err)
		}
		return toEntityAppVersion(updated), nil
	}

	created, err := r.client.AppVersion.Create().
		SetGameID(v.GameID).
		SetPlatform(entappversion.Platform(v.Platform)).
		SetVersion(v.Version).
		SetMinVersion(v.MinVersion).
		SetStoreURL(v.StoreURL).
		SetReleaseNote(v.ReleaseNote).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("앱 버전 생성 실패: %w", err)
	}
	return toEntityAppVersion(created), nil
}

func (r *AppVersionRepo) FindByGameAndPlatform(ctx context.Context, gameID uuid.UUID, platform string) (*entity.AppVersion, error) {
	v, err := r.client.AppVersion.Query().
		Where(
			entappversion.GameIDEQ(gameID),
			entappversion.PlatformEQ(entappversion.Platform(platform)),
		).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("앱 버전 조회 실패: %w", err)
	}
	return toEntityAppVersion(v), nil
}

func (r *AppVersionRepo) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.AppVersion, error) {
	versions, err := r.client.AppVersion.Query().
		Where(entappversion.GameIDEQ(gameID)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("앱 버전 목록 조회 실패: %w", err)
	}
	result := make([]*entity.AppVersion, len(versions))
	for i, v := range versions {
		result[i] = toEntityAppVersion(v)
	}
	return result, nil
}

func toEntityAppVersion(v *ent.AppVersion) *entity.AppVersion {
	return &entity.AppVersion{
		ID:          v.ID,
		GameID:      v.GameID,
		Platform:    string(v.Platform),
		Version:     v.Version,
		MinVersion:  v.MinVersion,
		StoreURL:    v.StoreURL,
		ReleaseNote: v.ReleaseNote,
		CreatedAt:   v.CreatedAt,
		UpdatedAt:   v.UpdatedAt,
	}
}
