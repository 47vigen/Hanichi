package podcast

import (
	"context"
	"errors"
	"math"
	"net"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/netguard"
)

const (
	defaultHost  = "fa_IR-amir-medium"
	defaultGuest = "fa_IR-ganji-medium"
	sampleText   = "سلام! من هنی‌چی هستم."
)

type invalidVoice string

func (e invalidVoice) Error() string { return string(e) }

func (s *Service) voiceRow(ctx context.Context, q *sqlc.Queries, userID uuid.UUID) (sqlc.VoiceSetting, error) {
	row, err := q.GetVoiceSetting(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.VoiceSetting{
			UserID: userID, Provider: string(api.VoiceProviderPiper), Speed: 1,
			HostVoice: defaultHost, GuestVoice: defaultGuest,
		}, nil
	}
	return row, err
}

func (s *Service) voiceOptions(ctx context.Context, row sqlc.VoiceSetting) ([]api.VoiceOption, bool) {
	if row.Provider == string(api.VoiceProviderPiper) {
		voices, err := s.tts.piperVoices(ctx)
		return voices, err == nil && includesVoice(voices, row.HostVoice) && includesVoice(voices, row.GuestVoice)
	}
	voices := []api.VoiceOption{}
	for _, name := range []string{"alloy", "ash", "ballad", "cedar", "coral", "echo", "fable", "marin", "nova", "onyx", "sage", "shimmer", "verse", row.HostVoice, row.GuestVoice} {
		if !includesVoice(voices, name) {
			voices = append(voices, api.VoiceOption{Id: name, Label: name, Provider: api.VoiceProviderOpenaiCompatible})
		}
	}
	key, err := s.voiceKey(row)
	return voices, err == nil && s.tts.compatibleReachable(ctx, row.BaseUrl.String, key)
}

func (s *Service) voiceResponse(ctx context.Context, row sqlc.VoiceSetting) api.VoiceSettings {
	voices, available := s.voiceOptions(ctx, row)
	return api.VoiceSettings{
		Provider: api.VoiceProvider(row.Provider), HostVoice: row.HostVoice, GuestVoice: row.GuestVoice,
		Speed: &row.Speed, Model: textPointer(row.Model), BaseUrl: textPointer(row.BaseUrl),
		HasKey: len(row.ApiKeyCiphertext) > 0, Voices: voices, Available: available,
	}
}

func includesVoice(voices []api.VoiceOption, id string) bool {
	return slices.ContainsFunc(voices, func(voice api.VoiceOption) bool { return voice.Id == id })
}

func (s *Service) saveVoice(ctx context.Context, userID uuid.UUID, input api.VoiceSettingsInput) (sqlc.VoiceSetting, error) {
	in := sqlc.UpsertVoiceSettingParams{
		UserID: userID, Provider: string(input.Provider), Speed: 1,
		HostVoice: strings.TrimSpace(input.HostVoice), GuestVoice: strings.TrimSpace(input.GuestVoice),
	}
	if !input.Provider.Valid() || !validVoiceID(in.HostVoice) || !validVoiceID(in.GuestVoice) {
		return sqlc.VoiceSetting{}, invalidVoice("برای میزبان و مهمان صدای معتبر انتخاب کنید.")
	}
	if input.Speed != nil {
		in.Speed = *input.Speed
	}
	if in.Speed < 0.7 || in.Speed > 1.5 || math.IsNaN(float64(in.Speed)) {
		return sqlc.VoiceSetting{}, invalidVoice("سرعت صدا باید بین ۰٫۷ و ۱٫۵ باشد.")
	}
	if input.Provider == api.VoiceProviderPiper {
		voices, err := s.tts.piperVoices(ctx)
		if err != nil {
			// The bundled voices can be selected while the service is starting up.
			for _, id := range []string{defaultHost, defaultGuest, "fa_IR-gyro-medium", "fa_IR-reza_ibrahim-medium"} {
				voices = append(voices, api.VoiceOption{Id: id})
			}
		}
		if !includesVoice(voices, in.HostVoice) || !includesVoice(voices, in.GuestVoice) {
			return sqlc.VoiceSetting{}, invalidVoice("صدای انتخاب‌شده در Piper وجود ندارد.")
		}
	} else {
		model := strings.TrimSpace(value(input.Model))
		if model == "" || utf8.RuneCountInString(model) > 120 || strings.ContainsRune(model, 0) {
			return sqlc.VoiceSetting{}, invalidVoice("نام مدل صوتی معتبر نیست.")
		}
		baseURL, err := validateVoiceURL(ctx, value(input.BaseUrl))
		if err != nil {
			return sqlc.VoiceSetting{}, err
		}
		in.Model = pgtype.Text{String: model, Valid: true}
		in.BaseUrl = pgtype.Text{String: baseURL, Valid: true}
	}

	var updated sqlc.VoiceSetting
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.LockVoiceSettingsUser(ctx, userID); err != nil {
			return err
		}
		if input.Provider == api.VoiceProviderOpenaiCompatible {
			key := strings.TrimSpace(value(input.ApiKey))
			if key == "" {
				stored, err := s.voiceRow(ctx, q, userID)
				if err != nil {
					return err
				}
				if stored.BaseUrl != in.BaseUrl || len(stored.ApiKeyCiphertext) == 0 {
					return invalidVoice("برای این نشانی باید کلید API وارد کنید.")
				}
				in.ApiKeyCiphertext, in.KeyVersion = stored.ApiKeyCiphertext, stored.KeyVersion
			} else {
				if len(key) > 4096 || strings.ContainsFunc(key, unicode.IsControl) {
					return invalidVoice("کلید API معتبر نیست.")
				}
				ciphertext, version, err := s.keys.Encrypt([]byte(key), voiceAAD(userID))
				if err != nil {
					return err
				}
				in.ApiKeyCiphertext = ciphertext
				in.KeyVersion = pgtype.Int4{Int32: int32(version), Valid: true}
			}
		}
		var err error
		updated, err = q.UpsertVoiceSetting(ctx, in)
		return err
	})
	return updated, err
}

func validVoiceID(id string) bool {
	return id != "" && len(id) <= 120 && !strings.ContainsFunc(id, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	})
}

func validateVoiceURL(ctx context.Context, raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 2048 || u.Scheme != "https" || u.Hostname() == "" ||
		u.User != nil || u.ForceQuery || u.RawQuery != "" || u.Fragment != "" {
		return "", invalidVoice("نشانی معتبر HTTPS سرویس صوتی را وارد کنید.")
	}
	host := u.Hostname()
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(addresses) == 0 || slices.ContainsFunc(addresses, func(ip netip.Addr) bool {
		return !netguard.IsPublic(ip)
	}) {
		return "", invalidVoice("نشانی سرویس صوتی باید به یک مقصد عمومی معتبر متصل شود.")
	}
	u.Path = strings.TrimRight(u.Path, "/")
	return strings.TrimRight(u.String(), "/"), nil
}

func voiceAAD(userID uuid.UUID) []byte { return []byte(userID.String() + "|voice") }

func (s *Service) voiceKey(row sqlc.VoiceSetting) (string, error) {
	if row.Provider == string(api.VoiceProviderPiper) {
		return "", nil
	}
	plain, err := s.keys.Decrypt(row.ApiKeyCiphertext, voiceAAD(row.UserID), int(row.KeyVersion.Int32))
	return string(plain), err
}

func value(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
