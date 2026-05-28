package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	pushapp "github.com/lagneid/game-platform/internal/application/push"
	"github.com/lagneid/game-platform/internal/delivery/http/middleware"
	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

// PushHandler 는 푸시 알림 관련 HTTP 핸들러이다.
type PushHandler struct {
	pushService *pushapp.Service
	logger      zerolog.Logger
}

// NewPushHandler 는 PushHandler를 생성한다.
func NewPushHandler(pushService *pushapp.Service, logger zerolog.Logger) *PushHandler {
	return &PushHandler{
		pushService: pushService,
		logger:      logger,
	}
}

// --- 클라이언트 API ---

// RegisterToken godoc
// @Summary      푸시 토큰 등록/갱신
// @Description  디바이스 푸시 토큰을 등록하거나 갱신한다.
// @Tags         Push
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string                          true  "게임 ID"
// @Param        body     body      entity.RegisterPushTokenRequest true  "푸시 토큰 등록 요청"
// @Success      200      {object}  response.SuccessResponse{data=entity.PushToken}
// @Failure      400      {object}  response.ErrorResponse
// @Router       /v1/games/{game_id}/push/token [post]
func (h *PushHandler) RegisterToken(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	userID, _ := uuid.Parse(c.GetString(middleware.AuthUserIDKey))

	var req entity.RegisterPushTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	result, err := h.pushService.RegisterToken(c.Request.Context(), userID, gameID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, result)
}

// UnregisterToken godoc
// @Summary      푸시 토큰 삭제
// @Description  유저의 게임 푸시 토큰을 삭제한다.
// @Tags         Push
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path  string  true  "게임 ID"
// @Success      204      "삭제 성공"
// @Failure      400      {object}  response.ErrorResponse
// @Router       /v1/games/{game_id}/push/token [delete]
func (h *PushHandler) UnregisterToken(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	userID, _ := uuid.Parse(c.GetString(middleware.AuthUserIDKey))

	if err := h.pushService.UnregisterToken(c.Request.Context(), userID, gameID); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

// --- 어드민 API: 즉시 발송 ---

// AdminSendPush godoc
// @Summary      [어드민] 즉시 푸시 발송
// @Description  대상 유저들에게 즉시 푸시를 발송한다.
// @Tags         Admin - Push
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string                  true  "게임 ID"
// @Param        body     body      entity.SendPushRequest  true  "푸시 발송 요청"
// @Success      200      {object}  response.SuccessResponse{data=entity.PushSchedule}
// @Failure      400      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/push/send [post]
func (h *PushHandler) AdminSendPush(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	var req entity.SendPushRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	result, err := h.pushService.SendImmediate(c.Request.Context(), gameID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, result)
}

// --- 어드민 API: 스케줄 푸시 ---

// AdminListSchedules godoc
// @Summary      [어드민] 스케줄 푸시 목록
// @Description  게임의 스케줄 푸시 목록을 조회한다.
// @Tags         Admin - Push
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Success      200      {object}  response.SuccessResponse{data=[]entity.PushSchedule}
// @Router       /v1/admin/games/{game_id}/push/schedules [get]
func (h *PushHandler) AdminListSchedules(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	schedules, err := h.pushService.ListSchedules(c.Request.Context(), gameID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, schedules)
}

// AdminCreateSchedule godoc
// @Summary      [어드민] 스케줄 푸시 생성
// @Description  예약 발송을 생성한다.
// @Tags         Admin - Push
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string                            true  "게임 ID"
// @Param        body     body      entity.CreatePushScheduleRequest  true  "스케줄 생성 요청"
// @Success      201      {object}  response.SuccessResponse{data=entity.PushSchedule}
// @Failure      400      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/push/schedules [post]
func (h *PushHandler) AdminCreateSchedule(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	var req entity.CreatePushScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	created, err := h.pushService.CreateSchedule(c.Request.Context(), gameID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, created)
}

// AdminGetSchedule godoc
// @Summary      [어드민] 스케줄 푸시 상세
// @Description  스케줄 푸시 상세 정보와 발송 결과를 조회한다.
// @Tags         Admin - Push
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Param        id       path      string  true  "스케줄 ID"
// @Success      200      {object}  response.SuccessResponse{data=entity.PushSchedule}
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/push/schedules/{id} [get]
func (h *PushHandler) AdminGetSchedule(c *gin.Context) {
	scheduleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 스케줄 ID"))
		return
	}

	schedule, err := h.pushService.GetSchedule(c.Request.Context(), scheduleID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, schedule)
}

