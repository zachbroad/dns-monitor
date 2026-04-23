package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/zachbroad/dns-monitor/internal/config"
	"github.com/zachbroad/dns-monitor/internal/mcpsrv"
	"github.com/zachbroad/dns-monitor/internal/store"
)

func main() {
	// STDIO transport: do not write to stdout. log defaults to stderr.
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	cfgPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	st, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := mcpsrv.New(cfg, st)
	if err := srv.Run(ctx); err != nil {
		log.Fatalf("mcp server: %v", err)
	}
}
