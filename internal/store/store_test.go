package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func mustInsert(t *testing.T, s *Store, c Check) {
	t.Helper()
	if err := s.Insert(context.Background(), c); err != nil {
		t.Fatalf("Insert: %v", err)
	}
}

func TestOpenCreatesSchema(t *testing.T) {
	s := newTestStore(t)
	checks, err := s.Recent(context.Background(), 10)
	if err != nil {
		t.Fatalf("Recent: %v", err)
	}
	if len(checks) != 0 {
		t.Errorf("expected empty, got %d", len(checks))
	}
}

func TestOpenInvalidPath(t *testing.T) {
	if _, err := Open("/nonexistent-dir/nope/file.db"); err == nil {
		t.Fatal("expected error opening bad path")
	}
}

func TestInsertAndRecent(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC().Truncate(time.Second)
	for i := 0; i < 3; i++ {
		mustInsert(t, s, Check{
			Target: "t", Host: "h", Type: "A", Result: "1.2.3.4",
			LatencyMS: int64(i), CheckedAt: now.Add(time.Duration(i) * time.Second),
		})
	}
	got, err := s.Recent(context.Background(), 10)
	if err != nil {
		t.Fatalf("Recent: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	// DESC order
	if got[0].LatencyMS != 2 || got[2].LatencyMS != 0 {
		t.Errorf("wrong order: %+v", got)
	}

	limited, err := s.Recent(context.Background(), 2)
	if err != nil {
		t.Fatalf("Recent: %v", err)
	}
	if len(limited) != 2 {
		t.Errorf("limit not applied, got %d", len(limited))
	}
}

func TestByTarget(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC()
	mustInsert(t, s, Check{Target: "a", Host: "a.com", Type: "A", CheckedAt: now})
	mustInsert(t, s, Check{Target: "b", Host: "b.com", Type: "A", CheckedAt: now})
	mustInsert(t, s, Check{Target: "a", Host: "a.com", Type: "A", CheckedAt: now.Add(time.Second)})

	got, err := s.ByTarget(context.Background(), "a", 10)
	if err != nil {
		t.Fatalf("ByTarget: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	for _, c := range got {
		if c.Target != "a" {
			t.Errorf("got target %q", c.Target)
		}
	}
}

func TestByTargetEmpty(t *testing.T) {
	s := newTestStore(t)
	got, err := s.ByTarget(context.Background(), "none", 10)
	if err != nil {
		t.Fatalf("ByTarget: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty, got %d", len(got))
	}
}

func TestStatsFor(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC().Truncate(time.Second)
	mustInsert(t, s, Check{Target: "t", Host: "h", Type: "A", Result: "ok", LatencyMS: 10, CheckedAt: now})
	mustInsert(t, s, Check{Target: "t", Host: "h", Type: "A", Result: "ok", LatencyMS: 30, CheckedAt: now.Add(time.Second)})
	mustInsert(t, s, Check{Target: "t", Host: "h", Type: "A", Error: "boom", LatencyMS: 20, CheckedAt: now.Add(2 * time.Second)})

	st, err := s.StatsFor(context.Background(), "t")
	if err != nil {
		t.Fatalf("StatsFor: %v", err)
	}
	if st.Total != 3 {
		t.Errorf("Total = %d", st.Total)
	}
	if st.Successes != 2 {
		t.Errorf("Successes = %d", st.Successes)
	}
	if st.Failures != 1 {
		t.Errorf("Failures = %d", st.Failures)
	}
	if st.MinLatency != 10 {
		t.Errorf("MinLatency = %d", st.MinLatency)
	}
	if st.MaxLatency != 30 {
		t.Errorf("MaxLatency = %d", st.MaxLatency)
	}
	if st.AvgLatency != 20 {
		t.Errorf("AvgLatency = %f", st.AvgLatency)
	}
	if st.FirstSeen.IsZero() || st.LastSeen.IsZero() {
		t.Errorf("times zero: first=%v last=%v", st.FirstSeen, st.LastSeen)
	}
	if !st.LastSeen.After(st.FirstSeen) {
		t.Errorf("LastSeen not after FirstSeen")
	}
}

func TestStatsForNoRows(t *testing.T) {
	s := newTestStore(t)
	st, err := s.StatsFor(context.Background(), "missing")
	if err != nil {
		t.Fatalf("StatsFor: %v", err)
	}
	if st.Target != "missing" {
		t.Errorf("Target = %q", st.Target)
	}
	if st.Total != 0 || st.Successes != 0 || st.Failures != 0 {
		t.Errorf("expected zero counts, got %+v", st)
	}
	if st.AvgLatency != 0 || st.MinLatency != 0 || st.MaxLatency != 0 {
		t.Errorf("expected zero latency, got %+v", st)
	}
	if !st.FirstSeen.IsZero() || !st.LastSeen.IsZero() {
		t.Errorf("expected zero times, got %+v", st)
	}
}

func TestLatestPerTarget(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC()
	mustInsert(t, s, Check{Target: "a", Host: "a", Type: "A", Result: "old", CheckedAt: now})
	mustInsert(t, s, Check{Target: "a", Host: "a", Type: "A", Result: "new", CheckedAt: now.Add(time.Second)})
	mustInsert(t, s, Check{Target: "b", Host: "b", Type: "A", Result: "only", CheckedAt: now})

	got, err := s.LatestPerTarget(context.Background())
	if err != nil {
		t.Fatalf("LatestPerTarget: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	byTarget := map[string]string{}
	for _, c := range got {
		byTarget[c.Target] = c.Result
	}
	if byTarget["a"] != "new" {
		t.Errorf("a = %q, want new", byTarget["a"])
	}
	if byTarget["b"] != "only" {
		t.Errorf("b = %q, want only", byTarget["b"])
	}
}

func TestLatestPerTargetEmpty(t *testing.T) {
	s := newTestStore(t)
	got, err := s.LatestPerTarget(context.Background())
	if err != nil {
		t.Fatalf("LatestPerTarget: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty, got %d", len(got))
	}
}
