// Copyright (c) 2026 LingByte. All rights reserved.
// SPDX-License-Identifier: MIT

package clickhouse

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	ch "github.com/ClickHouse/clickhouse-go/v2"
)

// Protocol selects the ClickHouse transport.
type Protocol string

const (
	ProtocolNative Protocol = "native" // default, port 9000 / 9440
	ProtocolHTTP   Protocol = "http"   // port 8123 / 8443
)

// Compression is the wire compression algorithm.
type Compression string

const (
	CompressionNone    Compression = "none"
	CompressionLZ4     Compression = "lz4"
	CompressionLZ4HC   Compression = "lz4hc"
	CompressionZSTD    Compression = "zstd"
	CompressionGZIP    Compression = "gzip"
	CompressionDeflate Compression = "deflate"
	CompressionBrotli  Compression = "br"
)

// ConnOpenStrategy selects how to pick among Addr entries.
type ConnOpenStrategy = ch.ConnOpenStrategy

const (
	ConnOpenInOrder = ch.ConnOpenInOrder
)

// ClientInfo identifies the application in system.query_log.
type ClientInfo = ch.ClientInfo

// ProductInfo is one ClientInfo.Products entry.
type ProductInfo struct {
	Name    string
	Version string
}

// Config is passed in by the application. This package never reads env vars.
type Config struct {
	// Addr is host:port list, e.g. []string{"127.0.0.1:9000"}.
	Addr []string
	// Database / Username / Password for Auth.
	Database string
	Username string
	Password string

	Protocol Protocol // empty => native

	// TLS enables TLS when non-nil. For HTTPS set ProtocolHTTP and TLS.
	TLS *tls.Config

	// GetJWT returns a JWT for ClickHouse Cloud auth (called per connection).
	GetJWT func(ctx context.Context) (string, error)

	Compression      Compression // empty => lz4
	CompressionLevel int         // gzip/deflate/brotli only; 0 => driver default

	DialTimeout      time.Duration
	ReadTimeout      time.Duration
	MaxExecutionTime time.Duration // connection-level query setting; 0 = unset

	MaxOpenConns         int
	MaxIdleConns         int
	ConnMaxLifetime      time.Duration
	ConnOpenStrategy     ConnOpenStrategy
	FreeBufOnConnRelease bool

	BlockBufferSize      uint8
	MaxCompressionBuffer int

	// HTTP-only options.
	HttpHeaders         map[string]string
	HttpUrlPath         string
	HttpMaxConnsPerHost int
	HTTPProxyURL        *url.URL
	TransportFunc       func(*http.Transport) (http.RoundTripper, error)

	// Dial hooks (advanced).
	DialContext  func(ctx context.Context, addr string) (net.Conn, error)
	DialStrategy func(ctx context.Context, connID int, options *ch.Options, dial ch.Dial) (ch.DialResult, error)

	// ClientInfo is appended to every connection for query_log attribution.
	ClientInfo ClientInfo
	// AppName / AppVersion are convenience fields merged into ClientInfo.Products.
	AppName    string
	AppVersion string

	// Settings applied on every connection (server query settings).
	Settings map[string]any

	// Logger prefers slog; Debug/Debugf kept for legacy clickhouse-go options.
	Logger *slog.Logger
	Debug  bool
	Debugf func(format string, v ...any)
}

func (c Config) validate() error {
	if len(c.Addr) == 0 {
		return fmt.Errorf("clickhouse: Addr required")
	}
	for _, a := range c.Addr {
		if strings.TrimSpace(a) == "" {
			return fmt.Errorf("clickhouse: Addr contains empty entry")
		}
	}
	return nil
}

func (c Config) compressionMethod() ch.CompressionMethod {
	switch Compression(strings.ToLower(string(c.Compression))) {
	case CompressionNone:
		return ch.CompressionNone
	case CompressionLZ4HC:
		return ch.CompressionLZ4HC
	case CompressionZSTD:
		return ch.CompressionZSTD
	case CompressionGZIP:
		return ch.CompressionGZIP
	case CompressionDeflate:
		return ch.CompressionDeflate
	case CompressionBrotli:
		return ch.CompressionBrotli
	default:
		return ch.CompressionLZ4
	}
}

func (c Config) toOptions() *ch.Options {
	proto := ch.Native
	switch Protocol(strings.ToLower(string(c.Protocol))) {
	case ProtocolHTTP, "https":
		proto = ch.HTTP
	}

	dial := c.DialTimeout
	if dial <= 0 {
		dial = 5 * time.Second
	}
	read := c.ReadTimeout
	if read <= 0 {
		read = 30 * time.Second
	}
	maxOpen := c.MaxOpenConns
	if maxOpen <= 0 {
		maxOpen = 10
	}
	maxIdle := c.MaxIdleConns
	if maxIdle <= 0 {
		maxIdle = 5
	}
	connLife := c.ConnMaxLifetime
	if connLife <= 0 {
		connLife = time.Hour
	}
	blockBuf := c.BlockBufferSize
	if blockBuf == 0 {
		blockBuf = 2
	}

	settings := ch.Settings{}
	for k, v := range c.Settings {
		settings[k] = v
	}
	if c.MaxExecutionTime > 0 {
		settings["max_execution_time"] = int(c.MaxExecutionTime.Seconds())
	}

	db := strings.TrimSpace(c.Database)
	if db == "" {
		db = "default"
	}

	clientInfo := c.ClientInfo
	if name := strings.TrimSpace(c.AppName); name != "" {
		clientInfo.Products = append(append([]struct {
			Name    string
			Version string
		}{}, clientInfo.Products...), struct {
			Name    string
			Version string
		}{Name: name, Version: strings.TrimSpace(c.AppVersion)})
	}

	opts := &ch.Options{
		Protocol:             proto,
		ClientInfo:           clientInfo,
		TLS:                  c.TLS,
		Addr:                 append([]string(nil), c.Addr...),
		Auth:                 ch.Auth{Database: db, Username: strings.TrimSpace(c.Username), Password: c.Password},
		GetJWT:               c.GetJWT,
		DialContext:          c.DialContext,
		DialStrategy:         c.DialStrategy,
		Debug:                c.Debug,
		Debugf:               c.Debugf,
		Logger:               c.Logger,
		Settings:             settings,
		DialTimeout:          dial,
		MaxOpenConns:         maxOpen,
		MaxIdleConns:         maxIdle,
		ConnMaxLifetime:      connLife,
		ConnOpenStrategy:     c.ConnOpenStrategy,
		FreeBufOnConnRelease: c.FreeBufOnConnRelease,
		HttpHeaders:          cloneStringMap(c.HttpHeaders),
		HttpUrlPath:          c.HttpUrlPath,
		HttpMaxConnsPerHost:  c.HttpMaxConnsPerHost,
		BlockBufferSize:      blockBuf,
		MaxCompressionBuffer: c.MaxCompressionBuffer,
		HTTPProxyURL:         c.HTTPProxyURL,
		TransportFunc:        c.TransportFunc,
		ReadTimeout:          read,
		Compression: &ch.Compression{
			Method: c.compressionMethod(),
			Level:  c.CompressionLevel,
		},
	}
	return opts
}

func cloneStringMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
