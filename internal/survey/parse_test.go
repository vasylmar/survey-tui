package survey

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var exampleFile = withFences(`-- HEADER --
@variables
finished=false // defines if user finished current run of survey
max_options=4
-- RESULTS --
[0]{19.12.2026}
0:4,1:3
[1]{19.12.2026}
0:4,1:3
-- QUESTION --

{0}

## Title

- question itself

'''go
func main () {
    fmt.Printl("code example if needed")
}
'''

@options

[1]: some asnwer
[2]: some asnwer
[3]: some asnwer
[4]: some asnwer

{1}

## Title

- question itself

'''go
func main () {
    fmt.Printl("code example if needed")
}
'''

@options

[1]: some asnwer
[2]: some asnwer
[3]: some asnwer
[4]: some asnwer`)

var exampleCanonical = withFences(`-- HEADER --
@variables
finished=false // defines if user finished current run of survey
max_options=4
-- RESULTS --
[0]{19.12.2026 00:00}
0:4,1:3
[1]{19.12.2026 00:00}
0:4,1:3
-- QUESTION --

{0}

## Title

- question itself

'''go
func main () {
    fmt.Printl("code example if needed")
}
'''

@options

[1]: some asnwer
[2]: some asnwer
[3]: some asnwer
[4]: some asnwer

{1}

## Title

- question itself

'''go
func main () {
    fmt.Printl("code example if needed")
}
'''

@options

[1]: some asnwer
[2]: some asnwer
[3]: some asnwer
[4]: some asnwer
`)

func withFences(s string) string {
	return strings.ReplaceAll(s, "'''", "```")
}

func TestParseExample(t *testing.T) {
	s := mustParse(t, exampleFile)

	if got, want := len(s.Questions), 2; got != want {
		t.Fatalf("questions = %d, want %d", got, want)
	}
	if got := s.MaxOptions(); got != 4 {
		t.Errorf("MaxOptions = %d, want 4", got)
	}
	if s.Finished() {
		t.Error("Finished = true, want false")
	}

	q := s.Questions[1]
	if q.ID != 1 || q.Title() != "Title" || len(q.Options) != 4 {
		t.Errorf("question 1 = %+v", q)
	}

	if got := len(s.Runs); got != 2 {
		t.Fatalf("runs = %d, want 2", got)
	}
	r := s.Runs[0]
	wantStart := time.Date(2026, 12, 19, 0, 0, 0, 0, time.Local)
	if !r.Started.Equal(wantStart) {
		t.Errorf("run 0 started %v, want %v", r.Started, wantStart)
	}
	if opt, _ := r.Answer(0); opt != 4 {
		t.Errorf("run 0 answer to question 0 = %d, want 4", opt)
	}
	if err := s.Validate(); err != nil {
		t.Errorf("Validate: %v", err)
	}
}

func TestFormatCanonical(t *testing.T) {
	got := mustParse(t, exampleFile).Format()
	if got != exampleCanonical {
		t.Errorf("Format =\n%s\nwant:\n%s", got, exampleCanonical)
	}
	if again := mustParse(t, got).Format(); again != got {
		t.Error("formatting the canonical form changed it")
	}
}

func TestParseKeepsMarkersInsideCodeFences(t *testing.T) {
	text := "-- HEADER --\n-- RESULTS --\n-- QUESTION --\n{0}\n\n## Fenced\n\n```text\n{1}\n@options\n-- RESULTS --\n```\n\n@options\n[1]: yes\n"

	s, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Questions) != 1 {
		t.Fatalf("questions = %d, want 1", len(s.Questions))
	}
	want := "## Fenced\n\n```text\n{1}\n@options\n-- RESULTS --\n```"
	if got := s.Questions[0].Body; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestParseFencesCloseOnlyOnTheirOwnMarker(t *testing.T) {
	text := "-- QUESTION --\n{0}\n````md\n~~~\n{1}\n```\n@options\n````\n@options\n[1]: a\n"

	s, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Questions) != 1 || len(s.Questions[0].Options) != 1 {
		t.Errorf("questions = %+v, want one question with one option", s.Questions)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		text string
		line int
	}{
		{"text before sections", "hello\n", 1},
		{"bad variable", "-- HEADER --\nnovalue\n", 2},
		{"answers before run", "-- RESULTS --\n0:1\n", 2},
		{"bad answer", "-- RESULTS --\n[0]{19.12.2026}\n0-1\n", 3},
		{"bad time", "-- RESULTS --\n[0]{yesterday}\n", 2},
		{"option out of order", "-- QUESTION --\n{0}\n@options\n[2]: no\n", 4},
		{"junk among options", "-- QUESTION --\n{0}\n@options\n[1]: a\nmore text\n", 5},
		{"body without id", "-- QUESTION --\n## lost\n", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.text)
			var perr *ParseError
			if !errors.As(err, &perr) {
				t.Fatalf("err = %v, want *ParseError", err)
			}
			if perr.Line != tt.line {
				t.Errorf("line = %d, want %d (%v)", perr.Line, tt.line, err)
			}
		})
	}
}

func mustParse(t *testing.T, text string) *Survey {
	t.Helper()
	s, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
