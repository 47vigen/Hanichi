package profile

import (
	"reflect"
	"strings"
	"testing"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
)

func input(mod func(*api.LearnerProfileInput)) api.LearnerProfileInput {
	in := api.LearnerProfileInput{
		StudyHabit:     api.StudyHabitModerate,
		PreferredTimes: []api.StudyTime{api.StudyTimeMorning},
		DailyMinutes:   api.LearnerProfileInputDailyMinutesN30,
		Seriousness:    api.Curious,
		Structure:      api.Flexible,
		Methods:        []api.LearningMethod{api.LearningMethodReading},
		KnownTopics:    []string{},
	}
	if mod != nil {
		mod(&in)
	}
	return in
}

func TestValidate(t *testing.T) {
	d := openapi_types.Date{Time: time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)}
	tests := []struct {
		name         string
		in           api.LearnerProfileInput
		wantErr      bool
		wantDeadline bool
		wantTopics   []string
	}{
		{"curious without deadline", input(nil), false, false, []string{}},
		{"deadline required", input(func(i *api.LearnerProfileInput) { i.Seriousness = api.Deadline }), true, false, nil},
		{"deadline given", input(func(i *api.LearnerProfileInput) { i.Seriousness = api.Deadline; i.Deadline = &d }), false, true, []string{}},
		{"deadline dropped when not deadline", input(func(i *api.LearnerProfileInput) { i.Seriousness = api.Career; i.Deadline = &d }), false, false, []string{}},
		{"topics trimmed and deduped", input(func(i *api.LearnerProfileInput) {
			i.KnownTopics = []string{" React ", "react", "", "  ", "Turbo", "English B1", "TURBO"}
		}), false, false, []string{"React", "Turbo", "English B1"}},
		{"topic too long", input(func(i *api.LearnerProfileInput) { i.KnownTopics = []string{strings.Repeat("x", 61)} }), true, false, nil},
		{"persian topic counted in runes", input(func(i *api.LearnerProfileInput) { i.KnownTopics = []string{strings.Repeat("ب", 60)} }), false, false, []string{strings.Repeat("ب", 60)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validate(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				if _, ok := err.(*ValidationError); !ok {
					t.Fatalf("want *ValidationError, got %T", err)
				}
				return
			}
			if (got.Deadline != nil) != tt.wantDeadline {
				t.Fatalf("deadline set = %v, want %v", got.Deadline != nil, tt.wantDeadline)
			}
			if !reflect.DeepEqual(got.KnownTopics, tt.wantTopics) {
				t.Fatalf("topics = %q, want %q", got.KnownTopics, tt.wantTopics)
			}
		})
	}
}
