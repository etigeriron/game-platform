package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/lagneid/game-platform/ent"
	"github.com/lagneid/game-platform/ent/user"
	"github.com/lagneid/game-platform/ent/userauth"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// AuthRepo 는 ent 기반 인증 리포지토리 구현체이다.
type AuthRepo struct {
	client *ent.Client
}

// NewAuthRepo 는 AuthRepo를 생성한다.
func NewAuthRepo(client *ent.Client) *AuthRepo {
	return &AuthRepo{client: client}
}

// FindUserAuthByProvider 는 provider + provider_id로 UserAuth를 조회한다.
func (r *AuthRepo) FindUserAuthByProvider(ctx context.Context, provider entity.AuthProvider, providerID string) (*entity.UserAuth, error) {
	ua, err := r.client.UserAuth.Query().
		Where(
			userauth.ProviderEQ(userauth.Provider(string(provider))),
			userauth.ProviderIDEQ(providerID),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("UserAuth 조회 실패: %w", err)
	}

	return toEntityUserAuth(ua), nil
}

// CreateUserWithAuth 는 새 유저와 인증 정보를 트랜잭션으로 함께 생성한다.
func (r *AuthRepo) CreateUserWithAuth(ctx context.Context, provider entity.AuthProvider, providerID string, email *string) (*entity.User, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("트랜잭션 시작 실패: %w", err)
	}

	// 유저 생성
	u, err := tx.User.Create().
		SetStatus(user.StatusActive).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("유저 생성 실패: %w", err)
	}

	// UserAuth 생성
	create := tx.UserAuth.Create().
		SetUserID(u.ID).
		SetProvider(userauth.Provider(string(provider))).
		SetProviderID(providerID)
	if email != nil {
		create.SetEmail(*email)
	}

	if _, err := create.Save(ctx); err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("UserAuth 생성 실패: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("트랜잭션 커밋 실패: %w", err)
	}

	return toEntityUser(u), nil
}

// FindUserByID 는 유저 ID로 유저를 조회한다.
func (r *AuthRepo) FindUserByID(ctx context.Context, userID uuid.UUID) (*entity.User, error) {
	u, err := r.client.User.Get(ctx, userID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("유저 조회 실패: %w", err)
	}

	return toEntityUser(u), nil
}

// UpdateLastLogin 은 마지막 로그인 시간을 업데이트한다.
func (r *AuthRepo) UpdateLastLogin(ctx context.Context, userID uuid.UUID) error {
	now := time.Now()
	return r.client.User.UpdateOneID(userID).
		SetLastLoginAt(now).
		Exec(ctx)
}

func toEntityUser(u *ent.User) *entity.User {
	eu := &entity.User{
		ID:        u.ID,
		Status:    entity.UserStatus(string(u.Status)),
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
	if u.LastLoginAt != nil {
		eu.LastLoginAt = u.LastLoginAt
	}
	return eu
}

func toEntityUserAuth(ua *ent.UserAuth) *entity.UserAuth {
	return &entity.UserAuth{
		ID:         ua.ID,
		UserID:     ua.UserID,
		Provider:   entity.AuthProvider(string(ua.Provider)),
		ProviderID: ua.ProviderID,
		Email:      ua.Email,
		CreatedAt:  ua.CreatedAt,
		UpdatedAt:  ua.UpdatedAt,
	}
}
