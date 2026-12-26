package main

import (
	"log"

	"risk-monitor/internal/alerts"
	"risk-monitor/internal/api"
)

func main() {
	log.Fatal(api.Serve(api.Routes(alerts.App{DB: openDB()})))
}
