package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	authapp "github.com/lagneid/game-platform/internal/application/auth"
	"github.com/lagneid/game-platform/internal/config"
	"github.com/lagneid/game-platform/internal/domain/entity"
	domainservice "github.com/lagneid/game-platform/internal/domain/service"
	"github.com/lagneid/game-platform/pkg/response"
	mockrepo "github.com/lagneid/game-platform/internal/testutil/mock"
)

func setupAuthRouter() (*gin.Engine, *mockrepo.MockAuthRepository, *mockrepo.MockTokenRepository, *mockrepo.MockSocialAuthProvider) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	authRepo := new(mockrepo.MockAuthRepository)
	tokenRepo := new(mockrepo.MockTokenRepository)
	socialProvider := new(mockrepo.MockSocialAuthProvider)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-jwt-secret",
		AccessTokenTTL:  1 * time.Hour,
		RefreshTokenTTL: 720 * time.Hour,
	}
	tokenService := authapp.NewTokenService(jwtCfg)

	providers := map[entity.AuthProvider]domainservice.SocialAuthProvider{
		entity.AuthProviderGoogle: socialProvider,
	}

	logger := zerolog.Nop()
	authService := authapp.NewService(authRepo, tokenRepo, tokenService, providers, logger)
	authHandler := NewAuthHandler(authService, logger)

	auth := router.Group("/v1/auth")
	{
		auth.POST("/login/guest", authHandler.GuestLogin)
		auth.POST("/login/social", authHandler.SocialLogin)
		auth.POST("/refresh", authHandler.RefreshToken)
	}

	return router, authRepo, tokenRepo, socialProvider
}

func TestGuestLoginHandler_Success(t *testing.T) {
	router, authRepo, tokenRepo, _ := setupAuthRouter()

	userID := uuid.New()
	providerID := "guest_device-test-001"

	authRepo.On("FindUserAuthByProvider", mock.Anything, entity.AuthProviderGuest, providerID).Return(nil, nil)
	newUser := &entity.User{ID: userID, Status: entity.UserStatusActive}
	var nilEmail *string
	authRepo.On("CreateUserWithAuth", mock.Anything, entity.AuthProviderGuest, providerID, nilEmail).Return(newUser, nil)
	authRepo.On("UpdateLastLogin", mock.Anything, userID).Return(nil)
	tokenRepo.On("StoreRefreshToken", mock.Anything, userID, mock.AnythingOfType("string")).Return(nil)

	body := `{"device_id":"device-test-001"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login/guest", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp response.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.True(t, resp.Success)

	data, ok := resp.Data.(map[string]interface{})
	assert.True(t, ok)
	assert.NotEmpty(t, data["access_token"])
	assert.NotEmpty(t, data["refresh_token"])
}

func TestGuestLoginHandler_MissingDeviceID(t *testing.T) {
	router, _, _, _ := setupAuthRouter()

	body := `{}`
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login/guest", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp response.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.False(t, resp.Success)
	assert.Equal(t, "VALIDATION_FAILED", resp.Error.Code)
}

func TestGuestLoginHandler_InvalidJSON(t *testing.T) {
	router, _, _, _ := setupAuthRouter()

	body := `not json`
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login/guest", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSocialLoginHandler_Success(t *testing.T) {
	router, authRepo, tokenRepo, socialProvider := setupAuthRouter()

	userID := uuid.New()
	email := "user@google.com"
	profile := &entity.SocialProfile{ProviderID: "g-123", Email: &email, Provider: entity.AuthProviderGoogle}

	socialProvider.On("VerifyToken", mock.Anything, "google-oauth-token").Return(profile, nil)
	authRepo.On("FindUserAuthByProvider", mock.Anything, entity.AuthProviderGoogle, "g-123").Return(nil, nil)
	newUser := &entity.User{ID: userID, Status: entity.UserStatusActive}
	authRepo.On("CreateUserWithAuth", mock.Anything, entity.AuthProviderGoogle, "g-123", &email).Return(newUser, nil)
	authRepo.On("UpdateLastLogin", mock.Anything, userID).Return(nil)
	tokenRepo.On("StoreRefreshToken", mock.Anything, userID, mock.AnythingOfType("string")).Return(nil)

	body := `{"provider":"google","token":"google-oauth-token"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login/social", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
