package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	bannerapp "github.com/lagneid/game-platform/internal/application/banner"
	"github.com/lagneid/game-platform/internal/delivery/http/middleware"
	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

// BannerHandler 는 배너 관련 HTTP 핸들러이다.
type BannerHandler struct {
	bannerService *bannerapp.Service
	logger        zerolog.Logger
}

// NewBannerHandler 는 BannerHandler를 생성한다.
func NewBannerHandler(bannerService *bannerapp.Service, logger zerolog.Logger) *BannerHandler {
	return &BannerHandler{
		bannerService: bannerService,
		logger:        logger,
	}
}

// --- 클라이언트 API ---

// ListActiveBanners godoc
// @Summary      활성 배너 목록 조회
// @Description  현재 활성화된 배너 목록을 조회한다. 플랫폼별 필터링 지원.
// @Tags         Banner
// @Security     BearerAuth
// @Produce      json
// @Param        game_id   path      string  true   "게임 ID"
// @Param        platform  query     string  false  "플랫폼 필터 (all, ios, android)"
// @Success      200       {object}  response.SuccessResponse{data=[]entity.Banner}
// @Failure      400       {object}  response.ErrorResponse
// @Router       /v1/games/{game_id}/banners [get]
func (h *BannerHandler) ListActiveBanners(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	platform := c.DefaultQuery("platform", "all")

	banners, err := h.bannerService.ListActiveBanners(c.Request.Context(), gameID, platform)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, banners)
}

// RecordClick godoc
// @Summary      배너 클릭 기록
// @Description  배너 클릭 수를 1 증가시킨다.
// @Tags         Banner
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path  string  true  "게임 ID"
// @Param        id       path  string  true  "배너 ID"
// @Success      204      "클릭 기록 성공"
// @Failure      400      {object}  response.ErrorResponse
// @Router       /v1/games/{game_id}/banners/{id}/click [post]
func (h *BannerHandler) RecordClick(c *gin.Context) {
	bannerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 배너 ID"))
		return
	}

	if err := h.bannerService.RecordClick(c.Request.Context(), bannerID); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

// --- 어드민 API ---

// AdminListBanners godoc
// @Summary      [어드민] 배너 목록 조회
// @Description  게임의 전체 배너 목록을 조회한다 (모든 상태 포함).
// @Tags         Admin - Banner
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Success      200      {object}  response.SuccessResponse{data=[]entity.Banner}
// @Router       /v1/admin/games/{game_id}/banners [get]
func (h *BannerHandler) AdminListBanners(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	banners, err := h.bannerService.ListByGameID(c.Request.Context(), gameID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, banners)
}

// AdminCreateBanner godoc
// @Summary      [어드민] 배너 생성
// @Description  새 배너를 생성한다.
// @Tags         Admin - Banner
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string                     true  "게임 ID"
// @Param        body     body      entity.CreateBannerRequest true  "배너 생성 요청"
// @Success      201      {object}  response.SuccessResponse{data=entity.Banner}
// @Failure      400      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/banners [post]
func (h *BannerHandler) AdminCreateBanner(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	var req entity.CreateBannerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	created, err := h.bannerService.Create(c.Request.Context(), gameID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, created)
}

// AdminGetBanner godoc
// @Summary      [어드민] 배너 상세 조회
// @Description  배너 상세 정보를 조회한다.
// @Tags         Admin - Banner
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Param        id       path      string  true  "배너 ID"
// @Success      200      {object}  response.SuccessResponse{data=entity.Banner}
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/banners/{id} [get]
func (h *BannerHandler) AdminGetBanner(c *gin.Context) {
	bannerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 배너 ID"))
		return
	}

	b, err := h.bannerService.GetByID(c.Request.Context(), bannerID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, b)
}

// AdminUpdateBanner godoc
// @Summary      [어드민] 배너 수정
// @Description  배너 정보를 수정한다. 변경할 필드만 전송.
// @Tags         Admin - Banner
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string                     true  "게임 ID"
// @Param        id       path      string                     true  "배너 ID"
// @Param        body     body      entity.UpdateBannerRequest true  "배너 수정 요청"
// @Success      200      {object}  response.SuccessResponse{data=entity.Banner}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/banners/{id} [patch]
func (h *BannerHandler) AdminUpdateBanner(c *gin.Context) {
	bannerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 배너 ID"))
		return
	}

	var req entity.UpdateBannerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	updated, err := h.bannerService.Update(c.Request.Context(), bannerID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, updated)
}

// AdminDeleteBanner godoc
// @Summary      [어드민] 배너 삭제
// @Description  배너를 삭제한다.
// @Tags         Admin - Banner
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path  string  true  "게임 ID"
// @Param        id       path  string  true  "배너 ID"
// @Success      204      "삭제 성공"
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/banners/{id} [delete]
func (h *BannerHandler) AdminDeleteBanner(c *gin.Context) {
	bannerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 배너 ID"))
		return
	}

	if err := h.bannerService.Delete(c.Request.Context(), bannerID); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}
