package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// AnalyticsEvent holds the schema definition for the AnalyticsEvent entity.
type AnalyticsEvent struct {
	ent.Schema
}

// Fields of the AnalyticsEvent.
func (AnalyticsEvent) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("game_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}).
			Optional().
			Nillable().
			Comment("nullable for guest/anonymous events"),
		field.String("event_name").
			NotEmpty().
			Comment("e.g. login, level_clear, purchase"),
		field.JSON("properties", map[string]interface{}{}).
			Optional().
			Comment("event-specific attributes"),
		field.String("session_id").
			Optional().
			Default(""),
		field.String("platform").
			Optional().
			Default("").
			Comment("ios or android"),
		field.String("app_version").
			Optional().
			Default(""),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

// Edges of the AnalyticsEvent.
func (AnalyticsEvent) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("game", Game.Type).
			Ref("analytics_events").
			Field("game_id").
			Unique().
			Required(),
	}
}

// Indexes of the AnalyticsEvent.
func (AnalyticsEvent) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("game_id", "event_name", "created_at"),
		index.Fields("game_id", "user_id", "created_at"),
		index.Fields("game_id", "created_at"),
	}
}
