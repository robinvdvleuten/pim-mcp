// Package transport holds the rule for when a connection may be unencrypted.
package transport

import (
	"errors"
	"fmt"
	"net"
	"net/url"
)

// ErrInsecure means an unencrypted connection was requested for a host that
// isn't loopback.
var ErrInsecure = errors.New("unencrypted connections are only allowed on loopback")

// Security is how an IMAP connection is protected. It is stored in the config
// file, so its values are words.
type Security string

// The IMAP security modes.
const (
	SecurityTLS      Security = "tls"
	SecurityStartTLS Security = "starttls"
	SecurityNone     Security = "none"
)

// CheckHost refuses a mode it doesn't know, and a plain connection to a host
// that isn't loopback.
func (s Security) CheckHost(host string) error {
	switch s {
	case SecurityTLS, SecurityStartTLS, SecurityNone:
	default:
		return fmt.Errorf("IMAP security %q must be %s, %s or %s", s, SecurityTLS, SecurityStartTLS, SecurityNone)
	}
	if s == SecurityNone && !isLoopback(host) {
		return fmt.Errorf("plain IMAP to %s: %w", host, ErrInsecure)
	}
	return nil
}

func isLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// CheckURL refuses a URL that would send credentials unencrypted.
func CheckURL(u *url.URL) error {
	switch {
	case u.Scheme == "https":
		return nil
	case u.Scheme == "http" && isLoopback(u.Hostname()):
		return nil
	case u.Scheme == "http":
		return fmt.Errorf("connect to %s: %w", u.Hostname(), ErrInsecure)
	default:
		return fmt.Errorf("unsupported URL scheme %q", u.Scheme)
	}
}
