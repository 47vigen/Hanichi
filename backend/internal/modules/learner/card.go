package learner

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
)

const cardValueLimit = 120

// cardKeys are the learner card fields, in display order.
var cardKeys = []string{"goal", "level", "style", "schedule", "focus"}

type cardField struct {
	Value  string `json:"value"`
	Source string `json:"source"`
}

type cardData map[string]cardField

func decodeCard(raw []byte) cardData {
	card := cardData{}
	if len(raw) != 0 {
		_ = json.Unmarshal(raw, &card)
	}
	return card
}

func (c cardData) api(updatedAt time.Time) api.LearnerCard {
	field := func(key string) *api.LearnerCardField {
		f, ok := c[key]
		if !ok || f.Value == "" {
			return nil
		}
		return &api.LearnerCardField{Value: f.Value, Source: api.MemoryItemSource(f.Source)}
	}
	return api.LearnerCard{Goal: field("goal"), Level: field("level"), Style: field("style"),
		Schedule: field("schedule"), Focus: field("focus"), UpdatedAt: updatedAt}
}

// loadCard returns nil when the learner has no card yet.
func loadCard(ctx context.Context, db queryer, userID uuid.UUID) (*api.LearnerCard, error) {
	var raw []byte
	var updatedAt time.Time
	err := db.QueryRow(ctx, `SELECT card, updated_at FROM learner_cards WHERE user_id = $1`, userID).Scan(&raw, &updatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	card := decodeCard(raw).api(updatedAt)
	return &card, nil
}

// UpdateCard applies the learner's edits: a non-empty string pins the field as theirs, an empty
// string clears the override, and an omitted field is left alone.
func (s *Service) UpdateCard(ctx context.Context, userID uuid.UUID, in api.LearnerCardInput) (api.LearnerCard, error) {
	edits := map[string]*string{"goal": in.Goal, "level": in.Level, "style": in.Style, "schedule": in.Schedule, "focus": in.Focus}
	values := map[string]string{}
	for key, value := range edits {
		if value == nil {
			continue
		}
		v := clip(*value, 1<<20)
		if utf8.RuneCountInString(v) > cardValueLimit {
			return api.LearnerCard{}, errInvalid
		}
		values[key] = v
	}
	var out api.LearnerCard
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT id FROM users WHERE id = $1 FOR NO KEY UPDATE`, userID); err != nil {
			return err
		}
		var raw []byte
		err := tx.QueryRow(ctx, `SELECT card FROM learner_cards WHERE user_id = $1`, userID).Scan(&raw)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		card := decodeCard(raw)
		for key, v := range values {
			if v == "" {
				delete(card, key)
			} else {
				card[key] = cardField{Value: v, Source: "user"}
			}
		}
		encoded, err := json.Marshal(card)
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO learner_cards (user_id, card) VALUES ($1, $2)
			ON CONFLICT (user_id) DO UPDATE SET card = excluded.card, updated_at = now()
			RETURNING updated_at`, userID, encoded).Scan(&out.UpdatedAt)
	})
	if err != nil {
		return api.LearnerCard{}, err
	}
	card, err := loadCard(ctx, s.pool, userID)
	if err != nil || card == nil {
		return out, err
	}
	return *card, nil
}

// aiCardDraft is the model's proposal for the card; empty fields mean "no opinion".
type aiCardDraft struct {
	Goal     *string `json:"goal"`
	Level    *string `json:"level"`
	Style    *string `json:"style"`
	Schedule *string `json:"schedule"`
	Focus    *string `json:"focus"`
}

// storeAICard merges the model's card into the stored one. Fields the learner wrote are never
// replaced, and an empty AI value leaves the current AI value in place.
func storeAICard(ctx context.Context, tx pgx.Tx, userID uuid.UUID, draft *aiCardDraft) error {
	if draft == nil {
		return nil
	}
	var raw []byte
	err := tx.QueryRow(ctx, `SELECT card FROM learner_cards WHERE user_id = $1`, userID).Scan(&raw)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	card := decodeCard(raw)
	proposals := map[string]*string{"goal": draft.Goal, "level": draft.Level, "style": draft.Style,
		"schedule": draft.Schedule, "focus": draft.Focus}
	changed := false
	for _, key := range cardKeys {
		p := proposals[key]
		if p == nil {
			continue
		}
		value := clip(*p, cardValueLimit)
		if value == "" || card[key].Source == "user" || card[key].Value == value {
			continue
		}
		card[key] = cardField{Value: value, Source: "ai"}
		changed = true
	}
	if !changed {
		return nil
	}
	encoded, err := json.Marshal(card)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO learner_cards (user_id, card) VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET card = excluded.card, updated_at = now()`, userID, encoded)
	return err
}

var cardTitles = map[string]string{"goal": "هدف", "level": "سطح", "style": "سبک یادگیری", "schedule": "زمان‌بندی", "focus": "تمرکز فعلی"}

// CardText renders the learner card and the freshest memory items as short Persian lines.
func (s *Service) CardText(ctx context.Context, userID uuid.UUID) (string, error) {
	card, err := loadCard(ctx, s.pool, userID)
	if err != nil {
		return "", err
	}
	var lines []string
	if card != nil {
		for _, f := range []struct {
			key   string
			field *api.LearnerCardField
		}{{"goal", card.Goal}, {"level", card.Level}, {"style", card.Style}, {"schedule", card.Schedule}, {"focus", card.Focus}} {
			if f.field != nil {
				lines = append(lines, cardTitles[f.key]+": "+f.field.Value)
			}
		}
	}
	items, err := memoryItems(ctx, s.pool, userID)
	if err != nil {
		return "", err
	}
	count := 0
	for _, it := range items {
		if (it.Stale != nil && *it.Stale) || count == 15 {
			continue
		}
		lines = append(lines, "- "+string(it.Kind)+": "+it.Text)
		count++
	}
	if len(lines) == 0 {
		return "هنوز اطلاعاتی دربارهٔ یادگیرنده ثبت نشده است.", nil
	}
	return strings.Join(lines, "\n"), nil
}
