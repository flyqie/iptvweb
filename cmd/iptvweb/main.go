package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"iptvweb/internal/config"
	"iptvweb/internal/m3u"
	"iptvweb/internal/scheduler"
	"iptvweb/internal/server"
)

var commit = "@latest"

func main() {
	fmt.Printf("[main] iptvweb commit: %s\n", commit)
	configPath := config.ConfigPath()
	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config %q: %v\n", configPath, err)
		fmt.Fprintf(os.Stderr, "please copy config.toml.example to %s and configure it, or set %s to an existing file\n", configPath, config.EnvConfigPath)
		os.Exit(1)
	}

	if cfg.M3U.URL == "" {
		fmt.Fprintf(os.Stderr, "error: m3u.url is not set in %s\n", configPath)
		os.Exit(1)
	}

	store := m3u.NewStore()
	sched := scheduler.New(store, cfg.M3U.URL, cfg.M3U.UpdateInterval)

	fmt.Println("[main] fetching initial M3U playlist...")
	if err := m3u.FetchAndStore(store, cfg.M3U.URL); err != nil {
		fmt.Fprintf(os.Stderr, "warning: initial fetch failed: %v\n", err)
		fmt.Fprintln(os.Stderr, "you can retry via the web UI")
	}

	if cfg.M3U.AutoUpdate > 0 {
		if err := sched.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "failed to start scheduler: %v\n", err)
			os.Exit(1)
		}
		defer sched.Stop()
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := server.New(cfg.ServerAddr, cfg.SecretKey, store, sched, cfg.M3U.DetectMode)
	if err := srv.StartContext(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}
