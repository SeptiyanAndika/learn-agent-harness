# Bonus 4: Let a person ask

This part of the [tutorial](https://andika.me/learn/agent-harness/ask) adds a box where a person tells the agent what to look into, once or on repeat.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

The agent does only the jobs that are built in.

```sh
git checkout bonus-3
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

![Before Bonus 4: Let a person ask](img/bonus-4-before.png)

## What changes

- New: `internal/api/ask_test.go`, `internal/schedule/watch_test.go`, `web/src/AskBox.jsx`
- Changed: `cmd/risk-monitor/main.go`, `internal/api/runner.go`, `internal/investigation/agent_test.go`, `internal/investigation/investigator.go`, `internal/schedule/scheduler.go`, `web/src/App.jsx`, `web/src/api.js`, `web/src/style.css`

See every line with `git diff bonus-3 bonus-4`.

## After

Type a request and click **Ask**. Set the minutes to repeat it. Repeats run only while the app was started with `auto`, and at most 100 times a day.

```sh
git checkout bonus-4
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor auto   # open http://localhost:8080
```

![After Bonus 4: Let a person ask](img/bonus-4-after.png)

**It works if:** The request appears under **Sessions** and ends with a verdict: here A-1002 is suspicious. The repeating request is listed with a **Cancel** button.

The free tests check the code without a model: `go test ./...`

If you use `SANDBOX=1`, build the image again on every branch (`docker build -t risk-monitor-agent .`). An image from an older branch contains the older agent.

---

The screenshots come from real runs on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice. Pictures of a terminal are its real output drawn as an image, with long parts cut where marked.
