package assess

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func mapOut(t *testing.T, s string) *MapOutput {
	t.Helper()
	var o MapOutput
	if err := json.Unmarshal([]byte(s), &o); err != nil {
		t.Fatal(err)
	}
	return &o
}

func TestMapBuildDropsBadPrerequisitesAndBreaksCycles(t *testing.T) {
	o := mapOut(t, `{"concepts":[
	 {"key":"c1","title":"A","summary":"الف","analogy":"شبیه Nx","prerequisites":["c1","zzz","C2"]},
	 {"key":"c2","title":"B","summary":"ب","analogy":null,"prerequisites":["c3","c1","c1"]},
	 {"key":"c3","title":"C","summary":"ج","analogy":"none","prerequisites":["c1","c2"]}]}`)
	if err := CheckMap(o); err != nil {
		t.Fatal(err)
	}
	cs := o.Build(true)
	// c1 -> c2 (c1 asks for c2) is kept; then c2 -> c3 would close c3 -> c2 -> c1 -> c2? Walk the edges in order.
	// c1: self and unknown dropped, c2 kept.            c1 -> {c2}
	// c2: c3 first (no path c3 -> c2 yet) kept, c1 would close c1 -> c2 -> c1 so dropped.   c2 -> {c3}
	// c3: c1 kept (c1 -> c2 -> c3 -> c1 would be a cycle!) ...
	if got := cs[0].Prereqs; len(got) != 1 || got[0] != 1 {
		t.Errorf("c1 prereqs = %v", got)
	}
	if got := cs[1].Prereqs; len(got) != 1 || got[0] != 2 {
		t.Errorf("c2 prereqs = %v", got)
	}
	if got := cs[2].Prereqs; len(got) != 0 {
		t.Errorf("c3 prereqs = %v (every edge would close a cycle)", got)
	}
	assertAcyclic(t, cs)
	if cs[0].Analogy != "شبیه Nx" || cs[1].Analogy != "" || cs[2].Analogy != "" {
		t.Errorf("analogies = %q %q %q", cs[0].Analogy, cs[1].Analogy, cs[2].Analogy)
	}
}

func assertAcyclic(t *testing.T, cs []Concept) {
	t.Helper()
	edges := make([][]int, len(cs))
	for i, c := range cs {
		edges[i] = c.Prereqs
	}
	for i := range cs {
		for _, p := range cs[i].Prereqs {
			if reaches(edges, p, i) {
				t.Fatalf("cycle through %d -> %d", i, p)
			}
		}
	}
}

func TestMapBuildDropsAnalogyWithoutKnownTopics(t *testing.T) {
	o := mapOut(t, `{"concepts":[{"key":"c1","title":"A","summary":"الف","analogy":"شبیه Nx","prerequisites":[]},
	 {"key":"c2","title":"B","summary":"ب","analogy":"","prerequisites":[]},{"key":"c3","title":"C","summary":"ج","analogy":"","prerequisites":[]}]}`)
	if cs := o.Build(false); cs[0].Analogy != "" {
		t.Errorf("analogy = %q", cs[0].Analogy)
	}
}

func TestMapBuildClampsToFifteen(t *testing.T) {
	var b strings.Builder
	b.WriteString(`{"concepts":[`)
	for i := 1; i <= 20; i++ {
		if i > 1 {
			b.WriteString(",")
		}
		// Every concept asks for its successor too; those past the cut must vanish.
		fmt.Fprintf(&b, `{"key":"c%d","title":"T%d","summary":"خلاصه","analogy":"","prerequisites":["c%d","c%d"]}`, i, i, max(i-1, 1), i+1)
	}
	b.WriteString(`]}`)
	o := mapOut(t, b.String())
	if err := CheckMap(o); err != nil {
		t.Fatal(err)
	}
	cs := o.Build(false)
	if len(cs) != MaxConcepts {
		t.Fatalf("len = %d", len(cs))
	}
	for i, c := range cs {
		for _, p := range c.Prereqs {
			if p < 0 || p >= len(cs) {
				t.Errorf("concept %d prereq %d out of range", i, p)
			}
		}
	}
	assertAcyclic(t, cs)
}

