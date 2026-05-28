package entity

import (
	"time"

	"github.com/google/uuid"
)

type PushTargetType string

const (
	PushTargetAll      PushTargetType = "all"
	PushTargetSegment  PushTargetType = "segment"
	PushTargetUserList PushTargetType = "user_list"
	PushTargetTopic    PushTargetType = "topic"
)

type PushScheduleStatus string

const (
	PushScheduleStatusPending   PushScheduleStatus = "pending"
	PushScheduleStatusSending   PushScheduleStatus = "sending"
	PushScheduleStatusSent      PushScheduleStatus = "sent"
	PushScheduleStatusFailed    PushScheduleStatus = "failed"
	PushScheduleStatusCancelled PushScheduleStatus = "cancelled"
)

type PushToken struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	GameID    uuid.UUID `json:"game_id"`
	Platform  string    `json:"platform"`
	Token     string    `json:"token"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PushTemplate struct {
	ID        uuid.UUID              `json:"id"`
	GameID    uuid.UUID              `json:"game_id"`
	Name      string                 `json:"name"`
	Title     string                 `json:"title"`
	Body      string                 `json:"body"`
	Data      map[string]interface{} `json:"data,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

type PushSchedule struct {
	ID           uuid.UUID              `json:"id"`
	GameID       uuid.UUID              `json:"game_id"`
	TemplateID   *uuid.UUID             `json:"template_id,omitempty"`
	Title        string                 `json:"title"`
	Body         string                 `json:"body"`
	TargetType   PushTargetType         `json:"target_type"`
	TargetValue  map[string]interface{} `json:"target_value,omitempty"`
	ScheduledAt  time.Time              `json:"scheduled_at"`
	SentAt       *time.Time             `json:"sent_at,omitempty"`
	Status       PushScheduleStatus     `json:"status"`
	TotalCount   int64                  `json:"total_count"`
	SuccessCount int64                  `json:"success_count"`
	FailCount    int64                  `json:"fail_count"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

// --- Request DTOs ---

type RegisterPushTokenRequest struct {
	Platform string `json:"platform" binding:"required,oneof=ios android"`
	Token    string `json:"token" binding:"required"`
}

type CreatePushTemplateRequest struct {
	Name  string                 `json:"name" binding:"required"`
	Title string                 `json:"title" binding:"required"`
	Body  string                 `json:"body" binding:"required"`
	Data  map[string]interface{} `json:"data"`
}

type UpdatePushTemplateRequest struct {
	Name  *string                 `json:"name"`
	Title *string                 `json:"title"`
	Body  *string                 `json:"body"`
	Data  *map[string]interface{} `json:"data"`
}

type SendPushRequest struct {
	TargetType  string                 `json:"target_type" binding:"required,oneof=all segment user_list topic"`
	TargetValue map[string]interface{} `json:"target_value"`
	Title       string                 `json:"title" binding:"required"`
	Body        string                 `json:"body" binding:"required"`
	Data        map[string]interface{} `json:"data"`
}

type CreatePushScheduleRequest struct {
	TemplateID  *string                `json:"template_id"`
	Title       string                 `json:"title" binding:"required"`
	Body        string                 `json:"body" binding:"required"`
	TargetType  string                 `json:"target_type" binding:"required,oneof=all segment user_list topic"`
	TargetValue map[string]interface{} `json:"target_value"`
	ScheduledAt string                 `json:"scheduled_at" binding:"required"`
}
