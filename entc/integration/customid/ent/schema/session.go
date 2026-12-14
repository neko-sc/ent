// Copyright 2019-2026 Facebook Inc.
// SPDX-License-Identifier: Apache-2.0

package schema

import (
	"database/sql/driver"
	"fmt"
	"uuid"

	"github.com/neko-sc/ent"
	"github.com/neko-sc/ent/schema/edge"
	"github.com/neko-sc/ent/schema/field"
)

type Session struct {
	ent.Schema
}

func (Session) Fields() []ent.Field {
	return []ent.Field{
		field.BytesAs[ID]("id").
			MaxLen(64).
			DefaultFunc(NewID),
	}
}

func (Session) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("device", Device.Type).
			Ref("sessions").
			Unique(),
	}
}

type Device struct {
	ent.Schema
}

func (Device) Fields() []ent.Field {
	return []ent.Field{
		field.BytesAs[ID]("id").
			MaxLen(64).
			DefaultFunc(NewID),
	}
}

func (Device) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("active_session", Session.Type).
			Unique(),
		edge.To("sessions", Session.Type),
	}
}

type ID [64]byte

func NewID() ID {
	var id [64]byte
	copy(id[:], uuid.New().String()+uuid.New().String()+uuid.New().String()+uuid.New().String())
	return id
}

func (i ID) String() string {
	return string(i[:])
}

func (i *ID) Scan(v any) error {
	switch v := v.(type) {
	case []byte:
		copy(i[:], v)
	case string:
		copy(i[:], v)
	default:
		return fmt.Errorf("unexpected type: %T", v)
	}
	return nil
}

func (i ID) Value() (driver.Value, error) {
	return string(i[:]), nil
}
