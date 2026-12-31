// Package config provides utilities for loading structured configuration from
// files into typed Go structs. It supports JSON, TOML, YAML, and environment
// variable overrides via the configor library.
//
// The config directory is resolved from the CONFIG_PATH environment variable;
// if that variable is unset, it falls back to the directory of this source
// file so the package works out-of-the-box without any runtime configuration.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-playground/validator/v10"
	"github.com/jinzhu/configor"
	"github.com/samber/lo"
)

// LoadConfig loads one or more config files into a value of type T and returns
// a pointer to the populated struct. File paths are relative to the config
// directory (see getConfigLocation). Multiple files are merged in order, with
// later files taking precedence. Environment variables can override any field
// according to configor conventions.
//
// Example:
//
//	type AppConfig struct {
//	    Port int    `json:"port"`
//	    DSN  string `json:"dsn"`
//	}
//
//	cfg, err := config.LoadConfig[AppConfig]("app.yaml")
func LoadConfig[T any](files ...string) (*T, error) {
	cfgPath, err := getConfigPath()
	if err != nil {
		return nil, fmt.Errorf("failed to find the config path location: %w", err)
	}
	configLoader := configor.New(&configor.Config{
		Debug:   false,
		Verbose: false,
		Silent:  true,
	})
	var config T
	files = lo.Map(files, func(item string, _ int) string {
		return fmt.Sprintf("%s/%s", cfgPath, item)
	})
	err = configLoader.Load(&config, files...)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	err = validator.New(validator.WithRequiredStructEnabled()).Struct(config)
	if err != nil {
		return nil, fmt.Errorf("failed validating config: %w", err)
	}

	return &config, nil
}

// getConfigPath returns the directory from which config files are loaded.
// It checks the CONFIG_PATH environment variable first; if unset it falls back
// to the directory that contains this source file, which makes the package
// self-contained when config files are bundled alongside the binary source.
func getConfigPath() (string, error) {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath != "" {
		return configPath, nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get working directory: %w", err)
	}
	if root, ok := findModuleRoot(cwd); ok {
		return filepath.Join(root, "internal/config"), nil
	}

	return "/etc/app", nil
}

func findModuleRoot(dir string) (string, bool) {
	for {
		info, err := os.Stat(filepath.Join(dir, "go.mod"))
		if err == nil && !info.IsDir() {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir { // reached the filesystem root
			return "", false
		}
		dir = parent
	}
}
