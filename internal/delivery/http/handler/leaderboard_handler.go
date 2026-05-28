package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	leaderboardapp "github.com/lagneid/game-platform/internal/application/leaderboard"
	"github.com/lagneid/game-platform/internal/delivery/http/middleware"
	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

// LeaderboardHandler 는 리더보드 관련 HTTP 핸들러이다.
type LeaderboardHandler struct {
	leaderboardService *leaderboardapp.Service
	logger             zerolog.Logger
}

func NewLeaderboardHandler(leaderboardService *leaderboardapp.Service, logger zerolog.Logger) *LeaderboardHandler {
	return &LeaderboardHandler{leaderboardService: leaderboardService, logger: logger}
}

// --- 클라이언트 API ---

// SubmitScore godoc
// @Summary      점수 등록
// @Tags         Leaderboard
// @Security     BearerAuth
// @Param        game_id        path  string                       true  "게임 ID"
// @Param        id             path  string                       true  "리더보드 ID"
// @Param        body           body  entity.SubmitScoreRequest    true  "점수 등록 요청"
// @Success      200  {object}  response.SuccessResponse{data=entity.SubmitScoreResponse}
// @Router       /v1/games/{game_id}/leaderboards/{id}/score [post]
func (h *LeaderboardHandler) SubmitScore(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	leaderboardID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 리더보드 ID"))
		return
	}
	userID := c.GetString(middleware.AuthUserIDKey)

	var req entity.SubmitScoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	result, err := h.leaderboardService.SubmitScore(c.Request.Context(), gameID, leaderboardID, userID, req.Score)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, result)
}

// GetRankings godoc
// @Summary      랭킹 목록 조회
// @Tags         Leaderboard
// @Security     BearerAuth
// @Param        game_id  path   string  true   "게임 ID"
// @Param        id       path   string  true   "리더보드 ID"
// @Param        limit    query  int     false  "조회 수 (기본 50)"
// @Param        offset   query  int     false  "오프셋 (기본 0)"
// @Success      200  {object}  response.SuccessResponse{data=entity.GetRankingsResponse}
// @Router       /v1/games/{game_id}/leaderboards/{id}/rankings [get]
func (h *LeaderboardHandler) GetRankings(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	leaderboardID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 리더보드 ID"))
		return
	}

	limit := int64(50)
	offset := int64(0)
	if v := c.Query("limit"); v != "" {
		if parsed, err := strconv.ParseInt(v, 10, 64); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	if v := c.Query("offset"); v != "" {
		if parsed, err := strconv.ParseInt(v, 10, 64); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	result, err := h.leaderboardService.GetRankings(c.Request.Context(), gameID, leaderboardID, offset, limit)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, result)
}

// GetMyRank godoc
// @Summary      내 순위 조회
// @Tags         Leaderboard
// @Security     BearerAuth
// @Param        game_id  path  string  true  "게임 ID"
// @Param        id       path  string  true  "리더보드 ID"
// @Success      200  {object}  response.SuccessResponse{data=entity.GetMyRankResponse}
// @Router       /v1/games/{game_id}/leaderboards/{id}/me [get]
func (h *LeaderboardHandler) GetMyRank(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	leaderboardID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 리더보드 ID"))
		return
	}
	userID := c.GetString(middleware.AuthUserIDKey)

	result, err := h.leaderboardService.GetMyRank(c.Request.Context(), gameID, leaderboardID, userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, result)
}

// --- 어드민 API ---

func (h *LeaderboardHandler) AdminListLeaderboards(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	lbs, err := h.leaderboardService.ListByGameID(c.Request.Context(), gameID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, lbs)
}

func (h *LeaderboardHandler) AdminCreateLeaderboard(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	var req entity.CreateLeaderboardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}
	lb, err := h.leaderboardService.Create(c.Request.Context(), gameID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, lb)
}

func (h *LeaderboardHandler) AdminGetLeaderboard(c *gin.Context) {
	leaderboardID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 리더보드 ID"))
		return
	}
	lb, err := h.leaderboardService.GetByID(c.Request.Context(), leaderboardID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, lb)
}

func (h *LeaderboardHandler) AdminUpdateLeaderboard(c *gin.Context) {
	leaderboardID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 리더보드 ID"))
		return
	}
	var req entity.UpdateLeaderboardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}
	lb, err := h.leaderboardService.Update(c.Request.Context(), leaderboardID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, lb)
}

func (h *LeaderboardHandler) AdminDeleteLeaderboard(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	leaderboardID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 리더보드 ID"))
		return
	}
	if err := h.leaderboardService.Delete(c.Request.Context(), gameID, leaderboardID); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}

func (h *LeaderboardHandler) AdminResetLeaderboard(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	leaderboardID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 리더보드 ID"))
		return
	}
	if err := h.leaderboardService.ResetLeaderboard(c.Request.Context(), gameID, leaderboardID); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"message": "리더보드 초기화 완료"})
}
