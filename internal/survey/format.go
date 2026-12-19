package survey

import (
	"fmt"
	"strings"
)

func (s *Survey) Format() string {
	var b strings.Builder

	b.WriteString(markerHeader + "\n")
	b.WriteString(directiveVariables + "\n")
	for _, v := range s.Variables {
		fmt.Fprintf(&b, "%s=%s", v.Name, v.Value)
		if v.Comment != "" {
			fmt.Fprintf(&b, " // %s", v.Comment)
		}
		b.WriteString("\n")
	}

	b.WriteString(markerResults + "\n")
	for _, r := range s.Runs {
		fmt.Fprintf(&b, "[%d]{%s}\n", r.ID, r.Started.Format(TimeLayout))
		if len(r.Answers) > 0 {
			b.WriteString(formatAnswers(r.Answers))
			b.WriteString("\n")
		}
	}

	b.WriteString(markerQuestions + "\n")
	for _, q := range s.Questions {
		fmt.Fprintf(&b, "\n{%d}\n\n", q.ID)
		if q.Body != "" {
			b.WriteString(q.Body)
			b.WriteString("\n\n")
		}
		b.WriteString(directiveOptions + "\n\n")
		for i, opt := range q.Options {
			fmt.Fprintf(&b, "[%d]: %s\n", i+1, opt)
		}
	}

	return b.String()
}

func formatAnswers(answers []Answer) string {
	pairs := make([]string, len(answers))
	for i, a := range answers {
		pairs[i] = fmt.Sprintf("%d:%d", a.QuestionID, a.Option)
	}
	return strings.Join(pairs, ",")
}
