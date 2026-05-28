package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// UserGame holds the schema definition for the UserGame entity.
type UserGame struct {
	ent.Schema
}

// Fields of the UserGame.
func (UserGame) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("user_id", uuid.UUID{}),
		field.UUID("game_id", uuid.UUID{}),
		field.String("nickname").
			Optional().
			Default(""),
		field.Int("level").
			Default(1),
		field.JSON("data", map[string]interface{}{}).
			Optional().
			Comment("게임별 유저 데이터"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the UserGame.
func (UserGame) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("user_games").
			Field("user_id").
			Unique().
			Required(),
		edge.From("game", Game.Type).
			Ref("user_games").
			Field("game_id").
			Unique().
			Required(),
	}
}

// Indexes of the UserGame.
func (UserGame) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "game_id").
			Unique(),
		index.Fields("game_id", "created_at"), // 신규 유저 통계 쿼리 최적화
	}
}
