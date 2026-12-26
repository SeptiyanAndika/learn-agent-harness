# Lesson 3: Skills

This part of the [tutorial](https://andika.me/learn/agent-harness/fraud-skills) adds the `skills/` folder, one text file per kind of fraud, and the `scan` command.

First do the [setup in the README](../README.md#quick-start): the database must be running and your key loaded.

## Before

There is no `scan` command.

```sh
git checkout lesson-2
go run ./cmd/risk-monitor scan rapid-deposit
```

![Before Lesson 3: Skills](img/lesson-3-before.png)

## What changes

- New: `internal/investigation/scans.go`, `internal/tools/rule_tool.go`, `internal/tools/skills.go`, `skills/linked-accounts/SKILL.md`, `skills/price-gap/SKILL.md`, `skills/rapid-deposit/SKILL.md`, `skills/rapid-payment/SKILL.md`
- Changed: `cmd/risk-monitor/main.go`

See every line with `git diff lesson-2 lesson-3`.

## After

The agent loads the `rapid-deposit` skill first and then follows it.

```sh
git checkout lesson-3
go run ./cmd/risk-monitor scan rapid-deposit
```

![After Lesson 3: Skills](img/lesson-3-after.png)

**It works if:** A-1001 is suspicious. A-2001, a shop, is cleared.

---

The screenshots come from real runs on 2026-12-26, with the model `deepseek/deepseek-v4.1-flash-1214`. Your wording and steps will differ, because a model does not answer the same way twice. Pictures of a terminal are its real output drawn as an image, with long parts cut where marked.
