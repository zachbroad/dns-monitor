package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.yaml")
	if err := writeFile(path, "targets: []\n"); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Interval != 60*time.Second {
		t.Errorf("Interval default = %v, want 60s", c.Interval)
	}
	if c.Listen != ":8080" {
		t.Errorf("Listen default = %q, want :8080", c.Listen)
	}
	if c.DBPath != "dns-monitor.db" {
		t.Errorf("DBPath default = %q", c.DBPath)
	}
}

func TestLoadValues(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.yaml")
	yaml := `
interval: 10s
listen: :9090
db_path: /tmp/x.db
targets:
  - name: example
    host: example.com
    type: A
    expect:
      - 1.2.3.4
`
	if err := writeFile(path, yaml); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Interval != 10*time.Second {
		t.Errorf("Interval = %v", c.Interval)
	}
	if c.Listen != ":9090" {
		t.Errorf("Listen = %q", c.Listen)
	}
	if c.DBPath != "/tmp/x.db" {
		t.Errorf("DBPath = %q", c.DBPath)
	}
	if len(c.Targets) != 1 {
		t.Fatalf("Targets len = %d", len(c.Targets))
	}
	got := c.Targets[0]
	want := Target{Name: "example", Host: "example.com", Type: "A", Expect: []string{"1.2.3.4"}}
	if got.Name != want.Name || got.Host != want.Host || got.Type != want.Type {
		t.Errorf("Target = %+v, want %+v", got, want)
	}
	if len(got.Expect) != 1 || got.Expect[0] != "1.2.3.4" {
		t.Errorf("Expect = %v", got.Expect)
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load("/nonexistent/path/nope.yaml"); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.yaml")
	if err := writeFile(path, "::::not yaml"); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for invalid yaml")
	}
}

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}
