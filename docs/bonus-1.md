# Bonus 1: Give the agent a command line

This part of the [tutorial](https://andika.me/learn/agent-harness/command-line) adds `run_cli`: the agent can run Python and shell commands in a locked Docker container, with no network.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

The agent has only SQL.

```sh
git checkout lesson-7
go run ./cmd/risk-monitor scan linked-accounts
```

![Before Bonus 1: Give the agent a command line](img/bonus-1-before.png)

## What changes

- New: `internal/sandbox/sandbox.go`, `internal/sandbox/sandbox_test.go`, `sandbox/Dockerfile`
- Changed: `internal/investigation/investigator.go`, `skills/linked-accounts/SKILL.md`

See every line with `git diff lesson-7 bonus-1`.

## After

The agent can also run a program on the rows. Look for `run_cli`. The model decides whether it needs it: some runs use only SQL.

```sh
git checkout bonus-1
docker build -t risk-monitor-sandbox sandbox
go test -v -run Sandbox ./internal/sandbox
go run ./cmd/risk-monitor scan linked-accounts
```

![After Bonus 1: Give the agent a command line](img/bonus-1-after.png)

**It works if:** Both sandbox tests pass (without Docker or the image they are skipped, not passed). D-77 is suspicious and D-88 is cleared.

The free tests check the code without a model: `go test ./...`

---

The screenshots come from real runs on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice. Pictures of a terminal are its real output drawn as an image, with long parts cut where marked.
