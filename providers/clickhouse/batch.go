// Copyright (c) 2026 LingByte. All rights reserved.
// SPDX-License-Identifier: MIT

package clickhouse

import (
	"context"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

// Batch option aliases.
var (
	WithReleaseConnection = driver.WithReleaseConnection
	WithCloseOnFlush      = driver.WithCloseOnFlush
)

// PrepareBatch starts a native batch insert.
func (c *Client) PrepareBatch(ctx context.Context, query string, opts ...driver.PrepareBatchOption) (driver.Batch, error) {
	if c == nil || c.conn == nil {
		return nil, fmt.Errorf("clickhouse: nil client")
	}
	return c.conn.PrepareBatch(ctx, query, opts...)
}

// InsertBatch prepares a batch, appends rows via fn, then Send().
func (c *Client) InsertBatch(ctx context.Context, insertSQL string, fn func(batch driver.Batch) error, opts ...driver.PrepareBatchOption) error {
	batch, err := c.PrepareBatch(ctx, insertSQL, opts...)
	if err != nil {
		return err
	}
	defer batch.Close()
	if err := fn(batch); err != nil {
		return err
	}
	return batch.Send()
}

// InsertStructs appends each struct as a row via AppendStruct, then Send().
func (c *Client) InsertStructs(ctx context.Context, insertSQL string, rows ...any) error {
	if len(rows) == 0 {
		return nil
	}
	return c.InsertBatch(ctx, insertSQL, func(b driver.Batch) error {
		for _, row := range rows {
			if err := b.AppendStruct(row); err != nil {
				return err
			}
		}
		return nil
	})
}

// InsertColumnar appends whole columns (already columnar layout) then Send().
// columns[i] is the value slice for column index i (must match INSERT column order).
func (c *Client) InsertColumnar(ctx context.Context, insertSQL string, columns ...any) error {
	if len(columns) == 0 {
		return nil
	}
	return c.InsertBatch(ctx, insertSQL, func(b driver.Batch) error {
		for i, col := range columns {
			if err := b.Column(i).Append(col); err != nil {
				return err
			}
		}
		return nil
	})
}

// AsyncExec runs Exec under async insert settings.
func (c *Client) AsyncExec(ctx context.Context, wait bool, query string, args ...any) error {
	return c.Exec(AsyncContext(ctx, wait), query, args...)
}

// AsyncInsertBatch runs InsertBatch under async insert settings.
func (c *Client) AsyncInsertBatch(ctx context.Context, wait bool, insertSQL string, fn func(batch driver.Batch) error, opts ...driver.PrepareBatchOption) error {
	return c.InsertBatch(AsyncContext(ctx, wait), insertSQL, fn, opts...)
}

// FlushingInsertBatch prepares a long-lived batch with WithReleaseConnection,
// calling flush every flushEvery appended rows (Flush keeps batch usable).
// A final Send() is always performed.
func (c *Client) FlushingInsertBatch(ctx context.Context, insertSQL string, flushEvery int, fn func(batch driver.Batch) error) error {
	opts := []driver.PrepareBatchOption{driver.WithReleaseConnection()}
	batch, err := c.PrepareBatch(ctx, insertSQL, opts...)
	if err != nil {
		return err
	}
	defer batch.Close()

	wrapped := &countingBatch{Batch: batch, flushEvery: flushEvery}
	if err := fn(wrapped); err != nil {
		return err
	}
	return batch.Send()
}

type countingBatch struct {
	driver.Batch
	flushEvery int
	n          int
}

func (b *countingBatch) Append(v ...any) error {
	if err := b.Batch.Append(v...); err != nil {
		return err
	}
	b.n++
	if b.flushEvery > 0 && b.n%b.flushEvery == 0 {
		return b.Batch.Flush()
	}
	return nil
}

func (b *countingBatch) AppendStruct(v any) error {
	if err := b.Batch.AppendStruct(v); err != nil {
		return err
	}
	b.n++
	if b.flushEvery > 0 && b.n%b.flushEvery == 0 {
		return b.Batch.Flush()
	}
	return nil
}
