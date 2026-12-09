// Copyright (c) 2026 LingByte. All rights reserved.
// SPDX-License-Identifier: MIT

package config

import (
	"os"
	"path/filepath"
	"strings"
)

// BootstrapOptions controls layered file discovery for GetEnv consumers.
type BootstrapOptions struct {
	// Mode is the environment name (dev/prod/test). Empty skips env-specific files.
	Mode string
	// Dirs are searched in order for config.yaml / config.env (default: config/, .).
	Dirs []string
	// AlsoLoadDotEnv loads .env / .env.<mode> from the working directory into the store
	// without overwriting already-set OS env vars (default true when via BootstrapFileConfig).
	AlsoLoadDotEnv bool
	// OverwriteEnvVars writes loaded .env values into os.Environ (default false).
	OverwriteEnvVars bool
}

// BootstrapResult reports which files were applied.
type BootstrapResult struct {
	Files []string
}

// Bootstrap discovers YAML/.env config files and merges them into the file store.
//
// Precedence within Bootstrap (later wins in the store):
//  1. config.yaml / config.env (first matching dir)
//  2. config.<mode>.yaml / config.<mode>.env
//  3. .env then .env.<mode> when AlsoLoadDotEnv
//
// OS process env always wins at read time over the file store.
func Bootstrap(opts BootstrapOptions) (BootstrapResult, error) {
	var out BootstrapResult
	dirs := opts.Dirs
	if len(dirs) == 0 {
		dirs = defaultBootstrapDirs()
	}
	mode := strings.TrimSpace(opts.Mode)
	modeFile := mode
	switch strings.ToLower(mode) {
	case "production", "prod":
		modeFile = "prod"
	case "development", "dev":
		modeFile = "dev"
	case "test", "testing":
		modeFile = "test"
	}

	format := FormatAuto
	baseDir := ""
	for _, dir := range dirs {
		for _, f := range []Format{FormatYAML, FormatENV} {
			p := filepath.Join(dir, "config"+extFor(f))
			if exists(p) {
				format = f
				baseDir = dir
				break
			}
		}
		if baseDir != "" {
			break
		}
	}

	if baseDir != "" {
		base := filepath.Join(baseDir, "config"+extFor(format))
		if err := applyBootstrapFile(base, format, opts.OverwriteEnvVars); err != nil {
			return out, err
		}
		out.Files = append(out.Files, base)

		if modeFile != "" {
			envPath := filepath.Join(baseDir, "config."+modeFile+extFor(format))
			if exists(envPath) {
				if err := applyBootstrapFile(envPath, format, opts.OverwriteEnvVars); err != nil {
					return out, err
				}
				out.Files = append(out.Files, envPath)
			}
		}
	}

	if opts.AlsoLoadDotEnv {
		for _, name := range []string{".env", ".env." + modeFile} {
			if strings.TrimSpace(name) == ".env." {
				continue
			}
			if !exists(name) {
				continue
			}
			if err := loadENVFile(name, opts.OverwriteEnvVars); err != nil {
				return out, err
			}
			out.Files = append(out.Files, name)
		}
	}

	return out, nil
}

func applyBootstrapFile(path string, format Format, overwrite bool) error {
	switch format {
	case FormatYAML:
		return FlattenYAMLFile(path)
	case FormatENV:
		return loadENVFile(path, overwrite)
	default:
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".yaml" || ext == ".yml" {
			return FlattenYAMLFile(path)
		}
		return loadENVFile(path, overwrite)
	}
}

func extFor(f Format) string {
	if f == FormatENV {
		return ".env"
	}
	return ".yaml"
}

// DefaultBootstrap loads config/ or ./ using SERVER_MODE from the process environment.
func DefaultBootstrap() (BootstrapResult, error) {
	mode := strings.TrimSpace(os.Getenv("SERVER_MODE"))
	return Bootstrap(BootstrapOptions{
		Mode:           mode,
		AlsoLoadDotEnv: true,
	})
}

// BootstrapFileConfig loads config.yaml / config.env (+ env-specific layers)
// and optional .env files into the shared file store, then exports unset keys
// into the process environment so GetEnv/LookupEnv can read them.
func BootstrapFileConfig(mode string) (BootstrapResult, error) {
	res, err := Bootstrap(BootstrapOptions{
		Mode:           mode,
		AlsoLoadDotEnv: true,
	})
	if err != nil {
		return res, err
	}
	ExportUnsetToEnviron()
	return res, nil
}

// defaultBootstrapDirs returns config/ and . from cwd, then walks parents so
// tests (cwd=package dir) and nested binaries still find repo config/.
func defaultBootstrapDirs() []string {
	dirs := []string{"config", "."}
	wd, err := os.Getwd()
	if err != nil || strings.TrimSpace(wd) == "" {
		return dirs
	}
	dir := filepath.Clean(wd)
	seen := map[string]struct{}{"config": {}, ".": {}}
	for {
		cand := filepath.Join(dir, "config")
		if _, ok := seen[cand]; !ok {
			if st, err := os.Stat(cand); err == nil && st != nil && st.IsDir() {
				dirs = append(dirs, cand)
				seen[cand] = struct{}{}
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return dirs
}
