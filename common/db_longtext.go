// Copyright (c) 2026 LingByte. All rights reserved.
// SPDX-License-Identifier: MIT

package common

import (
	"database/sql/driver"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// DBLongText is a large text column that migrates correctly on MySQL, PostgreSQL, and SQLite.
// Prefer omitting an explicit `type:` on plain string fields for the same effect:
// GORM dialectors map unbounded strings to longtext (MySQL) or text (Postgres/SQLite).
//
// Use this named type when you need an explicit Go type with:
//
//	MySQL      → LONGTEXT
//	PostgreSQL → TEXT
//	SQLite     → TEXT
type DBLongText string

// GormDataType implements schema.GormDataTypeInterface.
func (DBLongText) GormDataType() string { return "text" }

// GormDBDataType implements migrator.GormDataTypeInterface for dialect-specific DDL.
func (DBLongText) GormDBDataType(db *gorm.DB, _ *schema.Field) string {
	if db == nil || db.Dialector == nil {
		return "text"
	}
	switch db.Dialector.Name() {
	case "mysql":
		return "longtext"
	default:
		return "text"
	}
}

func (t *DBLongText) Scan(value any) error {
	if t == nil {
		return fmt.Errorf("DBLongText: Scan on nil pointer")
	}
	if value == nil {
		*t = ""
		return nil
	}
	switch v := value.(type) {
	case string:
		*t = DBLongText(v)
	case []byte:
		*t = DBLongText(v)
	default:
		return fmt.Errorf("DBLongText: unsupported Scan type %T", value)
	}
	return nil
}

func (t DBLongText) Value() (driver.Value, error) {
	return string(t), nil
}

func (t DBLongText) String() string { return string(t) }
