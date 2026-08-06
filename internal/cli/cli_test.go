package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestMappingCommands(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.yaml")

	run(t, configPath, "config", "init")
	output := run(t, configPath, "add", "Go.Example.COM.", "https://example.net/watch?v=1")
	if !strings.Contains(output, "Added go.example.com") {
		t.Fatalf("unexpected add output: %s", output)
	}
	output = run(t, configPath, "get", "go.example.com")
	if !strings.Contains(output, "https://example.net/watch?v=1") {
		t.Fatalf("unexpected get output: %s", output)
	}
	run(t, configPath, "update", "go.example.com", "--destination", "https://example.net/new", "--status", "301", "--disable")
	output = run(t, configPath, "list")
	if !strings.Contains(output, "https://example.net/new") || !strings.Contains(output, "301") || !strings.Contains(output, "false") {
		t.Fatalf("unexpected list output: %s", output)
	}
	run(t, configPath, "remove", "go.example.com")
	output = run(t, configPath, "list")
	if strings.Contains(output, "go.example.com") {
		t.Fatalf("mapping was not removed: %s", output)
	}
}

func run(t *testing.T, configPath string, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := newRootCmd(strings.NewReader(""), &stdout, &stderr, configPath)
	cmd.SetArgs(args)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("vines %v: %v; stderr: %s", args, err, stderr.String())
	}
	return stdout.String()
}
