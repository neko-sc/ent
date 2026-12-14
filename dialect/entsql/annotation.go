// Copyright 2019-2026 Facebook Inc.
// SPDX-License-Identifier: Apache-2.0

package entsql

import (
	"errors"
	"fmt"
	"maps"

	"github.com/neko-sc/ent/dialect/sql"
	"github.com/neko-sc/ent/schema"
)

type Annotation struct {
	// Schema is a no-op for the default migration engine and is applied only by schema extensions such as Atlas.
	Schema string `json:"schema,omitempty"`
	Table  string `json:"table,omitempty"`

	Charset   string `json:"charset,omitempty"`
	Collation string `json:"collation,omitempty"`

	// Default is a literal column default that overrides the default behavior of the code-generation.
	Default string `json:"default,omitempty"`
	// DefaultExpr is a column default expression, such as uuid_generate_v4(), that overrides the default behavior of the code-generation.
	DefaultExpr string `json:"default_expr,omitempty"`
	// DefaultExprs is DefaultExpr keyed by dialect.
	DefaultExprs map[string]string `json:"default_exprs,omitempty"`

	// Options holds additional table options, such as ENGINE = INNODB.
	Options string `json:"options,omitempty"`

	Size int64 `json:"size,omitempty"`

	// WithComments stores the comments of fields as column comments in the database schema.
	WithComments *bool `json:"with_comments,omitempty"`

	// Incremental overrides the auto-increment behavior of a column; nil picks whatever best fits each scenario.
	Incremental *bool `json:"incremental,omitempty"`
	// IncrementStart is the auto-increment start value of a column; nil keeps the database settings.
	IncrementStart *int `json:"increment_start,omitempty"`

	// OnDelete is the referential action applied to matching child rows when a parent row is deleted.
	OnDelete ReferenceOption `json:"on_delete,omitempty"`

	// Check is raw DDL for an unnamed CHECK clause in CREATE TABLE.
	Check string `json:"check,omitempty"`
	// Checks maps constraint names to raw DDL of named CHECK clauses in CREATE TABLE.
	Checks map[string]string `json:"checks,omitempty"`

	// Skip excludes the field or the schema from migration, e.g. when it is defined externally.
	Skip bool `json:"skip,omitempty"`

	// ViewAs is the query that defines the schema as a view.
	ViewAs string `json:"view_as,omitempty"`
	// ViewFor is ViewAs keyed by dialect.
	ViewFor map[string]string `json:"view_for,omitempty"`

	err error
}

func (Annotation) Name() string {
	return "EntSQL"
}

// Schema is a no-op for the default migration engine and is applied only by schema extensions such as Atlas.
func Schema(s string) *Annotation {
	return &Annotation{Schema: s}
}

func Table(t string) *Annotation {
	return &Annotation{Table: t}
}

func SchemaTable(s, t string) *Annotation {
	return &Annotation{Schema: s, Table: t}
}

// Check sets raw DDL for an unnamed CHECK clause in CREATE TABLE.
func Check(c string) *Annotation {
	return &Annotation{Check: c}
}

// Checks maps constraint names to raw DDL of named CHECK clauses in CREATE TABLE.
func Checks(c map[string]string) *Annotation {
	return &Annotation{Checks: c}
}

// Skip excludes the field or the schema from migration, e.g. when it is defined externally.
func Skip() *Annotation {
	return &Annotation{Skip: true}
}

func View(as string) *Annotation {
	return &Annotation{ViewAs: as}
}

func ViewFor(dialect string, as func(*sql.Selector)) *Annotation {
	b := sql.Dialect(dialect).Select()
	as(b)

	switch q, args := b.Query(); {
	case len(args) > 0:
		return &Annotation{err: fmt.Errorf("entsql: view query should not contain arguments. got: %d", len(args))}
	case q == "":
		return &Annotation{err: errors.New("entsql: view query is empty")}
	case b.Err() != nil:
		return &Annotation{err: b.Err()}
	default:
		return &Annotation{ViewFor: map[string]string{dialect: q}}
	}
}

