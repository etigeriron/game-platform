package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/lagneid/game-platform/internal/config"
	"github.com/lagneid/game-platform/internal/domain/entity"
	domainservice "github.com/lagneid/game-platform/internal/domain/service"
	mockrepo "github.com/lagneid/game-platform/internal/testutil/mock"
)

// newTestService creates a Service with mocked dependencies for testing.
func newTestService() (
	*Service,
	*mockrepo.MockAuthRepository,
	*mockrepo.MockTokenRepository,
	*TokenService,
	*mockrepo.MockSocialAuthProvider,
) {
	authRepo := new(mockrepo.MockAuthRepository)
	tokenRepo := new(mockrepo.MockTokenRepository)
	socialProvider := new(mockrepo.MockSocialAuthProvider)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-secret-key-for-unit-tests",
		AccessTokenTTL:  1 * time.Hour,
		RefreshTokenTTL: 720 * time.Hour,
	}
	tokenService := NewTokenService(jwtCfg)

	providers := map[entity.AuthProvider]domainservice.SocialAuthProvider{
		entity.AuthProviderGoogle: socialProvider,
	}

	logger := zerolog.Nop()
	svc := NewService(authRepo, tokenRepo, tokenService, providers, logger)

	return svc, authRepo, tokenRepo, tokenService, socialProvider
}

// --- SocialLogin Tests ---

