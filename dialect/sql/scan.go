// Copyright 2019-2026 Facebook Inc.
// SPDX-License-Identifier: Apache-2.0

package sql

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"
	"uuid"

	"github.com/neko-sc/ent/dialect"
)

// ScanOne fails unless rows hold exactly one row with exactly one column.
func ScanOne(rows dialect.Rows, v any) error {
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return err
		}
		return dialect.ErrNoRows
	}

	columns, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("sql/scan: failed getting column names: %w", err)
	}
	if n := len(columns); n != 1 {
		return fmt.Errorf("sql/scan: unexpected number of columns: %d", n)
	}

	if err := rows.Scan(v); err != nil {
		return err
	}

	if rows.Next() {
		return errors.New("sql/scan: expect exactly one row in result set")
	}
	return rows.Err()
}

func ScanInt64(rows dialect.Rows) (int64, error) {
	var n int64
	if err := ScanOne(rows, &n); err != nil {
		return 0, err
	}
	return n, nil
}

func ScanInt(rows dialect.Rows) (int, error) {
	n, err := ScanInt64(rows)
	if err != nil {
		return 0, err
	}
	return int(n), nil
}

func ScanBool(rows dialect.Rows) (bool, error) {
	var b bool
	if err := ScanOne(rows, &b); err != nil {
		return false, err
	}
	return b, nil
}

func ScanString(rows dialect.Rows) (string, error) {
	var s string
	if err := ScanOne(rows, &s); err != nil {
		return "", err
	}
	return s, nil
}

func ScanValue(rows dialect.Rows) (driver.Value, error) {
	var v driver.Value
	if err := ScanOne(rows, &v); err != nil {
		return "", err
	}
	return v, nil
}

// ScanSlice appends every row to the slice that v points to.
func ScanSlice(rows dialect.Rows, v any) error {
	columns, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("sql/scan: failed getting column names: %w", err)
	}

	rv := reflect.ValueOf(v)
	switch {
	case rv.Kind() != reflect.Pointer:
		if t := reflect.TypeOf(v); t != nil {
			return fmt.Errorf("sql/scan: ScanSlice(non-pointer %s)", t)
		}
		fallthrough
	case rv.IsNil():
		return errors.New("sql/scan: ScanSlice(nil)")
	}

	rv = reflect.Indirect(rv)
	if k := rv.Kind(); k != reflect.Slice {
		return fmt.Errorf("sql/scan: invalid type %s. expected slice as an argument", k)
	}

	scan, err := scanType(rv.Type().Elem(), columns)
	if err != nil {
		return err
	}
	if n, m := len(columns), len(scan.columns); n > m {
		return fmt.Errorf("sql/scan: columns do not match (%d > %d)", n, m)
	}

	for rows.Next() {
		values := scan.values()
		if err := rows.Scan(values...); err != nil {
			return fmt.Errorf("sql/scan: failed scanning rows: %w", err)
		}
		vv, err := scan.value(values...)
		if err != nil {
			return err
		}
		rv.Set(reflect.Append(rv, vv))
	}

	return rows.Err()
}

// ScanReflect is the reflection-based escape hatch for scanning slices of structs.
func ScanReflect(rows dialect.Rows, destination any) error { return ScanSlice(rows, destination) }

type rowScan struct {
	columns []reflect.Type
	value   func(v ...any) (reflect.Value, error)
}

func (r *rowScan) values() []any {
	values := make([]any, len(r.columns))
	for i := range r.columns {
		values[i] = reflect.New(r.columns[i]).Interface()
	}
	return values
}

func scanType(typ reflect.Type, columns []string) (*rowScan, error) {
	switch k := typ.Kind(); {
	case assignable(typ):
		return &rowScan{
			columns: []reflect.Type{typ},
			value: func(v ...any) (reflect.Value, error) {
				return reflect.Indirect(reflect.ValueOf(v[0])), nil
			},
		}, nil
	case k == reflect.Pointer:
		return scanPtr(typ, columns)
	case k == reflect.Struct:
		return scanStruct(typ, columns)
	default:
		return nil, fmt.Errorf("sql/scan: unsupported type ([]%s)", k)
	}
}

var (
	timeType     = reflect.TypeFor[time.Time]()
	uuidType     = reflect.TypeFor[uuid.UUID]()
	scannerType  = reflect.TypeFor[sql.Scanner]()
	nullJSONType = reflect.TypeFor[nullJSON]()
)

type nullJSON json.RawMessage

func (j *nullJSON) Scan(v any) error {
	if v == nil {
		return nil
	}
	data, ok := v.([]byte)
	if !ok {
		return fmt.Errorf("sql/scan: cannot scan %T into JSON", v)
	}
	*j = data
	return nil
}

// assignable reports if the given type can be assigned directly by `Rows.Scan`.
func assignable(typ reflect.Type) bool {
	switch k := typ.Kind(); {
	case typ == timeType || typ == uuidType || typ.Implements(scannerType):
	case k == reflect.Pointer:
		return assignable(typ.Elem())
	case k == reflect.Interface && typ.NumMethod() == 0:
	case k == reflect.String || k >= reflect.Bool && k <= reflect.Float64:
	case k == reflect.Slice && typ.Elem().Kind() == reflect.Uint8:
	default:
		return false
	}
	return true
}

