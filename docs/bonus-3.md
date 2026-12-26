# Bonus 3: Watch the agent work

This part of the [tutorial](https://andika.me/learn/agent-harness/watch) adds sessions: every step of every run is recorded and shown on the page, plus a full sweep that uses all the skills.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

The page shows the verdict but not how the agent got there.

```sh
git checkout bonus-2
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

![Before Bonus 3: Watch the agent work](img/bonus-3-before.png)

## What changes

- New: `internal/api/session.go`, `internal/api/session_test.go`, `web/src/Sessions.jsx`, `web/src/Timeline.jsx`
- Changed: `cmd/risk-monitor/main.go`, `internal/api/runner.go`, `internal/api/runner_test.go`, `internal/harness/harness.go`, `internal/investigation/investigator.go`, `internal/investigation/scans.go`, `internal/sandbox/pipe.go`, `internal/sandbox/sandbox.go`, `internal/sandbox/sandbox_test.go`, `web/src/App.jsx`, `web/src/style.css`

See every line with `git diff bonus-2 bonus-3`.

## After

Click **Run a full sweep** or **Run each separately**, then pick a session to read its steps. The screenshot shows five finished runs. The list of steps is long, so its middle was cut out at the red line.

```sh
git checkout bonus-3
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

![After Bonus 3: Watch the agent work](img/bonus-3-after.png)

**It works if:** Under **Sessions** each run is listed with its status and the skills that it loaded.

The free tests check the code without a model: `go test ./...`

If you use `SANDBOX=1`, build the image again on every branch (`docker build -t risk-monitor-agent .`). An image from an older branch contains the older agent.

---

The screenshots come from real runs on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice. Pictures of a terminal are its real output drawn as an image, with long parts cut where marked.
