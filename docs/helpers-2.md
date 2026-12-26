# Sub-agents 2: Ask a reviewer

This part of the Sub-agents module lets a second agent check every suspicious finding before it is saved. Your code starts it, not the agent.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

Your code checks that every number is true. But true numbers can still lead to a wrong verdict, and nobody looks at that.

```sh
git checkout helpers-1
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

## What changes

- New: `cmd/risk-monitor/demo_review.go`, `internal/investigation/review.go`, `internal/investigation/review_test.go`
- Changed: `cmd/risk-monitor/main.go`, `internal/investigation/helpers.go`, `internal/investigation/investigator.go`, `internal/investigation/report.go`, `internal/investigation/setup.go`, `internal/llm/model.go`, `web/src/Findings.jsx`, `web/src/Timeline.jsx`, `web/src/pages/Setup.jsx`, `web/src/style.css`

See every line with `git diff helpers-1 helpers-2`.

## After: one right finding, and one wrong one

```sh
git checkout helpers-2
go run ./cmd/risk-monitor demo review
```

This gives the reviewer two findings. All numbers in both are true, but shop A-2001 is not fraud.

**It works if:** the reviewer agrees with A-1001 and does not agree with A-2001. Nothing is saved.

## After: in a real run

```sh
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

Open **Ask** and type: *Look into the accounts A-1001, A-2001 and A-1002. Is any of them fraud?*

![The review is shown under each suspicious finding](img/helpers-2-report.png)

![The steps of the reviewer](img/helpers-2-steps.png)

**It works if:** every suspicious finding has a review. A cleared one has none.

The reviewer uses the same model. Another model makes other mistakes, so you can set `REVIEW_MODEL="provider/model-name"`. The **LLM** page shows which one is used.

The free tests check every case without a model: it agrees, it does not agree once, it does not agree twice, and it fails. Run `go test ./...`.

---

The screenshots come from a real run on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice.
