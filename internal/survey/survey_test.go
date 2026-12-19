package survey

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 19, 14, 3, 0, 0, time.Local)

func TestAddQuestion(t *testing.T) {
	s := New(2)

	q, err := s.AddQuestion("## First\n\nbody", []string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if q.ID != 0 || q.Title() != "First" {
		t.Errorf("first question = %+v", q)
	}

	q, err = s.AddQuestion("no heading", []string{"a"})
	if err != nil {
		t.Fatal(err)
	}
	if q.ID != 1 || q.Title() != "Question 1" {
		t.Errorf("second question = %+v", q)
	}

	for name, options := range map[string][]string{
		"no options":     nil,
		"over the limit": {"a", "b", "c"},
		"empty option":   {"a", " "},
		"multiline":      {"a\nb"},
		"blank option":   {"a", ""},
	} {
		if _, err := s.AddQuestion("x", options); err == nil {
			t.Errorf("%s: AddQuestion succeeded, want error", name)
		}
	}
	if len(s.Questions) != 2 {
		t.Errorf("rejected questions were stored: %d questions", len(s.Questions))
	}
}

func TestCurrentRun(t *testing.T) {
	s := New(4)
	mustAdd(t, s, "q0", "a", "b")

	first := s.CurrentRun(now)
	if first.ID != 0 || len(s.Runs) != 1 {
		t.Fatalf("first run = %+v, runs = %d", first, len(s.Runs))
	}

	if again := s.CurrentRun(now.Add(time.Hour)); again.ID != 0 {
		t.Errorf("unfinished run not resumed: got run %d", again.ID)
	}

	if err := s.Record(first, 0, 1); err != nil {
		t.Fatal(err)
	}
	if !s.FinishIfComplete(first) {
		t.Fatal("FinishIfComplete = false for a fully answered run")
	}
	next := s.CurrentRun(now.Add(time.Hour))
	if next.ID != 1 || s.Finished() {
		t.Errorf("after finish: run %d, finished %v; want run 1, not finished", next.ID, s.Finished())
	}
	if prev, _ := s.Run(0); prev != first || !s.IsRunFinished(prev) {
		t.Error("earlier run moved or reported unfinished")
	}
}

func TestRecord(t *testing.T) {
	s := New(4)
	mustAdd(t, s, "q0", "a", "b")
	mustAdd(t, s, "q1", "a", "b")
	r := s.CurrentRun(now)

	if err := s.Record(r, 0, 2); err != nil {
		t.Fatal(err)
	}
	if err := s.Record(r, 0, 1); err != nil {
		t.Fatal(err)
	}
	if opt, _ := r.Answer(0); opt != 1 || len(r.Answers) != 1 {
		t.Errorf("answer not replaced: %+v", r.Answers)
	}
	if got := s.Unanswered(r); !slices.Equal(got, []int{1}) {
		t.Errorf("Unanswered = %v, want [1]", got)
	}

	if err := s.Record(r, 0, 3); err == nil {
		t.Error("option out of range accepted")
	}
	if err := s.Record(r, 9, 1); err == nil {
		t.Error("unknown question accepted")
	}
}

func TestValidate(t *testing.T) {
	s := New(4)
	s.Questions = []Question{
		{ID: 0, Options: []string{"a"}},
		{ID: 0, Options: []string{"a"}},
	}
	s.Runs = []*Run{{ID: 0, Answers: []Answer{{QuestionID: 0, Option: 5}, {QuestionID: 7, Option: 1}}}}

	err := s.Validate()
	if err == nil {
		t.Fatal("Validate returned nil")
	}
	for _, want := range []string{"defined more than once", "unknown option 5", "unknown question 7"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestReport(t *testing.T) {
	s := New(4)
	mustAdd(t, s, "## Colour\n\nPick one", "red", "blue")
	mustAdd(t, s, "## Size", "S", "M")
	r := s.CurrentRun(now)
	if err := s.Record(r, 0, 2); err != nil {
		t.Fatal(err)
	}

	rep := s.Report(r)
	if rep.Finished || rep.Total != 2 || !slices.Equal(rep.Unanswered, []int{1}) {
		t.Errorf("report = %+v", rep)
	}
	want := ReportAnswer{QuestionID: 0, Title: "Colour", Body: "## Colour\n\nPick one", Option: 2, Answer: "blue"}
	if len(rep.Answers) != 1 || rep.Answers[0] != want {
		t.Errorf("answers = %+v, want [%+v]", rep.Answers, want)
	}
}

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "survey.md")
	s := New(4)
	mustAdd(t, s, "## Q\n\n```go\nfmt.Println(1)\n```", "yes", "no")
	r := s.CurrentRun(now)
	if err := s.Record(r, 0, 1); err != nil {
		t.Fatal(err)
	}

	if err := Save(path, s); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Format() != s.Format() {
		t.Errorf("loaded survey differs:\n%s\nwant:\n%s", loaded.Format(), s.Format())
	}
}

func mustAdd(t *testing.T, s *Survey, body string, options ...string) {
	t.Helper()
	if _, err := s.AddQuestion(body, options); err != nil {
		t.Fatal(err)
	}
}

func TestLoadOrCreate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "survey.md")

	s, err := LoadOrCreate(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.MaxOptions() != DefaultMaxOptions || len(s.Questions) != 0 {
		t.Errorf("new survey = %+v", s)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o644 {
		t.Errorf("mode = %v, want 0644", got)
	}

	mustAdd(t, s, "## Q", "a")
	if err := Save(path, s); err != nil {
		t.Fatal(err)
	}
	again, err := LoadOrCreate(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Questions) != 1 {
		t.Error("existing file was replaced")
	}
}

func TestAddQuestionTrimsOptions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "survey.md")
	s := New(4)
	q, err := s.AddQuestion("## Q", []string{"  yes ", "no\t"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(q.Options, []string{"yes", "no"}) {
		t.Errorf("options = %q, want trimmed", q.Options)
	}
	if err := Save(path, s); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(loaded.Questions[0].Options, q.Options) {
		t.Errorf("options after reload = %q, want %q", loaded.Questions[0].Options, q.Options)
	}
}

func TestAddQuestionRejectsBadBodies(t *testing.T) {
	tests := map[string]string{
		"empty":                                 "  \n ",
		"question id":                           "## Q\n\n{1}",
		"options":                               "text\n@options",
		"section marker":                        "text\n  -- RESULTS --",
		"after a closed fence":                  "```\ncode\n```\n{2}",
		"tilde inside backticks does not close": "````\n~~~\n````\n@options",
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := New(4).AddQuestion(body, []string{"a"}); err == nil {
				t.Errorf("body %q accepted", body)
			}
		})
	}
}

