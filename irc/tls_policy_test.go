package irc

import (
	"crypto/tls"
	"testing"
)

func TestTLSSecurityPolicy(t *testing.T) {
	cases := []struct {
		host          string
		compatibility bool
	}{
		{"irc.irchighway.net", true},
		{"IRC.IRCHIGHWAY.NET", true},
		{"irc.irchighway.net.", true},
		{"irc.example.com", false},
		{"irc.irchighway.net.example.com", false},
		{"fakeirc.irchighway.net", false},
		{"127.0.0.1", false},
		{"192.0.2.1", false},
	}

	for _, tc := range cases {
		t.Run(tc.host, func(t *testing.T) {
			config := tlsConfigForHost(tc.host)

			if config.InsecureSkipVerify != tc.compatibility {
				t.Fatal("incorrect certificate policy")
			}

			if config.MinVersion != tls.VersionTLS12 {
				t.Fatal("incorrect minimum TLS version")
			}

			if config.MaxVersion != 0 {
				t.Fatal("unexpected maximum TLS restriction")
			}

			if len(config.CipherSuites) != 0 {
				t.Fatal("unexpected custom cipher suites")
			}
		})
	}
}
