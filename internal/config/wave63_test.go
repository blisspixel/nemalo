package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadQuietPrecedenceAndValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"quiet":true}`), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path, true, func(string) string { return "" }, Config{})
	if err != nil {
		t.Fatalf("Load from file: %v", err)
	}
	if !cfg.Quiet {
		t.Fatal("expected quiet=true from config file")
	}

	cfg, err = Load(path, true, func(k string) string {
		if k == "NEMALO_QUIET" {
			return "off"
		}
		return ""
	}, Config{})
	if err != nil {
		t.Fatalf("Load with NEMALO_QUIET=off: %v", err)
	}
	if cfg.Quiet {
		t.Fatal("expected NEMALO_QUIET=off to override config file")
	}

	cfg, err = Load(path, true, func(k string) string {
		if k == "NEMALO_QUIET" {
			return "false"
		}
		return ""
	}, Config{Quiet: true})
	if err != nil {
		t.Fatalf("Load with Quiet override: %v", err)
	}
	if !cfg.Quiet {
		t.Fatal("expected Config{Quiet: true} override to win over env")
	}

	if _, err := Load(path, true, func(k string) string {
		if k == "NEMALO_QUIET" {
			return "maybe"
		}
		return ""
	}, Config{}); err == nil {
		t.Fatal("expected error for invalid NEMALO_QUIET")
	}
}
