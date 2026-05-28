package auth

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/internal/domain/repository"
	domainservice "github.com/lagneid/game-platform/internal/domain/service"
	"github.com/lagneid/game-platform/pkg/apperror"
)

// Service 는 인증 서비스 구현체이다.
type Service struct {
	authRepo     repository.AuthRepository
	tokenRepo    repository.TokenRepository
	tokenService *TokenService
	providers    map[entity.AuthProvider]domainservice.SocialAuthProvider
	logger       zerolog.Logger
}

// NewService 는 인증 서비스를 생성한다.
func NewService(
	authRepo repository.AuthRepository,
	tokenRepo repository.TokenRepository,
	tokenService *TokenService,
	providers map[entity.AuthProvider]domainservice.SocialAuthProvider,
	logger zerolog.Logger,
) *Service {
	return &Service{
		authRepo:     authRepo,
		tokenRepo:    tokenRepo,
		tokenService: tokenService,
		providers:    providers,
		logger:       logger,
	}
}

// SocialLogin 은 소셜 로그인을 수행한다.
func (s *Service) SocialLogin(ctx context.Context, req *entity.SocialLoginRequest) (*entity.TokenPair, error) {
	// 1. 소셜 프로바이더 찾기
	provider, ok := s.providers[req.Provider]
	if !ok {
		return nil, apperror.ErrBadRequest(fmt.Sprintf("지원하지 않는 프로바이더: %s", req.Provider))
	}

	// 2. 소셜 토큰 검증
	profile, err := provider.VerifyToken(ctx, req.Token)
	if err != nil {
		s.logger.Warn().Err(err).Str("provider", string(req.Provider)).Msg("소셜 토큰 검증 실패")
		return nil, apperror.ErrInvalidToken()
	}

	// 3. 기존 UserAuth 조회
	existingAuth, err := s.authRepo.FindUserAuthByProvider(ctx, profile.Provider, profile.ProviderID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	var userEntity *entity.User

	if existingAuth != nil {
		// 기존 유저 로그인
		userEntity, err = s.authRepo.FindUserByID(ctx, existingAuth.UserID)
		if err != nil {
			return nil, apperror.ErrInternal(err)
		}
		if userEntity == nil {
			return nil, apperror.ErrNotFound("USER")
		}
		if userEntity.Status == entity.UserStatusBanned {
			return nil, apperror.ErrInsufficientPermission()
		}
	} else {
		// 신규 유저 생성
		userEntity, err = s.authRepo.CreateUserWithAuth(ctx, profile.Provider, profile.ProviderID, profile.Email)
		if err != nil {
			return nil, apperror.ErrInternal(err)
		}
		s.logger.Info().Str("user_id", userEntity.ID.String()).Str("provider", string(profile.Provider)).Msg("신규 유저 생성")
	}

	// 4. 마지막 로그인 시간 업데이트
	if err := s.authRepo.UpdateLastLogin(ctx, userEntity.ID); err != nil {
		s.logger.Warn().Err(err).Msg("마지막 로그인 시간 업데이트 실패")
	}

	// 5. 토큰 쌍 생성
	return s.generateAndStoreTokens(ctx, userEntity.ID)
}

// GuestLogin 은 게스트 로그인을 수행한다.
func (s *Service) GuestLogin(ctx context.Context, req *entity.GuestLoginRequest) (*entity.TokenPair, error) {
	providerID := "guest_" + req.DeviceID

	// 기존 게스트 계정 조회
	existingAuth, err := s.authRepo.FindUserAuthByProvider(ctx, entity.AuthProviderGuest, providerID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	var userEntity *entity.User

	if existingAuth != nil {
		userEntity, err = s.authRepo.FindUserByID(ctx, existingAuth.UserID)
		if err != nil {
			return nil, apperror.ErrInternal(err)
		}
		if userEntity == nil {
			return nil, apperror.ErrNotFound("USER")
		}
	} else {
		userEntity, err = s.authRepo.CreateUserWithAuth(ctx, entity.AuthProviderGuest, providerID, nil)
		if err != nil {
			return nil, apperror.ErrInternal(err)
		}
		s.logger.Info().Str("user_id", userEntity.ID.String()).Msg("게스트 유저 생성")
	}

	// 마지막 로그인 시간 업데이트
	if err := s.authRepo.UpdateLastLogin(ctx, userEntity.ID); err != nil {
		s.logger.Warn().Err(err).Msg("마지막 로그인 시간 업데이트 실패")
	}

	return s.generateAndStoreTokens(ctx, userEntity.ID)
}

// RefreshToken 은 토큰을 갱신한다.
func (s *Service) RefreshToken(ctx context.Context, req *entity.RefreshTokenRequest) (*entity.TokenPair, error) {
	// 1. Refresh Token 검증
	claims, err := s.tokenService.ValidateToken(req.RefreshToken)
	if err != nil {
		return nil, apperror.ErrTokenExpired()
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return nil, apperror.ErrInvalidToken()
	}

	// 2. Redis에서 유효한 토큰인지 확인
	valid, err := s.tokenRepo.ValidateRefreshToken(ctx, userID, claims.TokenID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if !valid {
		return nil, apperror.ErrTokenExpired()
	}

	// 3. 기존 토큰 삭제
	if err := s.tokenRepo.DeleteRefreshToken(ctx, userID, claims.TokenID); err != nil {
		s.logger.Warn().Err(err).Msg("기존 refresh token 삭제 실패")
	}

	// 4. 유저 존재 확인
	userEntity, err := s.authRepo.FindUserByID(ctx, userID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if userEntity == nil || userEntity.Status != entity.UserStatusActive {
		return nil, apperror.ErrUnauthorized()
	}

	// 5. 새 토큰 쌍 발급
	return s.generateAndStoreTokens(ctx, userID)
}

// Logout 은 로그아웃을 수행한다.
func (s *Service) Logout(ctx context.Context, userIDStr string, tokenID string) error {
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return apperror.ErrInvalidToken()
	}

	if err := s.tokenRepo.DeleteRefreshToken(ctx, userID, tokenID); err != nil {
		return apperror.ErrInternal(err)
	}

	return nil
}

func (s *Service) generateAndStoreTokens(ctx context.Context, userID uuid.UUID) (*entity.TokenPair, error) {
	tokenPair, tokenID, err := s.tokenService.GenerateTokenPair(userID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	if err := s.tokenRepo.StoreRefreshToken(ctx, userID, tokenID); err != nil {
		return nil, apperror.ErrInternal(err)
	}

	return tokenPair, nil
}
