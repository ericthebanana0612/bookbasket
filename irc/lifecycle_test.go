package irc

import (
	"bufio"
	"errors"
	"net"
	"testing"
	"time"
)

func TestCloseClearsConnection(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()

	c := New("tester", "tester")
	c.Conn = client

	if !c.IsConnected() {
		t.Fatal("expected connected state")
	}

	if err := c.Close(); err != nil {
		t.Fatal(err)
	}

	if c.IsConnected() {
		t.Fatal("closed socket still marked connected")
	}

	if err := c.Close(); err != nil {
		t.Fatal("repeated close failed:", err)
	}

	if _, err := c.Write([]byte("test")); !errors.Is(err, errNotConnected) {
		t.Fatalf("unexpected write error: %v", err)
	}

	if _, err := c.Read(make([]byte, 16)); !errors.Is(err, errNotConnected) {
		t.Fatalf("unexpected read error: %v", err)
	}
}

func TestDisconnectClearsConnection(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()

	c := New("tester", "tester")
	c.Conn = client

	received := make(chan string, 1)

	go func() {
		line, _ := bufio.NewReader(server).ReadString('\n')
		received <- line
	}()

	c.Disconnect()

	if c.IsConnected() {
		t.Fatal("disconnect did not clear socket")
	}

	select {
	case line := <-received:
		if line != "QUIT :Goodbye\r\n" {
			t.Fatalf("unexpected QUIT message: %q", line)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("QUIT message not received")
	}

	c.Disconnect()
}

func TestDisconnectTimeout(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()

	c := New("tester", "tester")
	c.Conn = client

	done := make(chan struct{})

	go func() {
		c.Disconnect()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(4 * time.Second):
		t.Fatal("disconnect blocked indefinitely")
	}

	if c.IsConnected() {
		t.Fatal("socket remains connected")
	}
}
