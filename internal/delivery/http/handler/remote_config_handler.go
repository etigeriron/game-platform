package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	remoteconfigapp "github.com/lagneid/game-platform/internal/application/remoteconfig"
	"github.com/lagneid/game-platform/internal/delivery/http/middleware"
	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

// RemoteConfigHandler 는 원격 설정 관련 HTTP 핸들러이다.
type RemoteConfigHandler struct {
	configService *remoteconfigapp.Service
	logger        zerolog.Logger
}

func NewRemoteConfigHandler(configService *remoteconfigapp.Service, logger zerolog.Logger) *RemoteConfigHandler {
	return &RemoteConfigHandler{configService: configService, logger: logger}
}

// --- 클라이언트 API ---

// GetClientConfigs godoc
// @Summary      원격 설정 조회
// @Tags         RemoteConfig
// @Security     BearerAuth
// @Param        game_id  path  string  true  "게임 ID"
// @Success      200  {object}  response.SuccessResponse{data=entity.ClientConfigResponse}
// @Router       /v1/games/{game_id}/config [get]
func (h *RemoteConfigHandler) GetClientConfigs(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	result, err := h.configService.GetClientConfigs(c.Request.Context(), gameID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, result)
}

// --- 어드민 API ---

func (h *RemoteConfigHandler) AdminListConfigs(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	configs, err := h.configService.ListByGameID(c.Request.Context(), gameID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, configs)
}

func (h *RemoteConfigHandler) AdminCreateConfig(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	var req entity.CreateRemoteConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}
	cfg, err := h.configService.Create(c.Request.Context(), gameID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, cfg)
}

func (h *RemoteConfigHandler) AdminGetConfig(c *gin.Context) {
	configID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 설정 ID"))
		return
	}
	cfg, err := h.configService.GetByID(c.Request.Context(), configID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, cfg)
}

func (h *RemoteConfigHandler) AdminUpdateConfig(c *gin.Context) {
	configID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 설정 ID"))
		return
	}
	var req entity.UpdateRemoteConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}
	cfg, err := h.configService.Update(c.Request.Context(), configID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, cfg)
}

func (h *RemoteConfigHandler) AdminDeleteConfig(c *gin.Context) {
	configID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 설정 ID"))
		return
	}
	if err := h.configService.Delete(c.Request.Context(), configID); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}
