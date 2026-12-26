# Bonus 8: Agree on the plan first

This part of the [tutorial](https://andika.me/learn/agent-harness/plan-mode) adds plan mode to the **Ask** page. If your request is unclear, the agent asks first. Then it shows its steps, and you can change them. It can read your data only after you approve.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

You ask a question, and the agent starts at once. You see how it worked only afterwards.

```sh
git checkout bonus-7
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

## What changes

- New: `internal/investigation/plan.go`, `internal/investigation/plan_test.go`, `internal/api/plan.go`, `internal/investigation/question.go`, `internal/investigation/question_test.go`, `internal/api/plan_test.go`, `web/src/Plan.jsx`, `web/src/Questions.jsx`
- Changed: `internal/investigation/investigator.go`, `internal/investigation/setup.go`, `internal/api/runner.go`, `internal/api/session.go`, `internal/api/setup_test.go`, `internal/api/store.go`, `internal/api/talk.go`, `web/src/AskBox.jsx`, `web/src/Session.jsx`, `web/src/Status.jsx`, `web/src/Talk.jsx`, `web/src/Timeline.jsx`, `web/src/pages/Setup.jsx`, `web/src/style.css`

See every line with `git diff bonus-7 bonus-8`.

## After

Open **Ask**, type a question, turn on **Plan first** and click **Make a plan**. Edit the steps, or tell the agent what to change. Then click **Approve and start**. With an unclear request, such as *Check the suspicious accounts*, the agent asks you something first.

```sh
git checkout bonus-8
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

The full pages, from Google Chrome:

![Ask, with Plan first turned on](img/bonus-8-ask.png)

![The agent asks before it plans](img/bonus-8-questions.png)

![The plan waits for you. Step 7 was added by a person](img/bonus-8-plan.png)

![The finished plan. The agent skipped a step and said why](img/bonus-8-done.png)

**It works if:** an unclear request gets questions, the plan waits until you approve it, the steps close one by one, and a waiting plan is still there after you restart the app.

The free tests check the lock without a model: `go test ./...`. One of them tries every other tool before the approval, and fails if a query reaches the database.

If you use `SANDBOX=1`, build the image again on every branch (`docker build -t risk-monitor-agent .`). An image from an older branch contains the older agent.

---

The screenshots come from real runs on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice.
