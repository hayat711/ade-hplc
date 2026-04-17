// Package config provides configuration management for ADE
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
)

// Config represents the application configuration
type Config struct {
	DataDirs       []string `json:"data_dirs"`
	OutputDir      string   `json:"output_dir"`
	OutputFormats  []string `json:"output_formats"`
	ChannelFilter  string   `json:"channel_filter"`
	ExcludePattern []string `json:"exclude_pattern"`
	MaxWorkers     int      `json:"max_workers"`
}

// New creates a new configuration with default values
func New() *Config {
	return &Config{
		DataDirs:       getDefaultDataDirs(),
		OutputDir:      "output",
		OutputFormats:  []string{"cbor", "json"},
		ChannelFilter:  "DAD1A",
		ExcludePattern: []string{"wash", "bl", "blank"},
		MaxWorkers:     runtime.NumCPU(),
	}
}

// LoadFromFile loads configuration from a JSON file
func LoadFromFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Set defaults for zero values
	if cfg.MaxWorkers == 0 {
		cfg.MaxWorkers = runtime.NumCPU()
	}
	if len(cfg.OutputFormats) == 0 {
		cfg.OutputFormats = []string{"cbor", "json", "mocca2"}
	}
	if cfg.OutputDir == "" {
		cfg.OutputDir = "output"
	}

	return &cfg, nil
}

// LoadOrCreate loads configuration from file or creates default if not found
func LoadOrCreate(path string) (*Config, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		cfg := New()
		if err := cfg.SaveToFile(path); err != nil {
			return nil, fmt.Errorf("failed to create default config: %w", err)
		}
		return cfg, nil
	}

	return LoadFromFile(path)
}

// SaveToFile saves the configuration to a JSON file
func (c *Config) SaveToFile(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if len(c.DataDirs) == 0 {
		return fmt.Errorf("no data directories specified")
	}

	if c.OutputDir == "" {
		return fmt.Errorf("output directory not specified")
	}

	if len(c.OutputFormats) == 0 {
		return fmt.Errorf("no output formats specified")
	}

	for _, format := range c.OutputFormats {
		if !isValidFormat(format) {
			return fmt.Errorf("unsupported output format: %s", format)
		}
	}

	if c.MaxWorkers < 1 {
		c.MaxWorkers = runtime.NumCPU()
	}

	return nil
}

// Clone creates a deep copy of the configuration
func (c *Config) Clone() *Config {
	clone := &Config{
		DataDirs:       make([]string, len(c.DataDirs)),
		OutputFormats:  make([]string, len(c.OutputFormats)),
		ExcludePattern: make([]string, len(c.ExcludePattern)),
		OutputDir:      c.OutputDir,
		ChannelFilter:  c.ChannelFilter,
		MaxWorkers:     c.MaxWorkers,
	}

	copy(clone.DataDirs, c.DataDirs)
	copy(clone.OutputFormats, c.OutputFormats)
	copy(clone.ExcludePattern, c.ExcludePattern)

	return clone
}

// SetDataDir sets a single data directory (convenience method)
func (c *Config) SetDataDir(dir string) {
	c.DataDirs = []string{dir}
}

// AddDataDir adds a data directory to the list
func (c *Config) AddDataDir(dir string) {
	c.DataDirs = append(c.DataDirs, dir)
}

// SetOutputFormat sets a single output format (convenience method)
func (c *Config) SetOutputFormat(format string) {
	c.OutputFormats = []string{format}
}

// AddOutputFormat adds an output format to the list
func (c *Config) AddOutputFormat(format string) {
	c.OutputFormats = append(c.OutputFormats, format)
}

func isValidFormat(format string) bool {
	validFormats := map[string]bool{
		"cbor": true,
		"json": true,
		"csv":  true,
		"mocca2": true,
	}
	return validFormats[format]
}