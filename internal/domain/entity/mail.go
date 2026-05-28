package entity

import (
	"time"

	"github.com/google/uuid"
)

type MailSenderType string

const (
	MailSenderSystem MailSenderType = "system"
	MailSenderAdmin  MailSenderType = "admin"
)

type MailTargetType string

const (
	MailTargetAll     MailTargetType = "all"
	MailTargetSegment MailTargetType = "segment"
	MailTargetUser    MailTargetType = "user"
)

type Mail struct {
	ID          uuid.UUID                `json:"id"`
	GameID      uuid.UUID                `json:"game_id"`
	SenderType  MailSenderType           `json:"sender_type"`
	TargetType  MailTargetType           `json:"target_type"`
	TargetValue map[string]interface{}   `json:"target_value,omitempty"`
	Title       string                   `json:"title"`
	Body        string                   `json:"body"`
	Attachments []map[string]interface{} `json:"attachments,omitempty"`
	ExpiresAt   *time.Time               `json:"expires_at,omitempty"`
	CreatedAt   time.Time                `json:"created_at"`
}

type MailReceipt struct {
	ID        uuid.UUID  `json:"id"`
	MailID    uuid.UUID  `json:"mail_id"`
	UserID    uuid.UUID  `json:"user_id"`
	ReadAt    *time.Time `json:"read_at,omitempty"`
	ClaimedAt *time.Time `json:"claimed_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// MailWithReceipt 는 클라이언트 수신함 조회 시 우편 + 수신 상태를 합친 구조체이다.
type MailWithReceipt struct {
	Mail
	ReadAt    *time.Time `json:"read_at,omitempty"`
	ClaimedAt *time.Time `json:"claimed_at,omitempty"`
}

// --- Request DTOs ---

type SendMailRequest struct {
	SenderType  string                   `json:"sender_type" binding:"omitempty,oneof=system admin"`
	TargetType  string                   `json:"target_type" binding:"required,oneof=all segment user"`
	TargetValue map[string]interface{}   `json:"target_value"`
	Title       string                   `json:"title" binding:"required"`
	Body        string                   `json:"body" binding:"required"`
	Attachments []map[string]interface{} `json:"attachments"`
	ExpiresAt   *string                  `json:"expires_at"`
}
