package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mira/internal/api"
	"mira/internal/config"
	"mira/internal/discovery"
	"mira/internal/library"
	"mira/internal/store"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))
	cfg := config.Load()

	st, err := store.Open(cfg.DataDir, cfg.DefaultLibraryName, cfg.PhotosDir, cfg.WallIntervalSec)
	if err != nil {
		slog.Error("cannot open index", "error", err)
		os.Exit(1)
	}
	mgr := library.New(cfg, st)
	srv := api.New(cfg, st, mgr)

	httpSrv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	// No startup scan, no fs watcher, no background ticker touching photo disks.
	// The only things that ever read a library are an explicit scan and explicit
	// original-file requests; uploads write only when the user drops files.
	go func() {
		slog.Info("Mira started",
			"version", cfg.Version,
			"listen", httpSrv.Addr,
			"data_dir", cfg.DataDir,
			"photos_dir", cfg.PhotosDir,
			"wall_interval_sec", cfg.WallIntervalSec,
			"scan_mode", "manual-only",
			"wall_mode", "viewer-driven",
		)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// LAN discovery for the Android app: answers a tiny UDP probe with the
	// server name and HTTP port. It only listens on a UDP socket and never
	// touches the photo disks; disable with MIRA_DISCOVERY=0.
	var stopDiscovery context.CancelFunc
	if cfg.DiscoveryEnabled {
		discCtx, discCancel := context.WithCancel(context.Background())
		stopDiscovery = discCancel
		responder := &discovery.Responder{
			Name:     cfg.ServerName,
			Version:  cfg.Version,
			HTTPPort: cfg.DiscoveryHTTPPort,
			Port:     cfg.DiscoveryPort,
			Log:      slog.Default(),
		}
		go func() {
			slog.Info("LAN discovery on",
				"udp_port", cfg.DiscoveryPort,
				"http_port", cfg.DiscoveryHTTPPort,
				"server_name", cfg.ServerName,
			)
			if err := responder.Run(discCtx); err != nil {
				slog.Warn("LAN discovery stopped", "error", err)
			}
		}()
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	if stopDiscovery != nil {
		stopDiscovery()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
	_ = st.Save()
	slog.Info("Mira stopped")
}
