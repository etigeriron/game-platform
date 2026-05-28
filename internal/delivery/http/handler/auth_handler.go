package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	authapp "github.com/lagneid/game-platform/internal/application/auth"
	"github.com/lagneid/game-platform/internal/delivery/http/middleware"
	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

// AuthHandler 는 인증 관련 HTTP 핸들러이다.
type AuthHandler struct {
	authService *authapp.Service
	logger      zerolog.Logger
}

// NewAuthHandler 는 AuthHandler를 생성한다.
func NewAuthHandler(authService *authapp.Service, logger zerolog.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

// SocialLogin godoc
// @Summary      소셜 로그인
// @Description  Google/Apple 소셜 프로바이더 토큰으로 로그인한다. 신규 유저인 경우 자동 가입된다.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      entity.SocialLoginRequest  true  "소셜 로그인 요청"
// @Success      200   {object}  response.SuccessResponse{data=entity.TokenPair}  "토큰 쌍 반환"
// @Failure      400   {object}  response.ErrorResponse  "잘못된 요청"
// @Failure      401   {object}  response.ErrorResponse  "토큰 검증 실패"
// @Router       /v1/auth/login/social [post]
func (h *AuthHandler) SocialLogin(c *gin.Context) {
	var req entity.SocialLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	tokenPair, err := h.authService.SocialLogin(c.Request.Context(), &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, tokenPair)
}

// GuestLogin godoc
// @Summary      게스트 로그인
// @Description  디바이스 ID 기반 게스트 로그인. 기존 게스트 계정이 있으면 재로그인, 없으면 자동 생성.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      entity.GuestLoginRequest  true  "게스트 로그인 요청"
// @Success      200   {object}  response.SuccessResponse{data=entity.TokenPair}  "토큰 쌍 반환"
// @Failure      400   {object}  response.ErrorResponse  "잘못된 요청"
// @Router       /v1/auth/login/guest [post]
func (h *AuthHandler) GuestLogin(c *gin.Context) {
	var req entity.GuestLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	tokenPair, err := h.authService.GuestLogin(c.Request.Context(), &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, tokenPair)
}

// RefreshToken godoc
// @Summary      토큰 갱신
// @Description  Refresh Token으로 새 Access Token + Refresh Token 쌍을 발급받는다.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      entity.RefreshTokenRequest  true  "토큰 갱신 요청"
// @Success      200   {object}  response.SuccessResponse{data=entity.TokenPair}  "새 토큰 쌍 반환"
// @Failure      401   {object}  response.ErrorResponse  "토큰 만료 또는 무효"
// @Router       /v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req entity.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	tokenPair, err := h.authService.RefreshToken(c.Request.Context(), &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, tokenPair)
}

// Logout godoc
// @Summary      로그아웃
// @Description  현재 세션의 Refresh Token을 무효화한다.
// @Tags         Auth
// @Security     BearerAuth
// @Produce      json
// @Success      204  "로그아웃 성공"
// @Failure      401  {object}  response.ErrorResponse  "인증 필요"
// @Router       /v1/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	userID, _ := c.Get(middleware.AuthUserIDKey)
	tokenID, _ := c.Get(middleware.AuthTokenIDKey)

	if err := h.authService.Logout(c.Request.Context(), userID.(string), tokenID.(string)); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}
