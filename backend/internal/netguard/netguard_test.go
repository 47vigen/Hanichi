package netguard

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestIsPublic(t *testing.T) {
	tests := []struct {
		ip   string
		want bool
	}{
		{"8.8.8.8", true},
		{"1.1.1.1", true},
		{"2606:4700:4700::1111", true},
		{"127.0.0.1", false},
		{"127.255.255.254", false},
		{"::1", false},
		{"0.0.0.0", false},
		{"::", false},
		{"10.0.0.1", false},
		{"172.16.0.1", false},
		{"172.31.255.255", false},
		{"172.32.0.1", true},
		{"192.168.1.1", false},
		{"169.254.169.254", false}, // cloud metadata
		{"100.64.0.1", false},      // CGNAT
		{"100.127.255.255", false},
		{"100.128.0.1", true},
		{"224.0.0.1", false},
		{"239.255.255.250", false},
		{"255.255.255.255", false},
		{"240.0.0.1", false},
		{"198.18.0.1", false},
		{"fc00::1", false}, // ULA
		{"fd12:3456::1", false},
		{"fe80::1", false},
		{"ff02::1", false},
		{"::ffff:127.0.0.1", false}, // IPv4-mapped
		{"::ffff:10.1.2.3", false},
		{"::ffff:8.8.8.8", true},
		{"64:ff9b::7f00:1", false}, // NAT64 wrapping 127.0.0.1
		{"64:ff9b::808:808", true},
		{"2002:0a00:0001::1", false}, // 6to4 wrapping 10.0.0.1
	}
	for _, tt := range tests {
		if got := IsPublic(netip.MustParseAddr(tt.ip)); got != tt.want {
			t.Errorf("IsPublic(%s) = %v, want %v", tt.ip, got, tt.want)
		}
	}
}

func TestPolicyCheck(t *testing.T) {
	strict := Policy{}
	for addr, wantErr := range map[string]bool{
		"8.8.8.8:80":         false,
		"8.8.8.8:443":        false,
		"8.8.8.8:8080":       true,
		"8.8.8.8:22":         true,
		"10.0.0.1:80":        true,
		"127.0.0.1:443":      true,
		"[::1]:443":          true,
		"[2606:4700::1]:443": false,
		"not-an-address":     true,
	} {
		err := strict.check(addr)
		if (err != nil) != wantErr {
			t.Errorf("check(%q) err = %v, wantErr %v", addr, err, wantErr)
		}
		if err != nil && !IsBlocked(err) {
			t.Errorf("check(%q) error is not ErrBlocked: %v", addr, err)
		}
	}

	anyPort := Policy{AnyPort: true}
	if err := anyPort.check("8.8.8.8:8443"); err != nil {
		t.Errorf("AnyPort should allow 8443: %v", err)
	}
	if err := anyPort.check("10.0.0.1:8443"); err == nil {
		t.Error("AnyPort must still block private addresses")
	}

	loop := Policy{AnyPort: true, Permit: LoopbackOnly}
	if err := loop.check("127.0.0.1:11434"); err != nil {
		t.Errorf("loopback permitted: %v", err)
	}
	if err := loop.check("10.0.0.1:11434"); err == nil {
		t.Error("loopback-only policy must not permit 10.0.0.1")
	}
}

func TestClientBlocksLoopbackServer(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
	}))
	defer srv.Close()

	// httptest listens on 127.0.0.1 with a random port: blocked by both the IP and the port rule.
	_, err := NewClient(Policy{}).Get(srv.URL)
	if err == nil || !IsBlocked(err) {
		t.Fatalf("err = %v, want ErrBlocked", err)
	}
	if hits.Load() != 0 {
		t.Fatal("blocked request reached the server")
	}

	// A literal private IP is rejected after resolution, before connecting.
	for _, u := range []string{"http://10.0.0.1/", "http://169.254.169.254/latest/meta-data/", "http://[::1]/", "http://0.0.0.0/"} {
		if _, err := NewClient(Policy{Timeout: 3 * time.Second}).Get(u); !IsBlocked(err) {
			t.Errorf("GET %s: err = %v, want ErrBlocked", u, err)
		}
	}
	// A hostname that resolves to loopback is rejected too (DNS is resolved by the dialer).
	if _, err := NewClient(Policy{Timeout: 3 * time.Second}).Get("http://localhost/"); !IsBlocked(err) {
		t.Errorf("GET localhost: err = %v, want ErrBlocked", err)
	}
}

func TestClientAllowsPermittedAndRejectsRedirectToPrivate(t *testing.T) {
	var privateHit atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		privateHit.Add(1)
	}))
	defer target.Close()

	// The permitted server redirects to a private address that is NOT permitted.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			_, _ = w.Write([]byte("hello"))
		case "/to-private":
			http.Redirect(w, r, "http://10.0.0.1/secret", http.StatusFound)
		case "/to-ftp":
			http.Redirect(w, r, "ftp://example.com/x", http.StatusFound)
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		}
	}))
	defer srv.Close()

	srvAddr := netip.MustParseAddrPort(strings.TrimPrefix(srv.URL, "http://"))
	c := NewClient(Policy{AnyPort: true, Permit: func(a netip.Addr) bool { return a == srvAddr.Addr() }, Timeout: 5 * time.Second})

	resp, err := c.Get(srv.URL + "/ok")
	if err != nil {
		t.Fatalf("permitted request failed: %v", err)
	}
	_ = resp.Body.Close()

	// 10.0.0.1 is private and not permitted: the dialer refuses the redirect target.
	// (AnyPort is on so the port rule cannot be what rejects it.)
	if _, err := c.Get(srv.URL + "/to-private"); !IsBlocked(err) {
		t.Errorf("redirect to private: err = %v, want ErrBlocked", err)
	}
	if _, err := c.Get(srv.URL + "/to-ftp"); !IsBlocked(err) {
		t.Errorf("redirect to ftp: err = %v, want ErrBlocked", err)
	}
	if _, err := c.Get(srv.URL + "/loop"); err == nil || !strings.Contains(err.Error(), "redirects") {
		t.Errorf("redirect loop: err = %v, want redirect limit", err)
	}
}

func TestCheckRedirectLimit(t *testing.T) {
	c := NewClient(Policy{})
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://example.com/", nil)
	via := make([]*http.Request, MaxRedirects)
	if err := c.CheckRedirect(req, via); err != nil {
		t.Errorf("%d previous requests should still be allowed: %v", MaxRedirects, err)
	}
	if err := c.CheckRedirect(req, append(via, req)); err == nil {
		t.Error("the sixth redirect must be refused")
	}
}
