//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

// Package config provides functions and types to define config
// objects and load and save them to TOML files.
package config

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// Defaults creates a default config from the given
// default config data (usually statically embedded).
func Defaults[C any](cfg *C, defaultsData []byte) (*C, error) {
	decoder := toml.NewDecoder(bytes.NewReader(defaultsData)).DisallowUnknownFields()
	err := decoder.Decode(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal config defaults (cause: %w)", err)
	}
	return cfg, nil
}

// Load loads a config from a file. Before loading
// the config from the given path, the config object
// is initialized using the given default data.
//
// If the strict flag is set non-matching fields
// will cause errors. Otherwise they are silently
// ignored.
func Load[C any](cfg *C, path string, defaultsData []byte, strict bool) (*C, error) {
	logger := slog.With(slog.String("path", path))
	logger.Info("loading config")
	_, err := Defaults(cfg, defaultsData)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file '%s' (cause: %w)", path, err)
	}
	defer file.Close()
	decoder := toml.NewDecoder(file)
	if strict {
		decoder = decoder.DisallowUnknownFields()
	}
	err = decoder.Decode(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal config file '%s' (cause: %w)", path, err)
	}
	return cfg, nil
}

// Save saves the given config object to the given path.
func Save(cfg any, path string, perm os.FileMode) error {
	logger := slog.With(slog.String("path", path))
	logger.Info("saving config")
	data, err := toml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config (cause: %w)", err)
	}
	if err := os.WriteFile(path, data, perm); err != nil {
		return fmt.Errorf("failed to write config file '%s' (cause: %w)", path, err)
	}
	return nil
}
