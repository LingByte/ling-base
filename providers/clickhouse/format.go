// Copyright (c) 2026 LingByte. All rights reserved.
// SPDX-License-Identifier: MIT

package clickhouse

import (
	"context"
	"fmt"
	"io"
)

// Common ClickHouse output/input format names.
const (
	FormatJSONEachRow   = "JSONEachRow"
	FormatJSON          = "JSON"
	FormatCSV           = "CSV"
	FormatCSVWithNames  = "CSVWithNames"
	FormatTSV           = "TSV"
	FormatTSVWithNames  = "TSVWithNames"
	FormatParquet       = "Parquet"
	FormatNative        = "Native"
	FormatArrow         = "Arrow"
	FormatProtobuf      = "Protobuf"
)

// QueryFormat streams a query result encoded in the given ClickHouse format.
// HTTP protocol only (experimental in clickhouse-go). Caller must Close the stream.
func (c *Client) QueryFormat(ctx context.Context, format, query string, args ...any) (io.ReadCloser, error) {
	if c == nil || c.conn == nil {
		return nil, fmt.Errorf("clickhouse: nil client")
	}
	return c.conn.QueryFormat(ctx, format, query, args...)
}

// InsertFormat streams pre-encoded payload bytes into an INSERT (HTTP only).
func (c *Client) InsertFormat(ctx context.Context, format, query string, data io.Reader) error {
	if c == nil || c.conn == nil {
		return fmt.Errorf("clickhouse: nil client")
	}
	return c.conn.InsertFormat(ctx, format, query, data)
}

// QueryJSONEachRow is QueryFormat with FormatJSONEachRow.
func (c *Client) QueryJSONEachRow(ctx context.Context, query string, args ...any) (io.ReadCloser, error) {
	return c.QueryFormat(ctx, FormatJSONEachRow, query, args...)
}

// InsertJSONEachRow is InsertFormat with FormatJSONEachRow.
func (c *Client) InsertJSONEachRow(ctx context.Context, query string, data io.Reader) error {
	return c.InsertFormat(ctx, FormatJSONEachRow, query, data)
}
