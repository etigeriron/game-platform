package payment

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/internal/domain/repository"
	infrapayment "github.com/lagneid/game-platform/internal/infrastructure/payment"
	"github.com/lagneid/game-platform/pkg/apperror"
)

type Service struct {
	productRepo   repository.ProductRepository
	paymentRepo   repository.PaymentRepository
	appleVerifier infrapayment.ReceiptVerifier
	googleVerifier infrapayment.ReceiptVerifier
	logger        zerolog.Logger
}

func NewService(
	productRepo repository.ProductRepository,
	paymentRepo repository.PaymentRepository,
	appleVerifier infrapayment.ReceiptVerifier,
	googleVerifier infrapayment.ReceiptVerifier,
	logger zerolog.Logger,
) *Service {
	return &Service{
		productRepo:    productRepo,
		paymentRepo:    paymentRepo,
		appleVerifier:  appleVerifier,
		googleVerifier: googleVerifier,
		logger:         logger,
	}
}

// --- 상품 관리 (어드민) ---

func (s *Service) CreateProduct(ctx context.Context, gameID uuid.UUID, req *entity.CreateProductRequest) (*entity.Product, error) {
	p := &entity.Product{
		GameID:         gameID,
		Name:           req.Name,
		Description:    req.Description,
		ProductType:    entity.ProductType(req.ProductType),
		StoreProductID: req.StoreProductID,
		Price:          req.Price,
		Currency:       req.Currency,
		Rewards:        req.Rewards,
		SortOrder:      req.SortOrder,
	}

	created, err := s.productRepo.Create(ctx, p)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	s.logger.Info().Str("product_id", created.ID.String()).Msg("상품 생성")
	return created, nil
}

func (s *Service) UpdateProduct(ctx context.Context, id uuid.UUID, req *entity.UpdateProductRequest) (*entity.Product, error) {
	existing, err := s.productRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if existing == nil {
		return nil, apperror.ErrNotFound("PRODUCT")
	}

	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.ProductType != nil {
		existing.ProductType = entity.ProductType(*req.ProductType)
	}
	if req.StoreProductID != nil {
		existing.StoreProductID = *req.StoreProductID
	}
	if req.Price != nil {
		existing.Price = *req.Price
	}
	if req.Currency != nil {
		existing.Currency = *req.Currency
	}
	if req.Rewards != nil {
		existing.Rewards = *req.Rewards
	}
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}
	if req.SortOrder != nil {
		existing.SortOrder = *req.SortOrder
	}

	updated, err := s.productRepo.Update(ctx, existing)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return updated, nil
}

// ListProducts 는 활성 상품 목록을 조회한다 (클라이언트).
func (s *Service) ListProducts(ctx context.Context, gameID uuid.UUID) ([]*entity.Product, error) {
	products, err := s.productRepo.ListByGameID(ctx, gameID, true)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return products, nil
}

// ListAllProducts 는 전체 상품 목록을 조회한다 (어드민).
func (s *Service) ListAllProducts(ctx context.Context, gameID uuid.UUID) ([]*entity.Product, error) {
	products, err := s.productRepo.ListByGameID(ctx, gameID, false)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return products, nil
}

// --- 결제 검증 ---

// VerifyReceipt 는 영수증을 검증하고 결제를 기록한다.
func (s *Service) VerifyReceipt(ctx context.Context, userID, gameID uuid.UUID, req *entity.VerifyReceiptRequest) (*entity.Payment, error) {
	// 상품 확인
	productID, err := uuid.Parse(req.ProductID)
	if err != nil {
		return nil, apperror.ErrValidation("유효하지 않은 상품 ID", nil)
	}
	product, err := s.productRepo.FindByID(ctx, productID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if product == nil {
		return nil, apperror.ErrNotFound("PRODUCT")
	}

	// 중복 트랜잭션 체크
	existing, err := s.paymentRepo.FindByTransactionID(ctx, req.TransactionID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if existing != nil {
		return nil, apperror.ErrConflict("PAYMENT", "이미 처리된 트랜잭션입니다")
	}

	// 영수증 검증
	var verifier infrapayment.ReceiptVerifier
	switch entity.PaymentStore(req.Store) {
	case entity.PaymentStoreApple:
		verifier = s.appleVerifier
	case entity.PaymentStoreGoogle:
		verifier = s.googleVerifier
	default:
		return nil, apperror.ErrBadRequest("지원하지 않는 스토어입니다")
	}

	result, err := verifier.Verify(ctx, req.Receipt)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	now := time.Now()
	status := entity.PaymentStatusCompleted
	if !result.Valid {
		status = entity.PaymentStatusFailed
	}

	payment := &entity.Payment{
		UserID:        userID,
		GameID:        gameID,
		ProductID:     productID,
		Store:         entity.PaymentStore(req.Store),
		TransactionID: req.TransactionID,
		Receipt:       req.Receipt,
		Amount:        product.Price,
		Currency:      product.Currency,
		Status:        status,
		VerifiedAt:    &now,
	}

	created, err := s.paymentRepo.Create(ctx, payment)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	s.logger.Info().
		Str("payment_id", created.ID.String()).
		Str("store", req.Store).
		Str("status", string(status)).
		Msg("결제 검증 완료")

	return created, nil
}

// --- 결제 이력 ---

// PaymentHistory 는 유저의 결제 이력을 조회한다.
func (s *Service) PaymentHistory(ctx context.Context, userID, gameID uuid.UUID) ([]*entity.Payment, error) {
	payments, err := s.paymentRepo.ListByUserAndGame(ctx, userID, gameID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return payments, nil
}

// ListPaymentsByGameID 는 게임의 전체 결제 이력을 조회한다 (어드민).
func (s *Service) ListPaymentsByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Payment, error) {
	payments, err := s.paymentRepo.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return payments, nil
}

// --- 환불 ---

// Refund 는 결제를 환불 처리한다 (어드민).
func (s *Service) Refund(ctx context.Context, paymentID uuid.UUID, req *entity.RefundRequest) (*entity.Payment, error) {
	payment, err := s.paymentRepo.FindByID(ctx, paymentID)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if payment == nil {
		return nil, apperror.ErrNotFound("PAYMENT")
	}
	if payment.Status != entity.PaymentStatusCompleted {
		return nil, apperror.ErrBadRequest("완료된 결제만 환불할 수 있습니다")
	}

	payment.Status = entity.PaymentStatusRefunded
	payment.RefundReason = &req.Reason

	updated, err := s.paymentRepo.Update(ctx, payment)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	s.logger.Info().
		Str("payment_id", paymentID.String()).
		Str("reason", req.Reason).
		Msg("결제 환불 처리")

	return updated, nil
}