func TestCheckMapRejects(t *testing.T) {
	for name, in := range map[string]string{
		"too few":      `{"concepts":[{"key":"c1","title":"A","summary":"الف","analogy":"","prerequisites":[]}]}`,
		"empty title":  `{"concepts":[{"key":"c1","title":" ","summary":"الف","analogy":"","prerequisites":[]},{"key":"c2","title":"B","summary":"ب","analogy":"","prerequisites":[]},{"key":"c3","title":"C","summary":"ج","analogy":"","prerequisites":[]}]}`,
		"english only": `{"concepts":[{"key":"c1","title":"A","summary":"a","analogy":"","prerequisites":[]},{"key":"c2","title":"B","summary":"b","analogy":"","prerequisites":[]},{"key":"c3","title":"C","summary":"c","analogy":"","prerequisites":[]}]}`,
	} {
		if err := CheckMap(mapOut(t, in)); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

var rated = []RatedConcept{
	{Title: "A", Summary: "الف", Rating: RatingKnow},
	{Title: "B", Summary: "ب", Rating: RatingNone},
	{Title: "C", Summary: "ج", Rating: RatingSome},
}

func qOut(t *testing.T, s string) *QuestionsOutput {
	t.Helper()
	var o QuestionsOutput
	if err := json.Unmarshal([]byte(s), &o); err != nil {
		t.Fatal(err)
	}
	return &o
}

func TestQuestionsBuild(t *testing.T) {
	o := qOut(t, `{"questions":[
	 {"concept":"c1","kind":"single_choice","prompt":"p1","options":["a","b","c","d"],"correct_index":2,"rubric":""},
	 {"concept":"c2","kind":"single_choice","prompt":"about none-rated","options":["a","b","c","d"],"correct_index":0,"rubric":""},
	 {"concept":"c3","kind":"short_text","prompt":"p3","options":["ignored"],"correct_index":-1,"rubric":"must say X"},
	 {"concept":"c1","kind":"single_choice","prompt":"p4","options":["w","x","y","z"],"correct_index":2,"rubric":""}]}`)
	if err := CheckQuestions(o, rated); err != nil {
		t.Fatal(err)
	}
	qs, err := o.Build(rated, rand.New(rand.NewPCG(1, 2)))
	if err != nil {
		t.Fatal(err)
	}
	if len(qs) != 3 {
		t.Fatalf("len = %d: the question about a none-rated concept must be dropped", len(qs))
	}
	for _, q := range qs {
		if q.Concept == 1 {
			t.Error("question for concept rated none survived")
		}
	}
	if q := qs[0]; q.Options[q.CorrectIndex] != "c" || len(q.Options) != 4 {
		t.Errorf("shuffle lost the correct option: %+v", q)
	}
	if q := qs[1]; q.Kind != KindShortText || len(q.Options) != 0 || q.CorrectIndex != -1 || q.Rubric != "must say X" {
		t.Errorf("short_text = %+v", q)
	}
	if q := qs[2]; q.Options[q.CorrectIndex] != "y" {
		t.Errorf("shuffle lost the correct option: %+v", q)
	}
}

func TestQuestionsBuildClampsCount(t *testing.T) {
	var b strings.Builder
	b.WriteString(`{"questions":[`)
	for i := 0; i < 20; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `{"concept":"c1","kind":"single_choice","prompt":"p%d","options":["a","b","c","d"],"correct_index":0,"rubric":""}`, i)
	}
	b.WriteString(`]}`)
	o := qOut(t, b.String())
	if err := CheckQuestions(o, rated); err != nil {
		t.Fatal(err)
	}
	qs, err := o.Build(rated, rand.New(rand.NewPCG(1, 2)))
	if err != nil || len(qs) != MaxQuestions {
		t.Fatalf("len = %d err = %v", len(qs), err)
	}
}

