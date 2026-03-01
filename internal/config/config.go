package config

import (
	"os"
	"strconv"
)

const (
	DefaultBaseURL = "https://chatjimmy.ai"
	DefaultTimeout = 30
)

// Config holds CLI configuration from flags and environment.
type Config struct {
	BaseURL  string
	Timeout  int
	NoStream bool
	Stats    bool
	NoLogo   bool
	JSON     bool
	Version  string
}

// Load returns config with env overrides.
func Load(version string) *Config {
	cfg := &Config{
		BaseURL:  DefaultBaseURL,
		Timeout:  DefaultTimeout,
		NoStream: false,
		Stats:    false,
		NoLogo:   false,
		JSON:     false,
		Version:  version,
	}
	if v := os.Getenv("CHATJIMMY_BASE_URL"); v != "" {
		cfg.BaseURL = v
	}
	if v := os.Getenv("CHATJIMMY_TIMEOUT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Timeout = n
		}
	}
	return cfg
}
