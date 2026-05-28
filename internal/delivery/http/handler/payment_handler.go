package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	paymentapp "github.com/lagneid/game-platform/internal/application/payment"
	"github.com/lagneid/game-platform/internal/delivery/http/middleware"
	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

// PaymentHandler 는 상품/결제 관련 HTTP 핸들러이다.
type PaymentHandler struct {
	paymentService *paymentapp.Service
	logger         zerolog.Logger
}

// NewPaymentHandler 는 PaymentHandler를 생성한다.
func NewPaymentHandler(paymentService *paymentapp.Service, logger zerolog.Logger) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
		logger:         logger,
	}
}

// --- 클라이언트 API ---

// ListProducts godoc
// @Summary      상품 목록 조회
// @Description  활성화된 상품 목록을 조회한다.
// @Tags         Product
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Success      200      {object}  response.SuccessResponse{data=[]entity.Product}
// @Failure      400      {object}  response.ErrorResponse
// @Router       /v1/games/{game_id}/products [get]
func (h *PaymentHandler) ListProducts(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	products, err := h.paymentService.ListProducts(c.Request.Context(), gameID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, products)
}

// VerifyReceipt godoc
// @Summary      영수증 검증
// @Description  스토어 영수증을 검증하고 결제를 처리한다.
// @Tags         Payment
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string                       true  "게임 ID"
// @Param        body     body      entity.VerifyReceiptRequest  true  "영수증 검증 요청"
// @Success      200      {object}  response.SuccessResponse{data=entity.Payment}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      409      {object}  response.ErrorResponse
// @Router       /v1/games/{game_id}/payments/verify [post]
func (h *PaymentHandler) VerifyReceipt(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	userID, _ := uuid.Parse(c.GetString(middleware.AuthUserIDKey))

	var req entity.VerifyReceiptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	payment, err := h.paymentService.VerifyReceipt(c.Request.Context(), userID, gameID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, payment)
}

// PaymentHistory godoc
// @Summary      결제 이력 조회
// @Description  내 결제 이력을 조회한다.
// @Tags         Payment
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Success      200      {object}  response.SuccessResponse{data=[]entity.Payment}
// @Failure      400      {object}  response.ErrorResponse
// @Router       /v1/games/{game_id}/payments/history [get]
func (h *PaymentHandler) PaymentHistory(c *gin.Context) {
	gameID := middleware.GetGameID(c)
	userID, _ := uuid.Parse(c.GetString(middleware.AuthUserIDKey))

	payments, err := h.paymentService.PaymentHistory(c.Request.Context(), userID, gameID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, payments)
}

// --- 어드민 API ---

// AdminListProducts godoc
// @Summary      [어드민] 상품 목록 조회
// @Description  게임의 전체 상품 목록을 조회한다 (비활성 포함).
// @Tags         Admin - Product
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Success      200      {object}  response.SuccessResponse{data=[]entity.Product}
// @Router       /v1/admin/games/{game_id}/products [get]
func (h *PaymentHandler) AdminListProducts(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	products, err := h.paymentService.ListAllProducts(c.Request.Context(), gameID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, products)
}

// AdminCreateProduct godoc
// @Summary      [어드민] 상품 등록
// @Description  새 상품을 등록한다.
// @Tags         Admin - Product
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string                      true  "게임 ID"
// @Param        body     body      entity.CreateProductRequest true  "상품 등록 요청"
// @Success      201      {object}  response.SuccessResponse{data=entity.Product}
// @Failure      400      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/products [post]
func (h *PaymentHandler) AdminCreateProduct(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	var req entity.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	created, err := h.paymentService.CreateProduct(c.Request.Context(), gameID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, created)
}

// AdminUpdateProduct godoc
// @Summary      [어드민] 상품 수정
// @Description  상품 정보를 수정한다. 변경할 필드만 전송.
// @Tags         Admin - Product
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string                      true  "게임 ID"
// @Param        id       path      string                      true  "상품 ID"
// @Param        body     body      entity.UpdateProductRequest true  "상품 수정 요청"
// @Success      200      {object}  response.SuccessResponse{data=entity.Product}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/products/{id} [patch]
func (h *PaymentHandler) AdminUpdateProduct(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 상품 ID"))
		return
	}

	var req entity.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	updated, err := h.paymentService.UpdateProduct(c.Request.Context(), productID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, updated)
}

// AdminListPayments godoc
// @Summary      [어드민] 결제 이력 조회
// @Description  게임의 전체 결제 이력을 조회한다.
// @Tags         Admin - Payment
// @Security     BearerAuth
// @Produce      json
// @Param        game_id  path      string  true  "게임 ID"
// @Success      200      {object}  response.SuccessResponse{data=[]entity.Payment}
// @Router       /v1/admin/games/{game_id}/payments [get]
func (h *PaymentHandler) AdminListPayments(c *gin.Context) {
	gameID := middleware.GetGameID(c)

	payments, err := h.paymentService.ListPaymentsByGameID(c.Request.Context(), gameID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, payments)
}

// AdminRefund godoc
// @Summary      [어드민] 환불 처리
// @Description  완료된 결제를 환불 처리한다.
// @Tags         Admin - Payment
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        game_id  path      string               true  "게임 ID"
// @Param        id       path      string               true  "결제 ID"
// @Param        body     body      entity.RefundRequest true  "환불 요청"
// @Success      200      {object}  response.SuccessResponse{data=entity.Payment}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Router       /v1/admin/games/{game_id}/payments/{id}/refund [post]
func (h *PaymentHandler) AdminRefund(c *gin.Context) {
	paymentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("유효하지 않은 결제 ID"))
		return
	}

	var req entity.RefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrValidation("요청 바디 파싱 실패", err.Error()))
		return
	}

	refunded, err := h.paymentService.Refund(c.Request.Context(), paymentID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, refunded)
}
