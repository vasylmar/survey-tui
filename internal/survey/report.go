package survey

import "time"

type Report struct {
	RunID      int            `json:"run_id"`
	Started    time.Time      `json:"started"`
	Finished   bool           `json:"finished"`
	Total      int            `json:"total_questions"`
	Answers    []ReportAnswer `json:"answers"`
	Unanswered []int          `json:"unanswered"`
}

type ReportAnswer struct {
	QuestionID int    `json:"question_id"`
	Title      string `json:"title"`
	Body       string `json:"body"`
	Option     int    `json:"option"`
	Answer     string `json:"answer"`
}

func (s *Survey) Report(r *Run) Report {
	rep := Report{
		RunID:      r.ID,
		Started:    r.Started,
		Finished:   s.IsRunFinished(r),
		Total:      len(s.Questions),
		Answers:    []ReportAnswer{},
		Unanswered: []int{},
	}
	for _, q := range s.Questions {
		option, ok := r.Answer(q.ID)
		if !ok {
			rep.Unanswered = append(rep.Unanswered, q.ID)
			continue
		}
		rep.Answers = append(rep.Answers, ReportAnswer{
			QuestionID: q.ID,
			Title:      q.Title(),
			Body:       q.Body,
			Option:     option,
			Answer:     q.Options[option-1],
		})
	}
	return rep
}
