package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"risk-monitor/internal/alerts"
	"risk-monitor/internal/api"
	"risk-monitor/internal/events"
	"risk-monitor/internal/fake"
	"risk-monitor/internal/harness"
	"risk-monitor/internal/investigation"
	"risk-monitor/internal/llm"
	"risk-monitor/internal/notify"
	"risk-monitor/internal/sandbox"
	"risk-monitor/internal/schedule"
	"risk-monitor/internal/tools"
)

func newInvestigator(db *sql.DB) investigation.Investigator {
	return build(db, llm.New(), llm.Reviewer())
}

func build(db *sql.DB, model, reviewer harness.Model) investigation.Investigator {
	return investigation.Investigator{
		Model:    model,
		Reviewer: reviewer,
		DB:       tools.Postgres{DB: db},
		Rules:    tools.RuleTool(alerts.App{DB: db}),
		Notes:    tools.NotesTool(db),
		Memory:   &investigation.Memory{Path: "memory.json"},
		Skills:   "skills",
		Hold: func(account, reason string) error {
			log.Printf("HOLD REQUESTED %s: %s", account, reason) // call your own system here
			return nil
		},
		Log:     log.Printf,
		Sandbox: os.Getenv("SANDBOX") != "",
	}
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "inside" { // this copy runs in the container
		if err := sandbox.RunInside(os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	db := openDB()
	command, rest := "app", ""
	if len(os.Args) > 1 {
		command, rest = os.Args[1], strings.Join(os.Args[2:], " ")
	}
	switch command {
	case "app", "auto":
		app := alerts.App{DB: db}
		mux := api.Routes(app)
		var inv investigation.Investigator
		dir := "sessions"
		if command == "app" && rest == "gullible" { // the page with the free fake model; it keeps nothing
			tmp, err := os.MkdirTemp("", "gullible")
			if err != nil {
				log.Fatal(err)
			}
			inv, dir = build(db, fake.Gullible{}, fake.Gullible{}), filepath.Join(tmp, "sessions")
			inv.Memory = &investigation.Memory{Path: filepath.Join(tmp, "memory.json")}
		} else {
			inv = newInvestigator(db)
		}
		sessions, err := api.LoadSessions(dir) // earlier ones too, so you can continue them
		if err != nil {
			log.Fatal(err)
		}
		runner := &api.Runner{Investigator: inv, Sessions: sessions}
		runner.Routes(mux) // the agent sits next to the app
		if command == "auto" {
			// One place decides if a person gets a message, for the schedule and for events.
			teller := &notify.Teller{Path: "told.json", Send: func(f investigation.Finding) {
				log.Printf("NOTIFY %s %s: %s", f.Subject, f.Verdict, f.Reason) // send to Slack or email here
			}}
			s := &schedule.Scheduler{
				Runner: runner, LastChange: app.LastChange, Missed: app.Missed, MaxPerDay: 100,
				Notify: func(_ investigation.Scan, f investigation.Finding) { teller.Tell(f) },
			}
			every := time.Hour
			if v := os.Getenv("WAKE_EVERY"); v != "" { // such as 30m or 2h
				d, err := time.ParseDuration(v)
				if err != nil || d < time.Minute {
					log.Fatal("WAKE_EVERY must be at least 1m, such as 30m or 2h")
				}
				every = d
			}
			runner.AddWatch, runner.Watches, runner.StopWatch = s.AddWatch, s.Watches, s.StopWatch
			runner.WakeEvery, runner.MaxPerDay = every, s.MaxPerDay
			go s.Start(context.Background(), every)

			tellAll := func(report *investigation.Report, err error) {
				if err != nil {
					return // the runner already logged why
				}
				for _, f := range report.Findings {
					teller.Tell(f)
				}
			}
			w := &events.Waker{
				Busy: app.Busy, Wait: 10 * time.Minute, MaxPerDay: 50,
				Start: func(ctx context.Context, account string) {
					tellAll(runner.RunEvent(ctx, account))
				},
				Again: func(ctx context.Context, account, why string) {
					tellAll(runner.RunAgain(ctx, account, why))
				},
			}
			if v := os.Getenv("LOOK_AGAIN"); v != "" { // such as 2m, so you can see the second look in a demo
				d, err := time.ParseDuration(v)
				if err != nil || d <= 0 {
					log.Fatal("LOOK_AGAIN must be a time, such as 2m")
				}
				w.LookAfter = d
			}
			w.Listen(context.Background())
			runner.Later = func(account string, l investigation.Look) error {
				return w.Later(context.Background(), account, time.Duration(l.Minutes)*time.Minute, l.Why)
			}
			runner.RulesFor = func(from, to time.Time) harness.Tool {
				return tools.RuleTool(alerts.App{DB: db, From: from, To: to})
			}
			runner.EventLimits = &api.EventLimits{WaitMin: int(w.Wait / time.Minute), MaxPerDay: w.MaxPerDay}
			runner.Seen = w.Seen
		}
		log.Fatal(api.Serve(mux))
	case "ask": // a person's own instruction, once
		runner := &api.Runner{Investigator: newInvestigator(db), Sessions: &api.Sessions{}}
		runner.Investigator.Approve = harness.AskInTerminal
		if err := runner.RunAsk(context.Background(), rest); err != nil {
			os.Exit(1) // RunAsk already logged why
		}
		for _, sess := range runner.Sessions.All() {
			out := json.NewEncoder(os.Stdout)
			out.SetIndent("", "  ")
			out.Encode(sess.Verdicts)
		}
	case "scan":
		scan, err := investigation.FindScan(rest)
		if err != nil {
			log.Fatal(err)
		}
		inv := newInvestigator(db)
		inv.Approve = harness.AskInTerminal
		report, err := inv.Investigate(context.Background(), investigation.Case{Scan: scan, Tables: investigation.Tables, From: alerts.WindowFrom, To: alerts.WindowTo})
		if err != nil {
			log.Fatal(err)
		}
		out := json.NewEncoder(os.Stdout)
		out.SetIndent("", "  ")
		out.Encode(report)
	case "demo": // sends new payments, so an event can wake the agent
		if rest == "review" {
			if err := demoReview(context.Background(), newInvestigator(db)); err != nil {
				log.Fatal(err)
			}
			return
		}
		if kind, ok := strings.CutPrefix(rest, "attack"); ok {
			if err := demoAttack(context.Background(), db, strings.TrimSpace(kind)); err != nil {
				log.Fatal(err)
			}
			return
		}
		if err := demo(context.Background(), db, rest); err != nil {
			log.Fatal(err)
		}
	case "save-prices":
		log.Fatal(tools.SavePrices(context.Background(), db))
	default:
		log.Fatal("usage: go run ./cmd/risk-monitor [app gullible | auto | scan SCENARIO | ask INSTRUCTION | save-prices | demo [school | many | review | attack]]")
	}
}
