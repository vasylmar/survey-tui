---
name: survey
description: >
  Ask the user multiple-choice questions through the `survey` terminal app and read
  their answers back. Use when you need the user's preferences or decisions on several
  questions at once (code style, design choices, trade-offs), when the user asks for a
  survey or questionnaire, or when a survey.md file exists and you need its results.
---

# survey

`survey` stores questions and answers in one markdown file (default `./survey.md`).
The user answers in a TUI by running `survey`; you write questions and read results
with the subcommands below. Never run plain `survey` yourself: it opens the TUI.

## Workflow

1. Add questions with `survey add`, one call per question.
2. Ask the user to run `survey` in that folder (or `survey -f FILE`).
3. When they're done, read the answers with `survey export`.

## Commands

All take `-f FILE` (default `survey.md`). The file is created when missing.

```sh
survey add --title "Error handling" \
  --body "Which style do you prefer?" \
  --option "Wrap with context" --option "Return as is"   # prints the new question id

cat question.md | survey add --body-file - --option yes --option no   # long markdown bodies

survey list [--json]                          # question ids, titles, runs
survey export [--run ID] [--format json|md]   # latest run by default
survey validate                               # check the file after hand edits
survey init [--max-options N] [--force]       # only for a custom option cap
```

`export --format json` gives `run_id`, `finished`, `total_questions`, `unanswered`
(question ids), and `answers[]` with `question_id`, `title`, `body`, `option`
(numbered from 1) and `answer` (the option text). Check `finished` and `unanswered`
before acting on the results.

## Writing good questions

- The body is markdown: give context, and code samples in fenced blocks.
- Single choice only. Each option is one line of plain text.
- At most `max_options` options per question (default 4).
- Outside code blocks the body must not contain lines like `{3}`, `@options` or
  `-- RESULTS --`; `add` rejects them. Inside a code block they are fine.
- Adding a question after the user finished reopens their latest run, so the next
  `survey` asks only the new questions.
