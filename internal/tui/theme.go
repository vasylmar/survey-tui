package tui

import "charm.land/lipgloss/v2"

type theme struct {
	header   lipgloss.Style
	muted    lipgloss.Style
	cursor   lipgloss.Style
	chosen   lipgloss.Style
	option   lipgloss.Style
	answered lipgloss.Style
	current  lipgloss.Style
	pending  lipgloss.Style
	errText  lipgloss.Style
	summary  lipgloss.Style
}

func newTheme(dark bool) theme {
	pick := lipgloss.LightDark(dark)
	accent := pick(lipgloss.Color("#5A3FD6"), lipgloss.Color("#A594FF"))
	green := pick(lipgloss.Color("#1E7F4F"), lipgloss.Color("#5FD7A0"))
	muted := pick(lipgloss.Color("#8A8A8A"), lipgloss.Color("#6C6C6C"))
	red := pick(lipgloss.Color("#C0362C"), lipgloss.Color("#FF6B6B"))

	return theme{
		header:   lipgloss.NewStyle().Bold(true).Foreground(accent),
		muted:    lipgloss.NewStyle().Foreground(muted),
		cursor:   lipgloss.NewStyle().Bold(true).Foreground(accent),
		chosen:   lipgloss.NewStyle().Foreground(green),
		option:   lipgloss.NewStyle(),
		answered: lipgloss.NewStyle().Foreground(green),
		current:  lipgloss.NewStyle().Bold(true).Foreground(accent),
		pending:  lipgloss.NewStyle().Foreground(muted),
		errText:  lipgloss.NewStyle().Foreground(red),
		summary:  lipgloss.NewStyle().Bold(true).Foreground(green).Padding(1, 2),
	}
}
