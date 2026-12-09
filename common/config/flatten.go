// Copyright (c) 2026 LingByte. All rights reserved.
// SPDX-License-Identifier: MIT

package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// FlattenYAMLFile reads a YAML document and stores flattened UPPER_SNAKE keys
// into the file-backed env store (for GetEnv / LookupEnv / struct env tags).
// Nested maps become PREFIX_CHILD (e.g. server.port → SERVER_PORT).
func FlattenYAMLFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return nil
	}
	var root any
	if err := yaml.Unmarshal(data, &root); err != nil {
		return fmt.Errorf("yaml unmarshal: %w", err)
	}
	flattenIntoStore("", root)
	return nil
}

func flattenIntoStore(prefix string, v any) {
	switch t := v.(type) {
	case map[string]any:
		for k, child := range t {
			key := normalizeFlatKey(k)
			next := key
			if prefix != "" {
				next = prefix + "_" + key
			}
			flattenIntoStore(next, child)
		}
	case map[any]any:
		for k, child := range t {
			key := normalizeFlatKey(fmt.Sprint(k))
			next := key
			if prefix != "" {
				next = prefix + "_" + key
			}
			flattenIntoStore(next, child)
		}
	case []any:
		parts := make([]string, 0, len(t))
		for _, item := range t {
			parts = append(parts, fmt.Sprint(item))
		}
		if prefix != "" {
			envStore.Set(prefix, strings.Join(parts, ","))
		}
	case nil:
		return
	default:
		if prefix == "" {
			return
		}
		envStore.Set(prefix, stringifyYAMLScalar(t))
	}
}

func normalizeFlatKey(k string) string {
	k = strings.TrimSpace(k)
	k = strings.ReplaceAll(k, "-", "_")
	k = strings.ReplaceAll(k, ".", "_")
	return strings.ToUpper(k)
}

func stringifyYAMLScalar(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case bool:
		return strconv.FormatBool(x)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		if x == float64(int64(x)) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	default:
		return fmt.Sprint(v)
	}
}

// LookupFileValue returns a value from the file-backed store (YAML flatten / .env).
func LookupFileValue(key string) (string, bool) {
	return envStore.Get(key)
}

// SetFileValue sets a key in the file-backed store (does not touch OS env).
func SetFileValue(key, val string) { envStore.Set(key, val) }

// PurgeStoreForTest clears the file-backed env store (tests only).
func PurgeStoreForTest() { envStore.Purge() }

// ExportUnsetToEnviron copies file-store keys into the process environment when
// the OS key is not already set. Used after Bootstrap so GetEnv / LookupEnv
// consumers can see flattened YAML without overwriting real process env.
func ExportUnsetToEnviron() {
	envStore.mu.RLock()
	defer envStore.mu.RUnlock()
	for k, v := range envStore.data {
		if _, ok := os.LookupEnv(k); ok {
			continue
		}
		_ = os.Setenv(k, v)
	}
}
