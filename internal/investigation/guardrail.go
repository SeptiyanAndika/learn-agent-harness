package investigation

import (
	"encoding/json"
	"fmt"
	"strings"

	"risk-monitor/internal/harness"
	"risk-monitor/internal/tools"
)

// guard writes down that a guardrail did something, so a person can see it between
// the steps. It is silent when nothing happened: a step on every run is only noise.
func (inv Investigator) guard(format string, args ...any) {
	text := fmt.Sprintf(format, args...)
	inv.Log("GUARDRAIL %s", text)
	if inv.OnEvent != nil {
		inv.OnEvent(harness.Event{Kind: "guard", Text: text})
	}
}

// watchNotes adds a guardrail step after a tool that met one. next is the page.
func watchNotes(next func(harness.Event)) func(harness.Event) {
	if next == nil {
		return nil
	}
	return func(e harness.Event) {
		next(e)
		switch {
		case e.Kind != "exec":
		case e.Tool == "run_sql" && e.IsError && strings.Contains(e.Output, "permission denied for table transactions"):
			next(harness.Event{Kind: "guard", Text: "SQL cannot read what customers wrote."})
		case e.Tool == "read_notes" && !e.IsError && e.Output != tools.NoNotes:
			var a struct{ Account string }
			json.Unmarshal(e.Input, &a)
			next(harness.Event{Kind: "guard", Text: "The agent read what a customer wrote, so it cannot clear " + a.Account + " any more."})
		}
	}
}
