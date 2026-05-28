package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Product holds the schema definition for the Product entity.
type Product struct {
	ent.Schema
}

// Fields of the Product.
func (Product) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("game_id", uuid.UUID{}),
		field.String("name").
			NotEmpty(),
		field.Text("description").
			Optional().
			Default(""),
		field.Enum("product_type").
			Values("consumable", "non_consumable", "subscription"),
		field.String("store_product_id").
			NotEmpty().
			Comment("스토어 상품 ID"),
		field.Float("price"),
		field.String("currency").
			Default("KRW"),
		field.JSON("rewards", map[string]interface{}{}).
			Optional().
			Comment("지급 아이템/통화 정보"),
		field.Bool("is_active").
			Default(true),
		field.Int("sort_order").
			Default(0),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Product.
func (Product) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("game", Game.Type).
			Ref("products").
			Field("game_id").
			Unique().
			Required(),
		edge.To("payments", Payment.Type),
	}
}

// Indexes of the Product.
func (Product) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("game_id", "is_active"),
		index.Fields("store_product_id"),
	}
}
