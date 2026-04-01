package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	defaultTimeout  = 30 * time.Second
	defaultCacheTTL = 5 * time.Minute
)

// Config holds the plugin configuration.
type Config struct {
	// ConfigBaseDir is injected by DMR (absolute directory of the main config file)
	ConfigBaseDir string `json:"config_base_dir"`

	// BaseURL is the RSSHub server address (optional)
	BaseURL string `json:"base_url"`

	// SubscriptionsFile is the path to the subscriptions JSON file
	SubscriptionsFile string `json:"subscriptions_file"`

	// Timeout for HTTP requests
	Timeout string `json:"timeout"`

	// CacheTTL for RSS content caching
	CacheTTL string `json:"cache_ttl"`
}

func defaultConfig() Config {
	return Config{
		Timeout:  "30s",
		CacheTTL: "5m",
	}
}

func parseConfig(m map[string]any) (Config, error) {
	cfg := defaultConfig()

	if v, ok := m["config_base_dir"].(string); ok {
		cfg.ConfigBaseDir = v
	}
	if v, ok := m["base_url"].(string); ok {
		cfg.BaseURL = v
	}
	if v, ok := m["subscriptions_file"].(string); ok {
		cfg.SubscriptionsFile = v
	}
	if v, ok := m["timeout"].(string); ok {
		cfg.Timeout = v
	}
	if v, ok := m["cache_ttl"].(string); ok {
		cfg.CacheTTL = v
	}

	return cfg, nil
}

func (c Config) timeout() time.Duration {
	if c.Timeout == "" {
		return defaultTimeout
	}
	d, err := time.ParseDuration(c.Timeout)
	if err != nil {
		return defaultTimeout
	}
	return d
}

func (c Config) cacheTTL() time.Duration {
	if c.CacheTTL == "" {
		return defaultCacheTTL
	}
	d, err := time.ParseDuration(c.CacheTTL)
	if err != nil {
		return defaultCacheTTL
	}
	return d
}

// resolveSubscriptionsFile resolves the subscriptions file path.
// Supports ~ expansion and relative paths based on config_base_dir.
func (c Config) resolveSubscriptionsFile() (string, error) {
	path := strings.TrimSpace(c.SubscriptionsFile)
	if path == "" {
		return "", fmt.Errorf("subscriptions_file is required")
	}

	// Expand ~ to home directory
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("expand ~: %w", err)
		}
		path = filepath.Join(home, path[2:])
	}

	// If absolute, use as-is
	if filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}

	// Relative path: join with config_base_dir
	base := strings.TrimSpace(c.ConfigBaseDir)
	if base != "" {
		return filepath.Clean(filepath.Join(base, path)), nil
	}

	// Fallback: make absolute from current directory
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve path: %w", err)
	}
	return abs, nil
}
