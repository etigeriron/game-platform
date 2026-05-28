package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// EventParticipation holds the schema definition for the EventParticipation entity.
type EventParticipation struct {
	ent.Schema
}

// Fields of the EventParticipation.
func (EventParticipation) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("event_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}),
		field.UUID("game_id", uuid.UUID{}),
		field.JSON("progress", map[string]interface{}{}).
			Optional().
			Comment("진행 상황"),
		field.Bool("rewarded").
			Default(false),
		field.Time("rewarded_at").
			Optional().
			Nillable(),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the EventParticipation.
func (EventParticipation) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("event", Event.Type).
			Ref("participations").
			Field("event_id").
			Unique().
			Required(),
		edge.From("user", User.Type).
			Ref("event_participations").
			Field("user_id").
			Unique().
			Required(),
	}
}

// Indexes of the EventParticipation.
func (EventParticipation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("event_id", "user_id").
			Unique(),
		index.Fields("user_id", "game_id"),
	}
}
