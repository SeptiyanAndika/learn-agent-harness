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
	default:
		log.Fatal("usage: go run ./cmd/risk-monitor [ask QUESTION]")
	}
}
