package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	eventapp "github.com/lagneid/game-platform/internal/application/event"
	"github.com/lagneid/game-platform/internal/delivery/http/middleware"
	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

// EventHandler 는 이벤트 관련 HTTP 핸들러이다.
type EventHandler struct {
	eventService *eventapp.Service
	logger       zerolog.Logger
}

// NewEventHandler 는 EventHandler를 생성한다.
func NewEventHandler(eventService *eventapp.Service, logger zerolog.Logger) *EventHandler {
	return &EventHandler{
		eventService: eventService,
		logger:       logger,
	}
}

// --- 클라이언트 API ---

// ListActiveEvents godoc
// @Summary      활성 이벤트 목록 조회
// @Description  현재 활성화된 이벤트 목록을 조회한다.
// @Tags         Event
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Success      200      {object}  response.SuccessResponse{data=[]entity.Event}
// @Failure      400      {object}  response.ErrorResponse
// @Router       /v1/games/{game_id}/events [get]
func (h *EventHandler) ListActiveEvents(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	events, err := h.eventService.ListActiveEvents(c.Request.Context(), gameID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, events)
}

// Participate godoc
// @Summary      이벤트 참여
// @Description  이벤트에 참여한다. 중복 참여 불가.
// @Tags         Event
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Param        id       path      string  true  "이벤트 ID"
// @Success      201      {object}  response.SuccessResponse{data=entity.EventParticipation}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      409      {object}  response.ErrorResponse
// @Router       /v1/games/{game_id}/events/{id}/participate [post]
func (h *EventHandler) Participate(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	userID, _ := uuid.Parse(c.GetString(middleware.AuthUserIDKey))

	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 이벤트 ID"))
		return
	}

	p, err := h.eventService.Participate(c.Request.Context(), eventID, userID, gameID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, p)
}

// ClaimReward godoc
// @Summary      이벤트 보상 수령
// @Description  참여한 이벤트의 보상을 수령한다.
// @Tags         Event
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path  string  true  "게임 ID"
// @Param        id       path  string  true  "이벤트 ID"
// @Success      204      "보상 수령 성공"
// @Failure      400      {object}  response.ErrorResponse
// @Failure      409      {object}  response.ErrorResponse
// @Router       /v1/games/{game_id}/events/{id}/claim [post]
func (h *EventHandler) ClaimReward(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString(middleware.AuthUserIDKey))

	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 이벤트 ID"))
		return
	}

	if err := h.eventService.ClaimReward(c.Request.Context(), eventID, userID); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

// --- 어드민 API ---

// AdminListEvents godoc
// @Summary      [어드민] 이벤트 목록 조회
// @Description  게임의 전체 이벤트 목록을 조회한다 (모든 상태 포함).
// @Tags         Admin - Event
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Success      200      {object}  response.SuccessResponse{data=[]entity.Event}
// @Router       /v1/admin/games/{game_id}/events [get]
func (h *EventHandler) AdminListEvents(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	events, err := h.eventService.ListByGameID(c.Request.Context(), gameID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, events)
}

// AdminCreateEvent godoc
// @Summary      [어드민] 이벤트 생성
// @Description  새 이벤트를 생성한다.
// @Tags         Admin - Event
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string                    true  "게임 ID"
// @Param        body     body      entity.CreateEventRequest true  "이벤트 생성 요청"
// @Success      201      {object}  response.SuccessResponse{data=entity.Event}
// @Failure      400      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/events [post]
func (h *EventHandler) AdminCreateEvent(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	var req entity.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	created, err := h.eventService.Create(c.Request.Context(), gameID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, created)
}

// AdminGetEvent godoc
// @Summary      [어드민] 이벤트 상세 조회
// @Description  이벤트 상세 정보를 조회한다.
// @Tags         Admin - Event
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Param        id       path      string  true  "이벤트 ID"
// @Success      200      {object}  response.SuccessResponse{data=entity.Event}
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/events/{id} [get]
func (h *EventHandler) AdminGetEvent(c *gin.Context) {
	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 이벤트 ID"))
		return
	}

	e, err := h.eventService.GetByID(c.Request.Context(), eventID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, e)
}

// AdminUpdateEvent godoc
// @Summary      [어드민] 이벤트 수정
// @Description  이벤트 정보를 수정한다. 변경할 필드만 전송.
// @Tags         Admin - Event
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string                    true  "게임 ID"
// @Param        id       path      string                    true  "이벤트 ID"
// @Param        body     body      entity.UpdateEventRequest true  "이벤트 수정 요청"
// @Success      200      {object}  response.SuccessResponse{data=entity.Event}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/events/{id} [patch]
func (h *EventHandler) AdminUpdateEvent(c *gin.Context) {
	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 이벤트 ID"))
		return
	}

	var req entity.UpdateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	updated, err := h.eventService.Update(c.Request.Context(), eventID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, updated)
}

// AdminDeleteEvent godoc
// @Summary      [어드민] 이벤트 삭제
// @Description  이벤트를 삭제한다.
// @Tags         Admin - Event
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path  string  true  "게임 ID"
// @Param        id       path  string  true  "이벤트 ID"
// @Success      204      "삭제 성공"
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/events/{id} [delete]
func (h *EventHandler) AdminDeleteEvent(c *gin.Context) {
	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 이벤트 ID"))
		return
	}

	if err := h.eventService.Delete(c.Request.Context(), eventID); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}
