package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/internal/domain/repository"
)

// AuditLogMiddleware 는 어드민 API 호출을 자동으로 감사 로그에 기록하는 미들웨어이다.
// GET 요청은 조회이므로 기록하지 않는다. POST, PATCH, PUT, DELETE만 기록한다.
func AuditLogMiddleware(auditLogRepo repository.AuditLogRepository, logger zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// GET 요청은 조회이므로 감사 로그에 기록하지 않는다.
		if c.Request.Method == "GET" {
			c.Next()
			return
		}

		// 요청 처리 전 정보 수집
		method := c.Request.Method
		path := c.Request.URL.Path

		// 요청 처리
		c.Next()

		// 요청 처리 후 감사 로그 기록
		// AdminAuth 미들웨어가 먼저 실행되어 context에 admin 정보가 저장되어 있어야 한다.
		adminIDStr := c.GetString(AdminIDKey)
		if adminIDStr == "" {
			// 인증되지 않은 요청이면 기록하지 않는다
			return
		}

		adminID, err := uuid.Parse(adminIDStr)
		if err != nil {
			return
		}

		adminEmail := c.GetString(AdminEmailKey)
		adminName := c.GetString(AdminNameKey)
		statusCode := c.Writer.Status()

		action, resourceType, resourceID := parseAdminRoute(method, path)

		auditLog := &entity.AuditLog{
			AdminID:      adminID,
			AdminEmail:   adminEmail,
			AdminName:    adminName,
			Action:       action,
			ResourceType: resourceType,
			ResourceID:   resourceID,
			IPAddress:    c.ClientIP(),
			HttpMethod:   method,
			RequestPath:  path,
			StatusCode:   statusCode,
		}

		// 비동기로 감사 로그를 저장한다 (응답 지연 방지).
		// c.Request.Context()는 요청 완료 후 취소될 수 있으므로 background context를 사용한다.
		go func() {
			ctx := context.Background()
			if err := auditLogRepo.Create(ctx, auditLog); err != nil {
				logger.Error().
					Err(err).
					Str("action", action).
					Str("admin_email", adminEmail).
					Str("path", path).
					Msg("감사 로그 자동 기록 실패")
			}
		}()
	}
}

// parseAdminRoute 는 HTTP 메서드와 경로를 분석하여 action, resource_type, resource_id를 추출한다.
// 예:
//
//	POST   /v1/admin/games/:game_id/banners           -> create_banner, banner, ""
//	PATCH  /v1/admin/games/:game_id/banners/:id       -> update_banner, banner, ":id"
//	DELETE /v1/admin/games/:game_id/banners/:id       -> delete_banner, banner, ":id"
//	POST   /v1/admin/games/:game_id/push/send         -> send_push, push, ""
//	POST   /v1/admin/admins                            -> create_admin, admin, ""
//	POST   /v1/admin/games/:game_id/payments/:id/refund -> refund_payment, payment, ":id"
func parseAdminRoute(method, path string) (action, resourceType, resourceID string) {
	// /v1/admin/ 접두사 제거
	trimmed := strings.TrimPrefix(path, "/v1/admin/")

	// 경로 세그먼트 파싱
	segments := strings.Split(trimmed, "/")

	// HTTP 메서드를 action 접두사로 변환
	var actionPrefix string
	switch method {
	case "POST":
		actionPrefix = "create"
	case "PATCH", "PUT":
		actionPrefix = "update"
	case "DELETE":
		actionPrefix = "delete"
	default:
		actionPrefix = strings.ToLower(method)
	}

	// 기본값
	resourceType = "unknown"
	resourceID = ""

	if len(segments) == 0 {
		return actionPrefix + "_unknown", "unknown", ""
	}

	// games/:game_id 이후의 세그먼트를 분석
	if segments[0] == "games" && len(segments) >= 3 {
		// /games/:game_id/ 이후 세그먼트
		remaining := segments[2:]
		return parseResourceSegments(actionPrefix, remaining)
	}

	// /admins, /admins/:id, /audit-logs 등 직접 리소스
	resourceType = singularize(segments[0])
	if len(segments) >= 2 {
		resourceID = segments[1]
	}

	return actionPrefix + "_" + resourceType, resourceType, resourceID
}

// parseResourceSegments 는 게임 이후 경로 세그먼트에서 리소스 정보를 추출한다.
func parseResourceSegments(actionPrefix string, segments []string) (action, resourceType, resourceID string) {
	if len(segments) == 0 {
		return actionPrefix + "_unknown", "unknown", ""
	}

	// push/send, push/schedules, push/templates 등의 하위 리소스 처리
	switch {
	case len(segments) >= 2 && segments[0] == "push":
		// push/send -> send_push
		if segments[1] == "send" {
			return "send_push", "push", ""
		}
		// push/schedules, push/templates
		resourceType = singularize(segments[1])
		if len(segments) >= 3 {
			resourceID = segments[2]
		}
		return actionPrefix + "_push_" + resourceType, "push_" + resourceType, resourceID

	case len(segments) >= 2 && segments[0] == "stats":
		// stats/* 경로는 GET이므로 여기에 도달하지 않지만, 안전장치
		return "view_" + segments[1], "stats", ""

	case len(segments) >= 3 && segments[2] == "refund":
		// payments/:id/refund
		resourceType = singularize(segments[0])
		resourceID = segments[1]
		return "refund_" + resourceType, resourceType, resourceID

	case len(segments) >= 3 && segments[2] == "reset":
		// leaderboards/:id/reset
		resourceType = singularize(segments[0])
		resourceID = segments[1]
		return "reset_" + resourceType, resourceType, resourceID

	default:
		resourceType = singularize(segments[0])
		if len(segments) >= 2 {
			resourceID = segments[1]
		}
		return actionPrefix + "_" + resourceType, resourceType, resourceID
	}
}

// singularize 는 간단한 복수형 -> 단수형 변환을 수행한다.
func singularize(s string) string {
	// 하이픈을 언더스코어로 변환
	s = strings.ReplaceAll(s, "-", "_")

	mapping := map[string]string{
		"banners":      "banner",
		"events":       "event",
		"maintenances": "maintenance",
		"versions":     "version",
		"products":     "product",
		"payments":     "payment",
		"admins":       "admin",
		"games":        "game",
		"mails":        "mail",
		"coupons":      "coupon",
		"leaderboards": "leaderboard",
		"configs":      "config",
		"schedules":    "schedule",
		"templates":    "template",
		"audit_logs":   "audit_log",
	}

	if singular, ok := mapping[s]; ok {
		return singular
	}

	// 기본적으로 끝의 "s" 제거
	if strings.HasSuffix(s, "s") && len(s) > 1 {
		return s[:len(s)-1]
	}
	return s
}
