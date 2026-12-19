package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/glamour/v2/styles"
	"charm.land/lipgloss/v2"

	"github.com/vasylmar/survey-tui/internal/survey"
)

type SaveFunc func(*survey.Survey) error

type Model struct {
	survey *survey.Survey
	run    *survey.Run
	save   SaveFunc

	current     int
	cursor      int
	showSummary bool
	status      string

	keys  keyMap
	help  help.Model
	body  viewport.Model
	theme theme

	dark          bool
	width, height int
	renderer      *glamour.TermRenderer
}

func New(s *survey.Survey, run *survey.Run, save SaveFunc) Model {
	m := Model{
		survey: s,
		run:    run,
		save:   save,
		keys:   defaultKeyMap(),
		help:   help.New(),
		body:   viewport.New(),
		dark:   true,
	}
	m.theme = newTheme(m.dark)
	m.showSummary = !m.empty() && len(s.Unanswered(run)) == 0
	m.goTo(m.firstUnanswered())
	return m
}

func (m Model) Init() tea.Cmd {
	return tea.RequestBackgroundColor
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.SetWidth(msg.Width)
		m.renderer = nil
		m.refresh()
	case tea.BackgroundColorMsg:
		m.dark = msg.IsDark()
		m.theme = newTheme(m.dark)
		m.help.Styles = help.DefaultStyles(m.dark)
		m.renderer = nil
		m.refresh()
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.keys.Quit) {
		return m, tea.Quit
	}
	if m.empty() {
		return m, nil
	}
	if m.showSummary {
		if key.Matches(msg, m.keys.Prev, m.keys.Up) {
			m.showSummary = false
			m.goTo(len(m.survey.Questions) - 1)
		}
		return m, nil
	}

	switch {
	case key.Matches(msg, m.keys.Down):
		m.cursor = min(m.cursor+1, len(m.question().Options)-1)
	case key.Matches(msg, m.keys.Up):
		m.cursor = max(m.cursor-1, 0)
	case key.Matches(msg, m.keys.Select):
		m.choose(m.cursor + 1)
	case key.Matches(msg, m.keys.Pick):
		if n := int(msg.String()[0] - '0'); n <= len(m.question().Options) {
			m.choose(n)
		}
	case key.Matches(msg, m.keys.Next):
		m.goTo(m.current + 1)
	case key.Matches(msg, m.keys.Prev):
		m.goTo(m.current - 1)
	case key.Matches(msg, m.keys.First):
		m.goTo(0)
	case key.Matches(msg, m.keys.Last):
		m.goTo(len(m.survey.Questions) - 1)
	case key.Matches(msg, m.keys.ScrollDown):
		m.body.HalfPageDown()
	case key.Matches(msg, m.keys.ScrollUp):
		m.body.HalfPageUp()
	case key.Matches(msg, m.keys.Help):
		m.help.ShowAll = !m.help.ShowAll
		m.refresh()
	}
	return m, nil
}

func (m *Model) choose(option int) {
	m.cursor = option - 1
	if err := m.survey.Record(m.run, m.question().ID, option); err != nil {
		m.status = err.Error()
		return
	}

	m.showSummary = m.survey.FinishIfComplete(m.run)
	if err := m.save(m.survey); err != nil {
		m.status = fmt.Sprintf("save failed: %v", err)
		return
	}
	m.status = ""
	if !m.showSummary {
		m.goTo(m.nextUnanswered())
	}
}

func (m Model) empty() bool {
	return len(m.survey.Questions) == 0
}

func (m Model) question() survey.Question {
	return m.survey.Questions[m.current]
}

func (m *Model) goTo(i int) {
	if m.empty() {
		return
	}
	m.current = max(0, min(i, len(m.survey.Questions)-1))
	m.cursor = 0
	if option, ok := m.run.Answer(m.question().ID); ok {
		m.cursor = option - 1
	}
	m.refresh()
	m.body.GotoTop()
}

func (m Model) firstUnanswered() int {
	for i, q := range m.survey.Questions {
		if _, ok := m.run.Answer(q.ID); !ok {
			return i
		}
	}
	return 0
}

func (m Model) nextUnanswered() int {
	n := len(m.survey.Questions)
	for step := 1; step <= n; step++ {
		i := (m.current + step) % n
		if _, ok := m.run.Answer(m.survey.Questions[i].ID); !ok {
			return i
		}
	}
	return m.current
}

