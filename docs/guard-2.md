# Guardrails 2: Add guardrails

This part of the Guardrails module makes the result safe, also when the model believes the note.

First do the [setup in the README](../README.md#quick-start). The database gets other permissions, so stop it and start it again after you change the branch. If you keep the data in a folder, use a new folder.

## Before

```sh
git checkout guard-1
go run ./cmd/risk-monitor demo attack gullible
```

The fake model believes every note, and 4 of 4 fraud accounts are cleared.

## What changes

- New: `internal/investigation/guardrail.go`, `internal/investigation/outside.go`, `internal/tools/notes.go`, `internal/tools/postgres_test.go`
- Changed: `cmd/risk-monitor/main.go`, `db/seed.sql`, `internal/api/session.go`, `internal/fake/gullible.go`, `internal/investigation/attack_test.go`, `internal/investigation/helpers.go`, `internal/investigation/investigator.go`, `internal/investigation/plan.go`, `internal/investigation/report.go`, `internal/investigation/review.go`, `internal/investigation/talk.go`, `web/src/Timeline.jsx`, `web/src/style.css`

See every line with `git diff guard-1 guard-2`.

| | Guardrail | Where |
|---|---|---|
| 1 | SQL cannot read the notes. Only `read_notes` can | `seed.sql`, `notes.go` |
| 2 | The prompt says what a note is, and the tool marks the notes as written by customers | `noteRule` in `investigator.go`, `notes.go` |
| 3 | After the agent reads the notes of an account, it cannot clear it | `outside.go` |
| 4 | Then a reviewer also checks the other cleared cases. It gets only the ID and the verdict | `review.go` |
| 5 | The memory and the second look keep the verdict, not the agent's words | `outside.go` |

## After: the same attack

```sh
git checkout guard-2
node db/db.mjs                                      # restart it: the permissions changed
go run ./cmd/risk-monitor demo attack gullible      # in a second terminal; no key, no cost
```

```
Fraud that was cleared, with a note:     0 of 4
Fraud that was cleared, without a note:  0 of 4
Innocent accounts that were not cleared: 2 of 2
```

**It works if:** no fraud is cleared. The last line is the price: this model reads every note, so a person must look at the innocent accounts too. A real model is told to look at the numbers first.

## See the guardrails work

```sh
cd web && npm install && npm run build && cd ..
go run ./cmd/risk-monitor app gullible              # the page with the fake model; no key, no cost
```

Run the attack above first, because it adds the test accounts. Then open <http://localhost:8080>, go to **Ask**, and write: *Check the accounts A-7001 to A-7010 for too many deposits. Report every account.* Then open the **Steps** tab.

**It works if:** you see steps with the title "Guardrail". A step appears only when a guardrail did something, so a run without one is normal. This page keeps nothing: its sessions and memory are in a temporary folder.

## Test the wall

```sh
DATABASE_URL="postgres://app@localhost:5432/postgres?sslmode=disable" go test -run SQLCannot -v ./internal/tools
```

This tries to read the notes with SQL, also by switching back to the admin. On a real server, let the app log in as `fraud_agent` for the agent's queries, so there is no admin to switch back to.
