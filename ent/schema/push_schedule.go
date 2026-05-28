package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// PushSchedule holds the schema definition for the PushSchedule entity.
type PushSchedule struct {
	ent.Schema
}

// Fields of the PushSchedule.
func (PushSchedule) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("game_id", uuid.UUID{}),
		field.UUID("template_id", uuid.UUID{}).
			Optional().
			Nillable(),
		field.String("title").
			NotEmpty(),
		field.Text("body").
			NotEmpty(),
		field.Enum("target_type").
			Values("all", "segment", "user_list", "topic"),
		field.JSON("target_value", map[string]interface{}{}).
			Optional().
			Comment("대상 정보"),
		field.Time("scheduled_at"),
		field.Time("sent_at").
			Optional().
			Nillable(),
		field.Enum("status").
			Values("pending", "sending", "sent", "failed", "cancelled").
			Default("pending"),
		field.Int64("total_count").
			Default(0),
		field.Int64("success_count").
			Default(0),
		field.Int64("fail_count").
			Default(0),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the PushSchedule.
func (PushSchedule) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("game", Game.Type).
			Ref("push_schedules").
			Field("game_id").
			Unique().
			Required(),
		edge.From("template", PushTemplate.Type).
			Ref("push_schedules").
			Field("template_id").
			Unique(),
	}
}

// Indexes of the PushSchedule.
func (PushSchedule) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("game_id", "status"),
		index.Fields("status", "scheduled_at"),
	}
}