// Default sets a literal column default that overrides the default behavior of the code-generation.
func Default(literal string) *Annotation {
	return &Annotation{Default: literal}
}

// DefaultExpr sets a column default expression, such as uuid_generate_v4(), that overrides the default behavior of the code-generation.
func DefaultExpr(expr string) *Annotation {
	return &Annotation{DefaultExpr: expr}
}

// DefaultExprs is DefaultExpr keyed by dialect.
func DefaultExprs(exprs map[string]string) *Annotation {
	return &Annotation{DefaultExprs: exprs}
}

// WithComments stores the comments of fields as column comments in the database schema.
func WithComments(b bool) *Annotation {
	return &Annotation{WithComments: &b}
}

// OnDelete sets the referential action applied to matching child rows when a parent row is deleted.
func OnDelete(opt ReferenceOption) *Annotation {
	return &Annotation{OnDelete: opt}
}

func IncrementStart(i int) *Annotation {
	return &Annotation{IncrementStart: &i}
}

func (a Annotation) Merge(other schema.Annotation) schema.Annotation {
	var ant Annotation
	switch other := other.(type) {
	case Annotation:
		ant = other
	case *Annotation:
		if other != nil {
			ant = *other
		}
	default:
		return a
	}

	if s := ant.Schema; s != "" {
		a.Schema = s
	}
	if t := ant.Table; t != "" {
		a.Table = t
	}
	if c := ant.Charset; c != "" {
		a.Charset = c
	}
	if c := ant.Collation; c != "" {
		a.Collation = c
	}
	if d := ant.Default; d != "" {
		a.Default = d
	}
	if d := ant.DefaultExpr; d != "" {
		a.DefaultExpr = d
	}
	if d := ant.DefaultExprs; d != nil {
		if a.DefaultExprs == nil {
			a.DefaultExprs = make(map[string]string)
		}
		maps.Copy(a.DefaultExprs, d)
	}
	if o := ant.Options; o != "" {
		a.Options = o
	}
	if s := ant.Size; s != 0 {
		a.Size = s
	}
	if b := ant.WithComments; b != nil {
		a.WithComments = b
	}
	if i := ant.Incremental; i != nil {
		a.Incremental = i
	}
	if i := ant.IncrementStart; i != nil {
		a.IncrementStart = i
	}
	if od := ant.OnDelete; od != "" {
		a.OnDelete = od
	}
	if c := ant.Check; c != "" {
		a.Check = c
	}
	if checks := ant.Checks; len(checks) > 0 {
		if a.Checks == nil {
			a.Checks = make(map[string]string)
		}
		maps.Copy(a.Checks, checks)
	}
	if ant.Skip {
		a.Skip = true
	}
	if v := ant.ViewAs; v != "" {
		a.ViewAs = v
	}
	if vf := ant.ViewFor; len(vf) > 0 {
		if a.ViewFor == nil {
			a.ViewFor = make(map[string]string)
		}
		maps.Copy(a.ViewFor, vf)
	}
	if ant.err != nil {
		a.err = errors.Join(a.err, ant.err)
	}

	return a
}

func (a Annotation) Err() error {
	return a.err
}

var _ interface {
	schema.Annotation
	schema.Merger
} = (*Annotation)(nil)

type ReferenceOption string

const (
	NoAction   ReferenceOption = "NO ACTION"
	Restrict   ReferenceOption = "RESTRICT"
	Cascade    ReferenceOption = "CASCADE"
	SetNull    ReferenceOption = "SET NULL"
	SetDefault ReferenceOption = "SET DEFAULT"
)

