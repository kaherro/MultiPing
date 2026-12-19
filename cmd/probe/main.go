package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kaherro/MultiPing/internal/config"
	"github.com/kaherro/MultiPing/internal/probe"
)

func main() {
	path := flag.String("env-file", ".env", "probe dotenv file")
	flag.Parse()
	cfg, err := config.LoadProbe(*path)
	if err != nil {
		slog.Error("probe configuration", "error", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	client := probe.NewClient(cfg)
	ticker := time.NewTicker(cfg.HeartbeatInterval)
	defer ticker.Stop()
	online := false
	for {
		err := client.Heartbeat(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			slog.Error("heartbeat failed", "error", err)
		} else if !online {
			slog.Info("coordinator accepted heartbeat")
		}
		online = err == nil
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
