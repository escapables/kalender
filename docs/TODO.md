---
summary: 'Active task execution checklist.'
read_when:
  - Starting a session.
  - Looking for what to work on next.
---

# TODO

### 1. Project Skeleton ✅ DONE
Task: Initialize Go module and create project skeleton with version command.
Scope:
- Run `go mod init github.com/escapables/kalender`
- Create `main.go` calling `cmd.Execute()`, `cmd/root.go` with cobra root command, `cmd/version.go` printing version via `-ldflags`
- Create `Makefile` with `build`, `test`, `install` targets
- Add `.gitignore` for Go (binary, vendor, IDE files)
Done when:
- `make build` produces a `kalender` binary
- `./kalender version` prints a version string
- `./kalender --help` shows usage
