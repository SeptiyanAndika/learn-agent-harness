# Lesson 7: Let it run by itself

This part of the [tutorial](https://andika.me/learn/agent-harness/run-by-itself) adds the scheduler, a daily limit, and a check for cases that the agent missed.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

Nothing happens until a person clicks **Check now**.

```sh
git checkout lesson-6
go run ./cmd/risk-monitor   # open http://localhost:8080
```

![Before Lesson 7: Let it run by itself](img/lesson-7-before.png)

## What changes

- New: `internal/alerts/compare.go`, `internal/alerts/compare_test.go`, `internal/investigation/report_test.go`, `internal/schedule/scheduler.go`, `internal/schedule/scheduler_test.go`
- Changed: `cmd/risk-monitor/main.go`

See every line with `git diff lesson-6 lesson-7`.

## After

`auto` runs all four checks, one after another, as soon as it starts, and then every hour. Nobody clicked anything for this screenshot.

```sh
git checkout lesson-7
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor auto   # open http://localhost:8080
```

![After Lesson 7: Let it run by itself](img/lesson-7-after.png)

**It works if:** All four boxes fill in by themselves, and the terminal prints a `NOTIFY` line for each suspicious case.

The free tests check the code without a model: `go test ./...`

---

The screenshots come from real runs on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice. Pictures of a terminal are its real output drawn as an image, with long parts cut where marked.
