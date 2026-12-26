# Proactive agents 2: Make it smarter

This part of the [Proactive agents](https://andika.me/learn/proactive-agents) module lets the agent look again when it is not sure, and lets a person say if a message was useful.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

The event wakes the agent early, but it looks only once. It says `needs_review`, and nobody checks again when the money leaves.

```sh
git checkout proactive-1
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor auto   # open http://localhost:8080
```

## What changes

- New: `internal/api/feedback.go`, `internal/investigation/feedback.go`, `internal/investigation/feedback_test.go`, `internal/investigation/later.go`, `web/src/Feedback.jsx`
- Changed: `cmd/risk-monitor/demo.go`, `cmd/risk-monitor/main.go`, `internal/api/events.go`, `internal/api/events_test.go`, `internal/api/runner.go`, `internal/api/setup_test.go`, `internal/events/waker.go`, `internal/events/waker_test.go`, `internal/investigation/investigator.go`, `internal/investigation/report.go`, `internal/investigation/setup.go`, `web/src/Timeline.jsx`, `web/src/pages/Findings.jsx`, `web/src/pages/Setup.jsx`, `web/src/style.css`

See every line with `git diff proactive-1 proactive-2`.

## After: look again

`LOOK_AGAIN=2m` is only for the demo. Without it, the second look comes after the time the agent asked for, from 5 to 60 minutes.

```sh
git checkout proactive-2
(cd web && npm install && npm run build)
LOOK_AGAIN=2m go run ./cmd/risk-monitor auto   # open http://localhost:8080
```

In another terminal, with the same `DATABASE_URL`:

```sh
go run ./cmd/risk-monitor demo
```

After 90 seconds the demo moves the money out of A-5001. The second look finds it.

![The second look has its own session](img/proactive-2-sessions.png)

![The money left, so the verdict changed](img/proactive-2-second.png)

**It works if:** the server log shows `NOTIFY A-5001 needs_review`, and a few minutes later `NOTIFY A-5001 suspicious`.

## After: useful or false alarm?

```sh
go run ./cmd/risk-monitor demo school
```

Twelve parents pay the same fee. Open **Findings**, click **False alarm** on A-5003 and write a reason.

![Two answers from a person](img/proactive-2-feedback.png)

Now restart the app, so you do not have to wait 10 minutes, and run `demo school` again. The demo moves the old fees back 30 days, as if a month has passed.

**It works if:** the agent reads your answer (it is in its task, and in `past_findings`) but still checks the data itself. In our runs it cleared the school the second time, with and without the answer, because it found last month's fees itself. An answer that does not fit the data is not enough.

The free tests check the limits without a model: `go test ./...`.

If you use `SANDBOX=1`, build the image again (`docker build -t risk-monitor-agent .`).

---

The screenshots come from a real run on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice.
