// Copyright (c) 2026 LingByte. All rights reserved.
// SPDX-License-Identifier: MIT

package clickhouse

import (
	"context"
	"fmt"
	"strings"
)

// EnsureDatabase creates a database if it does not exist.
func (c *Client) EnsureDatabase(ctx context.Context, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("clickhouse: database name required")
	}
	return c.Exec(ctx, "CREATE DATABASE IF NOT EXISTS "+quoteIdent(name))
}

// DropDatabase drops a database (IF EXISTS).
func (c *Client) DropDatabase(ctx context.Context, name string, sync bool) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("clickhouse: database name required")
	}
	sql := "DROP DATABASE IF EXISTS " + quoteIdent(name)
	if sync {
		sql += " SYNC"
	}
	return c.Exec(ctx, sql)
}

// DatabaseExists reports whether a database exists.
func (c *Client) DatabaseExists(ctx context.Context, name string) (bool, error) {
	name = strings.TrimSpace(name)
	var n uint64
	err := c.QueryRow(ctx, `SELECT count() FROM system.databases WHERE name = ?`, name).Scan(&n)
	return n > 0, err
}

// TableExists reports whether a table exists in the given database
// (empty database => connection default).
func (c *Client) TableExists(ctx context.Context, database, table string) (bool, error) {
	table = strings.TrimSpace(table)
	if table == "" {
		return false, fmt.Errorf("clickhouse: table name required")
	}
	database = strings.TrimSpace(database)
	if database == "" {
		database = strings.TrimSpace(c.cfg.Database)
	}
	if database == "" {
		database = "default"
	}
	var n uint64
	err := c.QueryRow(ctx,
		`SELECT count() FROM system.tables WHERE database = ? AND name = ?`,
		database, table,
	).Scan(&n)
	return n > 0, err
}

// ExecDDL is an alias for Exec, documenting DDL intent.
func (c *Client) ExecDDL(ctx context.Context, ddl string, args ...any) error {
	return c.Exec(ctx, ddl, args...)
}

// OptimizeTable runs OPTIMIZE TABLE [db.]table [FINAL] [PARTITION ...].
func (c *Client) OptimizeTable(ctx context.Context, table string, final bool, partition string) error {
	table = strings.TrimSpace(table)
	if table == "" {
		return fmt.Errorf("clickhouse: table required")
	}
	sql := "OPTIMIZE TABLE " + table
	if p := strings.TrimSpace(partition); p != "" {
		sql += " PARTITION " + p
	}
	if final {
		sql += " FINAL"
	}
	return c.Exec(ctx, sql)
}

// KillQuery kills a running query by query_id.
func (c *Client) KillQuery(ctx context.Context, queryID string) error {
	queryID = strings.TrimSpace(queryID)
	if queryID == "" {
		return fmt.Errorf("clickhouse: query id required")
	}
	return c.Exec(ctx, "KILL QUERY WHERE query_id = ?", queryID)
}

// TruncateTable truncates a table.
func (c *Client) TruncateTable(ctx context.Context, table string) error {
	table = strings.TrimSpace(table)
	if table == "" {
		return fmt.Errorf("clickhouse: table required")
	}
	return c.Exec(ctx, "TRUNCATE TABLE IF EXISTS "+table)
}

func quoteIdent(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}
