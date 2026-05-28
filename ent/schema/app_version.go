package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// AppVersion holds the schema definition for the AppVersion entity.
type AppVersion struct {
	ent.Schema
}

// Fields of the AppVersion.
func (AppVersion) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("game_id", uuid.UUID{}),
		field.Enum("platform").
			Values("ios", "android"),
		field.String("version").
			NotEmpty().
			Comment("현재 최신 버전 (1.2.3)"),
		field.String("min_version").
			NotEmpty().
			Comment("강제 업데이트 최소 버전"),
		field.String("store_url").
			Optional().
			Default(""),
		field.Text("release_note").
			Optional().
			Default(""),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the AppVersion.
func (AppVersion) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("game", Game.Type).
			Ref("app_versions").
			Field("game_id").
			Unique().
			Required(),
	}
}

// Indexes of the AppVersion.
func (AppVersion) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("game_id", "platform").
			Unique(),
	}
}
