// Copyright 2019-2026 Facebook Inc.
// SPDX-License-Identifier: Apache-2.0

package schema

import (
	"time"
	"uuid"

	"github.com/neko-sc/ent"
	"github.com/neko-sc/ent/schema/edge"
	"github.com/neko-sc/ent/schema/field"
)

type TweetTag struct {
	ent.Schema
}

func (TweetTag) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id").
			DefaultFunc(uuid.New),
		field.Time("added_at").
			DefaultFunc(time.Now),
		field.Int("tag_id"),
		field.Int("tweet_id"),
	}
}

func (TweetTag) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("tag", Tag.Type).
			Unique().
			Required().
			Field("tag_id"),
		edge.To("tweet", Tweet.Type).
			Unique().
			Required().
			Field("tweet_id"),
	}
}
