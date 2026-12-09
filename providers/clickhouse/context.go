// Copyright (c) 2026 LingByte. All rights reserved.
// SPDX-License-Identifier: MIT

package clickhouse

import (
	"context"
	"time"

	ch "github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

// Settings is a ClickHouse query/settings map.
type Settings = ch.Settings

// Parameters are server-side query parameters ({name:Type}).
type Parameters = ch.Parameters

// Progress / ProfileInfo / Log are re-exported driver callbacks.
type (
	Progress    = ch.Progress
	ProfileInfo = ch.ProfileInfo
	Log         = ch.Log
)

// TimeUnit is used by DateNamed.
type TimeUnit = ch.TimeUnit

const (
	Seconds      = ch.Seconds
	MilliSeconds = ch.MilliSeconds
	MicroSeconds = ch.MicroSeconds
	NanoSeconds  = ch.NanoSeconds
)

// Named binds a named argument (@name or {name:Type}).
func Named(name string, value any) driver.NamedValue {
	return ch.Named(name, value)
}

// DateNamed binds a time.Time with explicit fractional scale.
func DateNamed(name string, value time.Time, scale TimeUnit) driver.NamedDateValue {
	return ch.DateNamed(name, value, scale)
}

// AsyncContext enables async_insert on ctx.
// wait=true => wait_for_async_insert=1 (safer; surface insert errors).
func AsyncContext(parent context.Context, wait bool) context.Context {
	waitVal := 0
	if wait {
		waitVal = 1
	}
	return WithSettings(parent, map[string]any{
		"async_insert":          1,
		"wait_for_async_insert": waitVal,
	})
}

// SyncInsertContext disables async_insert (force immediate write).
func SyncInsertContext(parent context.Context) context.Context {
	return WithSettings(parent, map[string]any{"async_insert": 0})
}

// WithSettings attaches/overrides ClickHouse query settings on ctx.
// Note: clickhouse-go replaces the whole Settings map for a single WithSettings
// option; this helper merges into one map intentionally.
func WithSettings(parent context.Context, settings map[string]any) context.Context {
	s := ch.Settings{}
	for k, v := range settings {
		s[k] = v
	}
	return ch.Context(parent, ch.WithSettings(s))
}

// WithParameters attaches server-side {name:Type} parameter values.
func WithParameters(parent context.Context, params map[string]string) context.Context {
	return ch.Context(parent, ch.WithParameters(ch.Parameters(params)))
}

// WithProgress attaches a progress callback.
func WithProgress(parent context.Context, fn func(*Progress)) context.Context {
	return ch.Context(parent, ch.WithProgress(fn))
}

// WithProfileInfo attaches a profile-info callback.
func WithProfileInfo(parent context.Context, fn func(*ProfileInfo)) context.Context {
	return ch.Context(parent, ch.WithProfileInfo(fn))
}

// WithLogs attaches a server log callback.
func WithLogs(parent context.Context, fn func(*Log)) context.Context {
	return ch.Context(parent, ch.WithLogs(fn))
}

// WithQueryID sets a stable query id (visible in system.query_log / KILL QUERY).
func WithQueryID(parent context.Context, queryID string) context.Context {
	return ch.Context(parent, ch.WithQueryID(queryID))
}

// WithQuotaKey sets a multi-tenant quota key.
func WithQuotaKey(parent context.Context, quotaKey string) context.Context {
	return ch.Context(parent, ch.WithQuotaKey(quotaKey))
}

// WithJWT overrides auth with a JWT for this query (ClickHouse Cloud HTTPS).
func WithJWT(parent context.Context, jwt string) context.Context {
	return ch.Context(parent, ch.WithJWT(jwt))
}

// WithBlockBufferSize overrides decoded-block buffering for this query.
func WithBlockBufferSize(parent context.Context, size uint8) context.Context {
	return ch.Context(parent, ch.WithBlockBufferSize(size))
}

// WithClientInfo appends client product info for this query.
func WithClientInfo(parent context.Context, info ClientInfo) context.Context {
	return ch.Context(parent, ch.WithClientInfo(info))
}

// Context applies multiple clickhouse-go QueryOptions at once.
func Context(parent context.Context, opts ...ch.QueryOption) context.Context {
	return ch.Context(parent, opts...)
}
