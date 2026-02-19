---
summary: 'Architecture plan and implementation roadmap for kalender.'
read_when:
  - Planning new features.
  - Understanding the architecture.
  - Reviewing the implementation sequence.
---

# Kalender — Architecture & UX Plan

## Context

Portable offline CLI scheduler for Linux, written in Go. Single binary, zero runtime deps, no network. User inserts tasks with deadlines + estimated hours, app calculates daily time allocation and generates a schedule.

Repo: `github.com/escapables/kalender` (empty, cloned to `~/projects/kalender/`)

---

## 1. Project Structure

```
kalender/
├── main.go                     # Entrypoint
├── go.mod / go.sum
├── Makefile
├── cmd/                        # CLI commands (Cobra)
│   ├── root.go                 # Root command, global flags, config loading
│   ├── add.go                  # kalender add
│   ├── list.go                 # kalender list
│   ├── schedule.go             # kalender schedule
│   ├── status.go               # kalender status (today view, default cmd)
│   ├── done.go                 # kalender done <id>
│   ├── log.go                  # kalender log <id> <hours>
│   ├── edit.go                 # kalender edit <id>
│   ├── remove.go               # kalender rm <id>
│   ├── config.go               # kalender config
│   ├── vacation.go             # kalender vacation (add/list/rm blocked date ranges)
│   └── version.go              # kalender version
├── internal/
│   ├── model/                  # Data types
│   │   ├── task.go             # Task struct, status constants
│   │   ├── schedule.go         # DayPlan, ScheduleBlock, WeekSchedule
│   │   └── config.go           # UserConfig, DayAvailability
│   ├── store/                  # Persistence layer
│   │   ├── store.go            # Store interface
│   │   └── jsonstore.go        # JSON file implementation + tests
│   ├── scheduler/              # Core scheduling algorithm
│   │   ├── scheduler.go        # Two-phase constraint solver
│   │   ├── constraint.go       # Deadline constraint pass
│   │   └── priority.go         # Priority fill pass
│   ├── display/                # Terminal rendering
│   │   ├── table.go            # Table formatting (lipgloss)
│   │   ├── colors.go           # Color scheme
│   │   └── calendar.go         # Weekly calendar grid
│   └── xdg/
│       └── paths.go            # XDG path resolution
└── testdata/                   # Test fixtures
```

**Dependencies:** cobra (CLI), lipgloss (terminal styling). No Viper.

---

## 2. Data Model

### Storage: single JSON file

Location: `$KALENDER_DATA` > `$XDG_DATA_HOME/kalender/data.json` > `~/.local/share/kalender/data.json`

Config and tasks live in the same file. One file to back up, zero coordination.

### JSON Schema

```json
{
  "version": 1,
  "config": {
    "availability": {
      "monday": { "hours": 8.0 },
      "tuesday": { "hours": 8.0 },
      "wednesday": { "hours": 8.0 },
      "thursday": { "hours": 8.0 },
      "friday": { "hours": 6.0 },
      "saturday": { "hours": 0.0 },
      "sunday": { "hours": 0.0 }
    },
    "default_priority": 3,
    "schedule_horizon_days": 14,
    "day_start_hour": 9
  },
  "tasks": [
    {
      "id": "t_a3Bf9x2K",
      "title": "Write API documentation",
      "estimate_hours": 12.0,
      "remaining_hours": 8.5,
      "deadline": "2026-03-01",
      "priority": 2,
      "status": "active",
      "tags": ["work", "docs"],
      "created": "2026-02-19T10:30:00Z",
      "updated": "2026-02-19T14:00:00Z",
      "notes": "Focus on auth endpoints first"
    }
  ]
}
```

### Vacations (date range blocks)

Stored in the config section of `data.json`:

```json
"vacations": [
  {
    "id": "v_x8Kp2m",
    "label": "Spring break",
    "start": "2026-03-15",
    "end": "2026-03-22"
  }
]
```

- Start and end are inclusive (both days blocked)
- Vacations override daily availability — those days become 0h regardless of weekday config
- Scheduler checks: can all deadline tasks still fit with vacation days removed? If not → WARNING with specifics
- Overlapping vacations are merged for scheduling purposes

### Task Status Lifecycle

```
add → active → done
              → cancelled
       ↕
     blocked
```

### ID scheme

`t_` + 8 random alphanumeric chars via `crypto/rand`. All commands accept unique prefix match (like git commit hashes).

---

## 3. Scheduling Algorithm

**Pure function:** `generate_schedule(tasks, config, today, horizon) → WeekSchedule`

Recomputed on every `kalender schedule` call. Never persisted. No stale state.

### Phase 0: Build Day List

Build the list of schedulable days for the horizon. For each day:
1. Look up weekday availability from config
2. If the day falls within any vacation range → override to 0h
3. Result: each day has its effective available hours

