package survey

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	markerHeader    = "-- HEADER --"
	markerResults   = "-- RESULTS --"
	markerQuestions = "-- QUESTION --"

	directiveVariables = "@variables"
	directiveOptions   = "@options"
)

const (
	TimeLayout = "02.01.2006 15:04"
	dateLayout = "02.01.2006"
)

var (
	questionLine = regexp.MustCompile(`^\{(\d+)\}$`)
	optionLine   = regexp.MustCompile(`^\[(\d+)\]:\s*(.*)$`)
	runLine      = regexp.MustCompile(`^\[(\d+)\]\{([^}]*)\}$`)
)

type ParseError struct {
	Line int
	Err  error
}

func (e *ParseError) Error() string { return fmt.Sprintf("line %d: %v", e.Line, e.Err) }
func (e *ParseError) Unwrap() error { return e.Err }

type section int

const (
	sectionNone section = iota
	sectionHeader
	sectionResults
	sectionQuestions
)

func Parse(text string) (*Survey, error) {
	p := parser{survey: &Survey{}}
	for i, line := range strings.Split(text, "\n") {
		if err := p.line(strings.TrimRight(line, "\r")); err != nil {
			return nil, &ParseError{Line: i + 1, Err: err}
		}
	}
	p.flushQuestion()
	return p.survey, nil
}

type parser struct {
	survey  *Survey
	section section

	question  *Question
	body      []string
	inOptions bool
	fence     fence
}

func (p *parser) line(line string) error {
	if !p.fence.open() {
		if next, ok := sectionMarker(line); ok {
			p.flushQuestion()
			p.section = next
			return nil
		}
	}

	switch p.section {
	case sectionHeader:
		return p.headerLine(line)
	case sectionResults:
		return p.resultsLine(line)
	case sectionQuestions:
		return p.questionLine(line)
	default:
		if strings.TrimSpace(line) != "" {
			return fmt.Errorf("text before the first section: %q", line)
		}
		return nil
	}
}

func sectionMarker(line string) (section, bool) {
	switch strings.TrimSpace(line) {
	case markerHeader:
		return sectionHeader, true
	case markerResults:
		return sectionResults, true
	case markerQuestions:
		return sectionQuestions, true
	}
	return sectionNone, false
}

func (p *parser) headerLine(line string) error {
	line = strings.TrimSpace(line)
	if line == "" || line == directiveVariables {
		return nil
	}

	var comment string
	if before, after, ok := strings.Cut(line, "//"); ok {
		line, comment = strings.TrimSpace(before), strings.TrimSpace(after)
	}
	name, value, ok := strings.Cut(line, "=")
	if !ok {
		return fmt.Errorf("header variable must look like name=value: %q", line)
	}
	p.survey.Variables = append(p.survey.Variables, Variable{
		Name:    strings.TrimSpace(name),
		Value:   strings.TrimSpace(value),
		Comment: comment,
	})
	return nil
}

func (p *parser) resultsLine(line string) error {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}

	if m := runLine.FindStringSubmatch(line); m != nil {
		id, _ := strconv.Atoi(m[1])
		started, err := parseTime(m[2])
		if err != nil {
			return fmt.Errorf("run %d: %w", id, err)
		}
		p.survey.Runs = append(p.survey.Runs, &Run{ID: id, Started: started})
		return nil
	}

	if len(p.survey.Runs) == 0 {
		return fmt.Errorf("answers before any run: %q", line)
	}
	run := p.survey.Runs[len(p.survey.Runs)-1]
	answers, err := parseAnswers(line)
	if err != nil {
		return fmt.Errorf("run %d: %w", run.ID, err)
	}
	run.Answers = append(run.Answers, answers...)
	return nil
}

func parseTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if t, err := time.ParseInLocation(TimeLayout, s, time.Local); err == nil {
		return t, nil
	}
	t, err := time.ParseInLocation(dateLayout, s, time.Local)
	if err != nil {
		return time.Time{}, fmt.Errorf("time %q is not %q or %q", s, TimeLayout, dateLayout)
	}
	return t, nil
}

func parseAnswers(line string) ([]Answer, error) {
	var answers []Answer
	for pair := range strings.SplitSeq(line, ",") {
		q, opt, ok := strings.Cut(strings.TrimSpace(pair), ":")
		if !ok {
			return nil, fmt.Errorf("answer must look like question:option: %q", pair)
		}
		questionID, err := strconv.Atoi(q)
		if err != nil {
			return nil, fmt.Errorf("answer %q: bad question id", pair)
		}
		option, err := strconv.Atoi(opt)
		if err != nil {
			return nil, fmt.Errorf("answer %q: bad option", pair)
		}
		answers = append(answers, Answer{QuestionID: questionID, Option: option})
	}
	return answers, nil
}

func (p *parser) questionLine(line string) error {
	trimmed := strings.TrimSpace(line)

	if !p.fence.open() {
		if m := questionLine.FindStringSubmatch(trimmed); m != nil {
			p.flushQuestion()
			id, _ := strconv.Atoi(m[1])
			p.question = &Question{ID: id}
			return nil
		}
	}

	if p.question == nil {
		if trimmed != "" {
			return fmt.Errorf("question text before a {id} line: %q", line)
		}
		return nil
	}

	if p.inOptions {
		return p.optionLine(trimmed)
	}

	if !p.fence.open() && trimmed == directiveOptions {
		p.inOptions = true
		return nil
	}
	p.fence.track(line)
	p.body = append(p.body, line)
	return nil
}

func (p *parser) optionLine(line string) error {
	if line == "" {
		return nil
	}
	m := optionLine.FindStringSubmatch(line)
	if m == nil {
		return fmt.Errorf("question %d: option must look like [n]: text: %q", p.question.ID, line)
	}
	n, _ := strconv.Atoi(m[1])
	if want := len(p.question.Options) + 1; n != want {
		return fmt.Errorf("question %d: option [%d] found, expected [%d]", p.question.ID, n, want)
	}
	p.question.Options = append(p.question.Options, strings.TrimSpace(m[2]))
	return nil
}

func isStructural(line string) bool {
	trimmed := strings.TrimSpace(line)
	if _, ok := sectionMarker(trimmed); ok {
		return true
	}
	return trimmed == directiveOptions || questionLine.MatchString(trimmed)
}

type fence struct {
	marker string
}

func (f *fence) open() bool { return f.marker != "" }

func (f *fence) track(line string) {
	trimmed := strings.TrimSpace(line)
	if !f.open() {
		f.marker = fenceMarker(trimmed)
		return
	}
	if strings.HasPrefix(trimmed, f.marker) && strings.Trim(trimmed, f.marker[:1]) == "" {
		f.marker = ""
	}
}

func fenceMarker(line string) string {
	if line == "" || (line[0] != '`' && line[0] != '~') {
		return ""
	}
	n := len(line) - len(strings.TrimLeft(line, line[:1]))
	if n < 3 {
		return ""
	}
	return line[:n]
}

func (p *parser) flushQuestion() {
	if p.question == nil {
		return
	}
	p.question.Body = strings.Trim(strings.Join(p.body, "\n"), "\n")
	p.survey.Questions = append(p.survey.Questions, *p.question)
	p.question, p.body, p.inOptions, p.fence = nil, nil, false, fence{}
}
