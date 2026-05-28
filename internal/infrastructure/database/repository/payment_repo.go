package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/lagneid/game-platform/ent"
	entpayment "github.com/lagneid/game-platform/ent/payment"
	entproduct "github.com/lagneid/game-platform/ent/product"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// --- ProductRepo ---

type ProductRepo struct {
	client *ent.Client
}

func NewProductRepo(client *ent.Client) *ProductRepo {
	return &ProductRepo{client: client}
}

func (r *ProductRepo) Create(ctx context.Context, p *entity.Product) (*entity.Product, error) {
	create := r.client.Product.Create().
		SetGameID(p.GameID).
		SetName(p.Name).
		SetDescription(p.Description).
		SetProductType(entproduct.ProductType(string(p.ProductType))).
		SetStoreProductID(p.StoreProductID).
		SetPrice(p.Price).
		SetCurrency(p.Currency).
		SetIsActive(true).
		SetSortOrder(p.SortOrder)
	if p.Rewards != nil {
		create.SetRewards(p.Rewards)
	}
	created, err := create.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("상품 생성 실패: %w", err)
	}
	return toEntityProduct(created), nil
}

func (r *ProductRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Product, error) {
	p, err := r.client.Product.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("상품 조회 실패: %w", err)
	}
	return toEntityProduct(p), nil
}

func (r *ProductRepo) Update(ctx context.Context, p *entity.Product) (*entity.Product, error) {
	update := r.client.Product.UpdateOneID(p.ID).
		SetName(p.Name).
		SetDescription(p.Description).
		SetProductType(entproduct.ProductType(string(p.ProductType))).
		SetStoreProductID(p.StoreProductID).
		SetPrice(p.Price).
		SetCurrency(p.Currency).
		SetIsActive(p.IsActive).
		SetSortOrder(p.SortOrder)
	if p.Rewards != nil {
		update.SetRewards(p.Rewards)
	} else {
		update.ClearRewards()
	}
	updated, err := update.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("상품 수정 실패: %w", err)
	}
	return toEntityProduct(updated), nil
}

func (r *ProductRepo) ListByGameID(ctx context.Context, gameID uuid.UUID, activeOnly bool) ([]*entity.Product, error) {
	query := r.client.Product.Query().
		Where(entproduct.GameIDEQ(gameID))
	if activeOnly {
		query.Where(entproduct.IsActiveEQ(true))
	}
	products, err := query.
		Order(ent.Asc(entproduct.FieldSortOrder)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("상품 목록 조회 실패: %w", err)
	}
	result := make([]*entity.Product, len(products))
	for i, p := range products {
		result[i] = toEntityProduct(p)
	}
	return result, nil
}

func toEntityProduct(p *ent.Product) *entity.Product {
	return &entity.Product{
		ID:             p.ID,
		GameID:         p.GameID,
		Name:           p.Name,
		Description:    p.Description,
		ProductType:    entity.ProductType(string(p.ProductType)),
		StoreProductID: p.StoreProductID,
		Price:          p.Price,
		Currency:       p.Currency,
		Rewards:        p.Rewards,
		IsActive:       p.IsActive,
		SortOrder:      p.SortOrder,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
}

// --- PaymentRepo ---

type PaymentRepo struct {
	client *ent.Client
}

func NewPaymentRepo(client *ent.Client) *PaymentRepo {
	return &PaymentRepo{client: client}
}

func (r *PaymentRepo) Create(ctx context.Context, p *entity.Payment) (*entity.Payment, error) {
	create := r.client.Payment.Create().
		SetUserID(p.UserID).
		SetGameID(p.GameID).
		SetProductID(p.ProductID).
		SetStore(entpayment.Store(string(p.Store))).
		SetTransactionID(p.TransactionID).
		SetReceipt(p.Receipt).
		SetAmount(p.Amount).
		SetCurrency(p.Currency).
		SetStatus(entpayment.Status(string(p.Status)))
	created, err := create.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("결제 생성 실패: %w", err)
	}
	return toEntityPayment(created), nil
}

func (r *PaymentRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Payment, error) {
	p, err := r.client.Payment.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("결제 조회 실패: %w", err)
	}
	return toEntityPayment(p), nil
}

func (r *PaymentRepo) FindByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error) {
	p, err := r.client.Payment.Query().
		Where(entpayment.TransactionIDEQ(transactionID)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("결제 조회 실패: %w", err)
	}
	return toEntityPayment(p), nil
}

func (r *PaymentRepo) Update(ctx context.Context, p *entity.Payment) (*entity.Payment, error) {
	update := r.client.Payment.UpdateOneID(p.ID).
		SetStatus(entpayment.Status(string(p.Status)))
	if p.RefundReason != nil {
		update.SetRefundReason(*p.RefundReason)
	}
	if p.VerifiedAt != nil {
		update.SetVerifiedAt(*p.VerifiedAt)
	}
	updated, err := update.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("결제 수정 실패: %w", err)
	}
	return toEntityPayment(updated), nil
}

func (r *PaymentRepo) ListByUserAndGame(ctx context.Context, userID, gameID uuid.UUID) ([]*entity.Payment, error) {
	payments, err := r.client.Payment.Query().
		Where(
			entpayment.UserIDEQ(userID),
			entpayment.GameIDEQ(gameID),
		).
		Order(ent.Desc(entpayment.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("결제 이력 조회 실패: %w", err)
	}
	return toEntityPayments(payments), nil
}

func (r *PaymentRepo) ListByGameID(ctx context.Context, gameID uuid.UUID) ([]*entity.Payment, error) {
	payments, err := r.client.Payment.Query().
		Where(entpayment.GameIDEQ(gameID)).
		Order(ent.Desc(entpayment.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("결제 목록 조회 실패: %w", err)
	}
	return toEntityPayments(payments), nil
}

func toEntityPayment(p *ent.Payment) *entity.Payment {
	return &entity.Payment{
		ID:            p.ID,
		UserID:        p.UserID,
		GameID:        p.GameID,
		ProductID:     p.ProductID,
		Store:         entity.PaymentStore(string(p.Store)),
		TransactionID: p.TransactionID,
		Receipt:       p.Receipt,
		Amount:        p.Amount,
		Currency:      p.Currency,
		Status:        entity.PaymentStatus(string(p.Status)),
		RefundReason:  p.RefundReason,
		VerifiedAt:    p.VerifiedAt,
		CreatedAt:     p.CreatedAt,
		UpdatedAt:     p.UpdatedAt,
	}
}

func toEntityPayments(payments []*ent.Payment) []*entity.Payment {
	result := make([]*entity.Payment, len(payments))
	for i, p := range payments {
		result[i] = toEntityPayment(p)
	}
	return result
}
