package podcast

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
)

func TestCompatibleSpeech(t *testing.T) {
	const key = "fake-speech-provider-key"
	voiceServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/audio/speech" || r.Header.Get("Authorization") != "Bearer "+key {
			t.Error("speech provider request used the wrong path or credentials")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var payload struct {
			Model          string
			Voice          string
			Input          string
			Speed          float32
			ResponseFormat string `json:"response_format"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || r.Method != http.MethodPost ||
			payload.Model != "test-tts" || payload.Voice != "alloy" || payload.Input != sampleText ||
			payload.Speed != 1.2 || payload.ResponseFormat != "wav" {
			t.Errorf("unexpected speech request: %+v, %v", payload, err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "audio/wav")
		_, _ = w.Write(tinyWAV())
	}))
	defer voiceServer.Close()
	s := newSpeechClient("")
	s.external = voiceServer.Client() // Use the test certificate and loopback address.
	ctx := context.Background()
	row := sqlc.VoiceSetting{
		Provider: string(api.VoiceProviderOpenaiCompatible), Speed: 1.2,
		BaseUrl: pgtype.Text{String: voiceServer.URL + "/v1", Valid: true},
		Model:   pgtype.Text{String: "test-tts", Valid: true},
	}
	if !s.compatibleReachable(ctx, voiceServer.URL, key) {
		t.Fatal("POST-only speech endpoint should be reachable")
	}
	if audio, err := s.synthesize(ctx, row, key, "alloy", sampleText); err != nil || audioFormat(audio) != "wav" {
		t.Fatalf("compatible speech did not produce WAV: %v", err)
	}
}
