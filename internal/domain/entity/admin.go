package entity

import (
	"time"

	"github.com/google/uuid"
)

type AdminRole string

const (
	AdminRoleSuperAdmin AdminRole = "super_admin"
	AdminRoleAdmin      AdminRole = "admin"
	AdminRoleOperator   AdminRole = "operator"
	AdminRoleViewer     AdminRole = "viewer"
)

type AdminStatus string

const (
	AdminStatusActive   AdminStatus = "active"
	AdminStatusInactive AdminStatus = "inactive"
)

type Admin struct {
	ID           uuid.UUID   `json:"id"`
	Email        string      `json:"email"`
	PasswordHash string      `json:"-"`
	Name         string      `json:"name"`
	Role         AdminRole   `json:"role"`
	GameScopes   []uuid.UUID `json:"game_scopes,omitempty"`
	Status       AdminStatus `json:"status"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

type AuditLog struct {
	ID           uuid.UUID              `json:"id"`
	AdminID      uuid.UUID              `json:"admin_id"`
	AdminEmail   string                 `json:"admin_email"`
	AdminName    string                 `json:"admin_name"`
	Action       string                 `json:"action"`
	ResourceType string                 `json:"resource_type"`
	ResourceID   string                 `json:"resource_id,omitempty"`
	Details      map[string]interface{} `json:"details,omitempty"`
	IPAddress    string                 `json:"ip_address,omitempty"`
	HttpMethod   string                 `json:"http_method,omitempty"`
	RequestPath  string                 `json:"request_path,omitempty"`
	StatusCode   int                    `json:"status_code,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
}

// --- Request DTOs ---

type AdminLoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type CreateAdminRequest struct {
	Email      string      `json:"email" binding:"required,email"`
	Password   string      `json:"password" binding:"required,min=8"`
	Name       string      `json:"name" binding:"required"`
	Role       string      `json:"role" binding:"required,oneof=super_admin admin operator viewer"`
	GameScopes []uuid.UUID `json:"game_scopes"`
}

type UpdateAdminRequest struct {
	Name       *string      `json:"name"`
	Role       *string      `json:"role" binding:"omitempty,oneof=super_admin admin operator viewer"`
	GameScopes *[]uuid.UUID `json:"game_scopes"`
	Status     *string      `json:"status" binding:"omitempty,oneof=active inactive"`
	Password   *string      `json:"password" binding:"omitempty,min=8"`
}

type CreateGameRequest struct {
	Name        string                 `json:"name" binding:"required"`
	PackageName string                 `json:"package_name" binding:"required"`
	Settings    map[string]interface{} `json:"settings"`
}

type UpdateGameRequest struct {
	Name        *string                 `json:"name"`
	PackageName *string                 `json:"package_name"`
	Status      *string                 `json:"status" binding:"omitempty,oneof=active inactive maintenance"`
	Settings    *map[string]interface{} `json:"settings"`
}