func TestQuestionsBuildAllNone(t *testing.T) {
	all := []RatedConcept{{Title: "A", Rating: RatingNone}, {Title: "B", Rating: RatingNone}}
	var b strings.Builder
	b.WriteString(`{"questions":[`)
	for i := 0; i < 6; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `{"concept":"c%d","kind":"single_choice","prompt":"p","options":["a","b","c","d"],"correct_index":1,"rubric":""}`, i%2+1)
	}
	b.WriteString(`]}`)
	o := qOut(t, b.String())
	qs, err := o.Build(all, rand.New(rand.NewPCG(1, 2)))
	if err != nil || len(qs) != MaxAllNone {
		t.Fatalf("len = %d err = %v; everything rated none keeps only %d basic questions", len(qs), err, MaxAllNone)
	}
}

func TestQuestionsBuildTooFewAfterDrops(t *testing.T) {
	o := qOut(t, `{"questions":[
	 {"concept":"c1","kind":"single_choice","prompt":"p","options":["a","b","c","d"],"correct_index":0,"rubric":""},
	 {"concept":"c2","kind":"single_choice","prompt":"p","options":["a","b","c","d"],"correct_index":0,"rubric":""}]}`)
	if _, err := o.Build(rated, rand.New(rand.NewPCG(1, 2))); err == nil {
		t.Fatal("one surviving question is below the minimum")
	}
}

