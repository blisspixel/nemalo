package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWave51CoversEnvPrecedence(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	if err := os.WriteFile(cfgPath, []byte(`{"covers":"off"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(cfgPath, true, environment(map[string]string{"NEMALO_COVERS": "ON"}), Config{})
	if err != nil {
		t.Fatal(err)
	}
	if c.Covers != "on" {
		t.Fatalf("expected NEMALO_COVERS=ON to override file off, got %q", c.Covers)
	}

	if err := os.WriteFile(cfgPath, []byte(`{"covers":"on"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err = Load(cfgPath, true, environment(map[string]string{"NEMALO_COVERS": "OFF"}), Config{})
	if err != nil {
		t.Fatal(err)
	}
	if c.Covers != "off" {
		t.Fatalf("expected NEMALO_COVERS=OFF to override file on, got %q", c.Covers)
	}

	if _, err := Load(cfgPath, true, environment(map[string]string{"NEMALO_COVERS": "maybe"}), Config{}); err == nil {
		t.Fatal("expected invalid NEMALO_COVERS value to fail")
	}
}
