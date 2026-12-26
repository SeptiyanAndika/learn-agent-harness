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

This is `main`, the finished project.

## Where you can use it

Keep the harness and change the skills. It fits any business where someone has to look
through data, find something strange, and work out if it is real.

| Industry | What to detect | Skill to start from |
|---|---|---|
| Crypto exchange | Stale prices, fast deposit and withdrawal, linked accounts | All four |
| E-wallet and payments | Mule accounts, stolen cards being tested | [Rapid deposit](skills/rapid-deposit), [rapid payment](skills/rapid-payment) |
| Money transfer | Wrong exchange rates | [Price gap](skills/price-gap) |
| Online lending | One person with many identities | [Linked accounts](skills/linked-accounts) |
| Marketplace | Promo abuse, fake orders | [Linked accounts](skills/linked-accounts) |

## See it work

A real run on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214` and the
test data in `db/`. Click a line with ▶ to see its screenshot.

**1. Start the checks.** Click **Run each separately**. Four agents work at the same
time. All four finished in about a minute.

<details>
<summary>Show the dashboard</summary>

<img src="docs/img/run-dashboard.png" width="760" alt="The dashboard: four suspicious and four cleared cases, the four checks with their verdicts, and the latest sessions">

</details>

**2. See what each agent did.** Open a session and click **Steps**. You see the skill, every
SQL query and the memory checks. Here the agent also asked to hold A-1002. The app refused,
because that needs a person.

<details>
<summary>Show a session, step by step</summary>

<img src="docs/img/run-session.png" width="760" alt="All 24 steps of one session: the skill, two tables, the agent's own SQL queries, its memory, a refused hold on A-1002, and the accepted report">

</details>

**3. Read the verdicts.**

| Check | Suspicious | Cleared |
|---|---|---|
| Price gap | The price froze from 10:30 and jumped at 10:42 | The 10:10 jump: the outside market moved too |
| Rapid deposit | A-1001, money passing through a new account | A-2001, a busy shop |
| Rapid payment | A-1002, testing stolen cards | A-2002, a monthly payroll |
| Linked accounts | D-77, six accounts that act as one | D-88, probably a family |

**4. Check the numbers.** Open **Checked numbers** in a report to see the SQL behind each
one. The app ran every query again before it accepted the report.

<details>
<summary>Show the report with its SQL</summary>

<img src="docs/img/run-report.png" width="760" alt="A-1001 is suspicious: 14 equal deposits from 14 senders, then 6,700 out. Eight numbers are listed, each with its SQL query">

</details>

**5. Ask more.** Continue any session, also after a restart.

<details>
<summary>Show the conversation</summary>

<img src="docs/img/bonus-7-chat.png" width="760" alt="A person asks why A-2001 was cleared, asks for a graph, and asks to add one more question to it">

</details>

**6. See how it got there.** The agent draws the graph, and your code checks every number
in it.

<details>
<summary>Show the graph</summary>

<img src="docs/img/bonus-7-graph.png" width="760" alt="A graph from the check to the verdict on A-1001: four ideas, six facts, and the verdict suspicious">

</details>

**7. Agree on the plan first.** For a bigger question, turn on **Plan first** on the
**Ask** page. If your request is unclear, the agent asks you first. Then it shows its
steps, and it can't read any data until you approve.

<details>
<summary>Show the agent's questions</summary>

<img src="docs/img/bonus-8-questions.png" width="760" alt="The agent asks two questions before it plans. One option is picked, and the other answer is typed: only personal accounts">

</details>

<details>
<summary>Show the plan</summary>

<img src="docs/img/bonus-8-plan.png" width="760" alt="The plan waits for approval. Each step can be edited or removed, and a person added the last one">

</details>

Your wording and steps will differ, because a model does not answer the same way
twice. To run it yourself, follow the [quick start](#quick-start).

## The stack

| Part | We use | Why |
|---|---|---|
| Server and harness | [Go](https://go.dev) 1.24+, with its standard library | The loop, tools and permissions are plain Go, so you can read all of it. No agent framework |
| Database | [PGlite](https://pglite.dev) | PostgreSQL that runs inside Node.js, so there is no server to install |
| Database driver | [lib/pq](https://github.com/lib/pq) | The only Go package. The app connects to PGlite as if it were a normal PostgreSQL |
| Model | Any model with tool calling, through [OpenRouter](https://openrouter.ai) | Change the `MODEL` setting, not the code |
| Outside prices | [Coinbase](https://www.coinbase.com) and [Frankfurter](https://frankfurter.dev) APIs | A second source for crypto prices and exchange rates (Lesson 5) |
| Web page | [React](https://react.dev) 19 and [Vite](https://vite.dev) 8 | One small app, served by the Go server |
| Graph | [React Flow](https://reactflow.dev) | Draws the boxes and arrows (Bonus 6) |
| Icons | [Lucide](https://lucide.dev) | The menu and the graph (Bonus 7) |
| Sandbox | [Docker](https://www.docker.com), with Python, NumPy and pandas inside | Runs the agent's commands in a locked container (Bonus 1 and 2, optional) |
| Sessions and memory | JSON files | Continue after a restart, without more tables |
| Tests | `go test` and `node --test` | A fake model, so they are free |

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

The next module, [Proactive agents](https://andika.me/learn/proactive-agents), continues from `bonus-8`. Its code is only on these branches, not on `main`:

| Branch | Section | Before and after |
|---|---|---|
| `proactive-1` | Wake the agent with events | [guide](https://github.com/SeptiyanAndika/learn-agent-harness/blob/proactive-1/docs/proactive-1.md) |
| `proactive-2` | Make it smarter (look again, learn from people) | [guide](https://github.com/SeptiyanAndika/learn-agent-harness/blob/proactive-2/docs/proactive-2.md) |

After that, [Sub-agents](https://andika.me/learn/sub-agents) continues from `proactive-2`, also only on its own branches:

| Branch | Section | Before and after |
|---|---|---|
| `helpers-1` | Ask helpers (they answer, or write the report together) | [guide](https://github.com/SeptiyanAndika/learn-agent-harness/blob/helpers-1/docs/helpers-1.md) |
| `helpers-2` | Ask a reviewer | [guide](https://github.com/SeptiyanAndika/learn-agent-harness/blob/helpers-2/docs/helpers-2.md) |

Then [Guardrails: protect your agent from prompt injection](https://andika.me/learn/guardrails) continues from `helpers-2`, also only on its own branches:

| Branch | Section | Before and after |
|---|---|---|
| `guard-1` | Attack your own agent | [guide](https://github.com/SeptiyanAndika/learn-agent-harness/blob/guard-1/docs/guard-1.md) |
| `guard-2` | Add guardrails | [guide](https://github.com/SeptiyanAndika/learn-agent-harness/blob/guard-2/docs/guard-2.md) |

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

In the **Chat** tab of a session you can ask more, or ask for a graph. Sessions are saved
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

**"crypto_price is not reachable right now"?** Some internet providers block crypto sites
such as Coinbase and Binance, for example in Indonesia. Your code is fine. Try another
network or a VPN, if that is allowed where you are, or
[use another source](https://andika.me/learn/agent-harness/outside-price), such as Binance
or Indodax. The four checks still work, because the test data has its own outside prices.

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
