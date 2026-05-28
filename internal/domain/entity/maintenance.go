package entity

import (
	"time"

	"github.com/google/uuid"
)

type MaintenanceStatus string

const (
	MaintenanceStatusScheduled MaintenanceStatus = "scheduled"
	MaintenanceStatusActive    MaintenanceStatus = "active"
	MaintenanceStatusEnded     MaintenanceStatus = "ended"
)

type Maintenance struct {
	ID             uuid.UUID         `json:"id"`
	GameID         uuid.UUID         `json:"game_id"`
	Title          map[string]string `json:"title"`
	Message        map[string]string `json:"message"`
	StartAt        time.Time         `json:"start_at"`
	EndAt          time.Time         `json:"end_at"`
	IsEmergency    bool              `json:"is_emergency"`
	WhitelistIPs   []string          `json:"whitelist_ips,omitempty"`
	WhitelistUsers []string          `json:"whitelist_users,omitempty"`
	Status         MaintenanceStatus `json:"status"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

type CreateMaintenanceRequest struct {
	Title          map[string]string `json:"title" binding:"required"`
	Message        map[string]string `json:"message" binding:"required"`
	StartAt        string            `json:"start_at" binding:"required"`
	EndAt          string            `json:"end_at" binding:"required"`
	IsEmergency    bool              `json:"is_emergency"`
	WhitelistIPs   []string          `json:"whitelist_ips"`
	WhitelistUsers []string          `json:"whitelist_users"`
}

type UpdateMaintenanceRequest struct {
	Title          *map[string]string `json:"title"`
	Message        *map[string]string `json:"message"`
	StartAt        *string            `json:"start_at"`
	EndAt          *string            `json:"end_at"`
	IsEmergency    *bool              `json:"is_emergency"`
	WhitelistIPs   *[]string          `json:"whitelist_ips"`
	WhitelistUsers *[]string          `json:"whitelist_users"`
	Status         *string            `json:"status" binding:"omitempty,oneof=scheduled active ended"`
}

type AppVersion struct {
	ID          uuid.UUID `json:"id"`
	GameID      uuid.UUID `json:"game_id"`
	Platform    string    `json:"platform"`
	Version     string    `json:"version"`
	MinVersion  string    `json:"min_version"`
	StoreURL    string    `json:"store_url,omitempty"`
	ReleaseNote string    `json:"release_note,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateAppVersionRequest struct {
	Platform    string `json:"platform" binding:"required,oneof=ios android"`
	Version     string `json:"version" binding:"required"`
	MinVersion  string `json:"min_version" binding:"required"`
	StoreURL    string `json:"store_url"`
	ReleaseNote string `json:"release_note"`
}

// GameInitResponse 는 게임 초기 데이터 통합 응답이다.
type GameInitResponse struct {
	Maintenance *Maintenance `json:"maintenance,omitempty"`
	Version     *AppVersion  `json:"version,omitempty"`
	Settings    interface{}  `json:"settings,omitempty"`
}
