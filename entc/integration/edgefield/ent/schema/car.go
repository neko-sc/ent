// Copyright 2019-2026 Facebook Inc.
// SPDX-License-Identifier: Apache-2.0

package schema

import (
	"uuid"

	"github.com/neko-sc/ent"
	"github.com/neko-sc/ent/schema/edge"
	"github.com/neko-sc/ent/schema/field"
)

type Car struct {
	ent.Schema
}

func (Car) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id").
			DefaultFunc(uuid.New),
		field.String("number").
			Optional(),
	}
}

func (Car) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("rentals", Rental.Type),
	}
}
