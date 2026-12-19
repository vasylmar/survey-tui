package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/vasylmar/survey-tui/internal/survey"
)

func newTestModel(t *testing.T) (Model, *survey.Survey, *int) {
	t.Helper()
	s := survey.New(4)
	for _, body := range []string{"## First\n\nbody one", "## Second", "## Third"} {
		if _, err := s.AddQuestion(body, []string{"a", "b", "c"}); err != nil {
			t.Fatal(err)
		}
	}
	saves := 0
	save := func(*survey.Survey) error { saves++; return nil }
	run := s.CurrentRun(time.Date(2026, 12, 19, 14, 3, 0, 0, time.Local))

	m := New(s, run, save)
	m = update(m, tea.WindowSizeMsg{Width: 80, Height: 30})
	return m, s, &saves
}

func TestNavigateAndAnswer(t *testing.T) {
	m, s, saves := newTestModel(t)

	m = press(m, "j", "j", "k", "enter")
	if opt, _ := s.Runs[0].Answer(0); opt != 2 {
		t.Errorf("question 0 answer = %d, want 2", opt)
	}
	if m.current != 1 {
		t.Errorf("after answering, current = %d, want 1", m.current)
	}

	m = press(m, "3")
	if opt, _ := s.Runs[0].Answer(1); opt != 3 {
		t.Errorf("question 1 answer = %d, want 3", opt)
	}

	m = press(m, "h", "h")
	if m.current != 0 || m.cursor != 1 {
		t.Errorf("back on question 0: current %d cursor %d, want 0 and 1", m.current, m.cursor)
	}

	m = press(m, "G", "1")
	if !m.showSummary || !s.Finished() {
		t.Errorf("after the last answer: done %v finished %v", m.showSummary, s.Finished())
	}
	if *saves != 3 {
		t.Errorf("saves = %d, want 3", *saves)
	}
	if !strings.Contains(m.View().Content, "Survey complete") {
		t.Error("summary not shown")
	}

	m = press(m, "h")
	if m.showSummary || m.current != 2 {
		t.Errorf("review after finish: done %v current %d", m.showSummary, m.current)
	}
}

func TestCursorStaysInRange(t *testing.T) {
	m, _, _ := newTestModel(t)
	m = press(m, "k")
	if m.cursor != 0 {
		t.Errorf("cursor = %d after k at top", m.cursor)
	}
	m = press(m, "j", "j", "j", "j")
	if m.cursor != 2 {
		t.Errorf("cursor = %d after j past bottom, want 2", m.cursor)
	}
	m = press(m, "9")
	if _, ok := m.run.Answer(0); ok {
		t.Error("option 9 recorded for a question with 3 options")
	}
}

func TestResumeOpensFirstUnanswered(t *testing.T) {
	m, s, _ := newTestModel(t)
	m = press(m, "1")

	resumed := New(s, s.Runs[0], func(*survey.Survey) error { return nil })
	if resumed.current != 1 {
		t.Errorf("resumed on question %d, want 1", resumed.current)
	}
}

func TestViewShowsQuestion(t *testing.T) {
	m, _, _ := newTestModel(t)
	view := m.View().Content
	for _, want := range []string{"Question 1/3", "First", "1. a"} {
		if !strings.Contains(view, want) {
			t.Errorf("view lacks %q:\n%s", want, view)
		}
	}
}

func press(m Model, keys ...string) Model {
	for _, k := range keys {
		m = update(m, keyPress(k))
	}
	return m
}

func keyPress(k string) tea.KeyPressMsg {
	switch k {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	default:
		r := []rune(k)[0]
		return tea.KeyPressMsg{Code: r, Text: k}
	}
}

func update(m Model, msg tea.Msg) Model {
	next, _ := m.Update(msg)
	return next.(Model)
}

func TestEmptySurvey(t *testing.T) {
	s := survey.New(4)
	m := New(s, s.CurrentRun(time.Now()), func(*survey.Survey) error { return nil })
	m = update(m, tea.WindowSizeMsg{Width: 80, Height: 30})
	m = press(m, "j", "enter", "l", "1")

	if !strings.Contains(m.View().Content, "No questions yet") {
		t.Errorf("empty state not shown:\n%s", m.View().Content)
	}
}

func TestCompleteRunOpensOnSummary(t *testing.T) {
	s := survey.New(4)
	if _, err := s.AddQuestion("## Only", []string{"a"}); err != nil {
		t.Fatal(err)
	}
	run := s.CurrentRun(time.Now())
	if err := s.Record(run, 0, 1); err != nil {
		t.Fatal(err)
	}

	m := New(s, run, func(*survey.Survey) error { return nil })
	m = update(m, tea.WindowSizeMsg{Width: 80, Height: 30})
	if !m.showSummary || !strings.Contains(m.View().Content, "Survey complete") {
		t.Error("complete run did not open on the summary")
	}
}

func TestProgressKeepsCurrentVisible(t *testing.T) {
	s := survey.New(4)
	for range 200 {
		if _, err := s.AddQuestion("q", []string{"a", "b"}); err != nil {
			t.Fatal(err)
		}
	}
	run := s.CurrentRun(time.Date(2026, 12, 19, 14, 3, 0, 0, time.Local))
	m := New(s, run, func(*survey.Survey) error { return nil })
	m = update(m, tea.WindowSizeMsg{Width: 40, Height: 30})

	for _, i := range []int{0, 1, 19, 20, 100, 180, 198, 199} {
		m.goTo(i)
		bar := m.progressView()
		if w := lipgloss.Width(bar); w > 40 {
			t.Errorf("current %d: bar width %d > 40", i, w)
		}
		if !strings.Contains(bar, "◆") {
			t.Errorf("current %d: current marker not visible", i)
		}
		if i > 20 && !strings.Contains(bar, "‹") {
			t.Errorf("current %d: missing left overflow marker", i)
		}
		if i < 180 && !strings.Contains(bar, "›") {
			t.Errorf("current %d: missing right overflow marker", i)
		}
	}
}
