package mcpsrv

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/zachbroad/dns-monitor/internal/config"
	"github.com/zachbroad/dns-monitor/internal/monitor"
	"github.com/zachbroad/dns-monitor/internal/store"
)

type Server struct {
	cfg   *config.Config
	store *store.Store
}

func New(cfg *config.Config, s *store.Store) *Server {
	return &Server{cfg: cfg, store: s}
}

func (s *Server) Run(ctx context.Context) error {
	srv := mcp.NewServer(&mcp.Implementation{
		Name:    "dns-monitor",
		Version: "0.1.0",
	}, nil)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "list_targets",
		Description: "List the DNS targets configured in dns-monitor.",
	}, s.listTargets)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "latest_checks",
		Description: "Return the most recent check result for every configured target.",
	}, s.latestChecks)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "target_history",
		Description: "Return recent check history for a single target (most recent first).",
	}, s.targetHistory)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "target_stats",
		Description: "Return aggregate stats (success/failure counts, latency, time range) for a target.",
	}, s.targetStats)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "resolve_now",
		Description: "Resolve a hostname on demand and return the answer. Does not persist to the history database.",
	}, s.resolveNow)

	return srv.Run(ctx, &mcp.StdioTransport{})
}

type emptyInput struct{}

func (s *Server) listTargets(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, any, error) {
	if len(s.cfg.Targets) == 0 {
		return textResult("No targets configured."), nil, nil
	}
	var b strings.Builder
	for _, t := range s.cfg.Targets {
		fmt.Fprintf(&b, "- %s (%s %s) expect=%v\n", t.Name, strings.ToUpper(t.Type), t.Host, t.Expect)
	}
	return textResult(b.String()), nil, nil
}

func (s *Server) latestChecks(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, any, error) {
	checks, err := s.store.LatestPerTarget(ctx)
	if err != nil {
		return nil, nil, err
	}
	if len(checks) == 0 {
		return textResult("No checks recorded yet."), nil, nil
	}
	var b strings.Builder
	for _, c := range checks {
		writeCheck(&b, c)
	}
	return textResult(b.String()), nil, nil
}

type TargetHistoryInput struct {
	Target string `json:"target" jsonschema:"Target name (as declared in config.yaml)"`
	Limit  int    `json:"limit,omitempty" jsonschema:"Maximum number of rows to return (default 20, max 500)"`
}

func (s *Server) targetHistory(ctx context.Context, _ *mcp.CallToolRequest, in TargetHistoryInput) (*mcp.CallToolResult, any, error) {
	if in.Target == "" {
		return textResult("target is required"), nil, nil
	}
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 500 {
		limit = 500
	}
	checks, err := s.store.ByTarget(ctx, in.Target, limit)
	if err != nil {
		return nil, nil, err
	}
	if len(checks) == 0 {
		return textResult(fmt.Sprintf("No history for target %q.", in.Target)), nil, nil
	}
	var b strings.Builder
	for _, c := range checks {
		writeCheck(&b, c)
	}
	return textResult(b.String()), nil, nil
}

type TargetStatsInput struct {
	Target string `json:"target" jsonschema:"Target name (as declared in config.yaml)"`
}

func (s *Server) targetStats(ctx context.Context, _ *mcp.CallToolRequest, in TargetStatsInput) (*mcp.CallToolResult, any, error) {
	if in.Target == "" {
		return textResult("target is required"), nil, nil
	}
	st, err := s.store.StatsFor(ctx, in.Target)
	if err != nil {
		return nil, nil, err
	}
	if st.Total == 0 {
		return textResult(fmt.Sprintf("No history for target %q.", in.Target)), nil, nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "target: %s\n", st.Target)
	fmt.Fprintf(&b, "total: %d  successes: %d  failures: %d\n", st.Total, st.Successes, st.Failures)
	fmt.Fprintf(&b, "latency_ms: avg=%.1f min=%d max=%d\n", st.AvgLatency, st.MinLatency, st.MaxLatency)
	fmt.Fprintf(&b, "first_seen: %s\n", st.FirstSeen.Format("2006-01-02 15:04:05 MST"))
	fmt.Fprintf(&b, "last_seen:  %s\n", st.LastSeen.Format("2006-01-02 15:04:05 MST"))
	return textResult(b.String()), nil, nil
}

type ResolveNowInput struct {
	Host string `json:"host" jsonschema:"Hostname to resolve"`
	Type string `json:"type,omitempty" jsonschema:"Record type: A, AAAA, CNAME, MX, TXT, NS (default A)"`
}

func (s *Server) resolveNow(ctx context.Context, _ *mcp.CallToolRequest, in ResolveNowInput) (*mcp.CallToolResult, any, error) {
	if in.Host == "" {
		return textResult("host is required"), nil, nil
	}
	rtype := in.Type
	if rtype == "" {
		rtype = "A"
	}
	c := monitor.Resolve(ctx, config.Target{Name: "ad-hoc", Host: in.Host, Type: rtype})
	var b strings.Builder
	writeCheck(&b, c)
	return textResult(b.String()), nil, nil
}

func textResult(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: s}},
	}
}

func writeCheck(b *strings.Builder, c store.Check) {
	status := "ok"
	if c.Error != "" {
		status = "error"
	}
	fmt.Fprintf(b, "[%s] %s (%s %s) %s latency=%dms result=%q",
		c.CheckedAt.Format("2006-01-02 15:04:05 MST"),
		c.Target, c.Type, c.Host, status, c.LatencyMS, c.Result)
	if c.Error != "" {
		fmt.Fprintf(b, " error=%q", c.Error)
	}
	b.WriteByte('\n')
}
