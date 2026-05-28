package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Event holds the schema definition for the Event entity.
type Event struct {
	ent.Schema
}

// Fields of the Event.
func (Event) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("game_id", uuid.UUID{}),
		field.String("title").
			NotEmpty(),
		field.Text("description").
			Optional().
			Default(""),
		field.Enum("event_type").
			Values("attendance", "mission", "collect", "custom").
			Default("custom"),
		field.String("image_url").
			Optional().
			Default(""),
		field.JSON("rewards", map[string]interface{}{}).
			Optional().
			Comment("보상 정보"),
		field.JSON("conditions", map[string]interface{}{}).
			Optional().
			Comment("참여 조건"),
		field.Int("max_participants").
			Optional().
			Nillable().
			Comment("최대 참여자수 (null=무제한)"),
		field.Time("start_at"),
		field.Time("end_at"),
		field.Enum("status").
			Values("draft", "active", "ended", "inactive").
			Default("draft"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Event.
func (Event) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("game", Game.Type).
			Ref("events").
			Field("game_id").
			Unique().
			Required(),
		edge.To("participations", EventParticipation.Type),
	}
}

// Indexes of the Event.
func (Event) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("game_id", "status", "start_at", "end_at"),
	}
}
