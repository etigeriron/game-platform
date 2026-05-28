package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// RemoteConfig holds the schema definition for the RemoteConfig entity.
type RemoteConfig struct {
	ent.Schema
}

// Fields of the RemoteConfig.
func (RemoteConfig) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("game_id", uuid.UUID{}),
		field.String("key").
			NotEmpty().
			Comment("설정 키 (예: max_level, event_banner_url)"),
		field.JSON("value", map[string]interface{}{}).
			Comment("설정 값 (JSON: string, number, boolean, object, array)"),
		field.String("value_type").
			Default("string").
			Comment("값 타입 힌트 (string, number, boolean, json)"),
		field.String("description").
			Default("").
			Comment("설정 설명"),
		field.Int("version").
			Default(1).
			Comment("설정 버전 (수정 시 증가)"),
		field.JSON("conditions", map[string]interface{}{}).
			Optional().
			Comment("조건부 배포 조건 (platform, user_segment 등)"),
		field.Enum("status").
			Values("active", "inactive", "deleted").
			Default("active"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the RemoteConfig.
func (RemoteConfig) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("game", Game.Type).
			Ref("remote_configs").
			Field("game_id").
			Unique().
			Required(),
	}
}

// Indexes of the RemoteConfig.
func (RemoteConfig) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("game_id", "key").
			Unique(),
		index.Fields("game_id", "status"),
	}
}
