package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Leaderboard holds the schema definition for the Leaderboard entity.
type Leaderboard struct {
	ent.Schema
}

// Fields of the Leaderboard.
func (Leaderboard) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("game_id", uuid.UUID{}),
		field.String("name").
			NotEmpty().
			Comment("리더보드 이름 (예: weekly_score, monthly_rank)"),
		field.String("display_name").
			NotEmpty().
			Comment("표시 이름 (예: 주간 랭킹)"),
		field.Enum("sort_order").
			Values("desc", "asc").
			Default("desc").
			Comment("정렬 방향 (desc=높은 점수 우선, asc=낮은 점수 우선)"),
		field.Enum("reset_schedule").
			Values("none", "daily", "weekly", "monthly", "season").
			Default("none").
			Comment("리셋 주기"),
		field.Time("season_start").
			Optional().
			Nillable().
			Comment("시즌 시작일 (reset_schedule=season 일 때)"),
		field.Time("season_end").
			Optional().
			Nillable().
			Comment("시즌 종료일"),
		field.Int("max_entries").
			Default(0).
			Comment("최대 엔트리 수 (0=무제한)"),
		field.JSON("metadata", map[string]interface{}{}).
			Optional().
			Comment("추가 메타데이터 (보상 정보 등)"),
		field.Enum("status").
			Values("active", "inactive", "archived").
			Default("active"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Leaderboard.
func (Leaderboard) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("game", Game.Type).
			Ref("leaderboards").
			Field("game_id").
			Unique().
			Required(),
	}
}

// Indexes of the Leaderboard.
func (Leaderboard) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("game_id", "name").
			Unique(),
		index.Fields("game_id", "status"),
	}
}
