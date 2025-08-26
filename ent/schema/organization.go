package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/edge"
	"github.com/google/uuid"
)

type Organization struct {
	ent.Schema
}

func (Organization) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),

		field.String("name").
			NotEmpty(),

		field.String("domain").
			Unique().
			Optional(),

		field.String("industry").
			Optional(),

		field.Enum("size").
			Values("startup", "sme", "enterprise").
			Optional(),

		field.Enum("status").
			Values("active", "inactive", "suspended").
			Default("active"),

		field.Time("created_at").
			Default(time.Now),

		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

func (Organization) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("campaigns", Campaign.Type),
	}
}
