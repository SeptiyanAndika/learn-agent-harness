# Learn: build an AI agent harness

I learned how to build an AI agent harness, and I want to share it with you.
Build one from scratch in Go, then put it inside a real app: 7 lessons and
8 bonuses, one branch each. The example app is called `risk-monitor`.

The companion code for **[Embed an agent harness into your product](https://andika.me/learn/agent-harness)**.

`risk-monitor` is a small fraud detection and transaction monitoring app. It
watches prices, payments and accounts, and looks for four kinds of risk: price
gaps, rapid deposits, rapid payments and linked accounts.

It starts as a Go server and a React page with plain SQL rules. Then you build an
AI **agent harness** from scratch and put it inside. The agent wakes on a timer,
investigates each case with SQL, and reports a verdict with the reason. Your code
checks every number before you see it.

## You are here

You are on `guard-2`: **Guardrails 2: Add guardrails**. See what it adds, before and after, in [docs/guard-2.md](docs/guard-2.md).

## Branches — one per section

History is **cumulative**: each branch contains everything up to and including
that section, so `git checkout lesson-3` is the full project as it stands after
Lesson 3. `main` is the finished project (all lessons + all bonuses).

| Branch | Section | Before and after |
|---|---|---|
| `lesson-1` | The app you already have (no AI yet) | [guide](docs/lesson-1.md) |
| `lesson-2` | The loop and the tools | [guide](docs/lesson-2.md) |
| `lesson-3` | Skills: teach the harness a job | [guide](docs/lesson-3.md) |
| `lesson-4` | Control: permissions, memory, checks | [guide](docs/lesson-4.md) |
| `lesson-5` | Connect the harness to the outside | [guide](docs/lesson-5.md) |
| `lesson-6` | Embed it in the app | [guide](docs/lesson-6.md) |
| `lesson-7` | Let it run by itself | [guide](docs/lesson-7.md) |
| `bonus-1` | Give the agent a command line (sandboxed) | [guide](docs/bonus-1.md) |
| `bonus-2` | Lock up the whole agent | [guide](docs/bonus-2.md) |
| `bonus-3` | Watch the agent work (sessions) | [guide](docs/bonus-3.md) |
| `bonus-4` | Let a person ask | [guide](docs/bonus-4.md) |
| `bonus-5` | Continue the conversation | [guide](docs/bonus-5.md) |
| `bonus-6` | Give the agent a pen (graph) | [guide](docs/bonus-6.md) |
| `bonus-7` | Give it a dashboard | [guide](docs/bonus-7.md) |
| `bonus-8` | Agree on the plan first (plan mode) | [guide](docs/bonus-8.md) |

The next module, [Proactive agents](https://andika.me/learn/proactive-agents), continues from `bonus-8`:

| Branch | Section | Before and after |
|---|---|---|
| `proactive-1` | Wake the agent with events | [guide](docs/proactive-1.md) |
| `proactive-2` | Make it smarter (look again, learn from people) | [guide](docs/proactive-2.md) |

The Sub-agents module continues from `proactive-2`:

| Branch | Section | Before and after |
|---|---|---|
| `helpers-1` | Ask helpers | [guide](docs/helpers-1.md) |
| `helpers-2` | Ask a reviewer | [guide](docs/helpers-2.md) |

The Guardrails module continues from `helpers-2`:

| Branch | Section | Before and after |
|---|---|---|
| `guard-1` | Attack your own agent | [guide](docs/guard-1.md) |
| `guard-2` | Add guardrails | [guide](docs/guard-2.md) |

## Folders

```
cmd/risk-monitor/        starts the program: commands and database connection
internal/alerts/         the SQL rules, and the check for missed cases
internal/investigation/  the agent's jobs, its instructions and the checked report
internal/harness/        the loop, permissions and memory; knows nothing about this app
internal/llm/            the model client (OpenRouter)
internal/tools/          the tools the agent can use
internal/sandbox/        running commands, or the whole agent, in Docker
internal/schedule/       the hourly timer and the limits
internal/events/         wakes the agent when an account gets busy
internal/notify/         decides when a person gets a message
internal/api/            the web server and background runs
internal/fake/           a fake model and database for the tests
db/                      test database and data
skills/                  one text file per kind of fraud
web/                     the React page
docs/                    before/after guides with screenshots
Dockerfile               the image for the whole agent
```

Run every command from the top folder.

## Prerequisites

- Go 1.24+
- Node.js 22.12+ (PostgreSQL runs in Node via PGlite — no server to install)
- An [OpenRouter](https://openrouter.ai) API key, from Lesson 2 on
- Docker, only for Bonus 1 and 2

## Dependency note

The only Go dependency is `github.com/lib/pq`. Run `go mod tidy` once (needs
network) to fetch it and generate `go.sum` before building.

## Quick start

```sh
go mod tidy                       # fetch lib/pq, write go.sum

npm install @electric-sql/pglite @electric-sql/pglite-socket
node db/db.mjs                    # start PGlite with the test data; leave running

# in a second terminal:
(cd web && npm install && npm run build)
export DATABASE_URL="postgres://app@localhost:5432/postgres?sslmode=disable"

# the agent needs a key; from Lesson 6 on, the app does not start without one
export OPENROUTER_API_KEY="your key"
export MODEL="provider/model-name"      # any model that supports tools

go run ./cmd/risk-monitor         # open http://localhost:8080
```

You can keep the key and the model in a `.env` file, which git ignores, and load
it with `set -a; . ./.env; set +a`.

In the **Chat** tab of a session you can ask more, or ask for a graph. Sessions are saved
in `sessions/`, so you can continue them after a restart. The files contain the data the
agent read; git ignores them.

Talk to the agent from the terminal:

```sh
go run ./cmd/risk-monitor ask "Which 3 accounts had the most deposits on 2026-12-01?"
go run ./cmd/risk-monitor scan rapid-deposit        # or rapid-payment, linked-accounts, price-gap
go run ./cmd/risk-monitor scan sweep                # all skills in one run
go run ./cmd/risk-monitor save-prices               # stores an outside price every minute
go run ./cmd/risk-monitor auto                      # the app, plus a check every hour, and events
go run ./cmd/risk-monitor demo                      # sends new payments to the app; start auto first
go run ./cmd/risk-monitor demo school               # the same, with school fees
go run ./cmd/risk-monitor demo many                 # adds 20 accounts to the test data
go run ./cmd/risk-monitor demo review               # one right and one wrong finding, for the reviewer
go run ./cmd/risk-monitor demo attack               # payment notes that try to fool the agent
go run ./cmd/risk-monitor demo attack gullible      # the same, with a free fake model that believes them
```

Run the whole agent in a locked container. Build the image again whenever you change
the code or the branch: an old image contains the old agent.

```sh
docker build -t risk-monitor-agent .
SANDBOX=1 go run ./cmd/risk-monitor scan rapid-deposit
```

## Validate

```sh
go vet ./...
go test ./...
(cd web && npm test)       # the graph and the addresses
```

The tests use a scripted (fake) model, so they are free and deterministic. To
measure judgement quality, run each scenario several times with a real model and
count the correct verdicts (see Lesson 7, "Measure it").

> The test data is made up. Before pointing this at real data, mask names and
> card numbers — the rows are sent to the model.
