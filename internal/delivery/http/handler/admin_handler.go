package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	adminapp "github.com/lagneid/game-platform/internal/application/admin"
	"github.com/lagneid/game-platform/internal/delivery/http/middleware"
	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

// AdminHandler 는 관리자 관련 HTTP 핸들러이다.
type AdminHandler struct {
	adminService *adminapp.Service
	logger       zerolog.Logger
}

// NewAdminHandler 는 AdminHandler를 생성한다.
func NewAdminHandler(adminService *adminapp.Service, logger zerolog.Logger) *AdminHandler {
	return &AdminHandler{
		adminService: adminService,
		logger:       logger,
	}
}

// --- 인증 ---

// Login godoc
// @Summary      관리자 로그인
// @Description  이메일/비밀번호로 관리자 로그인한다.
// @Tags         Admin - Auth
// @Accept       json
// @Produce      json
// @Param        body  body      entity.AdminLoginRequest  true  "로그인 요청"
// @Success      200   {object}  response.SuccessResponse
// @Failure      400   {object}  response.ErrorResponse
// @Router       /v1/admin/auth/login [post]
func (h *AdminHandler) Login(c *gin.Context) {
	var req entity.AdminLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	tokenPair, admin, err := h.adminService.Login(c.Request.Context(), &req, c.ClientIP())
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, gin.H{
		"token": tokenPair,
		"admin": admin,
	})
}

// --- 관리자 CRUD ---

// ListAdmins godoc
// @Summary      [어드민] 관리자 목록 조회
// @Description  전체 관리자 목록을 조회한다.
// @Tags         Admin - Management
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  response.SuccessResponse{data=[]entity.Admin}
// @Router       /v1/admin/admins [get]
func (h *AdminHandler) ListAdmins(c *gin.Context) {
	admins, err := h.adminService.ListAdmins(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, admins)
}

// CreateAdmin godoc
// @Summary      [어드민] 관리자 생성
// @Description  새 관리자를 생성한다 (super_admin만 가능).
// @Tags         Admin - Management
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      entity.CreateAdminRequest  true  "관리자 생성 요청"
// @Success      201   {object}  response.SuccessResponse{data=entity.Admin}
// @Failure      400   {object}  response.ErrorResponse
// @Failure      409   {object}  response.ErrorResponse
// @Router       /v1/admin/admins [post]
func (h *AdminHandler) CreateAdmin(c *gin.Context) {
	var req entity.CreateAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	created, err := h.adminService.CreateAdmin(
		c.Request.Context(),
		&req,
		middleware.GetAdminID(c),
		middleware.GetAdminEmail(c),
		c.ClientIP(),
	)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, created)
}

// GetAdmin godoc
// @Summary      [어드민] 관리자 상세 조회
// @Description  관리자 정보를 조회한다.
// @Tags         Admin - Management
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "관리자 ID"
// @Success      200  {object}  response.SuccessResponse{data=entity.Admin}
// @Failure      404  {object}  response.ErrorResponse
// @Router       /v1/admin/admins/{id} [get]
func (h *AdminHandler) GetAdmin(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 관리자 ID"))
		return
	}

	admin, err := h.adminService.GetAdmin(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, admin)
}

// UpdateAdmin godoc
// @Summary      [어드민] 관리자 수정
// @Description  관리자 정보를 수정한다.
// @Tags         Admin - Management
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string                     true  "관리자 ID"
// @Param        body  body      entity.UpdateAdminRequest  true  "관리자 수정 요청"
// @Success      200   {object}  response.SuccessResponse{data=entity.Admin}
// @Failure      400   {object}  response.ErrorResponse
// @Failure      404   {object}  response.ErrorResponse
// @Router       /v1/admin/admins/{id} [patch]
func (h *AdminHandler) UpdateAdmin(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 관리자 ID"))
		return
	}

	var req entity.UpdateAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	updated, err := h.adminService.UpdateAdmin(
		c.Request.Context(),
		id,
		&req,
		middleware.GetAdminID(c),
		middleware.GetAdminEmail(c),
		c.ClientIP(),
	)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, updated)
}

// DeleteAdmin godoc
// @Summary      [어드민] 관리자 삭제
// @Description  관리자를 삭제한다 (super_admin만 가능).
// @Tags         Admin - Management
// @Security     BearerAuth
// @Param        id   path  string  true  "관리자 ID"
// @Success      204
// @Failure      404  {object}  response.ErrorResponse
// @Router       /v1/admin/admins/{id} [delete]
func (h *AdminHandler) DeleteAdmin(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 관리자 ID"))
		return
	}

	if err := h.adminService.DeleteAdmin(
		c.Request.Context(),
		id,
		middleware.GetAdminID(c),
		middleware.GetAdminEmail(c),
		c.ClientIP(),
	); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

