package podcast

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

type PodcastHandler struct{ service *Service }

func NewHandler(s *Service) *PodcastHandler { return &PodcastHandler{service: s} }

var (
	unauthorized = api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد حساب خود شوید."}
	noStep       = api.NotFoundJSONResponse{Code: "not_found", Message: "این گام پیدا نشد."}
	noAudio      = api.NotFoundJSONResponse{Code: "not_found", Message: "صدای پادکست پیدا نشد."}
	voiceFailed  = "ساخت نمونهٔ صوتی ممکن نبود. تنظیمات صدا را بررسی کنید."
)

func (h *PodcastHandler) GetVoiceSettings(ctx context.Context, _ api.GetVoiceSettingsRequestObject) (api.GetVoiceSettingsResponseObject, error) {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetVoiceSettings401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	row, err := h.service.voiceRow(ctx, h.service.q, user.ID)
	if err != nil {
		return nil, err
	}
	return api.GetVoiceSettings200JSONResponse(h.service.voiceResponse(ctx, row)), nil
}

func (h *PodcastHandler) UpdateVoiceSettings(ctx context.Context, req api.UpdateVoiceSettingsRequestObject) (api.UpdateVoiceSettingsResponseObject, error) {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.UpdateVoiceSettings401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.UpdateVoiceSettings400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{
			Code: "invalid_request", Message: "تنظیمات صدا را وارد کنید.",
		}}, nil
	}
	row, err := h.service.saveVoice(ctx, user.ID, *req.Body)
	var invalid invalidVoice
	if errors.As(err, &invalid) {
		return api.UpdateVoiceSettings400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{
			Code: "invalid_voice_settings", Message: invalid.Error(),
		}}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.UpdateVoiceSettings200JSONResponse(h.service.voiceResponse(ctx, row)), nil
}

func (h *PodcastHandler) TestVoice(ctx context.Context, _ api.TestVoiceRequestObject) (api.TestVoiceResponseObject, error) {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.TestVoice401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	row, err := h.service.voiceRow(ctx, h.service.q, user.ID)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	key, err := h.service.voiceKey(row)
	if err == nil {
		_, err = h.service.tts.synthesize(ctx, row, key, row.HostVoice, sampleText)
	}
	elapsed := int(time.Since(start).Milliseconds())
	out := api.TestVoice200JSONResponse{Ok: err == nil, LatencyMs: &elapsed}
	if err != nil {
		out.Error = &voiceFailed
	}
	return out, nil
}

func (h *PodcastHandler) GetVoiceSample(ctx context.Context, req api.GetVoiceSampleRequestObject) (api.GetVoiceSampleResponseObject, error) {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetVoiceSample401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	invalid := api.GetVoiceSample400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{
		Code: "voice_sample_failed", Message: voiceFailed,
	}}
	row, err := h.service.voiceRow(ctx, h.service.q, user.ID)
	if err != nil {
		return nil, err
	}
	voice := req.Params.Voice
	if voice != row.HostVoice && voice != row.GuestVoice {
		options, _ := h.service.voiceOptions(ctx, row)
		if !includesVoice(options, voice) {
			return invalid, nil
		}
	}
	key, err := h.service.voiceKey(row)
	if err != nil {
		return invalid, nil
	}
	audio, err := h.service.tts.synthesize(ctx, row, key, voice, sampleText)
	if err != nil {
		return invalid, nil
	}
	pcm, err := decodePCM(ctx, audio)
	if err != nil {
		return invalid, nil
	}
	var mp3 bytes.Buffer
	if err := encodeMP3(ctx, bytes.NewReader(pcm), &mp3); err != nil {
		return invalid, nil
	}
	return api.GetVoiceSample200AudiompegResponse{Body: &mp3, ContentLength: int64(mp3.Len())}, nil
}

func (h *PodcastHandler) GetStepPodcast(ctx context.Context, req api.GetStepPodcastRequestObject) (api.GetStepPodcastResponseObject, error) {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetStepPodcast401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.service.getStepPodcast(ctx, user.ID, req.StepId)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.GetStepPodcast404JSONResponse{NotFoundJSONResponse: noStep}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GetStepPodcast200JSONResponse(out), nil
}

func (h *PodcastHandler) CreateStepPodcast(ctx context.Context, req api.CreateStepPodcastRequestObject) (api.CreateStepPodcastResponseObject, error) {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.CreateStepPodcast401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	input := api.PodcastCreate{}
	if req.Body != nil {
		input = *req.Body
	}
	out, err := h.service.queuePodcast(ctx, user.ID, req.StepId, input)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.CreateStepPodcast404JSONResponse{NotFoundJSONResponse: noStep}, nil
	case errors.Is(err, errGenerating):
		return api.CreateStepPodcast409JSONResponse{Code: "podcast_generating", Message: "پادکست در حال ساخته‌شدن است."}, nil
	case errors.Is(err, ai.ErrNotConfigured):
		return api.CreateStepPodcast409JSONResponse{Code: "ai_not_configured", Message: "برای مدل متوسط هنوز کلیدی تنظیم نشده است."}, nil
	case errors.Is(err, errVoice):
		return api.CreateStepPodcast409JSONResponse{Code: "voice_not_configured", Message: "سرویس صوتی در دسترس نیست. تنظیمات صدا را بررسی کنید."}, nil
	case errors.Is(err, ai.ErrQuotaExceeded):
		return api.CreateStepPodcast429JSONResponse{QuotaExceededJSONResponse: api.QuotaExceededJSONResponse{
			Code: "quota_exceeded", Message: "سهمیهٔ رایگان امروز برای مدل متوسط تمام شده است.",
		}}, nil
	case err != nil:
		return nil, err
	default:
		return api.CreateStepPodcast202JSONResponse(out), nil
	}
}

func (h *PodcastHandler) GetPodcastAudio(ctx context.Context, req api.GetPodcastAudioRequestObject) (api.GetPodcastAudioResponseObject, error) {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetPodcastAudio401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	path, modified, err := h.service.audioPath(ctx, user.ID, req.PodcastId)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.GetPodcastAudio404JSONResponse{NotFoundJSONResponse: noAudio}, nil
	}
	if err != nil {
		return nil, err
	}
	return &audioResponse{path: path, modified: modified}, nil
}

type audioResponse struct {
	path     string
	modified time.Time
	request  *http.Request
}

// AudioRequest retains the HTTP headers that the strict request discards.
func AudioRequest(next api.StrictHandlerFunc, operation string) api.StrictHandlerFunc {
	if operation != "GetPodcastAudio" {
		return next
	}
	return func(ctx context.Context, w http.ResponseWriter, req *http.Request, input any) (any, error) {
		response, err := next(ctx, w, req, input)
		if audio, ok := response.(*audioResponse); ok {
			audio.request = req
		}
		return response, err
	}
}

func (response *audioResponse) VisitGetPodcastAudioResponse(w http.ResponseWriter) error {
	file, err := os.Open(response.path)
	if errors.Is(err, os.ErrNotExist) {
		return (api.GetPodcastAudio404JSONResponse{NotFoundJSONResponse: noAudio}).VisitGetPodcastAudioResponse(w)
	}
	if err != nil {
		return err
	}
	defer file.Close()
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("Cache-Control", "private")
	http.ServeContent(w, response.request, "podcast.mp3", response.modified, file)
	return nil
}
