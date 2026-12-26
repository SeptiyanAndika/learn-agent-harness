# Lesson 1: The app you already have

This part of the [tutorial](https://andika.me/learn/agent-harness/the-app) adds the app: a Go server, a React page, a test database and plain SQL rules. There is no AI yet.

First do the [setup in the README](../README.md#quick-start): the database must be running.

## Before

You have an empty folder. There is nothing to run.

```sh
go run ./cmd/risk-monitor
```

![Before Lesson 1: The app you already have](img/lesson-1-before.png)

## What changes

- New: `cmd/risk-monitor/db.go`, `cmd/risk-monitor/main.go`, `db/db.mjs`, `db/prices.sql`, `db/seed.sql`, `go.mod`, `internal/alerts/alerts.go`, `internal/api/server.go`, `web/index.html`, `web/package.json`, `web/src/AlertCard.jsx`, `web/src/App.jsx`, `web/src/api.js`, `web/src/main.jsx`, `web/src/style.css`, `web/vite.config.js`

## After

The page lists what each SQL rule found. The rules cannot tell fraud from normal business: a shop with many customers is on the list next to a mule account.

```sh
git checkout lesson-1
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

![After Lesson 1: The app you already have](img/lesson-1-after.png)

**It works if:** The page shows three boxes, one per rule, with two cases in each.

---

The screenshots come from real runs on 2026-12-26. Pictures of a terminal are its real output drawn as an image, with long parts cut where marked.
