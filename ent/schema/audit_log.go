package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// AuditLog holds the schema definition for the AuditLog entity.
type AuditLog struct {
	ent.Schema
}

// Fields of the AuditLog.
func (AuditLog) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("admin_id", uuid.UUID{}),
		field.String("admin_email").
			NotEmpty(),
		field.String("admin_name").
			Optional().
			Default("").
			Comment("관리자 이름"),
		field.String("action").
			NotEmpty().
			Comment("수행한 동작 (create_banner, update_event 등)"),
		field.String("resource_type").
			NotEmpty().
			Comment("대상 리소스 타입 (banner, event 등)"),
		field.String("resource_id").
			Optional().
			Default("").
			Comment("대상 리소스 ID"),
		field.JSON("details", map[string]interface{}{}).
			Optional().
			Comment("변경 상세 정보"),
		field.String("ip_address").
			Optional().
			Default(""),
		field.String("http_method").
			Optional().
			Default("").
			Comment("HTTP 메서드 (GET, POST, PATCH, DELETE)"),
		field.String("request_path").
			Optional().
			Default("").
			Comment("요청 경로"),
		field.Int("status_code").
			Optional().
			Default(0).
			Comment("HTTP 응답 상태 코드"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

// Edges of the AuditLog.
func (AuditLog) Edges() []ent.Edge {
	return nil
}

// Indexes of the AuditLog.
func (AuditLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("admin_id"),
		index.Fields("admin_email"),
		index.Fields("admin_name"),
		index.Fields("action"),
		index.Fields("resource_type", "resource_id"),
		index.Fields("created_at"),
	}
}
