package config

import (
	"os"

	"github.com/BurntSushi/toml"
)

type Config struct {
	APIKey        string   `toml:"api_key"`
	Languages     []string `toml:"languages"`
	DisplayServer string   `toml:"display_server"`
	LogLevel      string   `toml:"log_level"`
}

func DefaultConfig() *Config {
	return &Config{
		Languages:     []string{"EN", "DE"},
		DisplayServer: "auto",
		LogLevel:      "info",
	}
}

func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	if _, err := os.Stat(path); os.IsNotExist(err) {
		cfg.Save(path)
		return cfg, nil
	}

	_, err := toml.DecodeFile(path, cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Save(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := toml.NewEncoder(f)
	return enc.Encode(c)
}