func (m *Model) refresh() {
	if m.width == 0 || m.empty() {
		return
	}
	m.body.SetWidth(m.width)
	m.body.SetContent(m.renderBody())

	used := lipgloss.Height(m.headerView()) + lipgloss.Height(m.optionsView()) + lipgloss.Height(m.footerView())
	m.body.SetHeight(max(m.height-used, 3))
}

func (m *Model) renderBody() string {
	body := m.question().Body
	if m.renderer == nil {
		style := styles.LightStyle
		if m.dark {
			style = styles.DarkStyle
		}
		r, err := glamour.NewTermRenderer(
			glamour.WithStandardStyle(style),
			glamour.WithWordWrap(max(m.width-4, 20)),
		)
		if err != nil {
			return body
		}
		m.renderer = r
	}
	out, err := m.renderer.Render(body)
	if err != nil {
		return body
	}
	return strings.TrimRight(out, "\n")
}

func (m Model) View() tea.View {
	var content string
	switch {
	case m.width == 0:
	case m.empty():
		content = m.emptyView()
	case m.showSummary:
		content = m.summaryView()
	default:
		content = lipgloss.JoinVertical(lipgloss.Left,
			m.headerView(),
			m.body.View(),
			m.optionsView(),
			m.footerView(),
		)
	}
	v := tea.NewView(content)
	v.AltScreen = true
	v.WindowTitle = "survey"
	return v
}

func (m Model) headerView() string {
	answered := len(m.survey.Questions) - len(m.survey.Unanswered(m.run))
	title := m.theme.header.Render(fmt.Sprintf("Question %d/%d", m.current+1, len(m.survey.Questions)))
	meta := m.theme.muted.Render(fmt.Sprintf(" · run %d · %d answered", m.run.ID, answered))
	return title + meta + "\n" + m.progressView()
}

// progressView draws one mark per question. When they do not fit the width,
// it shows a window that keeps the current question in view, with ‹ and ›
// marking hidden questions on either side.
func (m Model) progressView() string {
	n := len(m.survey.Questions)
	start, end := 0, n
	if n > m.width {
		visible := max(m.width-2, 1)
		start = max(0, min(m.current-visible/2, n-visible))
		end = start + visible
	}

	var b strings.Builder
	if n > m.width {
		b.WriteString(m.overflowMark(start > 0, "‹"))
	}
	for i := start; i < end; i++ {
		_, ok := m.run.Answer(m.survey.Questions[i].ID)
		switch {
		case i == m.current:
			b.WriteString(m.theme.current.Render("◆"))
		case ok:
			b.WriteString(m.theme.answered.Render("●"))
		default:
			b.WriteString(m.theme.pending.Render("○"))
		}
	}
	if n > m.width {
		b.WriteString(m.overflowMark(end < n, "›"))
	}
	return b.String()
}

func (m Model) overflowMark(hidden bool, mark string) string {
	if !hidden {
		return " "
	}
	return m.theme.muted.Render(mark)
}

func (m Model) optionsView() string {
	q := m.question()
	chosen, _ := m.run.Answer(q.ID)
	wrap := lipgloss.NewStyle().Width(max(m.width-6, 10))

	lines := make([]string, len(q.Options))
	for i, text := range q.Options {
		pointer, mark, style := "  ", "○", m.theme.option
		if i+1 == chosen {
			mark, style = "●", m.theme.chosen
		}
		if i == m.cursor {
			pointer, style = "› ", m.theme.cursor
		}
		label := fmt.Sprintf("%s %d. %s", mark, i+1, text)
		lines[i] = pointer + style.Render(wrap.Render(label))
	}
	return "\n" + strings.Join(lines, "\n")
}

func (m Model) footerView() string {
	var status string
	if m.status != "" {
		status = m.theme.errText.Render(m.status) + "\n"
	}
	return "\n" + status + m.help.View(m.keys)
}

func (m Model) summaryView() string {
	summary := fmt.Sprintf("Survey complete. Run %d saved with %d answers.", m.run.ID, len(m.run.Answers))
	hint := m.theme.muted.Render("h review answers · q quit")
	status := ""
	if m.status != "" {
		status = "\n" + m.theme.errText.Render(m.status)
	}
	return m.theme.summary.Render(summary) + "\n  " + hint + status
}

func (m Model) emptyView() string {
	msg := m.theme.header.Render("No questions yet.")
	hint := m.theme.muted.Render("Agents add them with `survey add`. q quit")
	return lipgloss.NewStyle().Padding(1, 2).Render(msg + "\n\n" + hint)
}
