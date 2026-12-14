package podcast

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/netguard"
)

type speechClient struct {
	piperURL string
	piper    *http.Client
	external *http.Client
}

func newSpeechClient(piperURL string) *speechClient {
	piperTransport := http.DefaultTransport.(*http.Transport).Clone()
	piperTransport.Proxy = nil
	external := netguard.NewClient(netguard.Policy{AnyPort: true, Timeout: 70 * time.Second})
	// Credentials belong to the configured endpoint, including across redirects.
	external.CheckRedirect = rejectRedirect
	return &speechClient{
		piperURL: strings.TrimRight(piperURL, "/"),
		piper:    &http.Client{Transport: piperTransport, Timeout: 70 * time.Second, CheckRedirect: rejectRedirect},
		external: external,
	}
}

func rejectRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

func (s *speechClient) piperVoices(ctx context.Context) ([]api.VoiceOption, error) {
	voices := []api.VoiceOption{}
	if s.piperURL == "" {
		return voices, errVoice
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.piperURL+"/voices", nil)
	if err != nil {
		return voices, errVoice
	}
	res, err := s.piper.Do(req)
	if err != nil {
		return voices, errVoice
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return voices, errVoice
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 32<<10)).Decode(&voices); err != nil || len(voices) == 0 {
		return []api.VoiceOption{}, errVoice
	}
	for i := range voices {
		voices[i].Provider = api.VoiceProviderPiper
	}
	return voices, nil
}

func speechURL(base string) string {
	if !strings.HasSuffix(base, "/v1") {
		base += "/v1"
	}
	return base + "/audio/speech"
}

func (s *speechClient) compatibleReachable(ctx context.Context, base, key string) bool {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, speechURL(base), nil)
	if err != nil {
		return false
	}
	req.Header.Set("Authorization", "Bearer "+key)
	res, err := s.external.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	// Some speech-only gateways register only POST. The explicit voice test
	// verifies the model and credentials without charging for every read.
	return res.StatusCode/100 == 2 || res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusMethodNotAllowed
}

func (s *speechClient) synthesize(ctx context.Context, settings sqlc.VoiceSetting, key, voice, text string) ([]byte, error) {
	client, endpoint := s.piper, s.piperURL+"/synthesize"
	params := map[string]any{"text": text, "voice": voice, "speed": settings.Speed}
	if settings.Provider == string(api.VoiceProviderOpenaiCompatible) {
		client, endpoint = s.external, speechURL(settings.BaseUrl.String)
		delete(params, "text")
		params["input"] = text
		params["model"] = settings.Model.String
		params["response_format"] = "wav"
	}
	body, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, errVoice
	}
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, errVoice
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, errVoice
	}
	const maxAudio = 8 << 20
	audio, err := io.ReadAll(io.LimitReader(res.Body, maxAudio+1))
	if err != nil || len(audio) > maxAudio || audioFormat(audio) == "" {
		return nil, errors.New("speech provider returned invalid audio")
	}
	return audio, nil
}

func audioFormat(audio []byte) string {
	switch {
	case len(audio) >= 44 && string(audio[:4]) == "RIFF" && string(audio[8:12]) == "WAVE":
		return "wav"
	case len(audio) >= 10 && (string(audio[:3]) == "ID3" || audio[0] == 0xff && audio[1]&0xe0 == 0xe0):
		return "mp3"
	default:
		return ""
	}
}
