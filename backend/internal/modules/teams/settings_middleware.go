package teams

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

type teamDescriptionKey struct{}

// TeamDescriptionField distinguishes an omitted description from an explicit null on PATCH.
func TeamDescriptionField(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || !strings.HasPrefix(r.URL.Path, "/api/teams/") ||
			strings.Contains(strings.TrimPrefix(r.URL.Path, "/api/teams/"), "/") {
			next.ServeHTTP(w, r)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(invalidBody)
			return
		}
		_ = r.Body.Close()
		r.Body = io.NopCloser(bytes.NewReader(body))
		var fields map[string]json.RawMessage
		if json.Unmarshal(body, &fields) == nil {
			if _, ok := fields["description"]; ok {
				r = r.WithContext(context.WithValue(r.Context(), teamDescriptionKey{}, true))
			}
		}
		next.ServeHTTP(w, r)
	})
}
