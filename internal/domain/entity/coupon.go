package entity

import (
	"time"

	"github.com/google/uuid"
)

type CouponType string

const (
	CouponTypeSingle CouponType = "single"
	CouponTypeMulti  CouponType = "multi"
)

type CouponStatus string

const (
	CouponStatusActive   CouponStatus = "active"
	CouponStatusInactive CouponStatus = "inactive"
	CouponStatusExpired  CouponStatus = "expired"
	CouponStatusDeleted  CouponStatus = "deleted"
)

type Coupon struct {
	ID          uuid.UUID                `json:"id"`
	GameID      uuid.UUID                `json:"game_id"`
	Code        string                   `json:"code"`
	CouponType  CouponType               `json:"coupon_type"`
	Rewards     []map[string]interface{} `json:"rewards"`
	MaxUses     int                      `json:"max_uses"`
	CurrentUses int                      `json:"current_uses"`
	Conditions  map[string]interface{}   `json:"conditions,omitempty"`
	StartAt     time.Time                `json:"start_at"`
	EndAt       time.Time                `json:"end_at"`
	Status      CouponStatus             `json:"status"`
	CreatedAt   time.Time                `json:"created_at"`
	UpdatedAt   time.Time                `json:"updated_at"`
}

type CouponUsage struct {
	ID       uuid.UUID `json:"id"`
	CouponID uuid.UUID `json:"coupon_id"`
	UserID   uuid.UUID `json:"user_id"`
	UsedAt   time.Time `json:"used_at"`
}

// --- Request DTOs ---

type CreateCouponRequest struct {
	Code       string                   `json:"code" binding:"required"`
	CouponType string                   `json:"coupon_type" binding:"required,oneof=single multi"`
	Rewards    []map[string]interface{} `json:"rewards" binding:"required"`
	MaxUses    int                      `json:"max_uses"`
	Conditions map[string]interface{}   `json:"conditions"`
	StartAt    string                   `json:"start_at" binding:"required"`
	EndAt      string                   `json:"end_at" binding:"required"`
}

type UpdateCouponRequest struct {
	Rewards    *[]map[string]interface{} `json:"rewards"`
	MaxUses    *int                      `json:"max_uses"`
	Conditions *map[string]interface{}   `json:"conditions"`
	StartAt    *string                   `json:"start_at"`
	EndAt      *string                   `json:"end_at"`
	Status     *string                   `json:"status" binding:"omitempty,oneof=active inactive expired"`
}

type RedeemCouponRequest struct {
	Code string `json:"code" binding:"required"`
}

// RedeemCouponResponse 는 쿠폰 사용 결과이다.
type RedeemCouponResponse struct {
	CouponID uuid.UUID                `json:"coupon_id"`
	Code     string                   `json:"code"`
	Rewards  []map[string]interface{} `json:"rewards"`
}
