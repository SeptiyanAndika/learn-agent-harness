# Lesson 5: Connect to the outside

This part of the [tutorial](https://andika.me/learn/agent-harness/outside-price) adds a tool that reads outside prices, and `save-prices`, which stores one each minute.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

There is no `save-prices` command.

```sh
git checkout lesson-4
go run ./cmd/risk-monitor save-prices
```

![Before Lesson 5: Connect to the outside](img/lesson-5-before.png)

## What changes

- New: `internal/tools/http.go`, `internal/tools/saver.go`
- Changed: `cmd/risk-monitor/main.go`, `internal/investigation/investigator.go`

See every line with `git diff lesson-4 lesson-5`.

## After

The agent compares your price with the outside market, and `save-prices` collects new outside prices.

```sh
git checkout lesson-5
go run ./cmd/risk-monitor scan price-gap
go run ./cmd/risk-monitor save-prices   # stop it with Ctrl+C
```

![After Lesson 5: Connect to the outside](img/lesson-5-after.png)

**It works if:** The jump at 10:10 is cleared (the whole market moved). The one at 10:42 is suspicious (only your price was frozen).

> **Not proven here:** the network used for these screenshots blocks `api.coinbase.com`, so `save-prices` shows only how the app handles that: it says so and tries again a minute later. A price being saved from the live service was not seen. The scan uses the test prices in `db/prices.sql`, so it is not affected.

---

The screenshots come from real runs on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice. Pictures of a terminal are its real output drawn as an image, with long parts cut where marked.
