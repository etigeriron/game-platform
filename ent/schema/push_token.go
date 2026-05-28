package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// PushToken holds the schema definition for the PushToken entity.
type PushToken struct {
	ent.Schema
}

// Fields of the PushToken.
func (PushToken) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("user_id", uuid.UUID{}),
		field.UUID("game_id", uuid.UUID{}),
		field.Enum("platform").
			Values("ios", "android"),
		field.String("token").
			NotEmpty(),
		field.Bool("is_active").
			Default(true),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the PushToken.
func (PushToken) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("push_tokens").
			Field("user_id").
			Unique().
			Required(),
		edge.From("game", Game.Type).
			Ref("push_tokens").
			Field("game_id").
			Unique().
			Required(),
	}
}

// Indexes of the PushToken.
func (PushToken) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "game_id", "platform"),
		index.Fields("game_id", "is_active"),
		index.Fields("token").Unique(),
	}
}
