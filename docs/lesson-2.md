# Lesson 2: The loop and the tools

This part of the [tutorial](https://andika.me/learn/agent-harness/loop-and-tools) adds the harness (the loop that calls the model), the model client, and read-only SQL tools.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

The app knows no `ask` command. It ignores the words and just starts the web server. (It was then stopped by hand, which is the last line.)

```sh
git checkout lesson-1
go run ./cmd/risk-monitor ask "Which 3 accounts had the most deposits on 2026-12-01?"
```

![Before Lesson 2: The loop and the tools](img/lesson-2-before.png)

## What changes

- New: `internal/harness/harness.go`, `internal/llm/model.go`, `internal/tools/postgres.go`
- Changed: `cmd/risk-monitor/main.go`

See every line with `git diff lesson-1 lesson-2`.

## After

The model looks at the tables, writes its own SQL and answers. Each `->` line is one tool call.

```sh
git checkout lesson-2
go run ./cmd/risk-monitor ask "Which 3 accounts had the most deposits on 2026-12-01?"
```

![After Lesson 2: The loop and the tools](img/lesson-2-after.png)

**It works if:** The answer names A-2001 (22 deposits) and A-1001 (14 deposits). The wording and the number of steps change from run to run.

---

The screenshots come from real runs on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice. Pictures of a terminal are its real output drawn as an image, with long parts cut where marked.
