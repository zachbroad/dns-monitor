package monitor

import (
	"context"
	"log/slog"
	"net"
	"strings"
	"time"

	"github.com/zachbroad/dns-monitor/internal/config"
	"github.com/zachbroad/dns-monitor/internal/store"
)

func Run(ctx context.Context, cfg *config.Config, s *store.Store) error {
	slog.Info("starting monitor", "interval", cfg.Interval, "targets", len(cfg.Targets))

	t := time.NewTicker(cfg.Interval)
	defer t.Stop()

	checkAll(ctx, cfg, s)
	for {
		select {
		case <-ctx.Done():
			slog.Info("shutting down monitor")
			return nil
		case <-t.C:
			checkAll(ctx, cfg, s)
		}
	}
}

func checkAll(ctx context.Context, cfg *config.Config, s *store.Store) {
	for _, tgt := range cfg.Targets {
		c := Resolve(ctx, tgt)
		if err := s.Insert(ctx, c); err != nil {
			slog.Error("store insert", "err", err)
		}
		slog.Info("check", "name", c.Target, "result", c.Result, "error", c.Error, "latency_ms", c.LatencyMS)
	}
}

func Resolve(ctx context.Context, tgt config.Target) store.Check {
	start := time.Now()
	c := store.Check{
		Target:    tgt.Name,
		Host:      tgt.Host,
		Type:      strings.ToUpper(tgt.Type),
		CheckedAt: start,
	}

	r := net.DefaultResolver
	var (
		values []string
		err    error
	)
	switch c.Type {
	case "A", "AAAA":
		var ips []net.IP
		ips, err = r.LookupIP(ctx, ipNetwork(c.Type), tgt.Host)
		for _, ip := range ips {
			values = append(values, ip.String())
		}
	case "CNAME":
		var cname string
		cname, err = r.LookupCNAME(ctx, tgt.Host)
		if cname != "" {
			values = append(values, strings.TrimSuffix(cname, "."))
		}
	case "TXT":
		values, err = r.LookupTXT(ctx, tgt.Host)
	case "MX":
		var mxs []*net.MX
		mxs, err = r.LookupMX(ctx, tgt.Host)
		for _, m := range mxs {
			values = append(values, strings.TrimSuffix(m.Host, "."))
		}
	case "NS":
		var nss []*net.NS
		nss, err = r.LookupNS(ctx, tgt.Host)
		for _, n := range nss {
			values = append(values, strings.TrimSuffix(n.Host, "."))
		}
	default:
		err = errUnsupported(c.Type)
	}

	c.LatencyMS = time.Since(start).Milliseconds()
	c.Result = strings.Join(values, ", ")
	if err != nil {
		c.Error = err.Error()
	}
	return c
}

func ipNetwork(t string) string {
	if t == "AAAA" {
		return "ip6"
	}
	return "ip4"
}

type errUnsupported string

func (e errUnsupported) Error() string { return "unsupported record type: " + string(e) }
