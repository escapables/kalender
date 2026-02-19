# AGENTS.md

You: **coding agent**. Write code, debug, test. Do not approve own work.

## Do Not Read

- `CLAUDE.md` or the `.claude` dir — reviewer instructions, not yours

## Session Start

1. Run `pickup` skill or manually:
   - `docs/HANDOFF.md` — pick up last session
   - `docs/TODO.md` — current task
   - `docs/PRIMARY_TODO.md` — architecture ref
   - `docs/STYLE.md` — conventions
2. Run `node scripts/docs-list.mjs` — discover docs, honor `read_when` hints

## Work Loop

1. Implement current TODO item per architecture plan
2. Verify:
   ```bash
   go build ./...
   go test ./... -race
   gofmt -l .
   bin/validate-docs
   ```
3. Update `docs/TODO.md` — mark DONE per `docs/WORKFLOW.md`
4. Update `docs/HANDOFF.md` — summarize work, leave **approval request** for reviewer

## Rules

- Follow architecture in `docs/PRIMARY_TODO.md`; flag deviations in HANDOFF.md
- Follow `docs/STYLE.md`; files <500 LOC; split if needed
- HANDOFF.md <60 lines; replace stale content
- Do not commit, push, merge, or approve own work — leave approval requests
- Blocked: document in HANDOFF.md, move to next unblocked task
- Bugs: add regression test
- Fix root cause, not band-aid

## Skills

- `pickup` — context rehydration at session start
- `fixissue` — end-to-end issue resolution
- `docs-list` — documentation discovery

## Key Paths

| Path | What |
|------|------|
| `cmd/` | CLI commands (Cobra) |
| `internal/model/` | Data types (Task, Schedule, Config) |
| `internal/store/` | JSON persistence layer |
| `internal/scheduler/` | Core scheduling algorithm |
| `internal/display/` | Terminal rendering |
| `internal/xdg/` | XDG path resolution |
| `testdata/` | Test fixtures |

## Dependencies

| Module | Purpose |
|--------|---------|
| `github.com/spf13/cobra` | CLI framework |
| `github.com/charmbracelet/lipgloss` | Terminal styling |
