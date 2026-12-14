package ai

import (
	"net/http"
	"net/netip"
	"net/url"

	"github.com/mahtifarahani/hanichishi/backend/internal/netguard"
)

// endpointClient returns the HTTP client for a user-supplied openai_compatible endpoint.
// Public addresses are always fine. The localhost case that validation accepts keeps working
// but may only reach loopback. Anything else private needs AI_ALLOW_PRIVATE_BASE_URL.
func endpointClient(baseURL string, allowPrivate bool) *http.Client {
	p := netguard.Policy{AnyPort: true}
	switch {
	case allowPrivate:
		p.Permit = func(netip.Addr) bool { return true }
	case isLocalhost(baseURL):
		p.Permit = netguard.LoopbackOnly
	}
	return netguard.NewClient(p)
}

func isLocalhost(baseURL string) bool {
	u, err := url.Parse(baseURL)
	if err != nil {
		return false
	}
	h := u.Hostname()
	return h == "localhost" || h == "127.0.0.1"
}
