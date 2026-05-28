package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	couponapp "github.com/lagneid/game-platform/internal/application/coupon"
	"github.com/lagneid/game-platform/internal/delivery/http/middleware"
	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

// CouponHandler 는 쿠폰 관련 HTTP 핸들러이다.
type CouponHandler struct {
	couponService *couponapp.Service
	logger        zerolog.Logger
}

func NewCouponHandler(couponService *couponapp.Service, logger zerolog.Logger) *CouponHandler {
	return &CouponHandler{couponService: couponService, logger: logger}
}

// --- 클라이언트 API ---

// RedeemCoupon godoc
// @Summary      쿠폰 사용
// @Description  쿠폰 코드를 입력하여 보상을 수령한다.
// @Tags         Coupon
// @Security     BearerAuth
// @Accept       json
// @Param        game_id  path      string                      true  "게임 ID"
// @Param        body     body      entity.RedeemCouponRequest  true  "쿠폰 사용 요청"
// @Success      200      {object}  response.SuccessResponse{data=entity.RedeemCouponResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      409      {object}  response.ErrorResponse
// @Router       /v1/games/{game_id}/coupons/redeem [post]
func (h *CouponHandler) RedeemCoupon(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	userID, _ := uuid.Parse(c.GetString(middleware.AuthUserIDKey))
	var req entity.RedeemCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}
	result, err := h.couponService.Redeem(c.Request.Context(), gameID, userID, req.Code)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, result)
}

// --- 어드민 API ---

// AdminListCoupons godoc
// @Summary      [어드민] 쿠폰 목록 조회
// @Tags         Admin - Coupon
// @Security     BearerAuth
// @Param        game_id  path      string  true  "게임 ID"
// @Success      200      {object}  response.SuccessResponse{data=[]entity.Coupon}
// @Router       /v1/admin/games/{game_id}/coupons [get]
func (h *CouponHandler) AdminListCoupons(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	coupons, err := h.couponService.ListByGameID(c.Request.Context(), gameID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, coupons)
}

// AdminCreateCoupon godoc
// @Summary      [어드민] 쿠폰 생성
// @Tags         Admin - Coupon
// @Security     BearerAuth
// @Accept       json
// @Param        game_id  path      string                       true  "게임 ID"
// @Param        body     body      entity.CreateCouponRequest   true  "쿠폰 생성 요청"
// @Success      201      {object}  response.SuccessResponse{data=entity.Coupon}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      409      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/coupons [post]
func (h *CouponHandler) AdminCreateCoupon(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	var req entity.CreateCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}
	coupon, err := h.couponService.Create(c.Request.Context(), gameID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, coupon)
}

// AdminGetCoupon godoc
// @Summary      [어드민] 쿠폰 상세 조회
// @Tags         Admin - Coupon
// @Security     BearerAuth
// @Param        game_id  path      string  true  "게임 ID"
// @Param        id       path      string  true  "쿠폰 ID"
// @Success      200      {object}  response.SuccessResponse{data=entity.Coupon}
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/coupons/{id} [get]
func (h *CouponHandler) AdminGetCoupon(c *gin.Context) {
	couponID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 쿠폰 ID"))
		return
	}
	coupon, err := h.couponService.GetByID(c.Request.Context(), couponID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, coupon)
}

// AdminUpdateCoupon godoc
// @Summary      [어드민] 쿠폰 수정
// @Tags         Admin - Coupon
// @Security     BearerAuth
// @Accept       json
// @Param        game_id  path      string                       true  "게임 ID"
// @Param        id       path      string                       true  "쿠폰 ID"
// @Param        body     body      entity.UpdateCouponRequest   true  "쿠폰 수정 요청"
// @Success      200      {object}  response.SuccessResponse{data=entity.Coupon}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/coupons/{id} [patch]
func (h *CouponHandler) AdminUpdateCoupon(c *gin.Context) {
	couponID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 쿠폰 ID"))
		return
	}
	var req entity.UpdateCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}
	coupon, err := h.couponService.Update(c.Request.Context(), couponID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, coupon)
}

// AdminDeleteCoupon godoc
// @Summary      [어드민] 쿠폰 삭제
// @Tags         Admin - Coupon
// @Security     BearerAuth
// @Param        game_id  path  string  true  "게임 ID"
// @Param        id       path  string  true  "쿠폰 ID"
// @Success      204      "삭제 성공"
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/coupons/{id} [delete]
func (h *CouponHandler) AdminDeleteCoupon(c *gin.Context) {
	couponID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 쿠폰 ID"))
		return
	}
	if err := h.couponService.Delete(c.Request.Context(), couponID); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}
