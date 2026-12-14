// Copyright 2019-2026 Facebook Inc.
// SPDX-License-Identifier: Apache-2.0

package schema

import (
	"uuid"

	"github.com/neko-sc/ent"
	"github.com/neko-sc/ent/schema/field"
	"github.com/neko-sc/ent/schema/index"
	"github.com/neko-sc/ent/schema/mixin"
)

type BaseMixin struct {
	mixin.Schema
}

func (BaseMixin) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id").DefaultFunc(uuid.New),
		field.String("some_field"),
	}
}

type MixinID struct {
	ent.Schema
}

func (MixinID) Fields() []ent.Field {
	return []ent.Field{
		field.String("mixin_field"),
	}
}

func (MixinID) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("id"),
		index.Fields("id", "some_field"),
		index.Fields("id", "mixin_field"),
		index.Fields("id", "mixin_field", "some_field"),
	}
}

func (MixinID) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}
