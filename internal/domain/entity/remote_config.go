package entity

import (
	"time"

	"github.com/google/uuid"
)

type RemoteConfigStatus string

const (
	RemoteConfigStatusActive   RemoteConfigStatus = "active"
	RemoteConfigStatusInactive RemoteConfigStatus = "inactive"
	RemoteConfigStatusDeleted  RemoteConfigStatus = "deleted"
)

// RemoteConfig 는 원격 설정 항목이다.
type RemoteConfig struct {
	ID          uuid.UUID              `json:"id"`
	GameID      uuid.UUID              `json:"game_id"`
	Key         string                 `json:"key"`
	Value       interface{}            `json:"value"`
	ValueType   string                 `json:"value_type"`
	Description string                 `json:"description"`
	Version     int                    `json:"version"`
	Conditions  map[string]interface{} `json:"conditions,omitempty"`
	Status      RemoteConfigStatus     `json:"status"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// RemoteConfigEntry 는 클라이언트에 내려줄 단순화된 설정 항목이다.
type RemoteConfigEntry struct {
	Key       string      `json:"key"`
	Value     interface{} `json:"value"`
	ValueType string      `json:"value_type"`
}

// --- Request DTOs ---

type CreateRemoteConfigRequest struct {
	Key         string                 `json:"key" binding:"required"`
	Value       interface{}            `json:"value" binding:"required"`
	ValueType   string                 `json:"value_type" binding:"required,oneof=string number boolean json"`
	Description string                 `json:"description"`
	Conditions  map[string]interface{} `json:"conditions"`
}

type UpdateRemoteConfigRequest struct {
	Value       interface{}             `json:"value"`
	ValueType   *string                 `json:"value_type" binding:"omitempty,oneof=string number boolean json"`
	Description *string                 `json:"description"`
	Conditions  *map[string]interface{} `json:"conditions"`
	Status      *string                 `json:"status" binding:"omitempty,oneof=active inactive"`
}

type RollbackRemoteConfigRequest struct {
	Version int `json:"version" binding:"required,min=1"`
}

// ClientConfigResponse 는 클라이언트에 내려줄 설정 응답이다.
type ClientConfigResponse struct {
	Configs []RemoteConfigEntry `json:"configs"`
	Version string              `json:"version"`
}