func scanStruct(typ reflect.Type, columns []string) (*rowScan, error) {
	var (
		scan  = &rowScan{}
		idxs  = make([][]int, 0, typ.NumField())
		names = make(map[string][]int, typ.NumField())
	)
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if f.PkgPath != "" {
			continue
		}
		// Only one level of embedding is supported.
		if typ := f.Type; f.Anonymous && typ.Kind() == reflect.Struct {
			for j := 0; j < typ.NumField(); j++ {
				names[columnName(typ.Field(j))] = []int{i, j}
			}
			continue
		}
		names[columnName(f)] = []int{i}
	}

	for _, c := range columns {
		var idx []int
		// Aggregate columns such as COUNT(*) match the field named after the function.
		switch name := strings.Split(c, "(")[0]; {
		case names[name] != nil:
			idx = names[name]
		case names[strings.ToLower(name)] != nil:
			idx = names[strings.ToLower(name)]
		default:
			return nil, fmt.Errorf("sql/scan: missing struct field for column: %s (%s)", c, name)
		}
		idxs = append(idxs, idx)
		rtype := typ.Field(idx[0]).Type
		if len(idx) > 1 {
			rtype = rtype.Field(idx[1]).Type
		}
		switch {
		// Fields that convertAssign cannot scan are decoded as JSON.
		case !supportsScan(rtype):
			rtype = nullJSONType
		// Pointers let non-nillable fields accept NULL.
		case !nillable(rtype):
			rtype = reflect.PointerTo(rtype)
		}
		scan.columns = append(scan.columns, rtype)
	}

	scan.value = func(vs ...any) (reflect.Value, error) {
		st := reflect.New(typ).Elem()
		for i, v := range vs {
			rv := reflect.Indirect(reflect.ValueOf(v))
			if rv.IsNil() {
				continue
			}
			idx := idxs[i]
			rvalue, ft := st.Field(idx[0]), st.Type().Field(idx[0])
			if len(idx) > 1 {
				rvalue, ft = rvalue.Field(idx[1]), ft.Type.Field(idx[1])
			}
			switch {
			case rv.Type() == nullJSONType:
				if rv = reflect.Indirect(rv); rv.IsNil() {
					continue
				}
				if err := json.Unmarshal(rv.Bytes(), rvalue.Addr().Interface()); err != nil {
					return reflect.Value{}, fmt.Errorf("unmarshal field %q: %w", ft.Name, err)
				}
			case !nillable(rvalue.Type()):
				rv = reflect.Indirect(rv)
				fallthrough
			default:
				rvalue.Set(rv)
			}
		}
		return st, nil
	}
	return scan, nil
}

func columnName(f reflect.StructField) string {
	name := strings.ToLower(f.Name)
	if tag, ok := f.Tag.Lookup("sql"); ok {
		name = tag
	} else if tag, ok := f.Tag.Lookup("json"); ok {
		name = strings.Split(tag, ",")[0]
	}
	return name
}

func nillable(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Interface, reflect.Slice, reflect.Map, reflect.Pointer, reflect.UnsafePointer:
		return true
	}
	return false
}

func scanPtr(typ reflect.Type, columns []string) (*rowScan, error) {
	typ = typ.Elem()
	scan, err := scanType(typ, columns)
	if err != nil {
		return nil, err
	}

	wrap := scan.value
	scan.value = func(vs ...any) (reflect.Value, error) {
		v, err := wrap(vs...)
		if err != nil {
			return reflect.Value{}, err
		}
		pt := reflect.PointerTo(v.Type())
		pv := reflect.New(pt.Elem())
		pv.Elem().Set(v)
		return pv, nil
	}
	return scan, nil
}

func supportsScan(t reflect.Type) bool {
	if t.Implements(scannerType) || reflect.PointerTo(t).Implements(scannerType) {
		return true
	}

	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	switch t.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64, reflect.Pointer, reflect.String:
		return true
	case reflect.Slice:
		return t == reflect.TypeFor[sql.RawBytes]() || t == reflect.TypeFor[[]byte]()
	case reflect.Interface:
		return t == reflect.TypeFor[any]()
	default:
		return t == timeType || t == uuidType || t.Implements(scannerType)
	}
}

// UnknownType marks a value whose type is taken from the underlying rows.
type UnknownType any

// ScanTypeOf returns a new nullable scan destination for column i, or *any when its type is unknown.
func ScanTypeOf(rows dialect.Rows, i int) any {
	unknown := new(any)
	typed, ok := rows.(interface {
		ColumnTypes() ([]*sql.ColumnType, error)
	})
	if !ok {
		return unknown
	}

	ct, err := typed.ColumnTypes()
	if err != nil || len(ct) <= i {
		return unknown
	}

	rt := ct[i].ScanType()
	if rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}

	switch k := rt.Kind(); k {
	case reflect.Bool:
		rt = reflect.TypeFor[sql.NullBool]()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		rt = reflect.TypeFor[sql.NullInt64]()
	case reflect.Float32, reflect.Float64:
		rt = reflect.TypeFor[sql.NullFloat64]()
	case reflect.String:
		rt = reflect.TypeFor[sql.NullString]()
	default:
		switch rt {
		case timeType:
			rt = reflect.TypeFor[sql.NullTime]()
		case uuidType:
			rt = reflect.TypeFor[sql.Null[uuid.UUID]]()
		}
	}

	return reflect.New(rt).Interface()
}
