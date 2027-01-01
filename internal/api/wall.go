package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/coder/websocket"
)

// handleWallLive pushes a fresh random wall batch on a fixed interval. The
// ticker exists only while at least one browser is connected and the wall is
// playing: when nobody is watching, the timer disappears completely and the
// server does no work (and no disk reads) for the wall.
func (s *Server) handleWallLive(w http.ResponseWriter, r *http.Request) {
	n, _ := strconv.Atoi(r.URL.Query().Get("count"))
	if n <= 0 {
		n = 8
	}
	if n > 24 {
		n = 24
	}
	currentInterval := func() int {
		iv := s.store.Settings().WallIntervalSec
		if iv < 120 {
			return 120
		}
		return iv
	}
	interval := currentInterval()

	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		slog.Warn("wall websocket accept", "error", err)
		return
	}
	defer c.CloseNow()
	c.SetReadLimit(4 << 10)

	before := s.mgr.ActiveWallViewers()
	s.mgr.AddWallViewer()
	defer func() {
		s.mgr.RemoveWallViewer()
		if after := s.mgr.ActiveWallViewers(); after == 0 {
			slog.Info("wall live idle: no viewers, rotation stopped")
		}
	}()
	if before == 0 {
		slog.Info("wall live active: viewer connected, rotation started", "interval_sec", interval)
	}

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	nextCh := make(chan struct{}, 1)
	go func() {
		defer cancel()
		for {
			_, data, err := c.Read(ctx)
			if err != nil {
				return
			}
			var msg struct {
				Type string `json:"type"`
			}
			if json.Unmarshal(data, &msg) == nil && msg.Type == "next" {
				select {
				case nextCh <- struct{}{}:
				default:
				}
			}
		}
	}()

	lastIDs := make([]string, 0, n)
	send := func() error {
		// Re-read the interval so a change in Settings applies to open viewers.
		interval = currentInterval()
		items := s.store.WallBatch(n, lastIDs)
		if len(items) > 0 {
			ids := make([]string, 0, len(items))
			for _, it := range items {
				ids = append(ids, it.ID)
			}
			lastIDs = ids
		}
		payload, err := json.Marshal(map[string]any{
			"type":     "wall",
			"items":    items,
			"interval": interval,
			"at":       time.Now().Unix(),
		})
		if err != nil {
			return err
		}
		wctx, wcancel := context.WithTimeout(ctx, 10*time.Second)
		defer wcancel()
		return c.Write(wctx, websocket.MessageText, payload)
	}

	if err := send(); err != nil {
		return
	}
	tickerDuration := time.Duration(interval) * time.Second
	ticker := time.NewTicker(tickerDuration)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-nextCh:
			if err := send(); err != nil {
				return
			}
			tickerDuration = time.Duration(interval) * time.Second
			ticker.Reset(tickerDuration)
		case <-ticker.C:
			if err := send(); err != nil {
				return
			}
			if want := time.Duration(currentInterval()) * time.Second; want != tickerDuration {
				tickerDuration = want
				ticker.Reset(want)
			}
		}
	}
}
