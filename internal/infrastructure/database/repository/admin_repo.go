package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/lagneid/game-platform/ent"
	entadmin "github.com/lagneid/game-platform/ent/admin"
	entauditlog "github.com/lagneid/game-platform/ent/auditlog"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// --- AdminRepo ---

type AdminRepo struct {
	client *ent.Client
}

func NewAdminRepo(client *ent.Client) *AdminRepo {
	return &AdminRepo{client: client}
}

func (r *AdminRepo) Create(ctx context.Context, a *entity.Admin) (*entity.Admin, error) {
	create := r.client.Admin.Create().
		SetEmail(a.Email).
		SetPasswordHash(a.PasswordHash).
		SetName(a.Name).
		SetRole(entadmin.Role(string(a.Role))).
		SetStatus(entadmin.Status(string(a.Status)))
	if a.GameScopes != nil {
		create.SetGameScopes(a.GameScopes)
	}
	created, err := create.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("관리자 생성 실패: %w", err)
	}
	return toEntityAdmin(created), nil
}

func (r *AdminRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Admin, error) {
	a, err := r.client.Admin.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("관리자 조회 실패: %w", err)
	}
	return toEntityAdmin(a), nil
}

func (r *AdminRepo) FindByEmail(ctx context.Context, email string) (*entity.Admin, error) {
	a, err := r.client.Admin.Query().
		Where(entadmin.EmailEQ(email)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("관리자 조회 실패 (email): %w", err)
	}
	return toEntityAdmin(a), nil
}

func (r *AdminRepo) Update(ctx context.Context, a *entity.Admin) (*entity.Admin, error) {
	update := r.client.Admin.UpdateOneID(a.ID).
		SetName(a.Name).
		SetRole(entadmin.Role(string(a.Role))).
		SetStatus(entadmin.Status(string(a.Status)))
	if a.PasswordHash != "" {
		update.SetPasswordHash(a.PasswordHash)
	}
	if a.GameScopes != nil {
		update.SetGameScopes(a.GameScopes)
	} else {
		update.ClearGameScopes()
	}
	updated, err := update.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("관리자 수정 실패: %w", err)
	}
	return toEntityAdmin(updated), nil
}

func (r *AdminRepo) Delete(ctx context.Context, id uuid.UUID) error {
	err := r.client.Admin.DeleteOneID(id).Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil
		}
		return fmt.Errorf("관리자 삭제 실패: %w", err)
	}
	return nil
}

func (r *AdminRepo) List(ctx context.Context) ([]*entity.Admin, error) {
	admins, err := r.client.Admin.Query().
		Order(ent.Desc(entadmin.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("관리자 목록 조회 실패: %w", err)
	}
	result := make([]*entity.Admin, len(admins))
	for i, a := range admins {
		result[i] = toEntityAdmin(a)
	}
	return result, nil
}

func toEntityAdmin(a *ent.Admin) *entity.Admin {
	return &entity.Admin{
		ID:           a.ID,
		Email:        a.Email,
		PasswordHash: a.PasswordHash,
		Name:         a.Name,
		Role:         entity.AdminRole(string(a.Role)),
		GameScopes:   a.GameScopes,
		Status:       entity.AdminStatus(string(a.Status)),
		CreatedAt:    a.CreatedAt,
		UpdatedAt:    a.UpdatedAt,
	}
}

// --- AuditLogRepo ---

type AuditLogRepo struct {
	client *ent.Client
}

func NewAuditLogRepo(client *ent.Client) *AuditLogRepo {
	return &AuditLogRepo{client: client}
}

func (r *AuditLogRepo) Create(ctx context.Context, log *entity.AuditLog) error {
	create := r.client.AuditLog.Create().
		SetAdminID(log.AdminID).
		SetAdminEmail(log.AdminEmail).
		SetAdminName(log.AdminName).
		SetAction(log.Action).
		SetResourceType(log.ResourceType)
	if log.ResourceID != "" {
		create.SetResourceID(log.ResourceID)
	}
	if log.Details != nil {
		create.SetDetails(log.Details)
	}
	if log.IPAddress != "" {
		create.SetIPAddress(log.IPAddress)
	}
	if log.HttpMethod != "" {
		create.SetHTTPMethod(log.HttpMethod)
	}
	if log.RequestPath != "" {
		create.SetRequestPath(log.RequestPath)
	}
	if log.StatusCode != 0 {
		create.SetStatusCode(log.StatusCode)
	}
	_, err := create.Save(ctx)
	if err != nil {
		return fmt.Errorf("감사 로그 생성 실패: %w", err)
	}
	return nil
}

func (r *AuditLogRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.AuditLog, error) {
	l, err := r.client.AuditLog.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("감사 로그 조회 실패: %w", err)
	}
	return toEntityAuditLog(l), nil
}

func (r *AuditLogRepo) ListByAdmin(ctx context.Context, adminID uuid.UUID, limit int) ([]*entity.AuditLog, error) {
	logs, err := r.client.AuditLog.Query().
		Where(entauditlog.AdminIDEQ(adminID)).
		Order(ent.Desc(entauditlog.FieldCreatedAt)).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("감사 로그 조회 실패: %w", err)
	}
	return toEntityAuditLogs(logs), nil
}

func (r *AuditLogRepo) ListRecent(ctx context.Context, limit int) ([]*entity.AuditLog, error) {
	logs, err := r.client.AuditLog.Query().
		Order(ent.Desc(entauditlog.FieldCreatedAt)).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("최근 감사 로그 조회 실패: %w", err)
	}
	return toEntityAuditLogs(logs), nil
}

func (r *AuditLogRepo) SearchByAdminName(ctx context.Context, query string, limit int) ([]*entity.AuditLog, error) {
	logs, err := r.client.AuditLog.Query().
		Where(
			entauditlog.Or(
				entauditlog.AdminNameContainsFold(query),
				entauditlog.AdminEmailContainsFold(query),
			),
		).
		Order(ent.Desc(entauditlog.FieldCreatedAt)).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("감사 로그 검색 실패: %w", err)
	}
	return toEntityAuditLogs(logs), nil
}

func toEntityAuditLog(l *ent.AuditLog) *entity.AuditLog {
	return &entity.AuditLog{
		ID:           l.ID,
		AdminID:      l.AdminID,
		AdminEmail:   l.AdminEmail,
		AdminName:    l.AdminName,
		Action:       l.Action,
		ResourceType: l.ResourceType,
		ResourceID:   l.ResourceID,
		Details:      l.Details,
		IPAddress:    l.IPAddress,
		HttpMethod:   l.HTTPMethod,
		RequestPath:  l.RequestPath,
		StatusCode:   l.StatusCode,
		CreatedAt:    l.CreatedAt,
	}
}

func toEntityAuditLogs(logs []*ent.AuditLog) []*entity.AuditLog {
	result := make([]*entity.AuditLog, len(logs))
	for i, l := range logs {
		result[i] = toEntityAuditLog(l)
	}
	return result
}
