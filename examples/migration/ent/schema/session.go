package schema

import (
	"uuid"

	"github.com/neko-sc/ent"
	"github.com/neko-sc/ent/dialect/entsql"
	"github.com/neko-sc/ent/schema"
	"github.com/neko-sc/ent/schema/edge"
	"github.com/neko-sc/ent/schema/field"
	"github.com/neko-sc/ent/schema/index"
)

type Session struct {
	ent.Schema
}

func (Session) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id").
			DefaultFunc(uuid.New),
		field.Bool("active").
			Default(false),
		field.Time("issued_at"),
		field.Time("expires_at").
			Optional(),
		field.String("token").
			Optional(),
		field.JSON[map[string]any]("method").
			Optional(),
		field.UUID("device_id").
			Optional(),
	}
}

func (Session) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("device", SessionDevice.Type).
			Ref("sessions").
			Unique().
			Field("device_id"),
	}
}

func (Session) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("active", "expires_at"),
	}
}

func (Session) Annotations() []schema.Annotation {
	return []schema.Annotation{
		// Named check constraints are compared by name, so the definition need not be normalized.
		entsql.Checks(map[string]string{
			"token_length": "(LENGTH(`token`) = 64)",
		}),
	}
}

type SessionDevice struct {
	ent.Schema
}

func (SessionDevice) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id").
			DefaultFunc(uuid.New),
		field.String("ip_address").
			MaxLen(50),
		field.String("user_agent").
			MaxLen(512),
		field.String("location").
			MaxLen(512),
		field.Time("created_at"),
		field.Time("updated_at").
			Optional(),
	}
}

func (SessionDevice) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("sessions", Session.Type),
	}
}

func (SessionDevice) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("ip_address", "user_agent"),
		index.Fields("location", "updated_at"),
	}
}
