package ai

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mahtifarahani/hanichishi/backend/internal/netguard"
)

func TestEndpointClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) }))
	defer srv.Close() // listens on 127.0.0.1

	// The explicitly allowed localhost endpoint keeps working.
	local := "http://127.0.0.1:" + srv.URL[len("http://127.0.0.1:"):]
	resp, err := endpointClient(local, false).Get(srv.URL)
	if err != nil {
		t.Fatalf("localhost endpoint rejected: %v", err)
	}
	_ = resp.Body.Close()

	// Any other base URL may not reach loopback or private addresses...
	for _, base := range []string{"https://llm.example.com/v1", "http://10.0.0.5:8000/v1"} {
		if _, err := endpointClient(base, false).Get(srv.URL); !netguard.IsBlocked(err) {
			t.Errorf("base %s reached loopback: err = %v", base, err)
		}
	}
	// ...and a localhost endpoint may not reach other private addresses.
	if _, err := endpointClient(local, false).Get("http://10.0.0.5:8000/"); !netguard.IsBlocked(err) {
		t.Errorf("localhost endpoint reached 10.0.0.5: err = %v", err)
	}

	// The operator switch opens everything.
	resp, err = endpointClient("http://10.0.0.5:8000/v1", true).Get(srv.URL)
	if err != nil {
		t.Fatalf("AllowPrivateBaseURL: %v", err)
	}
	_ = resp.Body.Close()
}
