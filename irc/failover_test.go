package irc

import (
	"context"
	"errors"
	"net"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestEndpointFailover(t *testing.T) {
	addresses := []net.IPAddr{
		{IP: net.ParseIP("192.0.2.1")},
		{IP: net.ParseIP("192.0.2.1")},
		{IP: net.ParseIP("2001:db8::1")},
		{IP: net.ParseIP("192.0.2.2")},
	}

	var attempts []string
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()

	dial := func(ctx context.Context, endpoint, host string, tls bool) (net.Conn, error) {
		attempts = append(attempts, endpoint)

		if host != "irc.example.test" || !tls {
			t.Fatal("original TLS settings were not preserved")
		}

		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("endpoint has no timeout")
		}

		switch endpoint {
		case "192.0.2.1:6697":
			return nil, errors.New("TLS handshake failed")
		case "[2001:db8::1]:6697":
			return nil, errors.New("network unreachable")
		case "192.0.2.2:6697":
			return client, nil
		default:
			t.Fatalf("unexpected endpoint: %s", endpoint)
			return nil, nil
		}
	}

	conn, err := tryEndpoints(
		context.Background(),
		"irc.example.test:6697",
		"irc.example.test",
		"6697",
		addresses,
		true,
		dial,
	)

	if err != nil || conn != client {
		t.Fatalf("failover failed: %v", err)
	}

	want := []string{
		"192.0.2.1:6697",
		"[2001:db8::1]:6697",
		"192.0.2.2:6697",
	}

	if !reflect.DeepEqual(attempts, want) {
		t.Fatalf("attempts = %v, want %v", attempts, want)
	}
}

func TestAllEndpointsFail(t *testing.T) {
	addresses := []net.IPAddr{
		{IP: net.ParseIP("192.0.2.1")},
		{IP: net.ParseIP("192.0.2.2")},
	}

	dial := func(ctx context.Context, endpoint, host string, tls bool) (net.Conn, error) {
		return nil, errors.New("failed: " + endpoint)
	}

	conn, err := tryEndpoints(
		context.Background(),
		"irc.example.test:6697",
		"irc.example.test",
		"6697",
		addresses,
		true,
		dial,
	)

	if conn != nil || err == nil {
		t.Fatal("expected all endpoints to fail")
	}

	for _, endpoint := range []string{
		"192.0.2.1:6697",
		"192.0.2.2:6697",
	} {
		if !strings.Contains(err.Error(), endpoint) {
			t.Fatalf("missing endpoint diagnostic: %s", endpoint)
		}
	}
}

func TestEndpointCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	addresses := []net.IPAddr{
		{IP: net.ParseIP("192.0.2.1")},
	}

	dial := func(ctx context.Context, endpoint, host string, tls bool) (net.Conn, error) {
		t.Fatal("dial attempted after cancellation")
		return nil, nil
	}

	_, err := tryEndpoints(
		ctx,
		"irc.example.test:6697",
		"irc.example.test",
		"6697",
		addresses,
		true,
		dial,
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation error, got %v", err)
	}
}

func TestEndpointTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(), 50*time.Millisecond,
	)
	defer cancel()

	addresses := []net.IPAddr{
		{IP: net.ParseIP("192.0.2.1")},
	}

	dial := func(ctx context.Context, endpoint, host string, tls bool) (net.Conn, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}

	_, err := tryEndpoints(
		ctx,
		"irc.example.test:6697",
		"irc.example.test",
		"6697",
		addresses,
		true,
		dial,
	)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected timeout error, got %v", err)
	}
}
