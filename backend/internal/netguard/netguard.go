// Package netguard builds HTTP clients for fetching URLs that users control.
//
// The check runs inside the dialer, on the IP address that is actually about to be
// connected, so DNS rebinding and redirects cannot reach internal services.
package netguard

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

// ErrBlocked is returned (wrapped) when a request targets a forbidden address, port or scheme.
var ErrBlocked = errors.New("netguard: destination not allowed")

// MaxRedirects is how many redirects a guarded client follows.
const MaxRedirects = 5

// Policy tunes a guarded client. The zero value is the strict one used for user URLs:
// public addresses only, ports 80 and 443 only.
type Policy struct {
	// Ports lists the allowed destination ports; nil means 80 and 443.
	Ports []int
	// AnyPort allows every port (still public addresses only).
	AnyPort bool
	// Permit lets specific addresses through even if they are not public.
	// It is how tests reach httptest servers and how localhost LLM endpoints are allowed.
	Permit func(netip.Addr) bool
	// Timeout bounds one whole request including redirects; zero means no client-level timeout.
	Timeout time.Duration
	// HeaderTimeout bounds the wait for response headers after the request is sent; zero means none.
	HeaderTimeout time.Duration
}

var blockedPrefixes = mustPrefixes(
	"0.0.0.0/8",       // "this" network
	"100.64.0.0/10",   // CGNAT
	"192.0.0.0/24",    // IETF protocol assignments
	"192.0.2.0/24",    // documentation
	"198.18.0.0/15",   // benchmarking
	"198.51.100.0/24", // documentation
	"203.0.113.0/24",  // documentation
	"240.0.0.0/4",     // reserved (incl. broadcast)
	"100::/64",        // discard-only
	"2001:db8::/32",   // documentation
)

func mustPrefixes(s ...string) []netip.Prefix {
	out := make([]netip.Prefix, len(s))
	for i, v := range s {
		out[i] = netip.MustParsePrefix(v)
	}
	return out
}

var (
	nat64  = netip.MustParsePrefix("64:ff9b::/96")
	sixToF = netip.MustParsePrefix("2002::/16")
)

// IsPublic reports whether ip is a globally routable unicast address.
func IsPublic(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || ip.IsUnspecified() || ip.IsLoopback() || ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsInterfaceLocalMulticast() ||
		ip.IsMulticast() {
		return false
	}
	for _, p := range blockedPrefixes {
		if p.Contains(ip) {
			return false
		}
	}
	// Tunnel formats that embed an IPv4 address must not smuggle in a private one.
	switch {
	case nat64.Contains(ip):
		b := ip.As16()
		return IsPublic(netip.AddrFrom4([4]byte{b[12], b[13], b[14], b[15]}))
	case sixToF.Contains(ip):
		b := ip.As16()
		return IsPublic(netip.AddrFrom4([4]byte{b[2], b[3], b[4], b[5]}))
	}
	return true
}

func (p Policy) portAllowed(port int) bool {
	if p.AnyPort {
		return true
	}
	if p.Ports == nil {
		return port == 80 || port == 443
	}
	for _, v := range p.Ports {
		if v == port {
			return true
		}
	}
	return false
}

// check validates one dial target ("ip:port"), as passed to net.Dialer.Control.
func (p Policy) check(address string) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil {
		return fmt.Errorf("%w: unparsable address", ErrBlocked)
	}
	if !p.portAllowed(int(ap.Port())) {
		return fmt.Errorf("%w: port %d", ErrBlocked, ap.Port())
	}
	if !IsPublic(ap.Addr()) && (p.Permit == nil || !p.Permit(ap.Addr().Unmap())) {
		return fmt.Errorf("%w: non-public address", ErrBlocked)
	}
	return nil
}

// NewClient returns an HTTP client that enforces the policy on every connection it opens,
// follows at most MaxRedirects redirects, and only speaks http/https. It ignores proxy
// environment variables, since a proxy would hide the real destination from the dialer.
func NewClient(p Policy) *http.Client {
	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			return p.check(address)
		},
	}
	tr := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: p.HeaderTimeout,
	}
	return &http.Client{
		Transport: tr,
		Timeout:   p.Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > MaxRedirects {
				return fmt.Errorf("stopped after %d redirects", MaxRedirects)
			}
			return checkScheme(req.URL.Scheme)
		},
	}
}

func checkScheme(scheme string) error {
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("%w: scheme %q", ErrBlocked, scheme)
	}
	return nil
}

// IsBlocked reports whether err (or anything it wraps) is a netguard rejection.
func IsBlocked(err error) bool { return errors.Is(err, ErrBlocked) }

// LoopbackOnly permits just the loopback addresses, for explicitly allowed localhost endpoints.
func LoopbackOnly(ip netip.Addr) bool { return ip.IsLoopback() }