type IndexAnnotation struct {
	// Prefix is the indexed prefix length of a single string column.
	Prefix uint
	// PrefixColumns maps the columns of a multi-column index to their indexed prefix lengths.
	PrefixColumns map[string]uint

	// Desc sorts a single-column index in descending order.
	Desc bool
	// DescColumns marks the columns of a multi-column index that sort in descending order.
	DescColumns map[string]bool

	// IncludeColumns is the INCLUDE clause of the index and works only in PostgreSQL.
	IncludeColumns []string

	// Type is the index method emitted as USING, such as GIN.
	Type string
	// Types is Type keyed by dialect.
	Types map[string]string

	// OpClass is the PostgreSQL operator class of a single-column index.
	OpClass string
	// OpClassColumns maps the columns of a multi-column index to their PostgreSQL operator classes.
	OpClassColumns map[string]string

	// Where is the partial-index predicate and must be written exactly in the normal form the database stores.
	Where string
}

func Prefix(prefix uint) *IndexAnnotation {
	return &IndexAnnotation{Prefix: prefix}
}

func PrefixColumn(name string, prefix uint) *IndexAnnotation {
	return &IndexAnnotation{PrefixColumns: map[string]uint{name: prefix}}
}

func OpClass(op string) *IndexAnnotation {
	return &IndexAnnotation{OpClass: op}
}

func OpClassColumn(name, op string) *IndexAnnotation {
	return &IndexAnnotation{OpClassColumns: map[string]string{name: op}}
}

func Desc() *IndexAnnotation {
	return &IndexAnnotation{Desc: true}
}

func DescColumns(names ...string) *IndexAnnotation {
	ant := &IndexAnnotation{DescColumns: make(map[string]bool, len(names))}
	for i := range names {
		ant.DescColumns[names[i]] = true
	}
	return ant
}

// IncludeColumns sets the INCLUDE clause of the index and works only in PostgreSQL.
func IncludeColumns(names ...string) *IndexAnnotation {
	return &IndexAnnotation{IncludeColumns: names}
}

func IndexType(t string) *IndexAnnotation {
	return &IndexAnnotation{Type: t}
}

// IndexTypes is IndexType keyed by dialect.
func IndexTypes(types map[string]string) *IndexAnnotation {
	return &IndexAnnotation{Types: types}
}

// IndexWhere sets the partial-index predicate, which must be written exactly in the normal form the database stores.
func IndexWhere(pred string) *IndexAnnotation {
	return &IndexAnnotation{Where: pred}
}

func (IndexAnnotation) Name() string {
	return "EntSQLIndexes"
}

func (a IndexAnnotation) Merge(other schema.Annotation) schema.Annotation {
	var ant IndexAnnotation
	switch other := other.(type) {
	case IndexAnnotation:
		ant = other
	case *IndexAnnotation:
		if other != nil {
			ant = *other
		}
	default:
		return a
	}

	if ant.Prefix != 0 {
		a.Prefix = ant.Prefix
	}
	if ant.PrefixColumns != nil {
		if a.PrefixColumns == nil {
			a.PrefixColumns = make(map[string]uint)
		}
		maps.Copy(a.PrefixColumns, ant.PrefixColumns)
	}
	if ant.OpClass != "" {
		a.OpClass = ant.OpClass
	}
	if ant.OpClassColumns != nil {
		if a.OpClassColumns == nil {
			a.OpClassColumns = make(map[string]string)
		}
		maps.Copy(a.OpClassColumns, ant.OpClassColumns)
	}
	if ant.Desc {
		a.Desc = ant.Desc
	}
	if ant.DescColumns != nil {
		if a.DescColumns == nil {
			a.DescColumns = make(map[string]bool)
		}
		maps.Copy(a.DescColumns, ant.DescColumns)
	}
	if ant.IncludeColumns != nil {
		a.IncludeColumns = append(a.IncludeColumns, ant.IncludeColumns...)
	}
	if ant.Type != "" {
		a.Type = ant.Type
	}
	if ant.Types != nil {
		if a.Types == nil {
			a.Types = make(map[string]string)
		}
		maps.Copy(a.Types, ant.Types)
	}
	if ant.Where != "" {
		a.Where = ant.Where
	}

	return a
}

var _ interface {
	schema.Annotation
	schema.Merger
} = (*IndexAnnotation)(nil)