### Phase 1: Deadline Constraint Pass

For each task with a deadline (sorted by deadline ASC, then priority ASC):
1. Calculate workable days until deadline with remaining capacity (vacation days excluded — they have 0h)
2. Spread hours evenly across those days, capped at daily capacity
3. If over-committed: WARNING, allocate what's possible

### Phase 2: Priority Fill Pass

For each task without a deadline (sorted by priority ASC, then created ASC):
1. Fill remaining daily capacity starting from today
2. If hours spill beyond horizon: SPILLOVER warning

### Edge Cases

| Situation | Behavior |
|-----------|----------|
| Over-committed deadline | WARNING, partial allocation |
| Deadline in the past | WARNING "OVERDUE", treated as highest-priority no-deadline |
| Zero-availability day | Shows "-- (no availability)" |
| Vacation day | Shows "-- (vacation: label)" in schedule |
| Vacation + tight deadline | WARNING: "Vacation 'label' removes N workable days before deadline for 'task'" |
| Task < 0.5h block | Consolidated into fewer days (min block: 0.5h) |
| Tasks freely split across days | A 12h task = 3h/day × 4 days |
| Ambiguous ID prefix | Error listing matches |

### Warn vs Error

- **Warnings** (schedule still generated): over-committed, overdue, spillover, >90% day utilization
- **Errors** (no schedule): corrupt data, no active tasks, zero total availability

---

## 4. CLI Commands & UX

### Command Reference

```
kalender                    # Alias for 'status' (today's plan)
kalender add                # Add task (all flag-based, no interactive prompts)
kalender list [--all]       # List active tasks (--all includes done/cancelled)
kalender schedule [--week]  # Generate and display schedule
kalender status             # Today's plan with progress
kalender done <id>          # Mark complete
kalender log <id> <hours>   # Log hours worked (reduces remaining)
kalender edit <id>          # Edit task fields
kalender rm <id>            # Cancel a task
kalender config             # View/edit availability and settings
kalender vacation           # Manage vacation/blocked date ranges
kalender version            # Print version
```

### Global Flags

```
--data <path>       Override data file location
--json              JSON output (for scripting)
--no-color          Disable colors
--quiet             Suppress warnings
```

### Example: Adding Tasks

```
$ kalender add --title "Write API docs" --estimate 12 --deadline 2026-03-01 --priority 2 --tags work,docs
  Added: [t_a3Bf9x2K] Write API docs
    Estimate: 12.0h | Deadline: 2026-03-01 (10 days) | Priority: 2

$ kalender add -t "Fix login bug" -e 3 -d 2026-02-22 -p 1
```

### Example: Schedule Output

```
$ kalender schedule

  Schedule: Feb 19 – Mar 04 (14 days)

  ┌─────────────┬────────────────────────────────────────────────┬───────┐
  │ Date        │ Blocks                                         │ Util  │
  ├─────────────┼────────────────────────────────────────────────┼───────┤
  │ Wed Feb 19  │ ██ Prepare talk slides (2.0h)                  │ 6/8h  │
  │ (today)     │ ██ Write API docs (1.5h)                       │ 75%   │
  │             │ ░░ Review PR backlog (2.5h)                    │       │
  ├─────────────┼────────────────────────────────────────────────┼───────┤
  │ Thu Feb 20  │ ██ Prepare talk slides (2.0h)                  │ 7/8h  │
  │             │ ██ Write API docs (1.5h)                       │ 88%   │
  │             │ ░░ Review PR backlog (1.5h)                    │       │
  └─────────────┴────────────────────────────────────────────────┴───────┘

  Legend: ██ deadline task | ░░ priority fill
```

### Example: Weekly Compact View

```
$ kalender schedule --week

           Mon    Tue    Wed    Thu    Fri    Sat    Sun
  ─────────────────────────────────────────────────────
  Slides   --     --     2.0    2.0    2.0    --     --
  API docs --     --     1.5    1.5    1.5    --     --
  PR rev.  --     --     2.5    1.5    --     --     --
  ─────────────────────────────────────────────────────
  Total    --     --     6.0    5.0    3.5    --     --
  Avail    8.0    8.0    8.0    8.0    6.0    0.0    0.0
```

### Example: Today's Status (default command)

```
$ kalender

  Wednesday, February 19, 2026

  Today's plan (6.0h / 8.0h allocated):
    1. ██ Prepare talk slides     2.0h    [P1, deadline Feb 25]
    2. ██ Write API docs          1.5h    [P2, deadline Mar 01]
    3. ░░ Review PR backlog       2.5h    [P3]

  Free: 2.0h
```

### Example: Vacation Management

