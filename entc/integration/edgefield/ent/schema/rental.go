// Copyright 2019-2026 Facebook Inc.
// SPDX-License-Identifier: Apache-2.0

package schema

import (
	"time"

	"github.com/neko-sc/ent"
	"github.com/neko-sc/ent/schema/edge"
	"github.com/neko-sc/ent/schema/field"
	"github.com/neko-sc/ent/schema/index"
)

type Rental struct {
	ent.Schema
}

func (Rental) Fields() []ent.Field {
	return []ent.Field{
		field.Time("date").
			DefaultFunc(time.Now),
		field.Int("user_id").
			Immutable(),
		field.UUID("car_id").
			Immutable(),
	}
}

func (Rental) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("rentals").
			Field("user_id").
			Unique().
			Required().
			Immutable(),
		edge.From("car", Car.Type).
			Ref("rentals").
			Field("car_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (Rental) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("car_id", "user_id").
			Unique(),
	}
}
