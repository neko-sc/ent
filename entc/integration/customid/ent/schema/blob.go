// Copyright 2019-2026 Facebook Inc.
// SPDX-License-Identifier: Apache-2.0

package schema

import (
	"time"
	"uuid"

	"github.com/neko-sc/ent"
	"github.com/neko-sc/ent/dialect/entsql"
	"github.com/neko-sc/ent/schema"
	"github.com/neko-sc/ent/schema/edge"
	"github.com/neko-sc/ent/schema/field"
)

type Blob struct {
	ent.Schema
}

func (Blob) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id").
			DefaultFunc(uuid.New).
			Annotations(entsql.Annotation{
				Default: "uuid_generate_v4()",
			}).
			Unique(),
		field.UUID("uuid").
			DefaultFunc(uuid.New).
			Unique(),
		field.Int("count").
			Default(0),
	}
}

func (Blob) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("parent", Blob.Type).
			Unique(),
		edge.To("links", Blob.Type).
			Through("blob_links", BlobLink.Type),
	}
}

type BlobLink struct {
	ent.Schema
}

func (BlobLink) Annotations() []schema.Annotation {
	return []schema.Annotation{
		field.ID("blob_id", "link_id"),
	}
}

func (BlobLink) Fields() []ent.Field {
	return []ent.Field{
		field.Time("created_at").
			DefaultFunc(time.Now),
		field.UUID("blob_id"),
		field.UUID("link_id"),
	}
}

func (BlobLink) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("blob", Blob.Type).
			Field("blob_id").
			Required().
			Unique(),
		edge.To("link", Blob.Type).
			Field("link_id").
			Required().
			Unique(),
	}
}
