# survey-tui

Answer markdown surveys in the terminal. Questions and answers live in one
file. Agents write questions and read results through the CLI.

```sh
make install        # binary into $GOBIN, agent skill into ~/.agents/skills/survey/
make build          # local build into bin/
make test           # vet + tests
make uninstall
```

## Answering (people)

```sh
survey                 # opens ./survey.md, creating it (mode 0644) if missing
survey -f other.md     # any other file
```

| Key            | Action                       |
| -------------- | ---------------------------- |
| `j` / `k`      | move between options         |
| `enter` `space`| choose highlighted option    |
| `1`-`9`        | choose option by number      |
| `l` `n` / `h` `p` | next / previous question  |
| `g` / `G`      | first / last question        |
| `ctrl+d` / `ctrl+u` | scroll a long question  |
| `?`            | all keys                     |
| `q`            | quit (answers already saved) |

Every answer is saved immediately. If the latest run is unfinished it is
resumed; once every question is answered the run is marked finished and the
next `survey` starts a new one.

## Writing and reading (agents)

The subcommands never open the TUI. All take `-f FILE` (default `survey.md`).

```sh
survey add --title "Error handling" \
  --body "Which style do you prefer?" \
  --option "Wrap with context" --option "Return as is"     # prints new id

cat question.md | survey add --body-file - --option yes --option no

survey list [--json]
survey export [--run ID] [--format json|md]   # latest run by default
survey validate
survey init [--max-options 4] [--force]       # optional: custom settings
```

`add` creates the file when it is missing, like the TUI does. Adding a
question after the latest run finished reopens that run, so the next `survey`
asks only the new question.

A body line such as `{3}`, `@options` or `-- RESULTS --` would be read as file
structure, so `add` rejects it unless it sits inside a code block.

`export` resolves every answer to the question title, body and chosen option
text, and lists unanswered question ids.

## File format

```text
-- HEADER --
@variables
finished=false // latest run completed?
max_options=4  // most options per question when adding, 0 = no limit
-- RESULTS --
[0]{19.12.2026 14:03}      run id and start time
0:4,1:3                    question:option pairs
-- QUESTION --

{0}

## Title

Question body in markdown, code blocks included.

@options

[1]: first answer
[2]: second answer
```

- Question ids start at `{0}` and may have gaps; options start at `[1]` and
  are numbered in order.
- `max_options` is checked when adding questions only, so lowering it never
  makes an existing file unreadable.
- Older date-only run lines (`[0]{19.12.2026}`) are read as midnight and
  written back as `19.12.2026 00:00`.
- Lines inside code fences are always question text, so samples may contain
  `{1}` or `@options`.
- `// comments` in the header are kept when the file is rewritten.
- The TUI owns the file while it runs: edits made by others during a session
  are overwritten on the next answer.
