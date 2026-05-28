package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// MailReceipt holds the schema definition for the MailReceipt entity.
type MailReceipt struct {
	ent.Schema
}

// Fields of the MailReceipt.
func (MailReceipt) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("mail_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}),
		field.Time("read_at").
			Optional().
			Nillable().
			Comment("열람 시각"),
		field.Time("claimed_at").
			Optional().
			Nillable().
			Comment("보상 수령 시각"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

// Edges of the MailReceipt.
func (MailReceipt) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("mail", Mail.Type).
			Ref("receipts").
			Field("mail_id").
			Unique().
			Required(),
		edge.From("user", User.Type).
			Ref("mail_receipts").
			Field("user_id").
			Unique().
			Required(),
	}
}

// Indexes of the MailReceipt.
func (MailReceipt) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("mail_id", "user_id").
			Unique(),
		index.Fields("user_id", "claimed_at"),
	}
}
