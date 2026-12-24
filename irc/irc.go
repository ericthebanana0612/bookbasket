package irc

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

var errNotConnected = errors.New("irc: not connected")

// dialTimeout bounds how long we wait to establish the IRC connection.
const dialTimeout = 30 * time.Second

// keepAlive enables TCP keepalive probes so an idle connection stays open
// through NAT/firewall mappings and a dead peer surfaces instead of leaving us
// blocked forever on a read.
const keepAlive = 30 * time.Second

// DefaultReadIdleTimeout is the longest we'll wait for *any* line from the IRC server
// before treating the link as dead. A healthy server talks constantly — it
// PINGs idle clients every couple of minutes and #ebooks is busy — so a long
// silence means the connection is half-open (e.g. the server already dropped us
// but no FIN/RST reached us). Hitting the deadline makes the reader return, which
// triggers core's auto-reconnect instead of leaving the client silently wedged.
const DefaultReadIdleTimeout = 5 * time.Minute

// Conn represents an IRC connection to a server
type Conn struct {
	net.Conn
	channel  string
	Username string
	realname string

	// ReadIdleTimeout overrides DefaultReadIdleTimeout for this connection;
	// zero disables the watchdog. Set it before the reader starts.
	ReadIdleTimeout time.Duration

	// mu guards the socket, nick and channel: auto-reconnect swaps the socket
	// in Connect while other goroutines (PONGs, searches) are writing to it.
	mu sync.RWMutex
}

// sock returns the current socket under the lock (nil if never connected).
func (i *Conn) sock() net.Conn {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.Conn
}

// Write sends raw bytes on the current socket.
func (i *Conn) Write(p []byte) (int, error) {
	c := i.sock()
	if c == nil {
		return 0, errNotConnected
	}
	return c.Write(p)
}

// detachSocket atomically removes the current socket.
func (i *Conn) detachSocket() net.Conn {
	i.mu.Lock()
	defer i.mu.Unlock()

	c := i.Conn
	i.Conn = nil
	return c
}

func (i *Conn) Close() error {
	c := i.detachSocket()
	if c == nil {
		return nil
	}
	return c.Close()
}

// CurrentNick returns the nick we're currently using.
func (i *Conn) CurrentNick() string {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.Username
}

// SetNick records the nick to register with on the next Connect, without
// sending anything.
func (i *Conn) SetNick(nick string) {
	i.mu.Lock()
	i.Username = nick
	i.mu.Unlock()
}

// New creates a new IRC connection to the server using the supplied username and realname
func New(username, realname string) *Conn {
	irc := &Conn{
		channel:         "",
		Username:        username,
		realname:        realname,
		ReadIdleTimeout: DefaultReadIdleTimeout,
	}

	return irc
}

// Connect connects to the given server at port 6667
// tlsConfigForHost applies the certificate policy for IRC connections.
func tlsConfigForHost(host string) *tls.Config {
	host = strings.TrimSuffix(strings.ToLower(host), ".")

	return &tls.Config{
		ServerName: host,
		MinVersion: tls.VersionTLS12,
		// Compatibility exception for IRCHighway's self-signed certificates.
		InsecureSkipVerify: host == "irc.irchighway.net",
	}
}

func dialEndpoint(ctx context.Context, address, host string, enableTLS bool) (net.Conn, error) {
	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: keepAlive,
	}

	raw, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, fmt.Errorf("TCP connection to %s failed: %w", address, err)
	}

	if !enableTLS {
		return raw, nil
	}

	conn := tls.Client(raw, tlsConfigForHost(host))

	if err := conn.HandshakeContext(ctx); err != nil {
		raw.Close()
		return nil, fmt.Errorf("TLS handshake with %s failed: %w", address, err)
	}

	return conn, nil
}

func dialIRC(address string, enableTLS bool) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, fmt.Errorf("invalid IRC server address %q: %w", address, err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), dialTimeout)
	defer cancel()

	addresses, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("DNS lookup for %s failed: %w", host, err)
	}

	if len(addresses) == 0 {
		return nil, fmt.Errorf("DNS returned no addresses for %s", host)
	}

	return tryEndpoints(ctx, address, host, port, addresses, enableTLS, dialEndpoint)
}

