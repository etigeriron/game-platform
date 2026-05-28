package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	analyticsapp "github.com/lagneid/game-platform/internal/application/analytics"
	"github.com/lagneid/game-platform/internal/delivery/http/middleware"
	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

// AnalyticsHandler handles analytics-related HTTP requests.
type AnalyticsHandler struct {
	analyticsService *analyticsapp.Service
	logger           zerolog.Logger
}

// NewAnalyticsHandler creates a new AnalyticsHandler.
func NewAnalyticsHandler(analyticsService *analyticsapp.Service, logger zerolog.Logger) *AnalyticsHandler {
	return &AnalyticsHandler{
		analyticsService: analyticsService,
		logger:           logger,
	}
}

// --- Client API ---

// TrackEvents godoc
// @Summary      Collect analytics events
// @Description  Receives a batch of analytics events from the client.
// @Tags         Analytics
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string                       true  "Game ID"
// @Param        body     body      entity.TrackEventsRequest    true  "Event batch"
// @Success      204      "Events accepted"
// @Failure      400      {object}  response.ErrorResponse
// @Router       /v1/games/{game_id}/analytics/events [post]
func (h *AnalyticsHandler) TrackEvents(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	userID, _ := uuid.Parse(c.GetString(middleware.AuthUserIDKey))

	var req entity.TrackEventsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("request body parse failed", err.Error()))
		return
	}

	if err := h.analyticsService.TrackEvents(c.Request.Context(), userID, gameID, &req); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

// --- Admin API ---

// AdminGetOverview godoc
// @Summary      [Admin] Statistics overview
// @Description  Returns DAU, MAU, revenue summary and daily trend for the game.
// @Tags         Admin - Analytics
// @Security     BearerAuth
// @Produce      json
// @Param        game_id     path      string  true   "Game ID"
// @Param        start_date  query     string  false  "Start date (YYYY-MM-DD)"
// @Param        end_date    query     string  false  "End date (YYYY-MM-DD)"
// @Success      200         {object}  response.SuccessResponse{data=entity.StatsOverviewResponse}
// @Failure      400         {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/stats/overview [get]
func (h *AnalyticsHandler) AdminGetOverview(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	stats, err := h.analyticsService.GetOverview(c.Request.Context(), gameID, startDate, endDate)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, stats)
}

// AdminGetRetention godoc
// @Summary      [Admin] Retention analysis
// @Description  Returns cohort-based D1/D3/D7/D14/D30 retention data.
// @Tags         Admin - Analytics
// @Security     BearerAuth
// @Produce      json
// @Param        game_id     path      string  true   "Game ID"
// @Param        start_date  query     string  false  "Start date (YYYY-MM-DD)"
// @Param        end_date    query     string  false  "End date (YYYY-MM-DD)"
// @Success      200         {object}  response.SuccessResponse{data=entity.RetentionResponse}
// @Failure      400         {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/stats/retention [get]
func (h *AnalyticsHandler) AdminGetRetention(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	data, err := h.analyticsService.GetRetention(c.Request.Context(), gameID, startDate, endDate)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, data)
}

// AdminGetRevenue godoc
// @Summary      [Admin] Revenue analysis
// @Description  Returns daily revenue, ARPU, ARPPU breakdown.
// @Tags         Admin - Analytics
// @Security     BearerAuth
// @Produce      json
// @Param        game_id     path      string  true   "Game ID"
// @Param        start_date  query     string  false  "Start date (YYYY-MM-DD)"
// @Param        end_date    query     string  false  "End date (YYYY-MM-DD)"
// @Success      200         {object}  response.SuccessResponse{data=entity.RevenueResponse}
// @Failure      400         {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/stats/revenue [get]
func (h *AnalyticsHandler) AdminGetRevenue(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	data, err := h.analyticsService.GetRevenue(c.Request.Context(), gameID, startDate, endDate)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, data)
}

// AdminGetEventStats godoc
// @Summary      [Admin] Event statistics
// @Description  Returns aggregated event counts and unique users per event name.
// @Tags         Admin - Analytics
// @Security     BearerAuth
// @Produce      json
// @Param        game_id     path      string  true   "Game ID"
// @Param        start_date  query     string  false  "Start date (YYYY-MM-DD)"
// @Param        end_date    query     string  false  "End date (YYYY-MM-DD)"
// @Success      200         {object}  response.SuccessResponse{data=entity.EventStatsResponse}
// @Failure      400         {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/stats/events [get]
func (h *AnalyticsHandler) AdminGetEventStats(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	data, err := h.analyticsService.GetEventStats(c.Request.Context(), gameID, startDate, endDate)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, data)
}
