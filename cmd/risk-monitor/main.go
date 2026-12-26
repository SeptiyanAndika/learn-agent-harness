package main

import (
	"context"
	"fmt"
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

func main() {
	db := openDB()
	command, rest := "app", ""
	if len(os.Args) > 1 {
		command, rest = os.Args[1], strings.Join(os.Args[2:], " ")
	}
	switch command {
	case "app":
		log.Fatal(api.Serve(api.Routes(alerts.App{DB: db})))
	case "ask": // a free question, to try the loop
		agent := &harness.Agent{
			Model:    llm.New(),
			System:   "You are a data analyst. Inspect tables before you query them.",
			Tools:    tools.DBTools(tools.Postgres{DB: db}),
			MaxTurns: 10,
			Log:      log.Printf,
		}
		answer, err := agent.Run(context.Background(), "Tables: transactions, accounts. "+rest)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(answer)
	case "scan":
		scan, err := investigation.FindScan(rest)
		if err != nil {
			log.Fatal(err)
		}
		skill, err := tools.SkillTool("skills")
		if err != nil {
			log.Fatal(err)
		}
		agent := &harness.Agent{
			Model: llm.New(),
			System: "You are a fraud investigator. Load the matching skill, inspect the tables, " +
				"find cases with SQL, then investigate each one. Give a verdict and the numbers behind it.",
			Tools:    append(tools.DBTools(tools.Postgres{DB: db}), skill, tools.RuleTool(alerts.App{DB: db})),
			MaxTurns: 25,
			Log:      log.Printf,
		}
		answer, err := agent.Run(context.Background(), "Look for: "+scan.Title+"\nSkill: "+scan.Scenario+
			"\nTables: local_prices, market_prices, trades, transactions, accounts"+
			"\nWindow: 2026-12-01 10:00 to 11:00 UTC")
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(answer)
	default:
		log.Fatal("usage: go run ./cmd/risk-monitor [ask QUESTION | scan SCENARIO]")
	}
}
