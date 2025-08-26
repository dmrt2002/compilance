package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/edge"
	"github.com/google/uuid"
)

type Campaign struct {
	ent.Schema
}

func (Campaign) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),

		field.UUID("organization_id", uuid.UUID{}).
			Optional(),

		field.String("name").
			NotEmpty(),

		field.Text("description").
			Optional(),

		field.String("brief").
			Optional(),

		field.JSON("deliverables", []string{}).
			Optional(),

		field.JSON("key_messages", []string{}).
			Optional(),

		field.Enum("status").
			Values("draft", "active", "paused", "completed").
			Default("draft"),

		field.Time("start_date").
			Optional(),

		field.Time("end_date").
			Optional(),

		field.Float("budget").
			Optional(),

		field.String("currency").
			Default("INR"),

		field.Time("created_at").
			Default(time.Now),

		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

func (Campaign) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("campaigns").
			Unique().
			Field("organization_id"),

		edge.To("influencers", Influencer.Type),
	}
}
