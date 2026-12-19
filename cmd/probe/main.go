package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/kaherro/MultiPing/internal/checker"
	"github.com/kaherro/MultiPing/internal/config"
	"github.com/kaherro/MultiPing/internal/probe"
	"github.com/kaherro/MultiPing/internal/probe/runner"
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
	var wg sync.WaitGroup
	wg.Go(func() { heartbeat(ctx, client, cfg.HeartbeatInterval) })
	runner.Poll(ctx, client, checker.NewHTTPChecker(), cfg.Workers, cfg.PollInterval)
	wg.Wait()
}

func heartbeat(ctx context.Context, client *probe.Client, interval time.Duration) {
	ticker := time.NewTicker(interval)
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
