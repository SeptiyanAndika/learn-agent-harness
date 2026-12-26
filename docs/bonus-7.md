# Bonus 7: Give it a dashboard

This part of the [tutorial](https://andika.me/learn/agent-harness/dashboard) turns the long page into a dashboard with a menu. It also shows how the agent is built: its model, skills, tools, permissions and memory.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

Everything is on one long page, and you cannot see which model, skills or tools the agent uses.

```sh
git checkout bonus-6
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

![Before Bonus 7: one long page](img/bonus-7-before.png)

## What changes

- New: `internal/api/setup.go`, `internal/api/setup_test.go`, `internal/investigation/setup.go`, `web/src/Menu.jsx`, `web/src/Session.jsx`, `web/src/Status.jsx`, `web/src/pages/Dashboard.jsx`, `web/src/pages/Findings.jsx`, `web/src/pages/Memory.jsx`, `web/src/pages/Schedule.jsx`, `web/src/pages/Setup.jsx`, `web/src/route.js`, `web/src/route.test.js`, `web/src/useLoad.js`
- Changed: `cmd/risk-monitor/main.go`, `internal/api/runner.go`, `internal/investigation/investigator.go`, `internal/investigation/report.go`, `internal/llm/model.go`, `internal/tools/skills.go`, `web/package.json`, `web/src/AlertCard.jsx`, `web/src/App.jsx`, `web/src/AskBox.jsx`, `web/src/Graph.jsx`, `web/src/Sessions.jsx`, `web/src/Talk.jsx`, `web/src/Timeline.jsx`, `web/src/buildGraph.js`, `web/src/buildGraph.test.js`, `web/src/style.css`

See every line with `git diff bonus-6 bonus-7`.

The page needs one new package for the icons, [Lucide](https://lucide.dev), so run `npm install` again.

## After

Click **Run each separately** and watch the numbers. Open a session: the chat from Bonus 5 is in the **Chat** tab, and the graph from Bonus 6 is in the **Graph** tab. Then open **Tools** and see what the agent may do. Your sessions from Bonus 5 and 6 still open.

```sh
git checkout bonus-7
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

The full pages, from Google Chrome:

![The dashboard: numbers, the four checks and the latest sessions](img/bonus-7-dashboard.png)

![The Chat tab: ask more, or draw the graph](img/bonus-7-chat.png)

![The Graph tab: how the agent got to its verdict on A-1001](img/bonus-7-graph.png)

![The Tools page: every tool, with its permission](img/bonus-7-tools.png)

**It works if:** every page in the menu opens, reloading keeps you on the same page, and you can still ask a question, draw the graph and continue after a restart.

The pages **LLM**, **Skills**, **Tools** and **Memory** only show things. The app has no login yet, so nobody can change the agent from the page.

The free tests check the code without a model: `go test ./...` and `(cd web && npm test)`.

If you use `SANDBOX=1`, build the image again on every branch (`docker build -t risk-monitor-agent .`). An image from an older branch contains the older agent.

---

The screenshots come from real runs on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice.
