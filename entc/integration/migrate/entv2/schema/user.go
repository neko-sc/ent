// Copyright 2019-2026 Facebook Inc.
// SPDX-License-Identifier: Apache-2.0

package schema

import (
	"time"
	"uuid"

	"github.com/neko-sc/ent"
	"github.com/neko-sc/ent/dialect"
	"github.com/neko-sc/ent/dialect/entsql"
	"github.com/neko-sc/ent/schema"
	"github.com/neko-sc/ent/schema/edge"
	"github.com/neko-sc/ent/schema/field"
	"github.com/neko-sc/ent/schema/index"
	"github.com/neko-sc/ent/schema/mixin"

	"github.com/neko-sc/atlas/sql/postgres"
)

type Mixin struct {
	mixin.Schema
}

func (m Mixin) Fields() []ent.Field {
	return []ent.Field{
		field.String("mixed_string").
			Default("default"),
		field.Enum("mixed_enum").
			Values("on", "off").
			Default("on"),
	}
}

type User struct {
	ent.Schema
}

func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{
		Mixin{},
	}
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").
			StorageKey("oid"),
		field.Bool("active").
			Default(true),
		field.Int("age"),
		field.Text("name"),
		field.Text("description").
			Optional(),
		// No longer unique, unlike entv1.
		field.String("nickname").
			MaxLen(255),
		// New columns must be optional or have a default value.
		field.String("phone").
			Default("unknown"),
		field.Bytes("buffer").
			Optional().
			DefaultFunc(func() []byte { return []byte("null") }),
		// The database-side default fills this new column in existing rows.
		field.String("title").
			Default("SWE"),
		field.String("new_name").
			Optional().
			StorageKey("renamed"),
		// Renamed from "old_token" by an Atlas diff hook in the migration test.
		field.String("new_token").
			DefaultFunc(func() string { return uuid.New().String() }),
		field.Bytes("blob").
			Optional().
			MaxLen(1000),
		field.Enum("state").
			Optional().
			Values("logged_in", "logged_out", "online").
			Default("logged_in"),
		field.Enum("status").
			Optional().
			Values("done", "pending"),
		// No max length, unlike entv1.
		field.String("workplace").
			Optional(),
		field.Strings("roles").
			Optional().
			Annotations(entsql.Default(`[]`)),
		field.String("default_expr").
			Optional().
			Annotations(entsql.DefaultExpr("lower('hello')")),
		field.String("default_exprs").
			Optional().
			Annotations(entsql.DefaultExprs(map[string]string{
				dialect.SQLite:   "hex('ent')",
				dialect.Postgres: "md5('ent')",
			})),
		field.Time("created_at").
			DefaultFunc(time.Now).
			Annotations(&entsql.Annotation{
				Default: "CURRENT_TIMESTAMP",
			}),
		// Nullable in entv1 and has no static default, so the migration needs an apply hook.
		field.String("drop_optional").
			DefaultFunc(func() string { return uuid.New().String() }),
		// The entv1 `address` column is dropped.
	}
}

func (User) Edges() []ent.Edge {
	return []ent.Edge{
		// The entv1 children/parent and spouse edges are dropped.
		edge.To("car", Car.Type),
		edge.To("pets", Pet.Type).
			StorageKey(edge.Column("owner_id"), edge.Symbol("user_pet_id")).
			Unique(),
		edge.To("friends", User.Type).
			StorageKey(
				edge.Table("friends"),
				edge.Columns("user", "friend"),
				edge.Symbols("user_friend_id1", "user_friend_id2"),
			),
	}
}

func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("description").
			Annotations(entsql.Prefix(100)),
		// The entv1 (name, address) index is dropped.
		index.Fields("phone", "age").
			Unique(),
		index.Fields("age").
			Annotations(entsql.Desc()),
		index.Fields("nickname").
			Annotations(
				entsql.IndexTypes(map[string]string{}),
			),
		// Included non-key columns are PostgreSQL only.
		index.Fields("workplace").
			Annotations(
				entsql.IncludeColumns("nickname"),
			),
		// Partial indexes are PostgreSQL and SQLite only.
		index.Fields("phone").
			Annotations(
				entsql.IndexWhere(`active AND "phone" <> ''`),
			),
		// Operator classes are PostgreSQL only.
		index.Fields("age", "phone").
			Annotations(
				entsql.OpClassColumn("phone", "bpchar_pattern_ops"),
			),
	}
}

type Car struct {
	ent.Schema
}

func (Car) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "Car"},
	}
}

func (Car) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			Optional().
			Unique(),
	}
}

func (Car) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("owner", User.Type).
			Ref("car").
			Unique().
			// Optional in entv1, so this needs a column and foreign-key migration.
			Required(),
	}
}

type Group struct{ ent.Schema }

type Blog struct{ ent.Schema }

func (Blog) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").
			SchemaType(map[string]string{
				dialect.Postgres: postgres.TypeSerial,
			}),
		field.Int("oid").
			SchemaType(map[string]string{
				dialect.Postgres: postgres.TypeSerial,
			}),
	}
}

func (Blog) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("admins", User.Type),
	}
}

type Pet struct {
	ent.Schema
}

func (Pet) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			Optional().
			Unique(),
	}
}

func (Pet) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("owner", User.Type).
			Ref("pets").
			Unique(),
	}
}
