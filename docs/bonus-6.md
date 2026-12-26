# Bonus 6: Give the agent a pen

This part of the [tutorial](https://andika.me/learn/agent-harness/graph) adds one tool to the harness, `note`. With it the agent can draw how it got from the check to the verdict, when you ask for it.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

You can ask the agent about a session, but it can only answer with text.

```sh
git checkout bonus-5
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

![Before Bonus 6: the agent answers only with text](img/bonus-6-before.png)

## What changes

- New: `internal/investigation/notes.go`, `internal/investigation/notes_test.go`, `web/src/Graph.jsx`, `web/src/buildGraph.js`, `web/src/buildGraph.test.js`
- Changed: `internal/investigation/investigator.go`, `internal/investigation/report.go`, `internal/investigation/talk.go`, `internal/investigation/talk_test.go`, `web/package.json`, `web/src/Sessions.jsx`, `web/src/Talk.jsx`, `web/src/Timeline.jsx`, `web/src/style.css`

See every line with `git diff bonus-5 bonus-6`.

The page needs one new package, [React Flow](https://reactflow.dev), so run `npm install` again.

## After

Open a session and click **Draw the graph**, or ask for it. Sessions from Bonus 5 work too. Click a fact to see its SQL. Then ask for one more box.

```sh
git checkout bonus-6
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

![After Bonus 6: the graph of A-1001, and the question that drew it](img/bonus-6-after.png)

**It works if:** the graph goes from the check to the verdict, every fact shows a number and its SQL, and new boxes join the old ones.

The free tests check the code without a model: `go test ./...` and `(cd web && npm test)`.

If you use `SANDBOX=1`, build the image again on every branch (`docker build -t risk-monitor-agent .`). An image from an older branch contains the older agent.

---

The screenshots come from real runs on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice.
