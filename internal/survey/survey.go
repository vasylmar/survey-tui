package survey

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	VarFinished   = "finished"
	VarMaxOptions = "max_options"
)

const DefaultMaxOptions = 4

type Survey struct {
	Variables []Variable
	Runs      []*Run
	Questions []Question
}

type Variable struct {
	Name    string
	Value   string
	Comment string
}

type Question struct {
	ID      int
	Body    string
	Options []string
}

type Run struct {
	ID      int
	Started time.Time
	Answers []Answer
}

type Answer struct {
	QuestionID int
	Option     int
}

func New(maxOptions int) *Survey {
	s := &Survey{}
	s.SetVariable(VarFinished, "false")
	s.SetVariable(VarMaxOptions, strconv.Itoa(maxOptions))
	return s
}

func (s *Survey) Variable(name string) (string, bool) {
	for _, v := range s.Variables {
		if v.Name == name {
			return v.Value, true
		}
	}
	return "", false
}

func (s *Survey) SetVariable(name, value string) {
	for i := range s.Variables {
		if s.Variables[i].Name == name {
			s.Variables[i].Value = value
			return
		}
	}
	s.Variables = append(s.Variables, Variable{Name: name, Value: value})
}

func (s *Survey) Finished() bool {
	v, _ := s.Variable(VarFinished)
	return v == "true"
}

func (s *Survey) setFinished(finished bool) {
	s.SetVariable(VarFinished, strconv.FormatBool(finished))
}

func (s *Survey) MaxOptions() int {
	v, ok := s.Variable(VarMaxOptions)
	if !ok {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func (s *Survey) Question(id int) (Question, bool) {
	for _, q := range s.Questions {
		if q.ID == id {
			return q, true
		}
	}
	return Question{}, false
}

func (s *Survey) AddQuestion(body string, options []string) (Question, error) {
	q := Question{
		ID:      s.nextQuestionID(),
		Body:    strings.TrimSpace(body),
		Options: make([]string, len(options)),
	}
	for i, opt := range options {
		q.Options[i] = strings.TrimSpace(opt)
	}

	if q.Body == "" {
		return Question{}, errors.New("question body is empty")
	}
	if err := checkQuestion(q); err != nil {
		return Question{}, err
	}
	if limit := s.MaxOptions(); limit > 0 && len(q.Options) > limit {
		return Question{}, fmt.Errorf("question has %d options, %s is %d", len(q.Options), VarMaxOptions, limit)
	}

	s.Questions = append(s.Questions, q)
	if len(s.Runs) > 0 {
		s.setFinished(false)
	}
	return q, nil
}

func (s *Survey) nextQuestionID() int {
	next := 0
	for _, q := range s.Questions {
		next = max(next, q.ID+1)
	}
	return next
}

func (s *Survey) Run(id int) (*Run, bool) {
	for _, r := range s.Runs {
		if r.ID == id {
			return r, true
		}
	}
	return nil, false
}

func (s *Survey) LatestRun() (*Run, bool) {
	if len(s.Runs) == 0 {
		return nil, false
	}
	return s.Runs[len(s.Runs)-1], true
}

func (s *Survey) CurrentRun(now time.Time) *Run {
	latest, ok := s.LatestRun()
	if ok && !s.Finished() {
		return latest
	}
	r := &Run{Started: now}
	if ok {
		r.ID = latest.ID + 1
	}
	s.Runs = append(s.Runs, r)
	s.setFinished(false)
	return r
}

func (s *Survey) IsRunFinished(r *Run) bool {
	latest, ok := s.LatestRun()
	if !ok || latest != r {
		return true
	}
	return s.Finished()
}

func (s *Survey) Record(r *Run, questionID, option int) error {
	q, ok := s.Question(questionID)
	if !ok {
		return fmt.Errorf("question %d does not exist", questionID)
	}
	if !q.HasOption(option) {
		return fmt.Errorf("question %d has no option %d", questionID, option)
	}
	r.setAnswer(questionID, option)
	return nil
}

func (s *Survey) FinishIfComplete(r *Run) bool {
	if len(s.Questions) == 0 || len(s.Unanswered(r)) > 0 {
		return false
	}
	s.setFinished(true)
	return true
}

func (s *Survey) Unanswered(r *Run) []int {
	var ids []int
	for _, q := range s.Questions {
		if _, ok := r.Answer(q.ID); !ok {
			ids = append(ids, q.ID)
		}
	}
	return ids
}

func (r *Run) Answer(questionID int) (int, bool) {
	for _, a := range r.Answers {
		if a.QuestionID == questionID {
			return a.Option, true
		}
	}
	return 0, false
}

func (r *Run) setAnswer(questionID, option int) {
	for i := range r.Answers {
		if r.Answers[i].QuestionID == questionID {
			r.Answers[i].Option = option
			return
		}
	}
	r.Answers = append(r.Answers, Answer{QuestionID: questionID, Option: option})
}

func (q Question) HasOption(n int) bool {
	return n >= 1 && n <= len(q.Options)
}

func (q Question) Title() string {
	for line := range strings.Lines(q.Body) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			return strings.TrimSpace(strings.TrimLeft(line, "#"))
		}
	}
	return fmt.Sprintf("Question %d", q.ID)
}

func (s *Survey) Validate() error {
	var errs []error

	seenQuestions := make(map[int]bool)
	for _, q := range s.Questions {
		if seenQuestions[q.ID] {
			errs = append(errs, fmt.Errorf("question %d is defined more than once", q.ID))
		}
		seenQuestions[q.ID] = true
		if err := checkQuestion(q); err != nil {
			errs = append(errs, fmt.Errorf("question %d: %w", q.ID, err))
		}
	}

	seenRuns := make(map[int]bool)
	for _, r := range s.Runs {
		if seenRuns[r.ID] {
			errs = append(errs, fmt.Errorf("run %d is defined more than once", r.ID))
		}
		seenRuns[r.ID] = true
		for _, a := range r.Answers {
			q, ok := s.Question(a.QuestionID)
			switch {
			case !ok:
				errs = append(errs, fmt.Errorf("run %d answers unknown question %d", r.ID, a.QuestionID))
			case !q.HasOption(a.Option):
				errs = append(errs, fmt.Errorf("run %d answers question %d with unknown option %d", r.ID, a.QuestionID, a.Option))
			}
		}
	}

	return errors.Join(errs...)
}

func checkQuestion(q Question) error {
	if len(q.Options) == 0 {
		return errors.New("question has no options")
	}
	for i, opt := range q.Options {
		if opt == "" {
			return fmt.Errorf("option %d is empty", i+1)
		}
		if strings.ContainsAny(opt, "\r\n") {
			return fmt.Errorf("option %d spans several lines", i+1)
		}
	}
	return checkBody(q.Body)
}

func checkBody(body string) error {
	var f fence
	for line := range strings.Lines(body) {
		line = strings.TrimRight(line, "\r\n")
		if !f.open() && isStructural(line) {
			return fmt.Errorf("body line %q is part of the file format; put it in a code block", line)
		}
		f.track(line)
	}
	return nil
}
