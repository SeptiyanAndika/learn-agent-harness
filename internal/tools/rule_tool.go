package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"risk-monitor/internal/alerts"
	"risk-monitor/internal/harness"
)

// RuleTool lets the agent run a SQL rule that you already trust. It chooses
// which one. Your app sets the time window.
func RuleTool(a alerts.App) harness.Tool {
	var names []string
	for _, r := range alerts.Rules {
		names = append(names, r.Scenario)
	}
	return harness.Tool{
		Name:        "run_rule",
		Description: "Run a saved SQL rule and get the cases it finds. Use it when the skill says so.",
		Schema:      harness.Object(map[string]any{"name": map[string]any{"type": "string", "enum": names}}),
		Run: func(ctx context.Context, in json.RawMessage) (string, error) {
			var args struct{ Name string }
			if err := json.Unmarshal(in, &args); err != nil {
				return "", err
			}
			for _, r := range alerts.Rules {
				if r.Scenario == args.Name {
					flags, err := a.Check(ctx, r)
					if err != nil {
						return "", err
					}
					b, err := json.Marshal(alerts.Alert{AlertRule: r, Flags: flags})
					return string(b), err
				}
			}
			return "", fmt.Errorf("no saved rule %q", args.Name)
		},
	}
}
