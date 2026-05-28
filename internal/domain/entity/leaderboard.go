package entity

import (
	"time"

	"github.com/google/uuid"
)

type LeaderboardSortOrder string

const (
	LeaderboardSortDesc LeaderboardSortOrder = "desc"
	LeaderboardSortAsc  LeaderboardSortOrder = "asc"
)

type LeaderboardResetSchedule string

const (
	LeaderboardResetNone    LeaderboardResetSchedule = "none"
	LeaderboardResetDaily   LeaderboardResetSchedule = "daily"
	LeaderboardResetWeekly  LeaderboardResetSchedule = "weekly"
	LeaderboardResetMonthly LeaderboardResetSchedule = "monthly"
	LeaderboardResetSeason  LeaderboardResetSchedule = "season"
)

type LeaderboardStatus string

const (
	LeaderboardStatusActive   LeaderboardStatus = "active"
	LeaderboardStatusInactive LeaderboardStatus = "inactive"
	LeaderboardStatusArchived LeaderboardStatus = "archived"
)

// Leaderboard 는 리더보드 정의(메타데이터)이다. PostgreSQL에 저장.
type Leaderboard struct {
	ID            uuid.UUID                `json:"id"`
	GameID        uuid.UUID                `json:"game_id"`
	Name          string                   `json:"name"`
	DisplayName   string                   `json:"display_name"`
	SortOrder     LeaderboardSortOrder     `json:"sort_order"`
	ResetSchedule LeaderboardResetSchedule `json:"reset_schedule"`
	SeasonStart   *time.Time               `json:"season_start,omitempty"`
	SeasonEnd     *time.Time               `json:"season_end,omitempty"`
	MaxEntries    int                      `json:"max_entries"`
	Metadata      map[string]interface{}   `json:"metadata,omitempty"`
	Status        LeaderboardStatus        `json:"status"`
	CreatedAt     time.Time                `json:"created_at"`
	UpdatedAt     time.Time                `json:"updated_at"`
}

// LeaderboardEntry 는 Redis Sorted Set에서 조회한 랭킹 엔트리이다.
type LeaderboardEntry struct {
	UserID string  `json:"user_id"`
	Score  float64 `json:"score"`
	Rank   int64   `json:"rank"`
}

// --- Request DTOs ---

type CreateLeaderboardRequest struct {
	Name          string                 `json:"name" binding:"required"`
	DisplayName   string                 `json:"display_name" binding:"required"`
	SortOrder     string                 `json:"sort_order" binding:"required,oneof=desc asc"`
	ResetSchedule string                 `json:"reset_schedule" binding:"required,oneof=none daily weekly monthly season"`
	SeasonStart   *string                `json:"season_start"`
	SeasonEnd     *string                `json:"season_end"`
	MaxEntries    int                    `json:"max_entries"`
	Metadata      map[string]interface{} `json:"metadata"`
}

type UpdateLeaderboardRequest struct {
	DisplayName   *string                 `json:"display_name"`
	SortOrder     *string                 `json:"sort_order" binding:"omitempty,oneof=desc asc"`
	ResetSchedule *string                 `json:"reset_schedule" binding:"omitempty,oneof=none daily weekly monthly season"`
	SeasonStart   *string                 `json:"season_start"`
	SeasonEnd     *string                 `json:"season_end"`
	MaxEntries    *int                    `json:"max_entries"`
	Metadata      *map[string]interface{} `json:"metadata"`
	Status        *string                 `json:"status" binding:"omitempty,oneof=active inactive archived"`
}

type SubmitScoreRequest struct {
	Score float64 `json:"score" binding:"required"`
}

type SubmitScoreResponse struct {
	UserID string  `json:"user_id"`
	Score  float64 `json:"score"`
	Rank   int64   `json:"rank"`
}

type GetRankingsResponse struct {
	LeaderboardID string              `json:"leaderboard_id"`
	Entries       []*LeaderboardEntry `json:"entries"`
	Total         int64               `json:"total"`
}

type GetMyRankResponse struct {
	UserID string  `json:"user_id"`
	Score  float64 `json:"score"`
	Rank   int64   `json:"rank"`
}
