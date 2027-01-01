package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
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
	handler := srv.Handler()

	newHTTPServer := func() *http.Server {
		return &http.Server{
			Handler:           handler,
			ReadHeaderTimeout: 10 * time.Second,
			IdleTimeout:       120 * time.Second,
			MaxHeaderBytes:    1 << 20,
		}
	}

	// Bind explicitly so the listener can move when the access port is changed
	// in the settings page (only when Mira is directly reachable on that port;
	// behind a Docker port mapping only the advertised port changes).
	firstLn, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		slog.Error("cannot listen", "addr", ":"+cfg.Port, "error", err)
		os.Exit(1)
	}
	var httpMu sync.Mutex
	firstSrv := newHTTPServer()
	currentSrv := firstSrv

	// No startup scan, no fs watcher, no background ticker touching photo disks.
	// The only things that ever read a library are an explicit scan and explicit
	// original-file requests; uploads write only when the user drops files.
	go func() {
		slog.Info("Mira started",
			"version", cfg.Version,
			"listen", ":"+cfg.Port,
			"access_port", srv.PublicPort(),
			"data_dir", cfg.DataDir,
			"photos_dir", cfg.PhotosDir,
			"wall_interval_sec", cfg.WallIntervalSec,
			"scan_mode", "manual-only",
			"wall_mode", "viewer-driven",
		)
		if err := firstSrv.Serve(firstLn); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// Move the HTTP listener to a new port without dropping the process. The
	// settings response is flushed first (the browser then redirects itself),
	// and the old listener is closed half a second later.
	rebind := func(port int) error {
		ln, err := net.Listen("tcp", ":"+strconv.Itoa(port))
		if err != nil {
			return err
		}
		next := newHTTPServer()
		httpMu.Lock()
		old := currentSrv
		currentSrv = next
		httpMu.Unlock()
		go func() {
			if err := next.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				slog.Error("server error", "error", err)
				os.Exit(1)
			}
		}()
		go func() {
			time.Sleep(500 * time.Millisecond)
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = old.Shutdown(ctx)
		}()
		slog.Info("access port changed", "port", port)
		return nil
	}

	// LAN discovery for the Android app: answers a tiny UDP probe with the
	// server name and HTTP port. It only listens on a UDP socket and never
	// touches the photo disks; disable with MIRA_DISCOVERY=0.
	responder := &discovery.Responder{
		Name:     cfg.ServerName,
		Version:  cfg.Version,
		HTTPPort: strconv.Itoa(srv.PublicPort()),
		Port:     cfg.DiscoveryPort,
		Log:      slog.Default(),
	}
	var onPort func(int)
	if cfg.DiscoveryEnabled {
		onPort = func(port int) { responder.SetHTTPPort(strconv.Itoa(port)) }
	}
	srv.SetPortHooks(rebind, onPort)

	var stopDiscovery context.CancelFunc
	if cfg.DiscoveryEnabled {
		discCtx, discCancel := context.WithCancel(context.Background())
		stopDiscovery = discCancel
		go func() {
			slog.Info("LAN discovery on",
				"udp_port", cfg.DiscoveryPort,
				"http_port", responder.HTTPPortNow(),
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
	httpMu.Lock()
	last := currentSrv
	httpMu.Unlock()
	_ = last.Shutdown(ctx)
	_ = st.Save()
	slog.Info("Mira stopped")
}
