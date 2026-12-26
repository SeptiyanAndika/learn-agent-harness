# Lesson 4: Control

This part of the [tutorial](https://andika.me/learn/agent-harness/control-and-checks) adds permissions, memory, and a report whose every number is checked against the database.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

The agent answers in free text. Nobody checks its numbers, it cannot ask for a hold, and it saves nothing: there is no `memory.json`.

```sh
git checkout lesson-3
go run ./cmd/risk-monitor scan rapid-deposit
ls memory.json
```

![Before Lesson 4: Control](img/lesson-4-before.png)

## What changes

- New: `internal/harness/guard.go`, `internal/investigation/investigator.go`, `internal/investigation/report.go`
- Changed: `cmd/risk-monitor/main.go`

See every line with `git diff lesson-3 lesson-4`.

## After

The agent must ask you before it requests a hold (type `y` or `n`), and it hands in a report as JSON. The code runs the SQL behind each number again and refuses the report if one is wrong. The result is kept in `memory.json`.

```sh
git checkout lesson-4
go run ./cmd/risk-monitor scan rapid-deposit
ls memory.json
```

![After Lesson 4: Control](img/lesson-4-after.png)

**It works if:** You see the `Allow request_hold …? [y/N]` question, two verdicts, and the file `memory.json`.

---

The screenshots come from real runs on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice. Pictures of a terminal are its real output drawn as an image, with long parts cut where marked.
