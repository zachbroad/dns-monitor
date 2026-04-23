package monitor

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zachbroad/dns-monitor/internal/config"
	"github.com/zachbroad/dns-monitor/internal/store"
)

func TestIpNetwork(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"A", "ip4"},
		{"AAAA", "ip6"},
		{"CNAME", "ip4"},
		{"", "ip4"},
	}
	for _, tc := range tests {
		if got := ipNetwork(tc.in); got != tc.want {
			t.Errorf("ipNetwork(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestErrUnsupported(t *testing.T) {
	e := errUnsupported("FOO")
	if !strings.Contains(e.Error(), "FOO") {
		t.Errorf("error = %q", e.Error())
	}
	if !strings.Contains(e.Error(), "unsupported") {
		t.Errorf("error = %q", e.Error())
	}
}

func TestResolveUnsupportedType(t *testing.T) {
	c := Resolve(context.Background(), config.Target{
		Name: "t", Host: "example.com", Type: "bogus",
	})
	if c.Error == "" {
		t.Fatal("expected error for unsupported type")
	}
	if !strings.Contains(c.Error, "unsupported") {
		t.Errorf("error = %q", c.Error)
	}
	if c.Target != "t" || c.Host != "example.com" {
		t.Errorf("unexpected check: %+v", c)
	}
	if c.Type != "BOGUS" {
		t.Errorf("Type not upcased: %q", c.Type)
	}
	if c.CheckedAt.IsZero() {
		t.Error("CheckedAt not set")
	}
}

func TestResolveLowercaseTypeUpcased(t *testing.T) {
	// Use a name that definitely won't resolve to avoid network flakiness;
	// we only care about the Type field being normalized.
	c := Resolve(context.Background(), config.Target{
		Name: "x", Host: "invalid.invalid", Type: "a",
	})
	if c.Type != "A" {
		t.Errorf("Type = %q, want A", c.Type)
	}
}

func TestResolveContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := Resolve(ctx, config.Target{Name: "t", Host: "example.com", Type: "A"})
	// Either an error populated, or no result; we just want it not to panic
	// and to set bookkeeping fields.
	if c.Target != "t" {
		t.Errorf("Target = %q", c.Target)
	}
}

func TestRunStopsOnContextCancel(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "m.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer s.Close()

	cfg := &config.Config{
		Interval: time.Hour, // effectively only the initial pass
		Targets: []config.Target{
			{Name: "bad", Host: "invalid.invalid", Type: "unsupported"},
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Run(ctx, cfg, s) }()

	// Give it a moment to run the initial checkAll.
	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run returned err: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop after context cancel")
	}

	// The initial pass should have inserted one row.
	got, err := s.Recent(context.Background(), 10)
	if err != nil {
		t.Fatalf("Recent: %v", err)
	}
	if len(got) == 0 {
		t.Error("expected initial check to be inserted")
	}
}
