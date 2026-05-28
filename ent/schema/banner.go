package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Banner holds the schema definition for the Banner entity.
type Banner struct {
	ent.Schema
}

// Fields of the Banner.
func (Banner) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("game_id", uuid.UUID{}),
		field.String("title").
			NotEmpty(),
		field.String("image_url").
			NotEmpty(),
		field.String("link_url").
			Optional().
			Default(""),
		field.Enum("link_type").
			Values("internal", "external", "webview").
			Default("external"),
		field.Enum("position").
			Values("main", "popup", "bottom").
			Default("main"),
		field.Int("priority").
			Default(0).
			Comment("정렬 순서 (높을수록 우선)"),
		field.Bool("is_rolling").
			Default(false),
		field.Enum("platform").
			Values("all", "ios", "android").
			Default("all"),
		field.Time("start_at"),
		field.Time("end_at"),
		field.Enum("status").
			Values("draft", "active", "inactive").
			Default("draft"),
		field.Int64("click_count").
			Default(0),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Banner.
func (Banner) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("game", Game.Type).
			Ref("banners").
			Field("game_id").
			Unique().
			Required(),
	}
}

// Indexes of the Banner.
func (Banner) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("game_id", "status", "start_at", "end_at"),
		index.Fields("game_id", "position"),
	}
}
