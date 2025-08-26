package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type User struct {
	ent.Schema
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),

		field.String("name").
			NotEmpty(),

		field.String("email").
			Unique().
			NotEmpty(),

		field.String("password").
			NotEmpty().
			Sensitive(),

		field.Enum("role").
			Values("user", "admin", "campaign_manager", "brand_manager").
			Default("user"),

		field.Enum("status").
			Values("active", "inactive").
			Default("active"),

		field.Time("created_at").
			Default(time.Now),

		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}
