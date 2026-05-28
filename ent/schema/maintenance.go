package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Maintenance holds the schema definition for the Maintenance entity.
type Maintenance struct {
	ent.Schema
}

// Fields of the Maintenance.
func (Maintenance) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("game_id", uuid.UUID{}),
		field.JSON("title", map[string]string{}).
			Comment("다국어 제목: {\"ko\":\"...\", \"en\":\"...\"}"),
		field.JSON("message", map[string]string{}).
			Comment("다국어 메시지"),
		field.Time("start_at"),
		field.Time("end_at"),
		field.Bool("is_emergency").
			Default(false),
		field.JSON("whitelist_ips", []string{}).
			Optional().
			Comment("허용 IP 목록"),
		field.JSON("whitelist_users", []string{}).
			Optional().
			Comment("허용 유저 ID 목록"),
		field.Enum("status").
			Values("scheduled", "active", "ended").
			Default("scheduled"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Maintenance.
func (Maintenance) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("game", Game.Type).
			Ref("maintenances").
			Field("game_id").
			Unique().
			Required(),
	}
}

// Indexes of the Maintenance.
func (Maintenance) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("game_id", "status"),
	}
}
