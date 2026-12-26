# Bonus 2: Lock up the whole agent

This part of the [tutorial](https://andika.me/learn/agent-harness/sandbox) moves the whole agent loop into the container. The app outside keeps the key, the database and the permissions.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

The agent runs inside your app. `docker ps` shows no agent container.

```sh
git checkout bonus-1
go run ./cmd/risk-monitor scan linked-accounts
```

![Before Bonus 2: Lock up the whole agent](img/bonus-2-before.png)

## What changes

- New: `Dockerfile`, `internal/sandbox/cli.go`, `internal/sandbox/pipe.go`
- Changed: `cmd/risk-monitor/main.go`, `internal/harness/harness.go`, `internal/investigation/investigator.go`, `internal/sandbox/sandbox.go`, `internal/sandbox/sandbox_test.go`, `skills/linked-accounts/SKILL.md`
- Removed: `sandbox/Dockerfile`

See every line with `git diff bonus-1 bonus-2`.

## After

With `SANDBOX=1`, `docker ps` shows the agent container while the scan runs.

```sh
git checkout bonus-2
docker build -t risk-monitor-agent .
SANDBOX=1 go run ./cmd/risk-monitor scan linked-accounts
docker ps   # in another terminal, while it runs
```

![After Bonus 2: Lock up the whole agent](img/bonus-2-after.png)

**It works if:** The verdicts are the same as before, and the container is gone when the run ends.

The free tests check the code without a model: `go test ./...`

---

The screenshots come from real runs on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice. Pictures of a terminal are its real output drawn as an image, with long parts cut where marked.
