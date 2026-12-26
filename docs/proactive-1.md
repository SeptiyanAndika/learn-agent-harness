# Proactive agents 1: Wake the agent with events

This part of the [Proactive agents](https://andika.me/learn/proactive-agents) module lets a new payment wake the agent in seconds. A cheap SQL check and a few limits stop it from starting too often.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

The agent starts when a person asks, or every hour. After a suspicious payment, it can take an hour before anyone looks.

```sh
git checkout bonus-8
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor auto   # open http://localhost:8080
```

## What changes

- New: `cmd/risk-monitor/demo.go`, `internal/alerts/busy.go`, `internal/api/events.go`, `internal/api/events_test.go`, `internal/events/waker.go`, `internal/events/waker_test.go`, `internal/notify/teller.go`, `internal/notify/teller_test.go`
- Changed: `cmd/risk-monitor/main.go`, `internal/alerts/alerts.go`, `internal/api/runner.go`, `internal/api/setup.go`, `internal/investigation/investigator.go`, `web/src/pages/Schedule.jsx`

See every line with `git diff bonus-8 proactive-1`.

## After

```sh
git checkout proactive-1
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor auto   # open http://localhost:8080
```

In another terminal, with the same `DATABASE_URL`:

```sh
go run ./cmd/risk-monitor demo
```

The demo saves payments that happen now: fast deposits into the new account A-5001, and slow ones into shop A-5002. Open **Sessions** and do not click anything.

![Nobody clicked. The event started its own session, next to the four hourly checks](img/proactive-1-sessions.png)

![The agent came early: the money is still there, so it needs a person](img/proactive-1-report.png)

![The Schedule page shows the limits](img/proactive-1-schedule.png)

**It works if:** after the 10th deposit there is one session for A-5001, and none for A-5002. The server log shows one `NOTIFY A-5001` line. The answer is usually `needs_review`, because no money has left yet.

To see the start again, wait 10 minutes, or restart the database and the app.

The free tests check the limits without a model: `go test ./...`.

If you use `SANDBOX=1`, build the image again (`docker build -t risk-monitor-agent .`).

---

The screenshots come from a real run on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice.
