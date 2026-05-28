package entity

import (
	"time"

	"github.com/google/uuid"
)

type ProductType string

const (
	ProductTypeConsumable    ProductType = "consumable"
	ProductTypeNonConsumable ProductType = "non_consumable"
	ProductTypeSubscription  ProductType = "subscription"
)

type PaymentStore string

const (
	PaymentStoreApple  PaymentStore = "apple"
	PaymentStoreGoogle PaymentStore = "google"
	PaymentStoreStripe PaymentStore = "stripe"
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusCompleted PaymentStatus = "completed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
	PaymentStatusFailed    PaymentStatus = "failed"
)

type Product struct {
	ID             uuid.UUID              `json:"id"`
	GameID         uuid.UUID              `json:"game_id"`
	Name           string                 `json:"name"`
	Description    string                 `json:"description"`
	ProductType    ProductType            `json:"product_type"`
	StoreProductID string                 `json:"store_product_id"`
	Price          float64                `json:"price"`
	Currency       string                 `json:"currency"`
	Rewards        map[string]interface{} `json:"rewards,omitempty"`
	IsActive       bool                   `json:"is_active"`
	SortOrder      int                    `json:"sort_order"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

type Payment struct {
	ID            uuid.UUID     `json:"id"`
	UserID        uuid.UUID     `json:"user_id"`
	GameID        uuid.UUID     `json:"game_id"`
	ProductID     uuid.UUID     `json:"product_id"`
	Store         PaymentStore  `json:"store"`
	TransactionID string        `json:"transaction_id"`
	Receipt       string        `json:"receipt,omitempty"`
	Amount        float64       `json:"amount"`
	Currency      string        `json:"currency"`
	Status        PaymentStatus `json:"status"`
	RefundReason  *string       `json:"refund_reason,omitempty"`
	VerifiedAt    *time.Time    `json:"verified_at,omitempty"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

// --- Request DTOs ---

type CreateProductRequest struct {
	Name           string                 `json:"name" binding:"required"`
	Description    string                 `json:"description"`
	ProductType    string                 `json:"product_type" binding:"required,oneof=consumable non_consumable subscription"`
	StoreProductID string                 `json:"store_product_id" binding:"required"`
	Price          float64                `json:"price" binding:"required"`
	Currency       string                 `json:"currency" binding:"required"`
	Rewards        map[string]interface{} `json:"rewards"`
	SortOrder      int                    `json:"sort_order"`
}

type UpdateProductRequest struct {
	Name           *string                 `json:"name"`
	Description    *string                 `json:"description"`
	ProductType    *string                 `json:"product_type" binding:"omitempty,oneof=consumable non_consumable subscription"`
	StoreProductID *string                 `json:"store_product_id"`
	Price          *float64                `json:"price"`
	Currency       *string                 `json:"currency"`
	Rewards        *map[string]interface{} `json:"rewards"`
	IsActive       *bool                   `json:"is_active"`
	SortOrder      *int                    `json:"sort_order"`
}

type VerifyReceiptRequest struct {
	Store         string `json:"store" binding:"required,oneof=apple google"`
	ProductID     string `json:"product_id" binding:"required"`
	TransactionID string `json:"transaction_id" binding:"required"`
	Receipt       string `json:"receipt" binding:"required"`
}

type RefundRequest struct {
	Reason string `json:"reason" binding:"required"`
}
