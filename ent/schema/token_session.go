package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

type TokenSession struct {
	ent.Schema
}

func (TokenSession) Fields() []ent.Field {
	return []ent.Field{
		field.String("session_id").Unique(),
		field.String("employee_id").
			Optional().
			Comment("Employee ID for identification and security"),
		field.Time("created_at").Default(time.Now),
		field.Time("expires_at"),
		field.String("user_agent").
			Optional().
			Comment("User agent string from the client browser/application"),
		field.String("ip_address").
			Optional().
			Comment("Client IP address"),
		field.String("device_type").
			Optional().
			Comment("Device type (mobile, desktop, tablet, etc.)"),
		field.String("platform").
			Optional().
			Comment("Operating system or platform"),
		field.Bool("is_active").
			Default(true).
			Comment("Whether the session is currently active"),
		field.Time("last_accessed_at").
			Optional().
			Comment("Last time the session was used"),
	}
}