```
$ kalender vacation add --label "Spring break" --start 2026-03-15 --end 2026-03-22

  Added vacation: [v_x8Kp2m] Spring break
    Mar 15 – Mar 22 (6 workdays blocked)

  ⚠ WARNING: "Write API docs" deadline is Mar 20 — vacation removes 4 workable
    days. Remaining capacity before deadline: 18.0h (need 12.0h). Still feasible.

$ kalender vacation list

  ID          Label            Start       End         Workdays
  ──────────────────────────────────────────────────────────────
  v_x8Kp2m   Spring break     Mar 15      Mar 22      6

$ kalender vacation rm v_x8

  Removed vacation: "Spring break" (Mar 15 – Mar 22)
```

### Example: Schedule with Vacation

```
$ kalender schedule

  ...
  │ Fri Mar 14  │ ██ Write API docs (3.0h)                       │ 3/6h  │
  ├─────────────┼────────────────────────────────────────────────┼───────┤
  │ Mon Mar 15  │ -- (vacation: Spring break)                    │  --   │
  ├─────────────┼────────────────────────────────────────────────┼───────┤
  │ Tue Mar 16  │ -- (vacation: Spring break)                    │  --   │
  ...
```

### Example: Config

```
$ kalender config --set friday=4.0
  Updated: Friday availability 6.0h → 4.0h

$ kalender config --set horizon=21
  Updated: Schedule horizon 14 → 21 days
```

---

## 5. Storage Layer

- **Atomic writes:** Write to `.tmp`, `fsync`, then `os.Rename()`
- **File locking:** `flock()` advisory lock during write
- **Auto-create:** First run creates default config (8h Mon-Fri, 0h weekends)
- **Schema version:** `"version": 1` enables future migrations
- **Store interface:** Swap JSON for SQLite later without touching scheduler

---

## 6. Display

- **lipgloss** for styled terminal output (no full TUI in v1)
- Detect terminal width; compact format if < 80 cols
- Strip colors when piped (not a TTY)
- Color scheme: cyan=deadline blocks, blue=priority fill, gray=free, yellow=warnings, red=errors/overdue

---

## 7. Build

```makefile
VERSION := $(shell git describe --tags --always --dirty)
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION)"

build:
    go build $(LDFLAGS) -o kalender .
install:
    go install $(LDFLAGS) .
test:
    go test ./... -race -cover
```

---

## 8. Implementation Sequence

| Step | What | Result |
|------|------|--------|
| 1 | `go mod init`, skeleton, `main.go`, `cmd/root.go`, `cmd/version.go` | Binary that prints version |
| 2 | `internal/model/` — all structs, `internal/xdg/paths.go` | Compilable types |
| 3 | `internal/store/jsonstore.go` + tests | Persistence layer |
| 4 | `cmd/add.go`, `cmd/list.go` | Can add and list tasks |
| 5 | `internal/scheduler/` + tests (core algorithm) | Scheduling logic, fully tested |
| 6 | `cmd/schedule.go`, `internal/display/` | Can view schedules |
| 7 | `cmd/status.go` (today view, default command) | Daily workflow usable |
| 8 | `cmd/done.go`, `cmd/log.go` | Progress tracking |
| 9 | `cmd/edit.go`, `cmd/rm.go` | Task management complete |
| 10 | `cmd/config.go`, `cmd/vacation.go` | Availability + vacation management |
| 11 | `--json` flag on all commands | Scripting support |
| 12 | Polish: error messages, color, terminal width | Production quality |

**Steps 1–7 = minimally usable tool. Steps 8–12 = complete v1.**

---

## 9. Out of Scope (v2+)

Designed for but not implemented: ICS export, markdown export, recurring tasks, Bubble Tea TUI mode, single-day overrides (use `vacation` for ranges; single-day holidays are a v2 shorthand), task dependencies, time-of-day blocks, shell completions, undo.

---

## 10. Key Design Decisions

1. **Recompute, don't persist schedules** — pure function of (tasks + config + today)
2. **One file** — config + tasks together, simpler backup
3. **Deadline-first, priority-fill** — missed deadline > delayed priority task
4. **Warn, don't block** — user knows their constraints better than the tool
5. **ID prefix matching** — nobody types full IDs
6. **No interactive prompts in v1** — every input is a flag, fully scriptable
7. **Pure function scheduler** — testable, composable, no side effects

---

## 11. Verification

1. `go build` produces a single binary
2. `go test ./... -race -cover` passes with >80% coverage on scheduler
3. Manual test: add 3-4 tasks with mixed deadlines/priorities, verify schedule output matches algorithm spec
4. Test over-commitment warning triggers correctly
5. Test atomic write: kill mid-save, verify no corruption
6. Test `--json` output parses with `jq`
7. Test on fresh system: first-run auto-creates config correctly
