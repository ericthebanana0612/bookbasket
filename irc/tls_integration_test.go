package irc

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRealTLSFailover(t *testing.T) {
	bad, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer bad.Close()

	go func() {
		conn, err := bad.Accept()
		if err == nil {
			conn.Close()
		}
	}()

	good := httptest.NewTLSServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}),
	)
	defer good.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()

	addresses := []net.IPAddr{
		{IP: net.ParseIP("192.0.2.1")},
		{IP: net.ParseIP("192.0.2.2")},
	}

	var attempts int

	dial := func(ctx context.Context, endpoint, host string, enableTLS bool) (net.Conn, error) {
		attempts++

		target := bad.Addr().String()
		if attempts == 2 {
			target = good.Listener.Addr().String()
		}

		conn, err := dialEndpoint(ctx, target, host, enableTLS)

		if attempts == 1 {
			if err == nil {
				conn.Close()
				t.Fatal("expected TLS handshake failure")
			}
			if !strings.Contains(err.Error(), "TLS handshake") {
				t.Fatalf("unexpected error: %v", err)
			}
		}

		return conn, err
	}

	conn, err := tryEndpoints(
		ctx,
		"irc.irchighway.net:6697",
		"irc.irchighway.net",
		"6697",
		addresses,
		true,
		dial,
	)

	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	if attempts != 2 {
		t.Fatalf("expected 2 attempts, got %d", attempts)
	}

	tlsConn, ok := conn.(*tls.Conn)
	if !ok {
		t.Fatal("expected TLS connection")
	}

	if !tlsConn.ConnectionState().HandshakeComplete {
		t.Fatal("TLS handshake incomplete")
	}
}

func TestCustomServerRejectsUntrustedCertificate(t *testing.T) {
	server := httptest.NewTLSServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}),
	)
	defer server.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()

	conn, err := dialEndpoint(
		ctx,
		server.Listener.Addr().String(),
		"example.com",
		true,
	)

	if conn != nil {
		conn.Close()
		t.Fatal("untrusted certificate was accepted")
	}

	if err == nil {
		t.Fatal("expected certificate verification failure")
	}

	if !strings.Contains(err.Error(), "certificate") {
		t.Fatalf("unexpected error: %v", err)
	}
}
