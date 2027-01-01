// Package discovery lets the Mira Android app find the server on the local
// network without typing an address: the app broadcasts a small probe to UDP
// port 47899 (MIRA-DISCOVER-1) and every Mira instance on the LAN answers with
// a tiny JSON document describing where its HTTP server listens.
//
// The responder only ever reveals the server name, version and HTTP port — no
// library contents, paths or counts — and it never touches the photo disks.
package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
)

const (
	// DefaultPort is the UDP port the responder listens on and the app probes.
	DefaultPort = 47899
	// Probe is the payload the app broadcasts. Anything else is ignored.
	Probe = "MIRA-DISCOVER-1"
)

// Announce is the JSON document sent back to the app.
type Announce struct {
	Service  string `json:"service"`
	Name     string `json:"name"`
	Version  string `json:"version"`
	HTTPPort string `json:"http_port"`
}

// Responder answers discovery probes on the LAN.
type Responder struct {
	Name     string
	Version  string
	HTTPPort string // initial HTTP port; can be changed live with SetHTTPPort
	Port     int
	Log      *slog.Logger

	live atomic.Value // string: current HTTP port announced to probes
}

// SetHTTPPort updates the announced HTTP port without restarting the socket.
// It is called when the access port is changed in the settings page.
func (r *Responder) SetHTTPPort(port string) {
	r.live.Store(strings.TrimSpace(port))
}

// HTTPPortNow returns the port that would be announced right now.
func (r *Responder) HTTPPortNow() string {
	if v, ok := r.live.Load().(string); ok && v != "" {
		return v
	}
	if p := strings.TrimSpace(r.HTTPPort); p != "" {
		return p
	}
	return "8080"
}

// Listen binds the UDP socket. Port 0 lets the OS pick a free port (tests).
func (r *Responder) Listen() (net.PacketConn, error) {
	port := r.Port
	if port == 0 {
		port = DefaultPort
	}
	pc, err := net.ListenPacket("udp4", ":"+strconv.Itoa(port))
	if err != nil {
		return nil, fmt.Errorf("discovery listen udp/%d: %w", port, err)
	}
	return pc, nil
}

// Run listens until ctx is cancelled or the socket fails.
func (r *Responder) Run(ctx context.Context) error {
	pc, err := r.Listen()
	if err != nil {
		return err
	}
	return r.Serve(ctx, pc)
}

// Serve answers probes on an already bound socket. It returns nil once ctx is
// cancelled or the socket is closed.
func (r *Responder) Serve(ctx context.Context, pc net.PacketConn) error {
	defer pc.Close()

	name := strings.TrimSpace(r.Name)
	if name == "" {
		name = "Mira"
	}

	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			_ = pc.Close()
		case <-done:
		}
	}()

	buf := make([]byte, 512)
	for {
		n, addr, err := pc.ReadFrom(buf)
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			return fmt.Errorf("discovery read: %w", err)
		}
		if !isProbe(buf[:n]) {
			continue
		}
		reply, err := json.Marshal(Announce{
			Service:  "mira",
			Name:     name,
			Version:  r.Version,
			HTTPPort: r.HTTPPortNow(),
		})
		if err != nil {
			return err
		}
		if _, err := pc.WriteTo(reply, addr); err != nil {
			if r.Log != nil {
				r.Log.Debug("discovery reply failed", "to", addr.String(), "error", err)
			}
		}
	}
}

func isProbe(b []byte) bool {
	s := strings.TrimSpace(string(b))
	if s == Probe {
		return true
	}
	// Tolerate a trailing newline or a short suffix such as "?v=1".
	return strings.HasPrefix(s, Probe) && (len(s) == len(Probe) || s[len(Probe)] == '\n' || s[len(Probe)] == ' ')
}
