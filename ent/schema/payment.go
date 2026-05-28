package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Payment holds the schema definition for the Payment entity.
type Payment struct {
	ent.Schema
}

// Fields of the Payment.
func (Payment) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("user_id", uuid.UUID{}),
		field.UUID("game_id", uuid.UUID{}),
		field.UUID("product_id", uuid.UUID{}),
		field.Enum("store").
			Values("apple", "google", "stripe"),
		field.String("transaction_id").
			NotEmpty().
			Comment("스토어 트랜잭션 ID"),
		field.Text("receipt").
			Optional().
			Default("").
			Comment("영수증 원본"),
		field.Float("amount"),
		field.String("currency").
			Default("KRW"),
		field.Enum("status").
			Values("pending", "completed", "refunded", "failed").
			Default("pending"),
		field.Text("refund_reason").
			Optional().
			Nillable(),
		field.Time("verified_at").
			Optional().
			Nillable(),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Payment.
func (Payment) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("payments").
			Field("user_id").
			Unique().
			Required(),
		edge.From("game", Game.Type).
			Ref("payments").
			Field("game_id").
			Unique().
			Required(),
		edge.From("product", Product.Type).
			Ref("payments").
			Field("product_id").
			Unique().
			Required(),
	}
}

// Indexes of the Payment.
func (Payment) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "game_id"),
		index.Fields("game_id", "status"),
		index.Fields("transaction_id").Unique(),
		index.Fields("game_id", "status", "created_at"), // 매출 통계 쿼리 최적화
	}
}
