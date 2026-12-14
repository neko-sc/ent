// Copyright 2019-2026 Facebook Inc.
// SPDX-License-Identifier: Apache-2.0

package schema

import (
	"uuid"

	"github.com/neko-sc/ent"
	"github.com/neko-sc/ent/schema/edge"
	"github.com/neko-sc/ent/schema/field"
)

type NoteID string

type Note struct {
	ent.Schema
}

func (Note) Fields() []ent.Field {
	return []ent.Field{
		field.StringAs[NoteID]("id").
			MaxLen(36).
			NotEmpty().
			Unique().
			Immutable().
			DefaultFunc(func() NoteID {
				return NoteID(uuid.New().String())
			}),
		field.String("text").
			Optional(),
	}
}

func (Note) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("children", Note.Type).
			From("parent").
			Unique(),
	}
}
