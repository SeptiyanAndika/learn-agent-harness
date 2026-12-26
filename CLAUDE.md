# CLAUDE.md

Companion code for a tutorial on https://andika.me/learn/agent-harness. Setup and commands: see README.md.

## Rules
- `internal/harness` never imports the other folders.
- Models are used only through the `Model` interface in `internal/harness/harness.go`.
- SQL tools stay read-only.
- Keep the number check in `internal/investigation/report.go`.
- Branches build on each other: a fix in an early lesson must also go into every later branch.
- After changing code, rebuild the `risk-monitor-agent` Docker image.
- Before committing: `go vet ./... && go test ./...`
