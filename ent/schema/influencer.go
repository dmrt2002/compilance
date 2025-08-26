package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/edge"
	"github.com/google/uuid"
)

type Influencer struct {
	ent.Schema
}

func (Influencer) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),

		field.UUID("campaign_id", uuid.UUID{}).
			Optional(),

		field.String("name").
			NotEmpty(),

		field.String("email").
			Optional(),

		field.String("phone").
			Optional(),

		field.String("instagram_handle").
			Optional(),

		field.String("address").
			Optional(),

		field.String("city").
			Optional(),

		field.String("state").
			Optional(),

		field.String("pincode").
			Optional(),

		field.Enum("status").
			Values("invited", "onboarded", "product_sent", "content_draft_submitted", "content_approved", "content_live", "payment_ready", "payment_completed").
			Default("invited"),

		field.Float("payment_amount").
			Optional(),

		field.Enum("payment_status").
			Values("pending", "paid", "failed").
			Default("pending"),

		field.String("upi_id").
			Optional(),

		field.String("product_tracking_number").
			Optional(),

		field.String("content_draft_link").
			Optional(),

		field.String("live_post_link").
			Optional(),

		field.Int("likes_count").
			Optional(),

		field.Int("comments_count").
			Optional(),

		field.Time("product_sent_date").
			Optional(),

		field.Time("content_submitted_date").
			Optional(),

		field.Time("content_approved_date").
			Optional(),

		field.Time("content_live_date").
			Optional(),

		field.Time("payment_date").
			Optional(),

		field.Time("created_at").
			Default(time.Now),

		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

func (Influencer) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("campaign", Campaign.Type).
			Ref("influencers").
			Unique().
			Field("campaign_id"),
	}
}
