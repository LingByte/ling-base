// Copyright (c) 2026 LingByte. All rights reserved.
// SPDX-License-Identifier: MIT

package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBootstrap_FlattenYAML_AndDotEnv(t *testing.T) {
	root := t.TempDir()
	cfgDir := filepath.Join(root, "config")
	require.NoError(t, os.MkdirAll(cfgDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "config.yaml"), []byte(`
addr: ":9003"
server:
  name: yaml-name
db:
  driver: mysql
`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, ".env"), []byte("DSN=from-dotenv\n"), 0o644))

	cwd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(root))
	t.Cleanup(func() { _ = os.Chdir(cwd) })

	PurgeStoreForTest()
	res, err := Bootstrap(BootstrapOptions{Mode: "dev", AlsoLoadDotEnv: true})
	require.NoError(t, err)
	require.NotEmpty(t, res.Files)

	v, ok := LookupFileValue("ADDR")
	require.True(t, ok)
	assert.Equal(t, ":9003", v)

	v, ok = LookupFileValue("SERVER_NAME")
	require.True(t, ok)
	assert.Equal(t, "yaml-name", v)

	v, ok = LookupFileValue("DB_DRIVER")
	require.True(t, ok)
	assert.Equal(t, "mysql", v)

	v, ok = LookupFileValue("DSN")
	require.True(t, ok)
	assert.Equal(t, "from-dotenv", v)
}

func TestBootstrap_ModeOverride(t *testing.T) {
	root := t.TempDir()
	cfgDir := filepath.Join(root, "config")
	require.NoError(t, os.MkdirAll(cfgDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "config.yaml"), []byte("addr: \":1\"\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "config.prod.yaml"), []byte("addr: \":2\"\n"), 0o644))

	cwd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(root))
	t.Cleanup(func() { _ = os.Chdir(cwd) })

	PurgeStoreForTest()
	_, err = Bootstrap(BootstrapOptions{Mode: "production", AlsoLoadDotEnv: false})
	require.NoError(t, err)
	v, ok := LookupFileValue("ADDR")
	require.True(t, ok)
	assert.Equal(t, ":2", v)
}