func TestCheckQuestionsRejects(t *testing.T) {
	cases := map[string]string{
		"none":              `{"questions":[]}`,
		"unknown concept":   `{"questions":[{"concept":"c9","kind":"short_text","prompt":"p","options":[],"correct_index":-1,"rubric":"r"}]}`,
		"index too big":     `{"questions":[{"concept":"c1","kind":"single_choice","prompt":"p","options":["a","b","c","d"],"correct_index":4,"rubric":""}]}`,
		"negative index":    `{"questions":[{"concept":"c1","kind":"single_choice","prompt":"p","options":["a","b","c","d"],"correct_index":-1,"rubric":""}]}`,
		"missing index":     `{"questions":[{"concept":"c1","kind":"single_choice","prompt":"p","options":["a","b","c","d"],"rubric":""}]}`,
		"two options":       `{"questions":[{"concept":"c1","kind":"single_choice","prompt":"p","options":["a","b"],"correct_index":0,"rubric":""}]}`,
		"three options":     `{"questions":[{"concept":"c1","kind":"single_choice","prompt":"p","options":["a","b","c"],"correct_index":0,"rubric":""}]}`,
		"six options":       `{"questions":[{"concept":"c1","kind":"single_choice","prompt":"p","options":["a","b","c","d","e","f"],"correct_index":0,"rubric":""}]}`,
		"empty option":      `{"questions":[{"concept":"c1","kind":"single_choice","prompt":"p","options":["a","b","c",""],"correct_index":0,"rubric":""}]}`,
		"all of the above":  `{"questions":[{"concept":"c1","kind":"single_choice","prompt":"p","options":["a","b","c","All of the above"],"correct_index":1,"rubric":""}]}`,
		"persian giveaway":  `{"questions":[{"concept":"c1","kind":"single_choice","prompt":"p","options":["الف","ب","ج","همه‌ی گزینه‌ها"],"correct_index":1,"rubric":""}]}`,
		"duplicate options": `{"questions":[{"concept":"c1","kind":"single_choice","prompt":"p","options":["a","b","c","A"],"correct_index":1,"rubric":""}]}`,
		"no rubric":         `{"questions":[{"concept":"c1","kind":"short_text","prompt":"p","options":[],"correct_index":-1,"rubric":" "}]}`,
		"bad kind":          `{"questions":[{"concept":"c1","kind":"essay","prompt":"p","options":[],"correct_index":-1,"rubric":"r"}]}`,
		"empty prompt":      `{"questions":[{"concept":"c1","kind":"short_text","prompt":"","options":[],"correct_index":-1,"rubric":"r"}]}`,
	}
	for name, in := range cases {
		if err := CheckQuestions(qOut(t, in), rated); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func idx(i int) *int { return &i }

func gradeFixture() ([]GradedQuestion, []string) {
	qs := []GradedQuestion{
		{Concept: 0, Kind: KindSingleChoice, CorrectIndex: 1, ChoiceIndex: idx(1), Score: 1},
		{Concept: 0, Kind: KindShortText},
		{Concept: 2, Kind: KindSingleChoice, CorrectIndex: 0, ChoiceIndex: idx(3), Score: 0},
		{Concept: 2, Kind: KindShortText, DontKnow: true},
	}
	return qs, []string{RatingKnow, RatingNone, RatingSome}
}

func gOut(t *testing.T, s string) *GradeOutput {
	t.Helper()
	var o GradeOutput
	if err := json.Unmarshal([]byte(s), &o); err != nil {
		t.Fatal(err)
	}
	return &o
}

func TestGradeBuild(t *testing.T) {
	qs, ratings := gradeFixture()
	o := gOut(t, `{"questions":[
	  {"n":1,"score":0,"feedback":"درست بود"},{"n":2,"score":1.7,"feedback":"عالی"},
	  {"n":3,"score":1,"feedback":"غلط"},{"n":4,"score":0.9,"feedback":"توضیح"}],
	 "concepts":[{"key":"c1","mastery":"solid","note":"خوب"},{"key":"c3","mastery":"solid","note":"?"}],
	 "result":{"level":"intermediate","summary":"خلاصه","strengths":["الف"," "],"gaps":["ب"],"start_concept":"c2"}}`)
	if err := CheckGrade(o, qs, len(ratings)); err != nil {
		t.Fatal(err)
	}
	g := o.Build(qs, ratings)
	want := []float64{1, 1, 0, 0}
	for i, w := range want {
		if g.Scores[i] != w {
			t.Errorf("score[%d] = %v, want %v (server scores single_choice; short_text clamps; don't-know is 0)", i, g.Scores[i], w)
		}
	}
	if g.Mastery[0] != "solid" {
		t.Errorf("mastery c1 = %q", g.Mastery[0])
	}
	if g.Mastery[1] != "none" || g.Notes[1] == "" {
		t.Errorf("c2 (rated none, no questions) = %q / %q", g.Mastery[1], g.Notes[1])
	}
	if g.Mastery[2] != "none" {
		t.Errorf("c3 scored 0 on everything (wrong MCQ + dontKnow) but got %q", g.Mastery[2])
	}
	if g.Start != 1 || g.Level != "beginner" || len(g.Strength) != 1 {
		t.Errorf("result = %+v", g)
	}
}

func TestGradeBuildFillsMissingConceptsAndStart(t *testing.T) {
	qs, ratings := gradeFixture()
	o := gOut(t, `{"questions":[{"n":1,"score":1,"feedback":"a"},{"n":2,"score":0.5,"feedback":"b"},{"n":3,"score":0,"feedback":"c"},{"n":4,"score":0,"feedback":"d"}],
	 "concepts":[],"result":{"level":"beginner","summary":"s","strengths":[],"gaps":[],"start_concept":"nope"}}`)
	if err := CheckGrade(o, qs, len(ratings)); err != nil {
		t.Fatal(err)
	}
	g := o.Build(qs, ratings)
	// c1 averaged 0.75 (partial); c2 was rated none and not asked; c3 earned nothing.
	if g.Mastery[0] != "partial" || g.Mastery[1] != "none" || g.Mastery[2] != "none" {
		t.Errorf("mastery = %v", g.Mastery)
	}
	if g.Start != 0 {
		t.Errorf("start = %d, want the first concept that is not solid", g.Start)
	}
}

func TestCheckGradeRejects(t *testing.T) {
	qs, _ := gradeFixture()
	ok := `"result":{"level":"beginner","summary":"s","strengths":[],"gaps":[],"start_concept":""}`
	q4 := `{"n":1,"score":1,"feedback":"a"},{"n":2,"score":1,"feedback":"a"},{"n":3,"score":1,"feedback":"a"},{"n":4,"score":1,"feedback":"a"}`
	cases := map[string]string{
		"missing question": `{"questions":[{"n":1,"score":1,"feedback":"a"}],"concepts":[],` + ok + `}`,
		"n out of range":   `{"questions":[` + q4 + `,{"n":9,"score":1,"feedback":"a"}],"concepts":[],` + ok + `}`,
		"n zero":           `{"questions":[{"n":0,"score":1,"feedback":"a"}],"concepts":[],` + ok + `}`,
		"duplicate n":      `{"questions":[` + q4 + `,{"n":1,"score":1,"feedback":"a"}],"concepts":[],` + ok + `}`,
		"empty feedback":   `{"questions":[{"n":1,"score":1,"feedback":""},{"n":2,"score":1,"feedback":"a"},{"n":3,"score":1,"feedback":"a"},{"n":4,"score":1,"feedback":"a"}],"concepts":[],` + ok + `}`,
		"bad mastery":      `{"questions":[` + q4 + `],"concepts":[{"key":"c1","mastery":"great","note":""}],` + ok + `}`,
		"unknown concept":  `{"questions":[` + q4 + `],"concepts":[{"key":"c7","mastery":"solid","note":""}],` + ok + `}`,
		"bad level":        `{"questions":[` + q4 + `],"concepts":[],"result":{"level":"expert","summary":"s","strengths":[],"gaps":[],"start_concept":""}}`,
		"empty summary":    `{"questions":[` + q4 + `],"concepts":[],"result":{"level":"beginner","summary":"","strengths":[],"gaps":[],"start_concept":""}}`,
	}
	for name, in := range cases {
		if err := CheckGrade(gOut(t, in), qs, 3); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestServerScore(t *testing.T) {
	if ServerScore(2, idx(2), false) != 1 || ServerScore(2, idx(1), false) != 0 || ServerScore(2, idx(2), true) != 0 || ServerScore(2, nil, false) != 0 {
		t.Error("ServerScore")
	}
}

func TestSampleSourcesIsFairAndBounded(t *testing.T) {
	long, short := uuid.New(), uuid.New()
	var rows []OutlineRow
	for i := int32(0); i < 50; i++ {
		rows = append(rows, OutlineRow{DocumentID: long, Title: "Long doc", Ord: &i, Heading: fmt.Sprintf("H%d", i), Excerpt: strings.Repeat("x", 1000)})
	}
	zero := int32(0)
	rows = append(rows, OutlineRow{DocumentID: short, Title: "Short doc", Ord: &zero, Heading: "Only", Excerpt: "tiny text"})
	got := SampleSources(rows, 3000)
	if n := len([]rune(got)); n > 3000+10 {
		t.Errorf("len = %d, over budget", n)
	}
	if !strings.Contains(got, "### Short doc") || !strings.Contains(got, "tiny text") {
		t.Error("the short document must be kept whole")
	}
	if !strings.Contains(got, "### Long doc") || !strings.Contains(got, "Outline: H0 | H1") {
		t.Error("the long document must keep its outline first")
	}
	if strings.Index(got, "Long doc") > strings.Index(got, "Short doc") {
		t.Error("reading order lost")
	}
}

func TestSampleSourcesManyDocuments(t *testing.T) {
	var rows []OutlineRow
	for i := 0; i < 500; i++ {
		zero := int32(0)
		rows = append(rows, OutlineRow{DocumentID: uuid.New(), Title: fmt.Sprintf("Doc %03d", i), Ord: &zero, Heading: "h", Excerpt: strings.Repeat("y", 400)})
	}
	got := SampleSources(rows, SourceBudget)
	if n := len([]rune(got)); n > SourceBudget+10 {
		t.Errorf("len = %d", n)
	}
	if !strings.Contains(got, "Doc 000") || !strings.Contains(got, "Doc 4") {
		t.Error("an even spread of documents should be kept, first to last")
	}
	if SampleSources(nil, 1000) != "" {
		t.Error("no documents, no text")
	}
}

func TestKeyRoundTrip(t *testing.T) {
	for i := 0; i < 20; i++ {
		if j, ok := ParseKey(Key(i)); !ok || j != i {
			t.Fatalf("Key/ParseKey %d", i)
		}
	}
	for _, bad := range []string{"", "c0", "cx", "-1"} {
		if _, ok := ParseKey(bad); ok {
			t.Errorf("ParseKey(%q) should fail", bad)
		}
	}
	if i, ok := ParseKey(" C3 "); !ok || i != 2 {
		t.Error("tolerant parse")
	}
}
