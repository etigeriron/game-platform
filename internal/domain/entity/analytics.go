package entity

import (
	"time"

	"github.com/google/uuid"
)

// AnalyticsEvent represents a single analytics event.
type AnalyticsEvent struct {
	ID         uuid.UUID              `json:"id"`
	GameID     uuid.UUID              `json:"game_id"`
	UserID     *uuid.UUID             `json:"user_id,omitempty"`
	EventName  string                 `json:"event_name"`
	Properties map[string]interface{} `json:"properties,omitempty"`
	SessionID  string                 `json:"session_id,omitempty"`
	Platform   string                 `json:"platform,omitempty"`
	AppVersion string                 `json:"app_version,omitempty"`
	CreatedAt  time.Time              `json:"created_at"`
}

// --- Request DTOs ---

// TrackEventRequest is a single event in a batch.
type TrackEventRequest struct {
	EventName  string                 `json:"event_name" binding:"required"`
	Properties map[string]interface{} `json:"properties"`
	SessionID  string                 `json:"session_id"`
	Platform   string                 `json:"platform" binding:"omitempty,oneof=ios android"`
	AppVersion string                 `json:"app_version"`
}

// TrackEventsRequest is a batch of events from a client.
type TrackEventsRequest struct {
	Events []TrackEventRequest `json:"events" binding:"required,min=1,max=100"`
}

// --- Response DTOs ---

// StatsOverview is the summary statistics for today.
type StatsOverview struct {
	GameID       string  `json:"game_id"`
	Date         string  `json:"date"`
	DAU          int64   `json:"dau"`
	MAU          int64   `json:"mau"`
	NewUsers     int64   `json:"new_users"`
	TotalRevenue float64 `json:"total_revenue"`
	PayingUsers  int64   `json:"paying_users"`
	ARPU         float64 `json:"arpu"`
	ARPPU        float64 `json:"arppu"`
}

// DailyStats is a single day's DAU/revenue data point for charts.
type DailyStats struct {
	Date    string  `json:"date"`
	DAU     int64   `json:"dau"`
	Revenue float64 `json:"revenue"`
}

// StatsOverviewResponse wraps overview with daily trend data.
type StatsOverviewResponse struct {
	Summary StatsOverview `json:"summary"`
	Daily   []DailyStats  `json:"daily"`
}

// RetentionCohort is retention data for a single cohort.
type RetentionCohort struct {
	CohortDate string  `json:"cohort_date"`
	CohortSize int64   `json:"cohort_size"`
	D1         float64 `json:"d1"`
	D3         float64 `json:"d3"`
	D7         float64 `json:"d7"`
	D14        float64 `json:"d14"`
	D30        float64 `json:"d30"`
}

// RetentionResponse wraps cohort retention data.
type RetentionResponse struct {
	Cohorts []RetentionCohort `json:"cohorts"`
}

// RevenueDaily is a single day's revenue breakdown.
type RevenueDaily struct {
	Date         string  `json:"date"`
	Revenue      float64 `json:"revenue"`
	Transactions int64   `json:"transactions"`
	PayingUsers  int64   `json:"paying_users"`
	ARPU         float64 `json:"arpu"`
	ARPPU        float64 `json:"arppu"`
}

// RevenueResponse wraps revenue data.
type RevenueResponse struct {
	Daily        []RevenueDaily `json:"daily"`
	TotalRevenue float64        `json:"total_revenue"`
	AvgARPU      float64        `json:"avg_arpu"`
	AvgARPPU     float64        `json:"avg_arppu"`
}

// EventStats shows aggregated event counts.
type EventStats struct {
	EventName   string `json:"event_name"`
	TotalCount  int64  `json:"total_count"`
	UniqueUsers int64  `json:"unique_users"`
}

// EventStatsResponse wraps event stats.
type EventStatsResponse struct {
	Events []EventStats `json:"events"`
}
