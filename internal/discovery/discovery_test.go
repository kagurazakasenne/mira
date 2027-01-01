package discovery

import (
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"
)

func startResponder(t *testing.T) (net.PacketConn, string, *Responder) {
	t.Helper()
	r := &Responder{Name: "客厅主机", Version: "1.0.0", HTTPPort: "8686", Port: 0}
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() {
		cancel()
		_ = pc.Close()
	})
	go func() { _ = r.Serve(ctx, pc) }()
	return pc, pc.LocalAddr().String(), r
}

func probeOnce(t *testing.T, conn net.Conn) Announce {
	t.Helper()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := conn.Write([]byte(Probe + "\n")); err != nil {
		t.Fatalf("write probe: %v", err)
	}
	buf := make([]byte, 512)
	n, err := conn.Read(buf)
	if err != nil {
		t.Fatalf("read reply: %v", err)
	}
	var got Announce
	if err := json.Unmarshal(buf[:n], &got); err != nil {
		t.Fatalf("reply is not JSON: %v (%q)", err, buf[:n])
	}
	return got
}

func TestResponderAnswersProbe(t *testing.T) {
	_, addr, _ := startResponder(t)
	conn, err := net.Dial("udp4", addr)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))

	if _, err := conn.Write([]byte(Probe + "\n")); err != nil {
		t.Fatalf("write probe: %v", err)
	}
	buf := make([]byte, 512)
	n, err := conn.Read(buf)
	if err != nil {
		t.Fatalf("read reply: %v", err)
	}
	var got Announce
	if err := json.Unmarshal(buf[:n], &got); err != nil {
		t.Fatalf("reply is not JSON: %v (%q)", err, buf[:n])
	}
	if got.Service != "mira" || got.Name != "客厅主机" || got.Version != "1.0.0" || got.HTTPPort != "8686" {
		t.Fatalf("unexpected announce: %+v", got)
	}
}

func TestResponderIgnoresOtherTraffic(t *testing.T) {
	_, addr, _ := startResponder(t)
	conn, err := net.Dial("udp4", addr)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(400 * time.Millisecond))

	if _, err := conn.Write([]byte("hello mira?")); err != nil {
		t.Fatalf("write: %v", err)
	}
	buf := make([]byte, 64)
	if n, err := conn.Read(buf); err == nil {
		t.Fatalf("expected no reply to non-probe, got %q", buf[:n])
	}
	// The responder must still be alive for a real probe afterwards.
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := conn.Write([]byte(Probe)); err != nil {
		t.Fatalf("write probe: %v", err)
	}
	if _, err := conn.Read(buf); err != nil {
		t.Fatalf("no reply after ignoring garbage: %v", err)
	}
}

func TestRunStopsOnCancel(t *testing.T) {
	r := &Responder{Name: "Mira", Version: "1.0.0", HTTPPort: "8080", Port: 0}
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	errc := make(chan error, 1)
	go func() { errc <- r.Serve(ctx, pc) }()
	cancel()
	select {
	case err := <-errc:
		if err != nil {
			t.Fatalf("Serve returned error on cancel: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Serve did not stop after cancel")
	}
}

func TestResponderAnnouncesLivePortChange(t *testing.T) {
	_, addr, r := startResponder(t)
	conn, err := net.Dial("udp4", addr)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	if got := probeOnce(t, conn); got.HTTPPort != "8686" {
		t.Fatalf("initial port = %q, want 8686", got.HTTPPort)
	}
	r.SetHTTPPort("9000")
	if got := probeOnce(t, conn); got.HTTPPort != "9000" {
		t.Fatalf("updated port = %q, want 9000", got.HTTPPort)
	}
	if r.HTTPPortNow() != "9000" {
		t.Fatalf("HTTPPortNow = %q, want 9000", r.HTTPPortNow())
	}
}
