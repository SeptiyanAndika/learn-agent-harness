# Lesson 6: Embed it in the app

This part of the [tutorial](https://andika.me/learn/agent-harness/into-your-product) adds the agent inside the web app: a **Check now** button for each kind of problem, and verdicts on the page.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

The page lists cases, but the agent only works in the terminal.

```sh
git checkout lesson-5
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

![Before Lesson 6: Embed it in the app](img/lesson-6-before.png)

## What changes

- New: `internal/api/runner.go`, `internal/api/runner_test.go`, `internal/fake/fake.go`, `internal/harness/guard_test.go`, `internal/investigation/agent_test.go`, `internal/llm/model_test.go`, `internal/tools/http_test.go`, `internal/tools/saver_test.go`, `web/src/Findings.jsx`
- Changed: `cmd/risk-monitor/main.go`, `web/src/AlertCard.jsx`, `web/src/App.jsx`, `web/src/style.css`

See every line with `git diff lesson-5 lesson-6`.

## After

Click **Check now**. The agent works in the background and its verdict appears in the box. The app now needs the key to start. In the screenshot, two of the four boxes were checked.

```sh
git checkout lesson-6
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

![After Lesson 6: Embed it in the app](img/lesson-6-after.png)

**It works if:** After about a minute the box shows verdicts, and **Checked numbers** opens the SQL behind them.

The free tests check the code without a model: `go test ./...`

---

The screenshots come from real runs on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice. Pictures of a terminal are its real output drawn as an image, with long parts cut where marked.