// --- 게임 관리 ---

// ListGames godoc
// @Summary      [어드민] 게임 목록 조회
// @Description  전체 게임 목록을 조회한다.
// @Tags         Admin - Game
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  response.SuccessResponse{data=[]entity.Game}
// @Router       /v1/admin/games [get]
func (h *AdminHandler) ListGames(c *gin.Context) {
	games, err := h.adminService.ListGames(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, games)
}

// GetGame godoc
// @Summary      [어드민] 게임 상세 조회
// @Description  게임 상세 정보를 조회한다.
// @Tags         Admin - Game
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Success      200      {object}  response.SuccessResponse{data=entity.Game}
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id} [get]
func (h *AdminHandler) GetGame(c *gin.Context) {
	id, err := uuid.Parse(c.Param("game_id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 게임 ID"))
		return
	}

	game, err := h.adminService.GetGame(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, game)
}

// CreateGame godoc
// @Summary      [어드민] 게임 생성
// @Description  새 게임을 생성한다. API Key/Secret은 자동 생성된다.
// @Tags         Admin - Game
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      entity.CreateGameRequest  true  "게임 생성 요청"
// @Success      201   {object}  response.SuccessResponse{data=entity.Game}
// @Failure      400   {object}  response.ErrorResponse
// @Router       /v1/admin/games [post]
func (h *AdminHandler) CreateGame(c *gin.Context) {
	var req entity.CreateGameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	created, err := h.adminService.CreateGame(
		c.Request.Context(),
		&req,
		middleware.GetAdminID(c),
		middleware.GetAdminEmail(c),
		c.ClientIP(),
	)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, created)
}

// UpdateGame godoc
// @Summary      [어드민] 게임 수정
// @Description  게임 정보를 수정한다.
// @Tags         Admin - Game
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string                    true  "게임 ID"
// @Param        body  body      entity.UpdateGameRequest  true  "게임 수정 요청"
// @Success      200   {object}  response.SuccessResponse{data=entity.Game}
// @Failure      400   {object}  response.ErrorResponse
// @Failure      404   {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id} [patch]
func (h *AdminHandler) UpdateGame(c *gin.Context) {
	id, err := uuid.Parse(c.Param("game_id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 게임 ID"))
		return
	}

	var req entity.UpdateGameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	updated, err := h.adminService.UpdateGame(
		c.Request.Context(),
		id,
		&req,
		middleware.GetAdminID(c),
		middleware.GetAdminEmail(c),
		c.ClientIP(),
	)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, updated)
}

// --- 감사 로그 ---

// GetAuditLog godoc
// @Summary      [어드민] 감사 로그 상세 조회
// @Description  감사 로그를 상세 조회한다. super_admin만 접근 가능.
// @Tags         Admin - AuditLog
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "감사 로그 ID"
// @Success      200  {object}  response.SuccessResponse{data=entity.AuditLog}
// @Failure      404  {object}  response.ErrorResponse
// @Router       /v1/admin/audit-logs/{id} [get]
func (h *AdminHandler) GetAuditLog(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 감사 로그 ID"))
		return
	}

	log, err := h.adminService.GetAuditLog(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, log)
}

// ListAuditLogs godoc
// @Summary      [어드민] 감사 로그 조회
// @Description  최근 감사 로그를 조회한다. super_admin만 접근 가능.
// @Tags         Admin - AuditLog
// @Security     BearerAuth
// @Produce      json
// @Param        limit     query     int     false  "조회 개수 (기본값 50)"
// @Param        admin_id  query     string  false  "관리자 ID (특정 관리자 로그만)"
// @Param        search    query     string  false  "관리자 이름 또는 이메일 검색"
// @Success      200       {object}  response.SuccessResponse{data=[]entity.AuditLog}
// @Router       /v1/admin/audit-logs [get]
func (h *AdminHandler) ListAuditLogs(c *gin.Context) {
	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	// 특정 관리자 ID 필터
	if adminIDStr := c.Query("admin_id"); adminIDStr != "" {
		adminID, err := uuid.Parse(adminIDStr)
		if err != nil {
			response.Error(c, apperror.ErrBadRequest("유효하지 않은 관리자 ID"))
			return
		}
		logs, err := h.adminService.ListAuditLogsByAdmin(c.Request.Context(), adminID, limit)
		if err != nil {
			response.Error(c, err)
			return
		}
		response.OK(c, logs)
		return
	}

	// 관리자 이름/이메일 검색
	search := c.Query("search")

	logs, err := h.adminService.ListAuditLogs(c.Request.Context(), limit, search)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, logs)
}
