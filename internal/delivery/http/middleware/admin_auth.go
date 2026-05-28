package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	adminapp "github.com/lagneid/game-platform/internal/application/admin"
	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

const (
	// AdminIDKey 는 gin.Context에 저장되는 관리자 ID 키이다.
	AdminIDKey = "admin_id"
	// AdminEmailKey 는 gin.Context에 저장되는 관리자 이메일 키이다.
	AdminEmailKey = "admin_email"
	// AdminRoleKey 는 gin.Context에 저장되는 관리자 역할 키이다.
	AdminRoleKey = "admin_role"
	// AdminNameKey 는 gin.Context에 저장되는 관리자 이름 키이다.
	AdminNameKey = "admin_name"
)

// AdminAuth 는 관리자 JWT 인증 미들웨어를 반환한다.
func AdminAuth(adminService *adminapp.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Abort(c, apperror.ErrUnauthorized())
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			response.Abort(c, apperror.ErrInvalidToken())
			return
		}

		claims, err := adminService.ValidateAdminToken(parts[1])
		if err != nil {
			response.Abort(c, apperror.ErrTokenExpired())
			return
		}

		c.Set(AdminIDKey, claims.AdminID)
		c.Set(AdminEmailKey, claims.Email)
		c.Set(AdminRoleKey, claims.Role)
		c.Set(AdminNameKey, claims.Name)
		c.Next()
	}
}

// RequireRole 은 특정 역할 이상의 권한을 요구하는 미들웨어이다.
// 역할 우선순위: super_admin > admin > operator > viewer
func RequireRole(minRole entity.AdminRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := entity.AdminRole(c.GetString(AdminRoleKey))
		if !hasMinRole(role, minRole) {
			response.Abort(c, apperror.ErrInsufficientPermission())
			return
		}
		c.Next()
	}
}

// RequireGameScope 는 관리자가 해당 게임에 대한 접근 권한이 있는지 확인하는 미들웨어이다.
// super_admin과 admin 역할은 모든 게임에 접근 가능하다.
func RequireGameScope(adminService *adminapp.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := entity.AdminRole(c.GetString(AdminRoleKey))
		// super_admin, admin은 모든 게임 접근 가능
		if role == entity.AdminRoleSuperAdmin || role == entity.AdminRoleAdmin {
			c.Next()
			return
		}

		// operator, viewer는 game_scopes 체크
		adminID, err := uuid.Parse(c.GetString(AdminIDKey))
		if err != nil {
			response.Abort(c, apperror.ErrUnauthorized())
			return
		}

		gameID := GetGameID(c)
		if gameID == uuid.Nil {
			response.Abort(c, apperror.ErrBadRequest("게임 ID가 필요합니다"))
			return
		}

		hasScope, err := adminService.HasGameScope(c.Request.Context(), adminID, gameID)
		if err != nil {
			response.Abort(c, apperror.ErrInternal(err))
			return
		}
		if !hasScope {
			response.Abort(c, apperror.ErrInsufficientPermission())
			return
		}

		c.Next()
	}
}

// GetAdminID 는 gin.Context에서 관리자 ID를 가져온다.
func GetAdminID(c *gin.Context) uuid.UUID {
	id, _ := uuid.Parse(c.GetString(AdminIDKey))
	return id
}

// GetAdminEmail 는 gin.Context에서 관리자 이메일을 가져온다.
func GetAdminEmail(c *gin.Context) string {
	return c.GetString(AdminEmailKey)
}

// GetAdminName 는 gin.Context에서 관리자 이름을 가져온다.
func GetAdminName(c *gin.Context) string {
	return c.GetString(AdminNameKey)
}

// hasMinRole 은 주어진 역할이 최소 역할 이상인지 확인한다.
func hasMinRole(role, minRole entity.AdminRole) bool {
	roleLevel := map[entity.AdminRole]int{
		entity.AdminRoleSuperAdmin: 4,
		entity.AdminRoleAdmin:      3,
		entity.AdminRoleOperator:   2,
		entity.AdminRoleViewer:     1,
	}
	return roleLevel[role] >= roleLevel[minRole]
}