func TestAddQuestionAllowsMarkersInFences(t *testing.T) {
	body := "## Q\n\n```text\n{1}\n~~~\n@options\n-- RESULTS --\n```"
	if _, err := New(4).AddQuestion(body, []string{"a"}); err != nil {
		t.Errorf("fenced markers rejected: %v", err)
	}
}

func TestMaxOptionsAppliesOnlyToAdd(t *testing.T) {
	path := filepath.Join(t.TempDir(), "survey.md")
	s := New(4)
	mustAdd(t, s, "## Q", "a", "b", "c")
	s.SetVariable(VarMaxOptions, "2")
	if err := Save(path, s); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("lowering max_options made the file unreadable: %v", err)
	}
	if _, err := loaded.AddQuestion("## R", []string{"a", "b", "c"}); err == nil {
		t.Error("AddQuestion ignored the lowered cap")
	}
}

func TestAddQuestionReopensFinishedRun(t *testing.T) {
	s := New(4)
	mustAdd(t, s, "## Q", "a")
	r := s.CurrentRun(now)
	if err := s.Record(r, 0, 1); err != nil {
		t.Fatal(err)
	}
	s.FinishIfComplete(r)

	mustAdd(t, s, "## New", "a")
	if s.Finished() {
		t.Fatal("survey still finished after adding a question")
	}
	if got := s.CurrentRun(now); got != r {
		t.Errorf("CurrentRun = run %d, want the reopened run %d", got.ID, r.ID)
	}
}

func TestFinishIfComplete(t *testing.T) {
	s := New(4)
	mustAdd(t, s, "## A", "a")
	mustAdd(t, s, "## B", "a")
	r := s.CurrentRun(now)

	if err := s.Record(r, 0, 1); err != nil {
		t.Fatal(err)
	}
	if s.FinishIfComplete(r) || s.Finished() {
		t.Error("finished with a question unanswered")
	}
	if err := s.Record(r, 1, 1); err != nil {
		t.Fatal(err)
	}
	if !s.FinishIfComplete(r) || !s.Finished() {
		t.Error("not finished with every question answered")
	}
}
