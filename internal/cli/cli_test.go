package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vasylmar/survey-tui/internal/survey"
)

var fixedNow = time.Date(2026, 12, 19, 14, 3, 0, 0, time.Local)

func TestAgentFlow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.md")

	execute(t, "", "init", "-f", path, "--max-options", "3")
	if _, err := executeErr("", "init", "-f", path); err == nil {
		t.Error("init over an existing file succeeded")
	}

	if got := execute(t, "", "add", "-f", path, "--title", "Colour", "--body", "Pick one", "--option", "red", "--option", "blue"); got != "0\n" {
		t.Errorf("add printed %q, want id 0", got)
	}
	stdin := "## Code\n\n```go\nfmt.Println(1)\n```\n"
	if got := execute(t, stdin, "add", "-f", path, "--body-file", "-", "--option", "ok", "--json"); !strings.Contains(got, `"id": 1`) {
		t.Errorf("add --json printed %q", got)
	}
	if _, err := executeErr("", "add", "-f", path, "--body", "x", "--option", "a", "--option", "b", "--option", "c", "--option", "d"); err == nil {
		t.Error("add with too many options succeeded")
	}

	answer(t, path, map[int]int{0: 2})

	var report survey.Report
	if err := json.Unmarshal([]byte(execute(t, "", "export", "-f", path)), &report); err != nil {
		t.Fatal(err)
	}
	if report.RunID != 0 || report.Finished || len(report.Answers) != 1 || report.Answers[0].Answer != "blue" {
		t.Errorf("export = %+v", report)
	}

	md := execute(t, "", "export", "-f", path, "--format", "md", "--run", "0")
	for _, want := range []string{"# Survey run 0", "## {0} Colour", "Answer: [2] blue", "Unanswered questions: 1"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown export lacks %q:\n%s", want, md)
		}
	}

	if _, err := executeErr("", "export", "-f", path, "--run", "7"); err == nil {
		t.Error("export of an unknown run succeeded")
	}
	if got := execute(t, "", "validate", "-f", path); got != "ok\n" {
		t.Errorf("validate printed %q", got)
	}
	if got := execute(t, "", "list", "-f", path); !strings.Contains(got, "Colour") || !strings.Contains(got, "1/2") {
		t.Errorf("list output:\n%s", got)
	}
}

func TestAddCreatesMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new.md")
	execute(t, "", "add", "-f", path, "--body", "## Q", "--option", "a")

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o644 {
		t.Errorf("file mode = %v, want 0644", got)
	}
}

func TestRootRejectsArguments(t *testing.T) {
	if _, err := executeErr("", "survey.md"); err == nil {
		t.Error("survey with a positional argument succeeded")
	}
}

func TestAddRejectsBadBodies(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.md")
	for name, args := range map[string][]string{
		"no body":         {"add", "-f", path, "--option", "a"},
		"structural line": {"add", "-f", path, "--body", "text\n@options", "--option", "a"},
	} {
		if _, err := executeErr("", args...); err == nil {
			t.Errorf("%s: add succeeded", name)
		}
	}
}

func TestAddReopensFinishedRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.md")
	execute(t, "", "add", "-f", path, "--body", "## A", "--option", "a")
	answer(t, path, map[int]int{0: 1})
	execute(t, "", "add", "-f", path, "--body", "## B", "--option", "a")

	var report survey.Report
	if err := json.Unmarshal([]byte(execute(t, "", "export", "-f", path)), &report); err != nil {
		t.Fatal(err)
	}
	if report.Finished || len(report.Unanswered) != 1 {
		t.Errorf("export after add = %+v, want unfinished with one unanswered", report)
	}
}

func TestExportWithoutRuns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.md")
	execute(t, "", "init", "-f", path)
	if _, err := executeErr("", "export", "-f", path); err == nil {
		t.Error("export without runs succeeded")
	}
}

func answer(t *testing.T, path string, answers map[int]int) {
	t.Helper()
	s, err := survey.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	run := s.CurrentRun(fixedNow)
	for q, opt := range answers {
		if err := s.Record(run, q, opt); err != nil {
			t.Fatal(err)
		}
	}
	s.FinishIfComplete(run)
	if err := survey.Save(path, s); err != nil {
		t.Fatal(err)
	}
}

func execute(t *testing.T, stdin string, args ...string) string {
	t.Helper()
	out, err := executeErr(stdin, args...)
	if err != nil {
		t.Fatalf("survey %s: %v", strings.Join(args, " "), err)
	}
	return out
}

func executeErr(stdin string, args ...string) (string, error) {
	cmd := NewRoot(func() time.Time { return fixedNow })
	var out bytes.Buffer
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetOut(&out)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}
