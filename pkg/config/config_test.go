package config

import (
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.toml")

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.APIKey != "" {
		t.Errorf("expected empty APIKey, got %q", cfg.APIKey)
	}
	if len(cfg.Languages) != 2 || cfg.Languages[0] != "EN" || cfg.Languages[1] != "DE" {
		t.Errorf("expected [EN DE], got %v", cfg.Languages)
	}
}

func TestSaveConfig(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.toml")

	cfg := &Config{
		APIKey:    "test-key",
		Languages: []string{"FR", "DE"},
	}

	err := cfg.Save(cfgPath)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load() after Save() error = %v", err)
	}
	if loaded.APIKey != "test-key" {
		t.Errorf("APIKey = %q, want %q", loaded.APIKey, "test-key")
	}
}
