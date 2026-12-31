// Package config loads JSON, TOML and YAML files into typed structs, with defaults,
// environment variable overrides and validation.
//
// Files are read from the directory in the CONFIG_PATH environment variable. If it's unset,
// internal/config inside the current Go module is used, or /etc/app outside of a module.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-playground/validator/v10"
	"github.com/jinzhu/configor"
	"github.com/samber/lo"
)

// LoadConfig loads files into a new T, which must be a struct, and validates the result.
// File names are relative to the config directory described in the package documentation.
//
// When a value is set in several files, the file listed first wins. Environment variables
// override all files, and `default` tags fill in whatever the files don't set. Files that don't
// exist are skipped without an error, so mark mandatory fields with `required:"true"` or
// `validate:"required"`.
//
// Example:
//
//	type AppConfig struct {
//	    Port int    `json:"port" env:"APP_PORT" default:"8080"`
//	    DSN  string `json:"dsn" env:"DB_DSN" validate:"required"`
//	}
//
//	cfg, err := config.LoadConfig[AppConfig]("app.json")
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

// getConfigPath returns the directory from which config files are loaded: CONFIG_PATH if it's set,
// then internal/config in the module containing the working directory, then /etc/app.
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
