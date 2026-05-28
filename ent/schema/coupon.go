package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Coupon holds the schema definition for the Coupon entity.
type Coupon struct {
	ent.Schema
}

// Fields of the Coupon.
func (Coupon) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("game_id", uuid.UUID{}),
		field.String("code").
			NotEmpty().
			Comment("쿠폰 코드"),
		field.Enum("coupon_type").
			Values("single", "multi").
			Default("single").
			Comment("single=일회용(코드당 1회), multi=다회용(여러 유저 사용 가능)"),
		field.JSON("rewards", []map[string]interface{}{}).
			Comment("보상 정보 [{type, item_id, amount}]"),
		field.Int("max_uses").
			Default(1).
			Comment("최대 사용 횟수 (0=무제한)"),
		field.Int("current_uses").
			Default(0).
			Comment("현재 사용 횟수"),
		field.JSON("conditions", map[string]interface{}{}).
			Optional().
			Comment("사용 조건 (레벨, VIP 등)"),
		field.Time("start_at"),
		field.Time("end_at"),
		field.Enum("status").
			Values("active", "inactive", "expired", "deleted").
			Default("active"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Coupon.
func (Coupon) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("game", Game.Type).
			Ref("coupons").
			Field("game_id").
			Unique().
			Required(),
		edge.To("usages", CouponUsage.Type),
	}
}

// Indexes of the Coupon.
func (Coupon) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("game_id", "code").
			Unique(),
		index.Fields("game_id", "status"),
		index.Fields("code"),
	}
}
