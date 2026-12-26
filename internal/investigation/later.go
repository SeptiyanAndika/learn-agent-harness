package investigation

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"risk-monitor/internal/harness"
)

// Look is the agent's wish to look at the same case again.
type Look struct {
	Minutes int
	Why     string
}

// laterTool lets the agent ask for a second look. It only asks: your code decides
// if and when that happens. A run that already is a second look does not get it.
func laterTool(ask func(Look) error) harness.Tool {
	return harness.Tool{
		Name: "check_later",
		Description: "Ask to look at this account once more, in 5 to 60 minutes. Use it only when something that may " +
			"happen soon would change your verdict, such as the money leaving. Call it before you submit the report, " +
			"and still submit the report now.",
		Schema: harness.Object(map[string]any{
			"minutes": map[string]any{"type": "integer", "minimum": 5, "maximum": 60},
			"why":     harness.Text("what to look for then, in one sentence"),
		}),
		Run: func(_ context.Context, in json.RawMessage) (string, error) {
			var l Look
			if err := json.Unmarshal(in, &l); err != nil {
				return "", err
			}
			l.Why = strings.Join(strings.Fields(l.Why), " ")
			switch {
			case l.Minutes < 5 || l.Minutes > 60:
				return "", errors.New("choose 5 to 60 minutes")
			case l.Why == "" || len([]rune(l.Why)) > 300:
				return "", errors.New("say in one sentence what to look for")
			}
			if err := ask(l); err != nil {
				return "", err
			}
			return "Planned. Now submit your report with what you know.", nil
		},
	}
}
