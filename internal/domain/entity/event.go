package entity

import (
	"time"

	"github.com/google/uuid"
)

type EventStatus string

const (
	EventStatusDraft    EventStatus = "draft"
	EventStatusActive   EventStatus = "active"
	EventStatusEnded    EventStatus = "ended"
	EventStatusInactive EventStatus = "inactive"
)

type EventType string

const (
	EventTypeAttendance EventType = "attendance"
	EventTypeMission    EventType = "mission"
	EventTypeCollect    EventType = "collect"
	EventTypeCustom     EventType = "custom"
)

type Event struct {
	ID              uuid.UUID              `json:"id"`
	GameID          uuid.UUID              `json:"game_id"`
	Title           string                 `json:"title"`
	Description     string                 `json:"description"`
	EventType       EventType              `json:"event_type"`
	ImageURL        string                 `json:"image_url,omitempty"`
	Rewards         map[string]interface{} `json:"rewards,omitempty"`
	Conditions      map[string]interface{} `json:"conditions,omitempty"`
	MaxParticipants *int                   `json:"max_participants,omitempty"`
	StartAt         time.Time              `json:"start_at"`
	EndAt           time.Time              `json:"end_at"`
	Status          EventStatus            `json:"status"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
}

type EventParticipation struct {
	ID         uuid.UUID              `json:"id"`
	EventID    uuid.UUID              `json:"event_id"`
	UserID     uuid.UUID              `json:"user_id"`
	GameID     uuid.UUID              `json:"game_id"`
	Progress   map[string]interface{} `json:"progress,omitempty"`
	Rewarded   bool                   `json:"rewarded"`
	RewardedAt *time.Time             `json:"rewarded_at,omitempty"`
	CreatedAt  time.Time              `json:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at"`
}

type CreateEventRequest struct {
	Title           string                 `json:"title" binding:"required"`
	Description     string                 `json:"description"`
	EventType       string                 `json:"event_type" binding:"omitempty,oneof=attendance mission collect custom"`
	ImageURL        string                 `json:"image_url"`
	Rewards         map[string]interface{} `json:"rewards"`
	Conditions      map[string]interface{} `json:"conditions"`
	MaxParticipants *int                   `json:"max_participants"`
	StartAt         string                 `json:"start_at" binding:"required"`
	EndAt           string                 `json:"end_at" binding:"required"`
}

type UpdateEventRequest struct {
	Title           *string                 `json:"title"`
	Description     *string                 `json:"description"`
	EventType       *string                 `json:"event_type" binding:"omitempty,oneof=attendance mission collect custom"`
	ImageURL        *string                 `json:"image_url"`
	Rewards         *map[string]interface{} `json:"rewards"`
	Conditions      *map[string]interface{} `json:"conditions"`
	MaxParticipants *int                    `json:"max_participants"`
	StartAt         *string                 `json:"start_at"`
	EndAt           *string                 `json:"end_at"`
	Status          *string                 `json:"status" binding:"omitempty,oneof=draft active ended inactive"`
}