func tryEndpoints(
	ctx context.Context,
	address, host, port string,
	addresses []net.IPAddr,
	enableTLS bool,
	dial func(context.Context, string, string, bool) (net.Conn, error),
) (net.Conn, error) {
	var failures []error
	seen := make(map[string]bool)

	for _, ip := range addresses {
		endpoint := net.JoinHostPort(ip.String(), port)

		if seen[endpoint] {
			continue
		}
		seen[endpoint] = true

		if ctx.Err() != nil {
			failures = append(failures, ctx.Err())
			break
		}

		attemptCtx, attemptCancel := context.WithTimeout(ctx, 10*time.Second)
		conn, err := dial(attemptCtx, endpoint, host, enableTLS)
		attemptCancel()

		if err == nil {
			return conn, nil
		}

		failures = append(failures, err)
	}

	return nil, fmt.Errorf("all IRC endpoints for %s failed: %w",
		address, errors.Join(failures...))
}

func (i *Conn) Connect(address string, enableTLS bool) error {
	if enableTLS {
		host, _, err := net.SplitHostPort(address)
		if err == nil && tlsConfigForHost(host).InsecureSkipVerify {
			fmt.Fprintln(os.Stderr, "WARNING: IRCHighway TLS is encrypted but server identity is not verified.")
		}
	}

	conn, err := dialIRC(address, enableTLS)
	if err != nil {
		return err
	}

	remote := conn.RemoteAddr().String()

	if err := conn.SetDeadline(time.Now().Add(dialTimeout)); err != nil {
		conn.Close()
		return fmt.Errorf("registration deadline for %s failed: %w", remote, err)
	}

	username := i.CurrentNick()
	user := "USER " + username + " 0 * :" + username + "\r\n"
	nick := "NICK " + username + "\r\n"

	if _, err := conn.Write([]byte(user)); err != nil {
		conn.Close()
		return fmt.Errorf("IRC USER registration write to %s failed: %w", remote, err)
	}

	if _, err := conn.Write([]byte(nick)); err != nil {
		conn.Close()
		return fmt.Errorf("IRC NICK registration write to %s failed: %w", remote, err)
	}

	if err := conn.SetDeadline(time.Time{}); err != nil {
		conn.Close()
		return fmt.Errorf("clearing connection deadline for %s failed: %w", remote, err)
	}

	i.mu.Lock()
	old := i.Conn
	i.Conn = conn
	i.mu.Unlock()

	if old != nil {
		old.Close()
	}

	return nil
}

// Disconnect closes connection to the IRC server
// Read implements io.Reader for the IRC line scanner. It refreshes the idle
// deadline before every read so a silent, half-open link surfaces as an error
// (and a reconnect) rather than blocking forever.
func (i *Conn) Read(p []byte) (int, error) {
	c := i.sock()
	if c == nil {
		return 0, errNotConnected
	}
	if i.ReadIdleTimeout > 0 {
		if err := c.SetReadDeadline(time.Now().Add(i.ReadIdleTimeout)); err != nil {
			return 0, err
		}
	}
	return c.Read(p)
}

// Nick changes our nickname (e.g. after the server rejects the current one as
// already in use).
func (i *Conn) Nick(nick string) {
	if !i.IsConnected() {
		return
	}
	i.SetNick(nick)
	i.Write([]byte("NICK " + nick + "\r\n"))
}

func (i *Conn) Disconnect() {
	c := i.detachSocket()
	if c == nil {
		return
	}

	defer c.Close()

	if err := c.SetWriteDeadline(time.Now().Add(2 * time.Second)); err == nil {
		c.Write([]byte("QUIT :Goodbye\r\n"))
	}
}

// SendMessage sends the given message string to the connected IRC server
func (i *Conn) SendMessage(message string) {
	if !i.IsConnected() {
		return
	}
	i.mu.RLock()
	channel := i.channel
	i.mu.RUnlock()
	i.Write([]byte("PRIVMSG #" + channel + " :" + message + "\r\n"))
}

// SendNotice sends a notice message to the specified user
func (i *Conn) SendNotice(user string, message string) {
	if !i.IsConnected() {
		return
	}
	i.Write([]byte("NOTICE " + user + " :" + message + "\r\n"))
}

// JoinChannel joins the channel given by channel string
func (i *Conn) JoinChannel(channel string) {
	if !i.IsConnected() {
		return
	}
	i.mu.Lock()
	i.channel = channel
	i.mu.Unlock()
	i.Write([]byte("JOIN #" + channel + "\r\n"))
}

// GetUsers sends a NAMES request to the IRC server
func (i *Conn) GetUsers(channel string) {
	if !i.IsConnected() {
		return
	}
	i.Write([]byte("NAMES #" + channel + "\r\n"))
}

// Pong sends a Pong message to the server, often used after a PING request
func (i *Conn) Pong(server string) {
	if !i.IsConnected() {
		return
	}
	i.Write([]byte("PONG " + server + "\r\n"))
}

// IsConnected returns true if the IRC connection is not null
func (i *Conn) IsConnected() bool {
	return i.sock() != nil
}
