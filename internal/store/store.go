package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type Check struct {
	ID        int64
	Target    string
	Host      string
	Type      string
	Result    string
	Error     string
	LatencyMS int64
	CheckedAt time.Time
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS checks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			target TEXT NOT NULL,
			host TEXT NOT NULL,
			type TEXT NOT NULL,
			result TEXT NOT NULL,
			error TEXT NOT NULL,
			latency_ms INTEGER NOT NULL,
			checked_at DATETIME NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_checks_checked_at ON checks(checked_at DESC);
		CREATE INDEX IF NOT EXISTS idx_checks_target ON checks(target, checked_at DESC);
	`); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Insert(ctx context.Context, c Check) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO checks (target, host, type, result, error, latency_ms, checked_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		c.Target, c.Host, c.Type, c.Result, c.Error, c.LatencyMS, c.CheckedAt)
	return err
}

func (s *Store) Recent(ctx context.Context, limit int) ([]Check, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, target, host, type, result, error, latency_ms, checked_at
		 FROM checks ORDER BY checked_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Check
	for rows.Next() {
		var c Check
		if err := rows.Scan(&c.ID, &c.Target, &c.Host, &c.Type, &c.Result, &c.Error, &c.LatencyMS, &c.CheckedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) ByTarget(ctx context.Context, target string, limit int) ([]Check, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, target, host, type, result, error, latency_ms, checked_at
		 FROM checks WHERE target = ? ORDER BY checked_at DESC LIMIT ?`, target, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Check
	for rows.Next() {
		var c Check
		if err := rows.Scan(&c.ID, &c.Target, &c.Host, &c.Type, &c.Result, &c.Error, &c.LatencyMS, &c.CheckedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type TargetStats struct {
	Target     string
	Total      int64
	Successes  int64
	Failures   int64
	AvgLatency float64
	MinLatency int64
	MaxLatency int64
	FirstSeen  time.Time
	LastSeen   time.Time
}

func (s *Store) StatsFor(ctx context.Context, target string) (TargetStats, error) {
	var st TargetStats
	st.Target = target
	var first, last sql.NullString
	var avg sql.NullFloat64
	var minL, maxL sql.NullInt64
	var succ, fail sql.NullInt64
	err := s.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			SUM(CASE WHEN error = '' THEN 1 ELSE 0 END),
			SUM(CASE WHEN error != '' THEN 1 ELSE 0 END),
			AVG(latency_ms), MIN(latency_ms), MAX(latency_ms),
			MIN(checked_at), MAX(checked_at)
		FROM checks WHERE target = ?`, target).
		Scan(&st.Total, &succ, &fail, &avg, &minL, &maxL, &first, &last)
	if err != nil {
		return st, err
	}
	if succ.Valid {
		st.Successes = succ.Int64
	}
	if fail.Valid {
		st.Failures = fail.Int64
	}
	if avg.Valid {
		st.AvgLatency = avg.Float64
	}
	if minL.Valid {
		st.MinLatency = minL.Int64
	}
	if maxL.Valid {
		st.MaxLatency = maxL.Int64
	}
	if first.Valid {
		st.FirstSeen = parseTime(first.String)
	}
	if last.Valid {
		st.LastSeen = parseTime(last.String)
	}
	return st, nil
}

func parseTime(s string) time.Time {
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999 -0700 MST",
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05",
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

func (s *Store) LatestPerTarget(ctx context.Context) ([]Check, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, target, host, type, result, error, latency_ms, checked_at
		FROM checks
		WHERE id IN (
			SELECT MAX(id) FROM checks GROUP BY target
		)
		ORDER BY target`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Check
	for rows.Next() {
		var c Check
		if err := rows.Scan(&c.ID, &c.Target, &c.Host, &c.Type, &c.Result, &c.Error, &c.LatencyMS, &c.CheckedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
