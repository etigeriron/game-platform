package entity

import (
	"time"

	"github.com/google/uuid"
)

// GameStatus 는 게임 상태이다.
type GameStatus string

const (
	GameStatusActive      GameStatus = "active"
	GameStatusInactive    GameStatus = "inactive"
	GameStatusMaintenance GameStatus = "maintenance"
)

// Game 은 게임 도메인 엔티티이다.
type Game struct {
	ID          uuid.UUID              `json:"id"`
	Name        string                 `json:"name"`
	PackageName string                 `json:"package_name"`
	APIKey      string                 `json:"api_key"`
	APISecret   string                 `json:"api_secret"`
	Status      GameStatus             `json:"status"`
	Settings    map[string]interface{} `json:"settings,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}
