// Copyright (c) 2026 LingByte. All rights reserved.
// SPDX-License-Identifier: MIT

package common

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func TestDBLongText_GormDBDataType(t *testing.T) {
	var zero DBLongText
	if got := zero.GormDataType(); got != "text" {
		t.Fatalf("GormDataType = %q", got)
	}
	if got := zero.GormDBDataType(nil, nil); got != "text" {
		t.Fatalf("nil db = %q", got)
	}

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if got := zero.GormDBDataType(db, &schema.Field{}); got != "text" {
		t.Fatalf("sqlite = %q, want text", got)
	}
}

func TestDBLongText_MigrateSQLite(t *testing.T) {
	type row struct {
		ID   uint
		Body DBLongText `gorm:"column:body"`
	}
	db, err := gorm.Open(sqlite.Open("file:longtext_migrate?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&row{}); err != nil {
		t.Fatalf("AutoMigrate: %v", err)
	}
	if err := db.Create(&row{Body: "hello long"}).Error; err != nil {
		t.Fatal(err)
	}
	var got row
	if err := db.First(&got).Error; err != nil {
		t.Fatal(err)
	}
	if got.Body.String() != "hello long" {
		t.Fatalf("body = %q", got.Body)
	}
}
