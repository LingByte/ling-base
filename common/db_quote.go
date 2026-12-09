// Copyright (c) 2026 LingByte. All rights reserved.
// SPDX-License-Identifier: MIT

package common

import (
	"strings"

	"gorm.io/gorm"
)

// QuoteIdent returns a dialect-quoted SQL identifier.
// MySQL uses backticks; PostgreSQL and SQLite use double quotes.
// Use this for reserved column names (key, desc, read, number, …).
func QuoteIdent(db *gorm.DB, name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return name
	}
	if db == nil || db.Dialector == nil {
		return name
	}
	var b strings.Builder
	db.Dialector.QuoteTo(&b, name)
	return b.String()
}

// ColEq is a portable "quoted_column = ?" fragment for Where.
func ColEq(db *gorm.DB, column string) string {
	return QuoteIdent(db, column) + " = ?"
}

// ColLike is a portable "quoted_column LIKE ?" fragment for Where.
func ColLike(db *gorm.DB, column string) string {
	return QuoteIdent(db, column) + " LIKE ?"
}

// QualCol quotes table.column when table is a plain identifier.
// Prefer QualCol(db, "trunk_numbers", "number") over embedding MySQL backticks in SQL.
func QualCol(db *gorm.DB, table, column string) string {
	t := strings.TrimSpace(table)
	c := strings.TrimSpace(column)
	if t == "" {
		return QuoteIdent(db, c)
	}
	if strings.Contains(t, ".") {
		return t + "." + QuoteIdent(db, c)
	}
	return QuoteIdent(db, t) + "." + QuoteIdent(db, c)
}
