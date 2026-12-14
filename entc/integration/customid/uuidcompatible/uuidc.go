// Copyright 2019-2026 Facebook Inc.
// SPDX-License-Identifier: Apache-2.0

package uuidc

import (
	"database/sql"
	"database/sql/driver"
	"uuid"
)

type UUIDC struct {
	uuid uuid.UUID
}

func NewUUIDC() UUIDC {
	return UUIDC{
		uuid: uuid.New(),
	}
}

func (u *UUIDC) Scan(src any) error {
	var id sql.Null[uuid.UUID]
	if err := id.Scan(src); err != nil {
		return err
	}
	if id.Valid {
		u.uuid = id.V
	}
	return nil
}

func (u UUIDC) Value() (driver.Value, error) {
	return u.uuid.String(), nil
}
