package entity

import (
	"time"

	"github.com/google/uuid"
)

// BannerStatus 는 배너 상태이다.
type BannerStatus string

const (
	BannerStatusDraft    BannerStatus = "draft"
	BannerStatusActive   BannerStatus = "active"
	BannerStatusInactive BannerStatus = "inactive"
)

// BannerLinkType 은 배너 링크 타입이다.
type BannerLinkType string

const (
	BannerLinkInternal BannerLinkType = "internal"
	BannerLinkExternal BannerLinkType = "external"
	BannerLinkWebview  BannerLinkType = "webview"
)

// BannerPosition 은 배너 위치이다.
type BannerPosition string

const (
	BannerPositionMain   BannerPosition = "main"
	BannerPositionPopup  BannerPosition = "popup"
	BannerPositionBottom BannerPosition = "bottom"
)

// BannerPlatform 은 노출 플랫폼이다.
type BannerPlatform string

const (
	BannerPlatformAll     BannerPlatform = "all"
	BannerPlatformIOS     BannerPlatform = "ios"
	BannerPlatformAndroid BannerPlatform = "android"
)

// Banner 는 배너 도메인 엔티티이다.
type Banner struct {
	ID         uuid.UUID      `json:"id"`
	GameID     uuid.UUID      `json:"game_id"`
	Title      string         `json:"title"`
	ImageURL   string         `json:"image_url"`
	LinkURL    string         `json:"link_url,omitempty"`
	LinkType   BannerLinkType `json:"link_type"`
	Position   BannerPosition `json:"position"`
	Priority   int            `json:"priority"`
	IsRolling  bool           `json:"is_rolling"`
	Platform   BannerPlatform `json:"platform"`
	StartAt    time.Time      `json:"start_at"`
	EndAt      time.Time      `json:"end_at"`
	Status     BannerStatus   `json:"status"`
	ClickCount int64          `json:"click_count"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

// CreateBannerRequest 는 배너 생성 요청이다.
type CreateBannerRequest struct {
	Title     string `json:"title" binding:"required"`
	ImageURL  string `json:"image_url" binding:"required,url"`
	LinkURL   string `json:"link_url" binding:"omitempty,url"`
	LinkType  string `json:"link_type" binding:"omitempty,oneof=internal external webview"`
	Position  string `json:"position" binding:"omitempty,oneof=main popup bottom"`
	Priority  int    `json:"priority"`
	IsRolling bool   `json:"is_rolling"`
	Platform  string `json:"platform" binding:"omitempty,oneof=all ios android"`
	StartAt   string `json:"start_at" binding:"required"`
	EndAt     string `json:"end_at" binding:"required"`
}

// UpdateBannerRequest 는 배너 수정 요청이다.
type UpdateBannerRequest struct {
	Title     *string `json:"title"`
	ImageURL  *string `json:"image_url" binding:"omitempty,url"`
	LinkURL   *string `json:"link_url" binding:"omitempty"`
	LinkType  *string `json:"link_type" binding:"omitempty,oneof=internal external webview"`
	Position  *string `json:"position" binding:"omitempty,oneof=main popup bottom"`
	Priority  *int    `json:"priority"`
	IsRolling *bool   `json:"is_rolling"`
	Platform  *string `json:"platform" binding:"omitempty,oneof=all ios android"`
	StartAt   *string `json:"start_at"`
	EndAt     *string `json:"end_at"`
	Status    *string `json:"status" binding:"omitempty,oneof=draft active inactive"`
}
