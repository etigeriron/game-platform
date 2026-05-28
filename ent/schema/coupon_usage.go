package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// CouponUsage holds the schema definition for the CouponUsage entity.
type CouponUsage struct {
	ent.Schema
}

// Fields of the CouponUsage.
func (CouponUsage) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("coupon_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}),
		field.Time("used_at").
			Default(time.Now).
			Immutable(),
	}
}

// Edges of the CouponUsage.
func (CouponUsage) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("coupon", Coupon.Type).
			Ref("usages").
			Field("coupon_id").
			Unique().
			Required(),
		edge.From("user", User.Type).
			Ref("coupon_usages").
			Field("user_id").
			Unique().
			Required(),
	}
}

// Indexes of the CouponUsage.
func (CouponUsage) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("coupon_id", "user_id").
			Unique(),
		index.Fields("user_id"),
	}
}
