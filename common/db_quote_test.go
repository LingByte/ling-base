// Copyright (c) 2026 LingByte. All rights reserved.
// SPDX-License-Identifier: MIT

package common

import (
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestQuoteIdent_SQLite(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:quote_ident?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	got := QuoteIdent(db, "key")
	if !strings.Contains(got, "key") {
		t.Fatalf("QuoteIdent = %q", got)
	}
	if ColEq(db, "key") != got+" = ?" {
		t.Fatalf("ColEq = %q", ColEq(db, "key"))
	}
}

func TestQuoteIdent_ConfigSeedQuery(t *testing.T) {
	type cfg struct {
		ID  uint `gorm:"primaryKey"`
		Key string
	}
	db, err := gorm.Open(sqlite.Open("file:quote_seed?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&cfg{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&cfg{Key: "SITE_URL"}).Error; err != nil {
		t.Fatal(err)
	}
	var n int64
	if err := db.Model(&cfg{}).Where(ColEq(db, "key"), "SITE_URL").Count(&n).Error; err != nil {
		t.Fatalf("portable Where failed: %v", err)
	}
	if n != 1 {
		t.Fatalf("count=%d", n)
	}
}
