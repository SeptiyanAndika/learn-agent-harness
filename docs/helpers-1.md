# Sub-agents 1: Ask helpers

This part of the Sub-agents module gives the agent one more tool, `ask_helpers`. It starts up to four helpers that work at the same time. There are two ways to use them, and the agent chooses:

- **answer:** the helpers only tell the main agent what they found. The main agent writes the whole report.
- **write:** each helper writes its own cases into one shared report. The main agent reviews it.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

One agent checks every case alone. With many cases, this is slow: 60 accounts took more than 6 minutes.

```sh
git checkout proactive-2
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

## What changes

- New: `internal/investigation/draft.go`, `internal/investigation/helpers.go`, `internal/investigation/helpers_test.go`, `web/src/group.js`, `web/src/group.test.js`
- Changed: `cmd/risk-monitor/demo.go`, `cmd/risk-monitor/main.go`, `internal/api/plan.go`, `internal/api/runner.go`, `internal/api/session.go`, `internal/api/session_test.go`, `internal/api/setup_test.go`, `internal/api/talk.go`, `internal/investigation/investigator.go`, `internal/investigation/report.go`, `internal/investigation/setup.go`, `web/src/Findings.jsx`, `web/src/Timeline.jsx`, `web/src/buildGraph.js`, `web/src/pages/Setup.jsx`, `web/src/style.css`

See every line with `git diff proactive-2 helpers-1`. The loop in `internal/harness` does not change.

## After

```sh
git checkout helpers-1
(cd web && npm install && npm run build)
go run ./cmd/risk-monitor   # open http://localhost:8080
```

In another terminal, with the same `DATABASE_URL`, add 20 accounts to the test data. You can do this once; restart the database to start again.

```sh
go run ./cmd/risk-monitor demo many
```

Open **Ask** and type:

> Check the accounts A-6001 to A-6020 for too many deposits and too many payments. Report every account. Split the work between 4 helpers, and let them write their own cases in the report.

To compare, ask again with another last sentence. Without one, the agent chooses by itself.

| Last sentence | What happens |
|---|---|
| Work alone, without helpers. | One agent does everything |
| Split the work between 4 helpers. They only answer, and you write the report. | Mode `answer` |
| Split the work between 4 helpers, and let them write their own cases in the report. | Mode `write` |

For a bigger job, restart the database and use `demo many 60`.

![Each helper has its own box under Steps](img/helpers-1-steps.png)

![One helper, with its task and its steps](img/helpers-1-helper.png)

![The report shows which helper wrote each case](img/helpers-1-report.png)

**It works if:** the Steps tab shows Helper 1 to Helper 4, and the report has 20 accounts. Eight are fraud: A-6001, 6003, 6006, 6008, 6011, 6013, 6016 and 6018.

## Three ways, compared

The same question, three runs for each way, with the real model:

| Job | | Time | All accounts right | Cost |
|---|---|---|---|---|
| **20 accounts** | Alone | 107 s | 3 of 3 | 1.4 cents |
|  | Helpers answer | 172 s | 2 of 3 | 2.3 cents |
|  | Helpers write | **86 s** | 3 of 3 | 2.0 cents |
| **40 accounts** | Alone | 151 s | 2 of 3 | 1.6 cents |
|  | Helpers answer | 167 s | 3 of 3 | 3.1 cents |
|  | Helpers write | **123 s** | 2 of 3 | 2.9 cents |
| **60 accounts** | Alone | 386 s | 3 of 3 | 2.6 cents |
|  | Helpers answer | 281 s | 2 of 3 | 4.2 cents |
|  | Helpers write | **167 s** | 2 of 3 | 4.8 cents |

Time is the middle one of the three runs. Helpers that write are the fastest, because nobody waits for one writer. For a small job, one agent is enough and cheaper.

The free tests check the limits without a model: `go test ./...`.

If you use `SANDBOX=1`, build the image again (`docker build -t risk-monitor-agent .`). Each helper then runs in its own container.

---

The screenshots come from a real run on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice.
