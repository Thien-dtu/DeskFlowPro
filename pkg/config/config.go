package config

import (
	"os"

	"github.com/BurntSushi/toml"
)

// Config represents the application configuration
type Config struct {
	Server    ServerConfig    `toml:"server"`
	Client    ClientConfig    `toml:"client"`
	Screen    ScreenConfig    `toml:"screen"`
	Clipboard ClipboardConfig `toml:"clipboard"`
}

// ServerConfig contains server-specific settings
type ServerConfig struct {
	Address string `toml:"address"`
	Port    int    `toml:"port"`
}

// ClientConfig contains client-specific settings
type ClientConfig struct {
	ServerAddress string `toml:"server_address"`
	ServerPort    int    `toml:"server_port"`
}

// ScreenConfig contains screen edge detection settings
type ScreenConfig struct {
	Edge          string `toml:"edge"`           // left, right, top, bottom
	EdgeThreshold int    `toml:"edge_threshold"` // pixels from edge
}

// ClipboardConfig contains clipboard sync settings
type ClipboardConfig struct {
	Enabled      bool `toml:"enabled"`
	SyncInterval int  `toml:"sync_interval"` // milliseconds
}

// Load reads configuration from a TOML file
func Load(path string) (*Config, error) {
	var config Config

	// Set defaults
	config.Server.Address = "0.0.0.0"
	config.Server.Port = 24800
	config.Client.ServerPort = 24800
	config.Screen.Edge = "right"
	config.Screen.EdgeThreshold = 5
	config.Clipboard.Enabled = true
	config.Clipboard.SyncInterval = 500

	// Try to load config file
	if _, err := os.Stat(path); err == nil {
		if _, err := toml.DecodeFile(path, &config); err != nil {
			return nil, err
		}
	}

	return &config, nil
}

// Save writes configuration to a TOML file
func (c *Config) Save(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	encoder := toml.NewEncoder(f)
	return encoder.Encode(c)
}
