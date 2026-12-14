package starters

import (
	"strings"
	"testing"
)

func good(label string) idea {
	return idea{Label: label, Emoji: "🚀", Goal: "می‌خوام " + label + " رو یاد بگیرم", Category: "programming", Reason: "چون به این موضوع علاقه دارید."}
}

func TestValidateIdeasDropsBadItems(t *testing.T) {
	tooLongGoal := good("طولانی")
	tooLongGoal.Goal = strings.Repeat("الف", 301)
	badURL := good("لینک")
	badURL.Goal = "http://"
	cases := map[string]idea{
		"long label":    {Label: strings.Repeat("ب", 25), Emoji: "🚀", Goal: "g", Category: "math", Reason: "r"},
		"no emoji":      {Label: "الف", Emoji: "", Goal: "g", Category: "math", Reason: "r"},
		"letters emoji": {Label: "الف", Emoji: "ab", Goal: "g", Category: "math", Reason: "r"},
		"many emoji":    {Label: "الف", Emoji: "🚀🚀🚀🚀🚀🚀🚀🚀🚀", Goal: "g", Category: "math", Reason: "r"},
		"bad category":  {Label: "الف", Emoji: "🚀", Goal: "g", Category: "sports", Reason: "r"},
		"no reason":     {Label: "الف", Emoji: "🚀", Goal: "g", Category: "math"},
		"long goal":     tooLongGoal,
		"bad url":       badURL,
	}
	for name, bad := range cases {
		d := draft{Items: []idea{bad, good("یک")}}
		if err := validateIdeas(&d, nil); err != nil || len(d.Items) != 1 || d.Items[0].Label != "یک" {
			t.Errorf("%s: err %v items %+v", name, err, d.Items)
		}
	}
	d := draft{Items: []idea{cases["long label"]}}
	if err := validateIdeas(&d, nil); err == nil {
		t.Error("an answer with no valid item must be rejected")
	}
}

func TestValidateIdeasDuplicatesAndExisting(t *testing.T) {
	zwj := good("برنامه‌نویس")
	zwj.Emoji = "👨‍💻"
	url := good("TanStack Query")
	url.Goal = "https://tanstack.com/query/latest"
	d := draft{Items: []idea{
		good("آشپزی"), good("آشپزی"), good("آش پزی"), // same label after normalisation
		good("زبان آلمانی"), good("my react project"), zwj, url,
	}}
	// "زبان آلمانی" and a learner project already named "React" are skipped.
	if err := validateIdeas(&d, []string{"زبان  آلمانی", "My React Project"}); err != nil {
		t.Fatal(err)
	}
	var labels []string
	for _, it := range d.Items {
		labels = append(labels, it.Label)
	}
	if strings.Join(labels, ",") != "آشپزی,برنامه‌نویس,TanStack Query" {
		t.Fatalf("kept %v", labels)
	}
}

func TestValidateIdeasCapsAtSix(t *testing.T) {
	var d draft
	for _, l := range []string{"الف", "ب‌ب", "جیم", "دال", "هاء", "واو", "زای", "حاء"} {
		d.Items = append(d.Items, good(l))
	}
	if err := validateIdeas(&d, nil); err != nil || len(d.Items) != 6 {
		t.Fatalf("err %v items %d", err, len(d.Items))
	}
}
