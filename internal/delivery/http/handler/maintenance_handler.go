package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	maintenanceapp "github.com/lagneid/game-platform/internal/application/maintenance"
	"github.com/lagneid/game-platform/internal/delivery/http/middleware"
	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

// MaintenanceHandler 는 점검/버전 관련 HTTP 핸들러이다.
type MaintenanceHandler struct {
	maintenanceService *maintenanceapp.Service
	logger             zerolog.Logger
}

// NewMaintenanceHandler 는 MaintenanceHandler를 생성한다.
func NewMaintenanceHandler(maintenanceService *maintenanceapp.Service, logger zerolog.Logger) *MaintenanceHandler {
	return &MaintenanceHandler{
		maintenanceService: maintenanceService,
		logger:             logger,
	}
}

// --- 클라이언트 API ---

// GameInit godoc
// @Summary      게임 초기화 데이터 조회
// @Description  게임 시작 시 필요한 초기 데이터(점검 상태, 앱 버전)를 통합 조회한다.
// @Tags         Game
// @Security     BearerAuth
// @Produce      json
// @Param        game_id   path      string  true   "게임 ID"
// @Param        platform  query     string  false  "플랫폼 (ios, android)"
// @Success      200       {object}  response.SuccessResponse{data=entity.GameInitResponse}
// @Failure      400       {object}  response.ErrorResponse
// @Router       /v1/games/{game_id}/init [get]
func (h *MaintenanceHandler) GameInit(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	platform := c.Query("platform")

	resp, err := h.maintenanceService.GameInit(c.Request.Context(), gameID, platform)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, resp)
}

// --- 어드민 API ---

// AdminListMaintenances godoc
// @Summary      [어드민] 점검 목록 조회
// @Description  게임의 전체 점검 목록을 조회한다.
// @Tags         Admin - Maintenance
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Success      200      {object}  response.SuccessResponse{data=[]entity.Maintenance}
// @Router       /v1/admin/games/{game_id}/maintenances [get]
func (h *MaintenanceHandler) AdminListMaintenances(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	list, err := h.maintenanceService.ListMaintenanceByGameID(c.Request.Context(), gameID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, list)
}

// AdminCreateMaintenance godoc
// @Summary      [어드민] 점검 생성
// @Description  새 점검을 생성한다.
// @Tags         Admin - Maintenance
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string                           true  "게임 ID"
// @Param        body     body      entity.CreateMaintenanceRequest  true  "점검 생성 요청"
// @Success      201      {object}  response.SuccessResponse{data=entity.Maintenance}
// @Failure      400      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/maintenances [post]
func (h *MaintenanceHandler) AdminCreateMaintenance(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	var req entity.CreateMaintenanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	created, err := h.maintenanceService.CreateMaintenance(c.Request.Context(), gameID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, created)
}

// AdminGetMaintenance godoc
// @Summary      [어드민] 점검 상세 조회
// @Description  점검 상세 정보를 조회한다.
// @Tags         Admin - Maintenance
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Param        id       path      string  true  "점검 ID"
// @Success      200      {object}  response.SuccessResponse{data=entity.Maintenance}
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/maintenances/{id} [get]
func (h *MaintenanceHandler) AdminGetMaintenance(c *gin.Context) {
	maintenanceID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 점검 ID"))
		return
	}

	m, err := h.maintenanceService.GetMaintenanceByID(c.Request.Context(), maintenanceID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, m)
}

// AdminUpdateMaintenance godoc
// @Summary      [어드민] 점검 수정
// @Description  점검 정보를 수정한다. 변경할 필드만 전송.
// @Tags         Admin - Maintenance
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string                           true  "게임 ID"
// @Param        id       path      string                           true  "점검 ID"
// @Param        body     body      entity.UpdateMaintenanceRequest  true  "점검 수정 요청"
// @Success      200      {object}  response.SuccessResponse{data=entity.Maintenance}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/maintenances/{id} [patch]
func (h *MaintenanceHandler) AdminUpdateMaintenance(c *gin.Context) {
	maintenanceID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 점검 ID"))
		return
	}

	var req entity.UpdateMaintenanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	updated, err := h.maintenanceService.UpdateMaintenance(c.Request.Context(), maintenanceID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, updated)
}

// --- 앱 버전 어드민 API ---

// AdminListAppVersions godoc
// @Summary      [어드민] 앱 버전 목록 조회
// @Description  게임의 앱 버전 목록을 조회한다.
// @Tags         Admin - AppVersion
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Success      200      {object}  response.SuccessResponse{data=[]entity.AppVersion}
// @Router       /v1/admin/games/{game_id}/versions [get]
func (h *MaintenanceHandler) AdminListAppVersions(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	versions, err := h.maintenanceService.ListAppVersionsByGameID(c.Request.Context(), gameID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, versions)
}

// AdminCreateOrUpdateAppVersion godoc
// @Summary      [어드민] 앱 버전 생성/수정
// @Description  앱 버전을 생성하거나 기존 버전을 수정한다 (game_id + platform 기준 upsert).
// @Tags         Admin - AppVersion
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string                        true  "게임 ID"
// @Param        body     body      entity.CreateAppVersionRequest true  "앱 버전 요청"
// @Success      200      {object}  response.SuccessResponse{data=entity.AppVersion}
// @Failure      400      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/versions [put]
func (h *MaintenanceHandler) AdminCreateOrUpdateAppVersion(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	var req entity.CreateAppVersionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	result, err := h.maintenanceService.CreateOrUpdateAppVersion(c.Request.Context(), gameID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, result)
}
