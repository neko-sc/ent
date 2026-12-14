// Copyright 2019-2026 Facebook Inc.
// SPDX-License-Identifier: Apache-2.0

package schema

import (
	"database/sql/driver"
	"fmt"
	"uuid"

	"github.com/neko-sc/ent"
	"github.com/neko-sc/ent/dialect"
	"github.com/neko-sc/ent/schema/edge"
	"github.com/neko-sc/ent/schema/field"

	"github.com/neko-sc/atlas/sql/postgres"
)

type Doc struct {
	ent.Schema
}

func (Doc) Fields() []ent.Field {
	return []ent.Field{
		field.StringAs[DocID]("id").
			MaxLen(36).
			NotEmpty().
			Unique().
			Immutable().
			DefaultFunc(func() DocID {
				return DocID(uuid.New().String())
			}).
			SchemaType(map[string]string{
				dialect.Postgres: postgres.TypeUUID,
			}),
		field.String("text").
			Optional(),
	}
}

func (Doc) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("children", Doc.Type).
			From("parent").
			Unique(),
		edge.To("related", Doc.Type),
	}
}

type DocID string

func (s *DocID) Scan(value any) (err error) {
	switch v := value.(type) {
	case nil:
	case []byte:
		*s = DocID(v)
	case string:
		*s = DocID(v)
	default:
		err = fmt.Errorf("unexpected type %T", v)
	}
	return
}

func (s DocID) Value() (driver.Value, error) {
	return string(s), nil
}
