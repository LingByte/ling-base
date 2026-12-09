// Copyright (c) 2026 LingByte. All rights reserved.
// SPDX-License-Identifier: MIT

package clickhouse

import (
	"testing"
	"time"
)

func TestNew_RequiresAddr(t *testing.T) {
	if _, err := New(Config{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestConfig_toOptions_Defaults(t *testing.T) {
	cfg := Config{
		Addr:       []string{"127.0.0.1:9000"},
		Database:   "analytics",
		Username:   "u",
		Password:   "p",
		AppName:    "LingEchoX",
		AppVersion: "dev",
		HttpHeaders: map[string]string{
			"X-Request-ID": "abc",
		},
	}
	opts := cfg.toOptions()
	if opts.Auth.Database != "analytics" {
		t.Fatalf("database=%q", opts.Auth.Database)
	}
	if len(opts.Addr) != 1 || opts.Addr[0] != "127.0.0.1:9000" {
		t.Fatalf("addr=%v", opts.Addr)
	}
	if opts.DialTimeout != 5*time.Second {
		t.Fatalf("dial=%v", opts.DialTimeout)
	}
	if len(opts.ClientInfo.Products) == 0 || opts.ClientInfo.Products[0].Name != "LingEchoX" {
		t.Fatalf("clientInfo=%+v", opts.ClientInfo)
	}
	if opts.HttpHeaders["X-Request-ID"] != "abc" {
		t.Fatalf("headers=%v", opts.HttpHeaders)
	}
}

func TestAsyncAndSyncContext(t *testing.T) {
	if AsyncContext(t.Context(), true) == nil {
		t.Fatal("async")
	}
	if SyncInsertContext(t.Context()) == nil {
		t.Fatal("sync")
	}
}

func TestWithHelpers(t *testing.T) {
	ctx := WithSettings(t.Context(), map[string]any{"max_threads": 2})
	ctx = WithParameters(ctx, map[string]string{"id": "1"})
	ctx = WithQuotaKey(ctx, "tenant-1")
	ctx = WithQueryID(ctx, "q-1")
	ctx = WithBlockBufferSize(ctx, 4)
	if ctx == nil {
		t.Fatal("nil ctx")
	}
	_ = Named("id", 1)
	_ = DateNamed("ts", time.Now(), MilliSeconds)
}

func TestQuoteIdent(t *testing.T) {
	if quoteIdent("a`b") != "`a``b`" {
		t.Fatal(quoteIdent("a`b"))
	}
}

func TestFormatConstants(t *testing.T) {
	if FormatJSONEachRow == "" || FormatParquet == "" {
		t.Fatal("format constants")
	}
}
