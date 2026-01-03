package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config holds user preferences
type Config struct {
	RefreshInterval int    `yaml:"refresh_interval"` // seconds
	Favorites       []int  `yaml:"favorites"`
	WatchedPorts    []int  `yaml:"watched_ports"`
	UI              UIConfig `yaml:"ui"`
}

// UIConfig holds UI preferences
type UIConfig struct {
	Theme       string `yaml:"theme"`        // "dark" or "light"
	DefaultView string `yaml:"default_view"` // "flat" or "tree"
}

// DefaultConfig returns config with sensible defaults
func DefaultConfig() Config {
	return Config{
		RefreshInterval: 2,
		Favorites:       []int{},
		WatchedPorts:    []int{},
		UI: UIConfig{
			Theme:       "dark",
			DefaultView: "flat",
		},
	}
}

// ConfigPath returns the path to the config file
func ConfigPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		configDir = filepath.Join(home, ".config")
	}

	return filepath.Join(configDir, "portkiller", "config.yaml"), nil
}

// Load reads config from disk, returning defaults if not found
func Load() (Config, error) {
	path, err := ConfigPath()
	if err != nil {
		return DefaultConfig(), nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
		return Config{}, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// Save writes config to disk
func Save(cfg Config) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}

	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
