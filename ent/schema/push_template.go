package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// PushTemplate holds the schema definition for the PushTemplate entity.
type PushTemplate struct {
	ent.Schema
}

// Fields of the PushTemplate.
func (PushTemplate) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("game_id", uuid.UUID{}),
		field.String("name").
			NotEmpty(),
		field.String("title").
			NotEmpty(),
		field.Text("body").
			NotEmpty(),
		field.JSON("data", map[string]interface{}{}).
			Optional().
			Comment("커스텀 데이터"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the PushTemplate.
func (PushTemplate) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("game", Game.Type).
			Ref("push_templates").
			Field("game_id").
			Unique().
			Required(),
		edge.To("push_schedules", PushSchedule.Type),
	}
}

// Indexes of the PushTemplate.
func (PushTemplate) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("game_id"),
	}
}