// AdminCancelSchedule godoc
// @Summary      [어드민] 스케줄 푸시 취소
// @Description  대기 중인 스케줄 푸시를 취소한다.
// @Tags         Admin - Push
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path  string  true  "게임 ID"
// @Param        id       path  string  true  "스케줄 ID"
// @Success      204      "취소 성공"
// @Failure      400      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/push/schedules/{id} [delete]
func (h *PushHandler) AdminCancelSchedule(c *gin.Context) {
	scheduleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 스케줄 ID"))
		return
	}

	if err := h.pushService.CancelSchedule(c.Request.Context(), scheduleID); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

// --- 어드민 API: 템플릿 관리 ---

// AdminListTemplates godoc
// @Summary      [어드민] 푸시 템플릿 목록
// @Description  게임의 푸시 템플릿 목록을 조회한다.
// @Tags         Admin - Push Template
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Success      200      {object}  response.SuccessResponse{data=[]entity.PushTemplate}
// @Router       /v1/admin/games/{game_id}/push/templates [get]
func (h *PushHandler) AdminListTemplates(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	templates, err := h.pushService.ListTemplates(c.Request.Context(), gameID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, templates)
}

// AdminCreateTemplate godoc
// @Summary      [어드민] 푸시 템플릿 생성
// @Description  새 푸시 템플릿을 생성한다.
// @Tags         Admin - Push Template
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string                            true  "게임 ID"
// @Param        body     body      entity.CreatePushTemplateRequest  true  "템플릿 생성 요청"
// @Success      201      {object}  response.SuccessResponse{data=entity.PushTemplate}
// @Failure      400      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/push/templates [post]
func (h *PushHandler) AdminCreateTemplate(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	var req entity.CreatePushTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	created, err := h.pushService.CreateTemplate(c.Request.Context(), gameID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, created)
}

// AdminGetTemplate godoc
// @Summary      [어드민] 푸시 템플릿 상세
// @Description  푸시 템플릿 상세 정보를 조회한다.
// @Tags         Admin - Push Template
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Param        id       path      string  true  "템플릿 ID"
// @Success      200      {object}  response.SuccessResponse{data=entity.PushTemplate}
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/push/templates/{id} [get]
func (h *PushHandler) AdminGetTemplate(c *gin.Context) {
	templateID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 템플릿 ID"))
		return
	}

	t, err := h.pushService.GetTemplate(c.Request.Context(), templateID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, t)
}

// AdminUpdateTemplate godoc
// @Summary      [어드민] 푸시 템플릿 수정
// @Description  푸시 템플릿을 수정한다. 변경할 필드만 전송.
// @Tags         Admin - Push Template
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string                            true  "게임 ID"
// @Param        id       path      string                            true  "템플릿 ID"
// @Param        body     body      entity.UpdatePushTemplateRequest  true  "템플릿 수정 요청"
// @Success      200      {object}  response.SuccessResponse{data=entity.PushTemplate}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/push/templates/{id} [patch]
func (h *PushHandler) AdminUpdateTemplate(c *gin.Context) {
	templateID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 템플릿 ID"))
		return
	}

	var req entity.UpdatePushTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	updated, err := h.pushService.UpdateTemplate(c.Request.Context(), templateID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, updated)
}

// AdminDeleteTemplate godoc
// @Summary      [어드민] 푸시 템플릿 삭제
// @Description  푸시 템플릿을 삭제한다.
// @Tags         Admin - Push Template
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path  string  true  "게임 ID"
// @Param        id       path  string  true  "템플릿 ID"
// @Success      204      "삭제 성공"
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/push/templates/{id} [delete]
func (h *PushHandler) AdminDeleteTemplate(c *gin.Context) {
	templateID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 템플릿 ID"))
		return
	}

	if err := h.pushService.DeleteTemplate(c.Request.Context(), templateID); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}