func TestSocialLogin_NewUser_Success(t *testing.T) {
	svc, authRepo, tokenRepo, _, socialProvider := newTestService()
	ctx := context.Background()

	userID := uuid.New()
	email := "test@example.com"
	profile := &entity.SocialProfile{
		ProviderID: "google_123",
		Email:      &email,
		Provider:   entity.AuthProviderGoogle,
	}

	socialProvider.On("VerifyToken", ctx, "valid-google-token").Return(profile, nil)
	authRepo.On("FindUserAuthByProvider", ctx, entity.AuthProviderGoogle, "google_123").Return(nil, nil)
	newUser := &entity.User{ID: userID, Status: entity.UserStatusActive}
	authRepo.On("CreateUserWithAuth", ctx, entity.AuthProviderGoogle, "google_123", &email).Return(newUser, nil)
	authRepo.On("UpdateLastLogin", ctx, userID).Return(nil)
	tokenRepo.On("StoreRefreshToken", ctx, userID, mock.AnythingOfType("string")).Return(nil)

	req := &entity.SocialLoginRequest{
		Provider: entity.AuthProviderGoogle,
		Token:    "valid-google-token",
	}

	result, err := svc.SocialLogin(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotEmpty(t, result.AccessToken)
	assert.NotEmpty(t, result.RefreshToken)
	assert.Greater(t, result.ExpiresIn, int64(0))
	authRepo.AssertExpectations(t)
	tokenRepo.AssertExpectations(t)
	socialProvider.AssertExpectations(t)
}

func TestSocialLogin_ExistingUser_Success(t *testing.T) {
	svc, authRepo, tokenRepo, _, socialProvider := newTestService()
	ctx := context.Background()

	userID := uuid.New()
	profile := &entity.SocialProfile{
		ProviderID: "google_456",
		Provider:   entity.AuthProviderGoogle,
	}

	socialProvider.On("VerifyToken", ctx, "valid-token").Return(profile, nil)
	existingAuth := &entity.UserAuth{UserID: userID}
	authRepo.On("FindUserAuthByProvider", ctx, entity.AuthProviderGoogle, "google_456").Return(existingAuth, nil)
	existingUser := &entity.User{ID: userID, Status: entity.UserStatusActive}
	authRepo.On("FindUserByID", ctx, userID).Return(existingUser, nil)
	authRepo.On("UpdateLastLogin", ctx, userID).Return(nil)
	tokenRepo.On("StoreRefreshToken", ctx, userID, mock.AnythingOfType("string")).Return(nil)

	req := &entity.SocialLoginRequest{Provider: entity.AuthProviderGoogle, Token: "valid-token"}
	result, err := svc.SocialLogin(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotEmpty(t, result.AccessToken)
}

func TestSocialLogin_UnsupportedProvider(t *testing.T) {
	svc, _, _, _, _ := newTestService()
	ctx := context.Background()

	req := &entity.SocialLoginRequest{Provider: entity.AuthProviderApple, Token: "token"}
	result, err := svc.SocialLogin(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "지원하지 않는 프로바이더")
}

func TestSocialLogin_InvalidToken(t *testing.T) {
	svc, _, _, _, socialProvider := newTestService()
	ctx := context.Background()

	socialProvider.On("VerifyToken", ctx, "invalid-token").Return(nil, errors.New("invalid token"))

	req := &entity.SocialLoginRequest{Provider: entity.AuthProviderGoogle, Token: "invalid-token"}
	result, err := svc.SocialLogin(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestSocialLogin_BannedUser(t *testing.T) {
	svc, authRepo, _, _, socialProvider := newTestService()
	ctx := context.Background()

	userID := uuid.New()
	profile := &entity.SocialProfile{ProviderID: "google_789", Provider: entity.AuthProviderGoogle}

	socialProvider.On("VerifyToken", ctx, "token").Return(profile, nil)
	existingAuth := &entity.UserAuth{UserID: userID}
	authRepo.On("FindUserAuthByProvider", ctx, entity.AuthProviderGoogle, "google_789").Return(existingAuth, nil)
	bannedUser := &entity.User{ID: userID, Status: entity.UserStatusBanned}
	authRepo.On("FindUserByID", ctx, userID).Return(bannedUser, nil)

	req := &entity.SocialLoginRequest{Provider: entity.AuthProviderGoogle, Token: "token"}
	result, err := svc.SocialLogin(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "PERM_INSUFFICIENT")
}

// --- GuestLogin Tests ---

func TestGuestLogin_NewGuest_Success(t *testing.T) {
	svc, authRepo, tokenRepo, _, _ := newTestService()
	ctx := context.Background()

	userID := uuid.New()
	deviceID := "device-abc-123"
	providerID := "guest_" + deviceID

	authRepo.On("FindUserAuthByProvider", ctx, entity.AuthProviderGuest, providerID).Return(nil, nil)
	newUser := &entity.User{ID: userID, Status: entity.UserStatusActive}
	var nilEmail *string
	authRepo.On("CreateUserWithAuth", ctx, entity.AuthProviderGuest, providerID, nilEmail).Return(newUser, nil)
	authRepo.On("UpdateLastLogin", ctx, userID).Return(nil)
	tokenRepo.On("StoreRefreshToken", ctx, userID, mock.AnythingOfType("string")).Return(nil)

	req := &entity.GuestLoginRequest{DeviceID: deviceID}
	result, err := svc.GuestLogin(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotEmpty(t, result.AccessToken)
}

func TestGuestLogin_ExistingGuest_Success(t *testing.T) {
	svc, authRepo, tokenRepo, _, _ := newTestService()
	ctx := context.Background()

	userID := uuid.New()
	deviceID := "device-existing"
	providerID := "guest_" + deviceID

	existingAuth := &entity.UserAuth{UserID: userID}
	authRepo.On("FindUserAuthByProvider", ctx, entity.AuthProviderGuest, providerID).Return(existingAuth, nil)
	existingUser := &entity.User{ID: userID, Status: entity.UserStatusActive}
	authRepo.On("FindUserByID", ctx, userID).Return(existingUser, nil)
	authRepo.On("UpdateLastLogin", ctx, userID).Return(nil)
	tokenRepo.On("StoreRefreshToken", ctx, userID, mock.AnythingOfType("string")).Return(nil)

	req := &entity.GuestLoginRequest{DeviceID: deviceID}
	result, err := svc.GuestLogin(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
}

// --- RefreshToken Tests ---

func TestRefreshToken_Success(t *testing.T) {
	svc, authRepo, tokenRepo, tokenService, _ := newTestService()
	ctx := context.Background()

	userID := uuid.New()
	tokenPair, tokenID, _ := tokenService.GenerateTokenPair(userID)

	tokenRepo.On("ValidateRefreshToken", ctx, userID, tokenID).Return(true, nil)
	tokenRepo.On("DeleteRefreshToken", ctx, userID, tokenID).Return(nil)
	activeUser := &entity.User{ID: userID, Status: entity.UserStatusActive}
	authRepo.On("FindUserByID", ctx, userID).Return(activeUser, nil)
	tokenRepo.On("StoreRefreshToken", ctx, userID, mock.AnythingOfType("string")).Return(nil)

	req := &entity.RefreshTokenRequest{RefreshToken: tokenPair.RefreshToken}
	result, err := svc.RefreshToken(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotEmpty(t, result.AccessToken)
	assert.NotEqual(t, tokenPair.AccessToken, result.AccessToken)
}

func TestRefreshToken_ExpiredToken(t *testing.T) {
	svc, _, _, _, _ := newTestService()
	ctx := context.Background()

	req := &entity.RefreshTokenRequest{RefreshToken: "invalid.jwt.token"}
	result, err := svc.RefreshToken(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestRefreshToken_InvalidatedToken(t *testing.T) {
	svc, _, tokenRepo, tokenService, _ := newTestService()
	ctx := context.Background()

	userID := uuid.New()
	tokenPair, tokenID, _ := tokenService.GenerateTokenPair(userID)

	tokenRepo.On("ValidateRefreshToken", ctx, userID, tokenID).Return(false, nil)

	req := &entity.RefreshTokenRequest{RefreshToken: tokenPair.RefreshToken}
	result, err := svc.RefreshToken(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)
}

// --- Logout Tests ---

func TestLogout_Success(t *testing.T) {
	svc, _, tokenRepo, _, _ := newTestService()
	ctx := context.Background()

	userID := uuid.New()
	tokenID := "token-id-123"

	tokenRepo.On("DeleteRefreshToken", ctx, userID, tokenID).Return(nil)

	err := svc.Logout(ctx, userID.String(), tokenID)

	assert.NoError(t, err)
	tokenRepo.AssertExpectations(t)
}

func TestLogout_InvalidUserID(t *testing.T) {
	svc, _, _, _, _ := newTestService()
	ctx := context.Background()

	err := svc.Logout(ctx, "invalid-uuid", "token-id")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "AUTH_INVALID_TOKEN")
}
