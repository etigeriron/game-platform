package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Game holds the schema definition for the Game entity.
type Game struct {
	ent.Schema
}

// Fields of the Game.
func (Game) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.String("name").
			NotEmpty(),
		field.String("package_name").
			NotEmpty().
			Comment("번들 ID / 패키지명"),
		field.String("api_key").
			Unique().
			NotEmpty().
			Comment("API 인증용 키"),
		field.String("api_secret").
			NotEmpty().
			Comment("서버간 통신용 시크릿"),
		field.Enum("status").
			Values("active", "inactive", "maintenance").
			Default("active"),
		field.JSON("settings", map[string]interface{}{}).
			Optional().
			Comment("게임별 설정 (JSON)"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Game.
func (Game) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("user_games", UserGame.Type),
		edge.To("banners", Banner.Type),
		edge.To("events", Event.Type),
		edge.To("maintenances", Maintenance.Type),
		edge.To("app_versions", AppVersion.Type),
		edge.To("push_tokens", PushToken.Type),
		edge.To("push_templates", PushTemplate.Type),
		edge.To("push_schedules", PushSchedule.Type),
		edge.To("products", Product.Type),
		edge.To("payments", Payment.Type),
		edge.To("analytics_events", AnalyticsEvent.Type),
		edge.To("mails", Mail.Type),
		edge.To("coupons", Coupon.Type),
		edge.To("leaderboards", Leaderboard.Type),
		edge.To("remote_configs", RemoteConfig.Type),
	}
}

// Indexes of the Game.
func (Game) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("status"),
		index.Fields("package_name"),
	}
}
