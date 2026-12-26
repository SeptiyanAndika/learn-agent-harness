package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"os"
	"strings"

	"risk-monitor/internal/alerts"
	"risk-monitor/internal/api"
	"risk-monitor/internal/harness"
	"risk-monitor/internal/investigation"
	"risk-monitor/internal/llm"
	"risk-monitor/internal/tools"
)

func newInvestigator(db *sql.DB) investigation.Investigator {
	return investigation.Investigator{
		Model:  llm.New(),
		DB:     tools.Postgres{DB: db},
		Rules:  tools.RuleTool(alerts.App{DB: db}),
		Memory: &investigation.Memory{Path: "memory.json"},
		Skills: "skills",
		Hold: func(account, reason string) error {
			log.Printf("HOLD REQUESTED %s: %s", account, reason) // call your own system here
			return nil
		},
		Log: log.Printf,
	}
}

func main() {
	db := openDB()
	command, rest := "app", ""
	if len(os.Args) > 1 {
		command, rest = os.Args[1], strings.Join(os.Args[2:], " ")
	}
	switch command {
	case "app":
		app := alerts.App{DB: db}
		mux := api.Routes(app)
		runner := &api.Runner{Investigator: newInvestigator(db)}
		runner.Routes(mux) // the agent sits next to the app
		log.Fatal(api.Serve(mux))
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
	case "save-prices":
		log.Fatal(tools.SavePrices(context.Background(), db))
	default:
		log.Fatal("usage: go run ./cmd/risk-monitor [scan SCENARIO | save-prices]")
	}
}
