// Copyright 2019-2026 Facebook Inc.
// SPDX-License-Identifier: Apache-2.0

package field_test

import (
	"database/sql"
	"database/sql/driver"
	"net/url"
	"reflect"
	"regexp"
	"testing"
	"uuid"

	"github.com/neko-sc/ent/dialect"
	"github.com/neko-sc/ent/schema/field"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInt(t *testing.T) {
	fd := field.Int("age").
		Positive().
		Comment("comment").
		Descriptor()

	assert.Equal(t, "age", fd.Name)
	assert.Equal(t, field.TypeInt, fd.Type)
	assert.Len(t, fd.Validators, 1)
	assert.Equal(t, "comment", fd.Comment)

	fd = field.Int("age").
		Min(10).
		Max(20).
		Descriptor()

	assert.Len(t, fd.Validators, 2)

	fd = field.Int("age").
		Range(20, 40).
		Nillable().
		SchemaType(map[string]string{dialect.Postgres: "int_type"}).
		Descriptor()

	assert.True(t, fd.Nillable)
	assert.Len(t, fd.Validators, 1)
	assert.Equal(t, "int_type", fd.SchemaType[dialect.Postgres])

	assert.Equal(t, field.TypeInt8, field.Int8("age").Descriptor().Type)
	assert.Equal(t, field.TypeInt16, field.Int16("age").Descriptor().Type)
	assert.Equal(t, field.TypeInt32, field.Int32("age").Descriptor().Type)
	assert.Equal(t, field.TypeInt64, field.Int64("age").Descriptor().Type)
	assert.Equal(t, field.TypeUint, field.Uint("age").Descriptor().Type)
	assert.Equal(t, field.TypeUint8, field.Uint8("age").Descriptor().Type)
	assert.Equal(t, field.TypeUint16, field.Uint16("age").Descriptor().Type)
	assert.Equal(t, field.TypeUint32, field.Uint32("age").Descriptor().Type)
	assert.Equal(t, field.TypeUint64, field.Uint64("age").Descriptor().Type)
}

func TestFloat(t *testing.T) {
	assert.Equal(t, field.TypeFloat64, field.Float("age").Descriptor().Type)
	assert.Equal(t, field.TypeFloat32, field.Float32("age").Descriptor().Type)
}

func TestBool(t *testing.T) {
	fd := field.Bool("active").Immutable().Descriptor()

	assert.Equal(t, field.TypeBool, fd.Type)
	assert.True(t, fd.Immutable)
}

func TestBytes(t *testing.T) {
	fd := field.Bytes("active").Unique().MaxLen(50).Descriptor()

	assert.True(t, fd.Unique)
	assert.Equal(t, field.TypeBytes, fd.Type)
	assert.Len(t, fd.Validators, 1)
}

func TestString_ValueScanner(t *testing.T) {
	fd := field.String("dir").
		Codec(field.ValueScannerFunc[string, *sql.NullString]{
			V: func(s string) (driver.Value, error) { return s, nil },
			S: func(ns *sql.NullString) (string, error) { return ns.String, nil },
		}).
		Descriptor()

	_, ok := fd.ValueScanner.(field.TypeValueScanner[string])
	require.True(t, ok)

	fd = field.StringAs[*url.URL]("url").
		Codec(field.BinaryValueScanner[*url.URL]{}).
		Descriptor()

	_, ok = fd.ValueScanner.(field.TypeValueScanner[*url.URL])
	require.True(t, ok)
}

func TestSlices(t *testing.T) {
	assert.Equal(t, field.TypeJSON, field.Strings("strings").Descriptor().Type)
	assert.Equal(t, field.TypeJSON, field.Ints("ints").Descriptor().Type)
	assert.Equal(t, field.TypeJSON, field.Floats("floats").Descriptor().Type)
}

func TestString(t *testing.T) {
	fd := field.String("name").
		Unique().
		Match(regexp.MustCompile("[a-zA-Z0-9]")).
		Validate(func(string) error { return nil }).
		Sensitive().
		Descriptor()

	assert.Equal(t, field.TypeString, fd.Type)
	assert.True(t, fd.Unique)
	assert.Len(t, fd.Validators, 2)
	assert.True(t, fd.Sensitive)
}

func TestTime(t *testing.T) {
	assert.Equal(t, field.TypeTime, field.Time("created_at").Descriptor().Type)
}

func TestJSON(t *testing.T) {
	assert.True(t, field.JSON[map[string]string]("name").Optional().Descriptor().Optional)
}

func TestField_Tag(t *testing.T) {
	fd := field.Bool("expired").
		StructTag(`json:"expired,omitempty"`).
		Descriptor()

	assert.Equal(t, `json:"expired,omitempty"`, fd.Tag)
}

type Role string

func (Role) Values() []string {
	return []string{"admin", "owner"}
}

func TestField_Enums(t *testing.T) {
	fd := field.Enum("role").Values("user", "admin").Descriptor()

	assert.Equal(t, "user", fd.Enums[0].V)
	assert.Equal(t, "admin", fd.Enums[1].V)

	fd = field.Enum("role").NamedValues("USER", "user").Descriptor()

	assert.Equal(t, "USER", fd.Enums[0].N)
	assert.Equal(t, "user", fd.Enums[0].V)
}

func TestField_EnumValuesFrom(t *testing.T) {
	descriptor := field.Enum("role").ValuesFrom(Role("")).Descriptor()

	assert.Equal(t, []struct{ N, V string }{{N: "admin", V: "admin"}, {N: "owner", V: "owner"}}, descriptor.Enums)
}

func TestField_UUID(t *testing.T) {
	fd := field.UUID("id").Unique().Descriptor()

	assert.True(t, fd.Unique)
	assert.Equal(t, reflect.TypeFor[uuid.UUID](), fd.RuntimeType)
}

func TestField_Other(t *testing.T) {
	fd := field.Other[*typedPayload]("other").
		Unique().
		SchemaType(map[string]string{dialect.Postgres: "varchar"}).
		Descriptor()

	assert.NoError(t, fd.Err)
	assert.True(t, fd.Unique)

	fd = field.Other[*typedPayload]("other").Descriptor()

	assert.Error(t, fd.Err, "missing SchemaType option")
}

func TestTypeString(t *testing.T) {
	typ := field.TypeBool
	assert.Equal(t, "bool", typ.String())
	typ = field.TypeArray + 1
	assert.Equal(t, "invalid", typ.String())
}

func TestTypeNumeric(t *testing.T) {
	typ := field.TypeBool
	assert.False(t, typ.Numeric())
	typ = field.TypeUint8
	assert.True(t, typ.Numeric())
}

func TestTypeValid(t *testing.T) {
	typ := field.TypeBool
	assert.True(t, typ.Valid())
	typ = 0
	assert.False(t, typ.Valid())
	typ = field.TypeArray + 1
	assert.False(t, typ.Valid())
}

func TestTypeConstName(t *testing.T) {
	typ := field.TypeJSON
	assert.Equal(t, "TypeJSON", typ.ConstName())
	typ = field.TypeInt
	assert.Equal(t, "TypeInt", typ.ConstName())
	typ = field.TypeArray + 1
	assert.Equal(t, "invalid", typ.ConstName())
}

func TestString_MinRuneLen(t *testing.T) {
	fd := field.String("name").MinRuneLen(5).Descriptor()
	assert.Len(t, fd.Validators, 1)

	validate := fd.Validators[0].(func(string) error)
	assert.NoError(t, validate("hello"))
	assert.Error(t, validate("你好"))
}

func TestString_MaxRuneLen(t *testing.T) {
	fd := field.String("name").MaxRuneLen(5).Descriptor()
	assert.Len(t, fd.Validators, 1)

	validate := fd.Validators[0].(func(string) error)
	assert.Error(t, validate("你好世界你好"))
	assert.NoError(t, validate("你好世界！"))
}
