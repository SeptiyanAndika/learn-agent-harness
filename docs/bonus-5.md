# Bonus 5: Continue the conversation

This part of the [tutorial](https://andika.me/learn/agent-harness/talk) lets you continue a session: ask why, or ask for more. Sessions are saved as files, so you can continue them after a restart.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

A session ends with the verdict. You can read its steps, but you cannot ask about them, and a restart deletes it.

```sh
git checkout bonus-4
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

![Before Bonus 5: a session is a list of steps](img/bonus-5-before.png)

## What changes

- New: `internal/api/store.go`, `internal/api/store_test.go`, `internal/api/talk.go`, `internal/api/talk_test.go`, `internal/investigation/talk.go`, `internal/investigation/talk_test.go`, `web/src/Talk.jsx`
- Changed: `.gitignore`, `cmd/risk-monitor/main.go`, `internal/api/runner.go`, `internal/api/session.go`, `internal/harness/harness.go`, `internal/investigation/investigator.go`, `internal/sandbox/pipe.go`, `internal/sandbox/sandbox_test.go`, `web/src/App.jsx`, `web/src/Sessions.jsx`, `web/src/Timeline.jsx`, `web/src/style.css`

See every line with `git diff bonus-4 bonus-5`.

## After

Start a check and wait for the verdict. Under the session, ask a question. Then stop the app, start it again, and ask one more question in the same session.

```sh
git checkout bonus-5
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

![After Bonus 5: a conversation under the session](img/bonus-5-after.png)

**It works if:** the agent answers about the same investigation, and after a restart the session is still there and the agent remembers what you asked. In the picture, the app was stopped and started again before the last question.

The free tests check the code without a model: `go test ./...`

If you use `SANDBOX=1`, build the image again on every branch (`docker build -t risk-monitor-agent .`). An image from an older branch contains the older agent.

---

The screenshots come from real runs on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice.
