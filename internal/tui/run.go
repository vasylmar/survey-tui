package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/vasylmar/survey-tui/internal/survey"
)

func Run(path string, now time.Time) error {
	s, err := survey.LoadOrCreate(path)
	if err != nil {
		return err
	}

	save := func(s *survey.Survey) error { return survey.Save(path, s) }

	run := s.CurrentRun(now)
	if s.FinishIfComplete(run) {
		if err := save(s); err != nil {
			return err
		}
	}

	_, err = tea.NewProgram(New(s, run, save)).Run()
	return err
}
