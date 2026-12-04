package transport

import (
	"net/url"
	"testing"
)

func TestCheckHost(t *testing.T) {
	tests := map[string]bool{
		"localhost":             true,
		"127.0.0.1":             true,
		"127.0.0.53":            true,
		"::1":                   true,
		"localhost.example.org": false,
		"127.0.0.1.example.org": false,
		"mail.example.org":      false,
		"192.0.2.1":             false,
		"":                      false,
	}

	for host, want := range tests {
		if got := SecurityNone.CheckHost(host) == nil; got != want {
			t.Errorf("plain to %q allowed = %v, want %v", host, got, want)
		}
		if err := SecurityStartTLS.CheckHost(host); err != nil {
			t.Errorf("STARTTLS to %q: %v", host, err)
		}
	}
	for _, unknown := range []Security{"", "ssl"} {
		if unknown.CheckHost("mail.example.org") == nil {
			t.Errorf("mode %q was accepted", unknown)
		}
	}
}

func TestCheckURL(t *testing.T) {
	tests := map[string]bool{
		"https://dav.example.org/":  true,
		"http://127.0.0.1:5232/":    true,
		"http://localhost:5232/":    true,
		"http://dav.example.org/":   false,
		"http://localhost.evil.org": false,
		"ftp://dav.example.org/":    false,
		"dav.example.org":           false,
	}

	for raw, want := range tests {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		if got := CheckURL(u) == nil; got != want {
			t.Errorf("CheckURL(%q) allowed = %v, want %v", raw, got, want)
		}
	}
}
