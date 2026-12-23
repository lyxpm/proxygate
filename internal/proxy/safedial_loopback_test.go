package proxy

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestSafeDialerBlocksLoopbackUnlessAllowed(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if conn, err := safeDialer(time.Second, false).DialContext(ctx, "tcp", ln.Addr().String()); err == nil {
		conn.Close()
		t.Fatal("loopback dial should be blocked when loopback upstreams are disabled")
	}
	if conn, err := safeDialer(time.Second, true).DialContext(ctx, "tcp", ln.Addr().String()); err != nil {
		t.Fatalf("explicitly allowed loopback dial failed: %v", err)
	} else {
		conn.Close()
	}
}
