package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.yaml")
	cfg := Default()
	cfg.DNS.CNAME = "edge.example.com"

	if err := Write(path, cfg, false); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o644 {
		t.Fatalf("config permissions: %v, %v", info, err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.DNS.CNAME != cfg.DNS.CNAME {
		t.Fatalf("got cname %q", loaded.DNS.CNAME)
	}
	expectedDB := filepath.Join(filepath.Dir(path), cfg.Database.Path)
	if loaded.Database.Path != expectedDB {
		t.Fatalf("got database path %q, want %q", loaded.Database.Path, expectedDB)
	}
}

func TestLoadRejectsUnknownFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("unknown: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected unknown field error")
	}
}

func TestLoadAppliesEnvironmentOverrides(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := Write(path, Default(), false); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VINES_DNS_CNAME", "Edge.Example.COM.")
	t.Setenv("VINES_DNS_IPV6", "2606:4700:4700::1111")
	t.Setenv("VINES_DNS_AUTO_DETECT", "false")

	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.DNS.CNAME != "edge.example.com" || loaded.DNS.IPv6 != "2606:4700:4700::1111" || loaded.DNS.AutoDetect {
		t.Fatalf("environment overrides were not applied: %#v", loaded.DNS)
	}
}
