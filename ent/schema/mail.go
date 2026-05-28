package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Mail holds the schema definition for the Mail entity.
type Mail struct {
	ent.Schema
}

// Fields of the Mail.
func (Mail) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("game_id", uuid.UUID{}),
		field.Enum("sender_type").
			Values("system", "admin").
			Default("admin").
			Comment("발송자 타입"),
		field.Enum("target_type").
			Values("all", "segment", "user").
			Default("user").
			Comment("발송 대상 타입"),
		field.JSON("target_value", map[string]interface{}{}).
			Optional().
			Comment("대상 상세 (user_ids 목록 등)"),
		field.String("title").
			NotEmpty(),
		field.Text("body").
			NotEmpty(),
		field.JSON("attachments", []map[string]interface{}{}).
			Optional().
			Comment("첨부 보상 [{type, item_id, amount}]"),
		field.Time("expires_at").
			Optional().
			Nillable().
			Comment("우편 만료 시각 (null=무제한)"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

// Edges of the Mail.
func (Mail) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("game", Game.Type).
			Ref("mails").
			Field("game_id").
			Unique().
			Required(),
		edge.To("receipts", MailReceipt.Type),
	}
}

// Indexes of the Mail.
func (Mail) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("game_id", "target_type", "created_at"),
		index.Fields("game_id", "created_at"),
	}
}
