// Copyright (c) 2026 LingByte. All rights reserved.
// SPDX-License-Identifier: MIT

// Package clickhouse wraps the official ClickHouse Go driver
// (github.com/ClickHouse/clickhouse-go/v2) for application use.
//
// Configuration is always passed in; this package does not read environment
// variables. Callers that want env-based config should map env → Config
// themselves.
package clickhouse

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	ch "github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

// Client is a thin facade over clickhouse-go Conn with pool/lifecycle helpers.
type Client struct {
	cfg  Config
	conn driver.Conn

	mu      sync.RWMutex
	healthy bool
}

var (
	globalMu sync.RWMutex
	global   *Client
)

// New opens a ClickHouse connection from an explicit Config.
func New(cfg Config) (*Client, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	conn, err := ch.Open(cfg.toOptions())
	if err != nil {
		return nil, fmt.Errorf("clickhouse: open: %w", err)
	}
	return &Client{cfg: cfg, conn: conn}, nil
}

// OpenDSN parses a clickhouse-go DSN and opens a client.
// Example: clickhouse://user:pass@127.0.0.1:9000/db?dial_timeout=5s
func OpenDSN(dsn string) (*Client, error) {
	opts, err := ch.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("clickhouse: parse dsn: %w", err)
	}
	conn, err := ch.Open(opts)
	if err != nil {
		return nil, fmt.Errorf("clickhouse: open: %w", err)
	}
	cfg := Config{
		Addr:     append([]string(nil), opts.Addr...),
		Database: opts.Auth.Database,
		Username: opts.Auth.Username,
		Password: opts.Auth.Password,
		TLS:      opts.TLS,
	}
	switch opts.Protocol {
	case ch.HTTP:
		cfg.Protocol = ProtocolHTTP
	default:
		cfg.Protocol = ProtocolNative
	}
	return &Client{cfg: cfg, conn: conn}, nil
}

// OpenDB returns a database/sql DB using the same Config (std interface).
func OpenDB(cfg Config) (*sql.DB, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return ch.OpenDB(cfg.toOptions()), nil
}

// OpenDBDSN returns database/sql DB from a DSN.
func OpenDBDSN(dsn string) (*sql.DB, error) {
	opts, err := ch.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("clickhouse: parse dsn: %w", err)
	}
	return ch.OpenDB(opts), nil
}

// ParseDSN exposes clickhouse-go DSN parsing for callers that build Options themselves.
func ParseDSN(dsn string) (*ch.Options, error) {
	return ch.ParseDSN(dsn)
}

// SetGlobal / GetGlobal store an optional process-wide client.
func SetGlobal(c *Client) {
	globalMu.Lock()
	defer globalMu.Unlock()
	global = c
}

// GetGlobal returns the process-wide client (may be nil).
func GetGlobal() *Client {
	globalMu.RLock()
	defer globalMu.RUnlock()
	return global
}

// Conn exposes the underlying clickhouse-go connection for advanced use.
func (c *Client) Conn() driver.Conn {
	if c == nil {
		return nil
	}
	return c.conn
}

// Config returns a copy of the client config.
func (c *Client) Config() Config {
	if c == nil {
		return Config{}
	}
	return c.cfg
}

// Available reports whether the last Ping succeeded.
func (c *Client) Available() bool {
	if c == nil {
		return false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.healthy
}

func (c *Client) setHealthy(v bool) {
	c.mu.Lock()
	c.healthy = v
	c.mu.Unlock()
}

// Ping checks connectivity and updates Available().
func (c *Client) Ping(ctx context.Context) error {
	if c == nil || c.conn == nil {
		return fmt.Errorf("clickhouse: nil client")
	}
	if err := c.conn.Ping(ctx); err != nil {
		c.setHealthy(false)
		return err
	}
	c.setHealthy(true)
	return nil
}

// EnsurePing runs Ping with a timeout (startup convenience).
func (c *Client) EnsurePing(ctx context.Context, timeout time.Duration) error {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return c.Ping(ctx)
}

// Close closes the underlying connection pool.
func (c *Client) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	c.setHealthy(false)
	return c.conn.Close()
}

// Exec runs a statement (DDL / DML).
func (c *Client) Exec(ctx context.Context, query string, args ...any) error {
	if c == nil || c.conn == nil {
		return fmt.Errorf("clickhouse: nil client")
	}
	return c.conn.Exec(ctx, query, args...)
}

// Query runs a query and returns rows.
func (c *Client) Query(ctx context.Context, query string, args ...any) (driver.Rows, error) {
	if c == nil || c.conn == nil {
		return nil, fmt.Errorf("clickhouse: nil client")
	}
	return c.conn.Query(ctx, query, args...)
}

// QueryRow runs a query expected to return at most one row.
func (c *Client) QueryRow(ctx context.Context, query string, args ...any) driver.Row {
	if c == nil || c.conn == nil {
		return errRow{err: fmt.Errorf("clickhouse: nil client")}
	}
	return c.conn.QueryRow(ctx, query, args...)
}

// Select scans all rows into dest (slice of structs / maps per clickhouse-go).
func (c *Client) Select(ctx context.Context, dest any, query string, args ...any) error {
	if c == nil || c.conn == nil {
		return fmt.Errorf("clickhouse: nil client")
	}
	return c.conn.Select(ctx, dest, query, args...)
}

// ScanStruct queries one row into a struct via ScanStruct.
func (c *Client) ScanStruct(ctx context.Context, dest any, query string, args ...any) error {
	return c.QueryRow(ctx, query, args...).ScanStruct(dest)
}

// Iterate runs Query and invokes fn for each row until exhausted or fn errors.
func (c *Client) Iterate(ctx context.Context, query string, args []any, fn func(rows driver.Rows) error) error {
	rows, err := c.Query(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := fn(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// Count is a convenience SELECT count() wrapper.
func (c *Client) Count(ctx context.Context, fromAndWhere string, args ...any) (uint64, error) {
	var n uint64
	err := c.QueryRow(ctx, "SELECT count() FROM "+fromAndWhere, args...).Scan(&n)
	return n, err
}

// ServerVersion returns the remote server version.
func (c *Client) ServerVersion() (*ch.ServerVersion, error) {
	if c == nil || c.conn == nil {
		return nil, fmt.Errorf("clickhouse: nil client")
	}
	return c.conn.ServerVersion()
}

// Stats returns connection pool stats from clickhouse-go.
func (c *Client) Stats() driver.Stats {
	if c == nil || c.conn == nil {
		return driver.Stats{}
	}
	return c.conn.Stats()
}

// Contributors returns server contributors (diagnostic).
func (c *Client) Contributors() []string {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Contributors()
}

type errRow struct{ err error }

func (r errRow) Err() error                               { return r.err }
func (r errRow) Scan(dest ...any) error                   { return r.err }
func (r errRow) ScanStruct(dest any) error                { return r.err }
func (r errRow) Columns() []string                        { return nil }
func (r errRow) ColumnTypes() []driver.ColumnType         { return nil }
func (r errRow) Totals(dest ...any) error                 { return r.err }
func (r errRow) ScanStructWithColumnTypes(dest any) error { return r.err }
