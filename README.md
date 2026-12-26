# Learn: build an AI agent harness

I learned how to build an AI agent harness, and I want to share it with you.
Build one from scratch in Go, then put it inside a real app: 7 lessons and
6 bonuses, one branch each. The example app is called `risk-monitor`.

The companion code for **[Embed an agent harness into your product](https://andika.me/learn/agent-harness)**.

`risk-monitor` is a small fraud detection and transaction monitoring app. It
watches prices, payments and accounts, and looks for four kinds of risk: price
gaps, rapid deposits, rapid payments and linked accounts.

It starts as a Go server and a React page with plain SQL rules. Then you build an
AI **agent harness** from scratch and put it inside. The agent wakes on a timer,
investigates each case with SQL, and reports a verdict with the reason. Your code
checks every number before you see it.

## You are here

This is `main`, the finished project.

## See it work

A real run of this code on 2026-12-26, from a fresh `git clone`, with the model
`deepseek/deepseek-v4.1-flash-1214` and the test data in `db/`.

**1. Start the checks.** Click **Run each separately**. Four agents work at the same
time, and you can follow each step.

<img src="docs/img/run-1-checking.png" width="640" alt="Four checks are running. The session list shows four agents, and the timeline shows one of them loading its skill and reading the tables">

**2. Read the verdicts.** All four checks finished in about a minute.

| Check | Suspicious | Cleared |
|---|---|---|
| Price gap | The price froze from 10:30 and jumped at 10:42 | The 10:10 jump: the outside market moved too |
| Rapid deposit | A-1001, money passing through a new account | A-2001, a busy shop |
| Rapid payment | A-1002, testing stolen cards | A-2002, a monthly payroll |
| Linked accounts | D-77, six accounts that act as one | D-88, probably a family |

<details>
<summary>Show the full result page</summary>

<img src="docs/img/run-2-verdicts.png" width="640" alt="The four checks with their verdicts. Red marks suspicious cases and green marks cleared ones, each with a reason">

</details>

**3. Check the numbers.** Open **Checked numbers** to see the SQL behind each one. The
app ran every query again before it accepted the report.

<img src="docs/img/run-3-numbers.png" width="560" alt="A-1001 is suspicious: 14 equal deposits from 14 senders, then 6,700 out. Seven numbers are listed, each with its SQL query">

**4. Ask your own question.** The agent answered this one in under 30 seconds.

<img src="docs/img/run-4-ask.png" width="640" alt="The Ask the agent box with the text: Look into account A-1002 and whether its payments this hour are card testing">

<details>
<summary>Show every step the agent took, and its answer</summary>

<img src="docs/img/run-5-session.png" width="560" alt="The session timeline from loading the skill to the verdict: A-1002 is suspicious, 27 of 30 payments were declined">

</details>

Your wording and steps will differ, because a model does not answer the same way
twice. To run it yourself, follow the [quick start](#quick-start).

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

Under each session on the page you can ask more, or ask for a graph. Sessions are saved
in `sessions/`, so you can continue them after a restart. The files contain the data the
agent read; git ignores them.

Talk to the agent from the terminal:

```sh
go run ./cmd/risk-monitor ask "Which 3 accounts had the most deposits on 2026-12-01?"
go run ./cmd/risk-monitor scan rapid-deposit        # or rapid-payment, linked-accounts, price-gap
go run ./cmd/risk-monitor scan sweep                # all skills in one run
go run ./cmd/risk-monitor save-prices               # stores an outside price every minute
go run ./cmd/risk-monitor auto                      # the app, plus a check every hour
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
(cd web && npm test)       # the graph
```

The tests use a scripted (fake) model, so they are free and deterministic. To
measure judgement quality, run each scenario several times with a real model and
count the correct verdicts (see Lesson 7, "Measure it").

> The test data is made up. Before pointing this at real data, mask names and
> card numbers — the rows are sent to the model.
