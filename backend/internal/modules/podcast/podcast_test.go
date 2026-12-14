package podcast

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/crypto"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
)

func TestVoiceSettings(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	piper := fakePiper(t, nil)
	keys, err := crypto.NewKeyring(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if err != nil {
		t.Fatal(err)
	}
	s := NewService(pool, nil, nil, keys, piper.URL, t.TempDir())
	user := dbtest.User(t, s.q, "voice@example.com")
	row, err := s.voiceRow(ctx, s.q, user)
	if err != nil {
		t.Fatal(err)
	}
	defaults := s.voiceResponse(ctx, row)
	if defaults.Provider != api.VoiceProviderPiper || !defaults.Available || defaults.HasKey ||
		defaults.HostVoice == defaults.GuestVoice || len(defaults.Voices) != 2 {
		t.Fatalf("default settings %+v", defaults)
	}

	// A literal private address and a hostname resolving to loopback are both blocked.
	for _, endpoint := range []string{"https://127.0.0.1", "https://localhost", "https://[::1]", "http://8.8.8.8"} {
		_, err := s.saveVoice(ctx, user, api.VoiceSettingsInput{
			Provider: api.VoiceProviderOpenaiCompatible, HostVoice: "alloy", GuestVoice: "echo",
			Model: ptr("tts-1"), BaseUrl: &endpoint, ApiKey: ptr("fake-speech-key"),
		})
		var invalid invalidVoice
		if !errors.As(err, &invalid) {
			t.Errorf("expected a validation error for %s, got %v", endpoint, err)
		}
	}

	input := api.VoiceSettingsInput{
		Provider: api.VoiceProviderOpenaiCompatible, HostVoice: "alloy", GuestVoice: "nova",
		Model: ptr("tts-1"), BaseUrl: ptr("https://8.8.8.8/v1/"), ApiKey: ptr("fake-speech-key"), Speed: ptr(float32(1.2)),
	}
	if _, err := s.saveVoice(ctx, user, input); err != nil {
		t.Fatal(err)
	}
	stored, err := s.q.GetVoiceSetting(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	key, err := s.voiceKey(stored)
	if err != nil || key != *input.ApiKey || bytes.Contains(stored.ApiKeyCiphertext, []byte(key)) || !stored.KeyVersion.Valid {
		t.Fatal("stored speech key was not encrypted and bound to the user")
	}
	changedOwner := stored
	changedOwner.UserID = uuid.New()
	if _, err := s.voiceKey(changedOwner); !errors.Is(err, crypto.ErrDecrypt) {
		t.Fatalf("key moved to another user: %v", err)
	}

	input.ApiKey, input.GuestVoice = nil, "echo"
	updated, err := s.saveVoice(ctx, user, input)
	if err != nil || updated.GuestVoice != "echo" || updated.Speed != 1.2 ||
		updated.BaseUrl.String != "https://8.8.8.8/v1" || !bytes.Equal(updated.ApiKeyCiphertext, stored.ApiKeyCiphertext) {
		t.Fatalf("voice update did not preserve the existing key: %v", err)
	}
	input.BaseUrl = ptr("https://1.1.1.1/v1")
	if _, err := s.saveVoice(ctx, user, input); err == nil {
		t.Fatal("changing the base URL reused the existing key")
	}

	row, err = s.saveVoice(ctx, user, api.VoiceSettingsInput{
		Provider: api.VoiceProviderPiper, HostVoice: defaultGuest, GuestVoice: defaultHost,
	})
	if err != nil || row.Provider != "piper" || len(row.ApiKeyCiphertext) != 0 || row.Model.Valid || row.BaseUrl.Valid || row.KeyVersion.Valid {
		t.Fatalf("Piper settings switch did not clear compatible credentials: %v", err)
	}
}

func TestPodcastJob(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	inserter, err := jobs.NewInserter(pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var voices []string
	piper := fakePiper(t, func(voice string) {
		mu.Lock()
		defer mu.Unlock()
		voices = append(voices, voice)
	})
	model := &podcastAI{}
	s := NewService(pool, inserter, model, nil, piper.URL, t.TempDir())
	user := dbtest.User(t, s.q, "podcast@example.com")
	other := dbtest.User(t, s.q, "another-podcast-user@example.com")
	insert := func(sql string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if err := pool.QueryRow(ctx, sql+" RETURNING id", args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	project := insert("INSERT INTO projects (user_id, title, goal) VALUES ($1, 'پروژه', 'یادگیری')", user)
	plan := insert("INSERT INTO plans (project_id, user_id, status) VALUES ($1, $2, 'ready')", project, user)
	step := insert("INSERT INTO plan_steps (plan_id, user_id, position, title, summary) VALUES ($1, $2, 1, 'قدم', 'خلاصهٔ گام')", plan, user)
	insert(`INSERT INTO plan_tasks (step_id, plan_id, user_id, position, kind, title, minutes, lesson_status, lesson_content)
		VALUES ($1, $2, $3, 1, 'lesson', 'عنوان درس', 10, 'ready', 'محتوای آماده')`, step, plan, user)

	idle, err := s.getStepPodcast(ctx, user, step)
	if err != nil || idle.Status != api.PodcastStatusIdle || idle.Transcript == nil {
		t.Fatalf("idle response = %+v, %v", idle, err)
	}
	if _, err := s.queuePodcast(ctx, other, step, api.PodcastCreate{}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("another user can queue the podcast: %v", err)
	}
	queued, err := s.queuePodcast(ctx, user, step, api.PodcastCreate{})
	if err != nil || queued.Status != api.PodcastStatusGenerating || queued.Id == nil {
		t.Fatalf("queue response = %+v, %v", queued, err)
	}
	if _, err := s.queuePodcast(ctx, user, step, api.PodcastCreate{Regenerate: ptr(true)}); !errors.Is(err, errGenerating) {
		t.Fatalf("duplicate queue: %v", err)
	}
	var queue string
	var args jobs.PodcastArgs
	if err := pool.QueryRow(ctx, "SELECT queue, args FROM river_job WHERE kind = 'generate_podcast'").Scan(&queue, &args); err != nil {
		t.Fatal(err)
	}
	if queue != jobs.QueueAI || args.PodcastID != *queued.Id || args.Minutes != 6 || args.UserID != user {
		t.Fatalf("unexpected River job: queue %q args %+v", queue, args)
	}

	worker := &Worker{service: s}
	model.err = &ai.ErrAwaitingAgent{}
	var snooze *river.JobSnoozeError
	if err := worker.Work(ctx, &river.Job[jobs.PodcastArgs]{Args: args}); !errors.As(err, &snooze) {
		t.Fatalf("waiting for MCP should park the job: %v", err)
	}
	stillGenerating, err := s.getStepPodcast(ctx, user, step)
	if err != nil || stillGenerating.Status != api.PodcastStatusGenerating {
		t.Fatalf("parked podcast = %+v, %v", stillGenerating, err)
	}
	model.err = nil
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg needed for podcast audio assertions")
	}
	if err := worker.Work(ctx, &river.Job[jobs.PodcastArgs]{Args: args}); err != nil {
		t.Fatal(err)
	}
	if model.request.ProjectID != project || !strings.Contains(model.request.User, "محتوای آماده") {
		t.Fatalf("script prompt missed the ready lesson: %+v", model.request)
	}
	ready, err := s.getStepPodcast(ctx, user, step)
	if err != nil || ready.Status != api.PodcastStatusReady || ready.AudioUrl == nil ||
		ready.DurationSec == nil || !near(*ready.DurationSec, 0.12) || len(ready.Transcript) != 3 ||
		!near(ready.Transcript[1].StartSec, 0.04) || !near(ready.Transcript[2].StartSec, 0.08) ||
		ready.Transcript[0].Speaker != api.Host || ready.Transcript[1].Speaker != api.Guest {
		t.Fatalf("ready podcast = %+v, %v", ready, err)
	}
	mu.Lock()
	if len(voices) != 3 || !slices.Contains(voices, defaultGuest) || !slices.Contains(voices, defaultHost) {
		t.Errorf("synthesized voices = %v", voices)
	}
	mu.Unlock()
	path, _, err := s.audioPath(ctx, user, *ready.Id)
	if err != nil {
		t.Fatal(err)
	}
	audio, err := os.ReadFile(path)
	if err != nil || audioFormat(audio) != "mp3" || !strings.HasPrefix(path, s.store.Dir+"/"+user.String()+"/") {
		t.Fatalf("audio was not stored as private MP3: %v", err)
	}
	existing, err := s.queuePodcast(ctx, user, step, api.PodcastCreate{})
	if err != nil || existing.Id == nil || *existing.Id != *ready.Id {
		t.Fatalf("idempotent request = %+v, %v", existing, err)
	}
	replaced, err := s.queuePodcast(ctx, user, step, api.PodcastCreate{Regenerate: ptr(true), Minutes: ptr(3)})
	if err != nil || replaced.Id == nil || *replaced.Id == *ready.Id {
		t.Fatalf("regenerate = %+v, %v", replaced, err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("replaced MP3 still exists: %v", err)
	}

	model.err = errors.New("fake model error")
	if err := worker.Work(ctx, &river.Job[jobs.PodcastArgs]{
		JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 3},
		Args:   jobs.PodcastArgs{PodcastID: *replaced.Id, UserID: user, Minutes: 3},
	}); err == nil {
		t.Fatal("expected AI generation failure")
	}
	failed, err := s.getStepPodcast(ctx, user, step)
	if err != nil || failed.Status != api.PodcastStatusFailed || failed.Error == nil || strings.Contains(*failed.Error, "fake") {
		t.Fatalf("failed podcast = %+v, %v", failed, err)
	}
}

type podcastAI struct {
	request ai.Request
	err     error
}

func (f *podcastAI) Preflight(context.Context, uuid.UUID, ai.Tier) error { return f.err }

func (f *podcastAI) Complete(_ context.Context, _ uuid.UUID, tier ai.Tier, input ai.Request) (ai.Response, error) {
	f.request = input
	if tier != ai.Medium {
		return ai.Response{}, errors.New("expected medium model")
	}
	return ai.Response{Text: `{"title":"پادکست","lines":[{"speaker":"host","text":"سلام"},
		{"speaker":"guest","text":"چرا؟"},{"speaker":"host","text":"یک مثال را بررسی می‌کنیم."}]}`}, f.err
}

func fakePiper(t *testing.T, heard func(string)) *httptest.Server {
	t.Helper()
	wav := tinyWAV()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /voices":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode([]api.VoiceOption{
				{Id: defaultHost, Label: "امیر"}, {Id: defaultGuest, Label: "گنجی"},
			})
		case "POST /synthesize":
			var input struct {
				Text  string
				Voice string
				Speed float32
			}
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Text == "" || input.Speed != 1 {
				t.Errorf("invalid synthesis payload: %+v, %v", input, err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if heard != nil {
				heard(input.Voice)
			}
			w.Header().Set("Content-Type", "audio/wav")
			_, _ = w.Write(wav)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func tinyWAV() []byte {
	// 40ms of mono 24 kHz PCM with a small nonzero amplitude.
	const dataSize = 1920
	data := make([]byte, 44+dataSize)
	copy(data, "RIFF")
	binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
	copy(data[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1)
	binary.LittleEndian.PutUint16(data[22:], 1)
	binary.LittleEndian.PutUint32(data[24:], 24000)
	binary.LittleEndian.PutUint32(data[28:], 48000)
	binary.LittleEndian.PutUint16(data[32:], 2)
	binary.LittleEndian.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], dataSize)
	for i := 44; i < len(data); i += 2 {
		binary.LittleEndian.PutUint16(data[i:], uint16(i%100))
	}
	return data
}

func near(actual, expected float32) bool {
	return actual > expected-0.001 && actual < expected+0.001
}

func ptr[T any](value T) *T { return &value }
