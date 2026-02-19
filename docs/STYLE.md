---
summary: 'Go coding conventions for kalender.'
read_when:
  - Writing new code.
  - Reviewing a pull request.
---

# Style

## Formatting

- All code must pass `gofmt`. No exceptions.
- Run `gofmt -w .` before committing.

## Naming

- **Packages:** lowercase, single word (`store`, `scheduler`, `display`)
- **Exported types:** PascalCase (`Task`, `DayPlan`, `ScheduleBlock`)
- **Unexported:** camelCase (`parseDeadline`, `buildDayList`)
- **Constants:** PascalCase for exported, camelCase for unexported
- **Acronyms:** all caps (`ID`, `JSON`, `XDG`, not `Id`, `Json`)

## Error Handling

- Return errors, don't panic. `panic` is only for programmer bugs (unreachable code).
- Wrap errors with context: `fmt.Errorf("loading data: %w", err)`
- User-facing errors should be clear and suggest a fix: `"No task found matching \"t_xyz\". Run 'kalender list' to see active tasks."`

## File Size

- Keep files under ~500 LOC. Split/refactor when approaching the limit.

## Project Layout

- `cmd/` — one file per CLI command, thin wrappers that call into `internal/`
- `internal/` — all business logic; not importable by external packages
- Keep `cmd/` files thin — parse flags, call internal functions, format output
- Keep `internal/scheduler/` as a pure function with no side effects

## Imports

Group and separate with blank lines:

```go
import (
    "fmt"
    "os"
    "time"

    "github.com/spf13/cobra"

    "github.com/escapables/kalender/internal/model"
    "github.com/escapables/kalender/internal/store"
)
```

Order: stdlib, external, internal.

## Testing

- Tests live next to the code they test (`scheduler_test.go` beside `scheduler.go`)
- Use table-driven tests for the scheduler — many input combinations
- Test fixtures go in `testdata/`
- Run with race detector: `go test ./... -race`

## Comments

- Don't over-comment obvious code
- Do comment: exported functions (godoc), non-obvious algorithms, edge case handling
- The scheduler algorithm deserves inline comments explaining each phase
