package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	mailapp "github.com/lagneid/game-platform/internal/application/mail"
	"github.com/lagneid/game-platform/internal/delivery/http/middleware"
	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

// MailHandler 는 우편 관련 HTTP 핸들러이다.
type MailHandler struct {
	mailService *mailapp.Service
	logger      zerolog.Logger
}

func NewMailHandler(mailService *mailapp.Service, logger zerolog.Logger) *MailHandler {
	return &MailHandler{mailService: mailService, logger: logger}
}

// --- 클라이언트 API ---

// ListMailbox godoc
// @Summary      수신함 조회
// @Description  내 수신함의 우편 목록을 조회한다.
// @Tags         Mail
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Success      200      {object}  response.SuccessResponse{data=[]entity.MailWithReceipt}
// @Router       /v1/games/{game_id}/mails [get]
func (h *MailHandler) ListMailbox(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	userID, _ := uuid.Parse(c.GetString(middleware.AuthUserIDKey))

	mails, err := h.mailService.ListMailbox(c.Request.Context(), userID, gameID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, mails)
}

// ReadMail godoc
// @Summary      우편 읽음 처리
// @Description  우편을 읽음 처리한다.
// @Tags         Mail
// @Security     BearerAuth
// @Param        game_id  path  string  true  "게임 ID"
// @Param        id       path  string  true  "우편 ID"
// @Success      204      "읽음 처리 성공"
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/games/{game_id}/mails/{id}/read [post]
func (h *MailHandler) ReadMail(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	userID, _ := uuid.Parse(c.GetString(middleware.AuthUserIDKey))
	mailID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 우편 ID"))
		return
	}
	if err := h.mailService.ReadMail(c.Request.Context(), mailID, userID, gameID); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}

// ClaimMail godoc
// @Summary      우편 보상 수령
// @Description  우편의 첨부 보상을 수령한다.
// @Tags         Mail
// @Security     BearerAuth
// @Param        game_id  path      string  true  "게임 ID"
// @Param        id       path      string  true  "우편 ID"
// @Success      200      {object}  response.SuccessResponse{data=entity.Mail}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      409      {object}  response.ErrorResponse
// @Router       /v1/games/{game_id}/mails/{id}/claim [post]
func (h *MailHandler) ClaimMail(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	userID, _ := uuid.Parse(c.GetString(middleware.AuthUserIDKey))
	mailID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 우편 ID"))
		return
	}
	mail, err := h.mailService.ClaimMail(c.Request.Context(), mailID, userID, gameID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, mail)
}

// --- 어드민 API ---

// AdminListMails godoc
// @Summary      [어드민] 우편 목록 조회
// @Tags         Admin - Mail
// @Security     BearerAuth
// @Param        game_id  path      string  true  "게임 ID"
// @Success      200      {object}  response.SuccessResponse{data=[]entity.Mail}
// @Router       /v1/admin/games/{game_id}/mails [get]
func (h *MailHandler) AdminListMails(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	mails, err := h.mailService.ListByGameID(c.Request.Context(), gameID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, mails)
}

// AdminGetMail godoc
// @Summary      [어드민] 우편 상세 조회
// @Tags         Admin - Mail
// @Security     BearerAuth
// @Param        game_id  path      string  true  "게임 ID"
// @Param        id       path      string  true  "우편 ID"
// @Success      200      {object}  response.SuccessResponse{data=entity.Mail}
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/mails/{id} [get]
func (h *MailHandler) AdminGetMail(c *gin.Context) {
	mailID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 우편 ID"))
		return
	}
	mail, err := h.mailService.GetByID(c.Request.Context(), mailID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, mail)
}

// AdminSendMail godoc
// @Summary      [어드민] 우편 발송
// @Tags         Admin - Mail
// @Security     BearerAuth
// @Accept       json
// @Param        game_id  path      string                   true  "게임 ID"
// @Param        body     body      entity.SendMailRequest   true  "우편 발송 요청"
// @Success      201      {object}  response.SuccessResponse{data=entity.Mail}
// @Failure      400      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/mails [post]
func (h *MailHandler) AdminSendMail(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	var req entity.SendMailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}
	mail, err := h.mailService.SendMail(c.Request.Context(), gameID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, mail)
}
