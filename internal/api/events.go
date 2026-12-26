package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"time"

	"risk-monitor/internal/investigation"
)

// EventLimits is what the Schedule page shows about events.
type EventLimits struct {
	WaitMin   int `json:"waitMin"`
	MaxPerDay int `json:"maxPerDay"`
}

// The account ends up in the agent's task, so accept nothing but a plain ID.
var accountID = regexp.MustCompile(`^[A-Za-z0-9-]{1,32}$`)

// event is the door for your other systems: "this account has a new payment". It
// answers at once. fromApp is not a login, so add a real one before production.
func (r *Runner) event(w http.ResponseWriter, req *http.Request) {
	var body struct{ Account string }
	if err := json.NewDecoder(io.LimitReader(req.Body, 1024)).Decode(&body); err != nil || !accountID.MatchString(body.Account) {
		http.Error(w, "send an account, such as {\"account\":\"A-1001\"}", http.StatusBadRequest)
		return
	}
	switch {
	case r.Seen == nil:
		http.Error(w, "start the server with \"auto\" to use events", http.StatusServiceUnavailable)
	case !r.Seen(body.Account): // the line is full: say so, and let the schedule find it
		http.Error(w, "too many events", http.StatusTooManyRequests)
	default:
		writeJSON(w, http.StatusAccepted, map[string]string{"status": "seen"})
	}
}

// RunEvent starts the same agent for one busy account. It looks at the last hour,
// not at the hour of the test data, or it would miss the payments that woke it.
func (r *Runner) RunEvent(ctx context.Context, account string) (*investigation.Report, error) {
	c := investigation.Case{Event: account, Scan: investigation.Scan{Scenario: "event", Title: "Event: " + account + " is busier than normal"}}
	if r.Later != nil {
		c.Later = func(l investigation.Look) error { return r.Later(account, l) }
	}
	return r.runEvent(ctx, c)
}

// RunAgain is the second look. It has no check_later, so an unsure agent cannot
// wake itself all day.
func (r *Runner) RunAgain(ctx context.Context, account, why string) (*investigation.Report, error) {
	return r.runEvent(ctx, investigation.Case{Event: account, Again: why, Scan: investigation.Scan{Scenario: "event", Title: "Second look: " + account}})
}

func (r *Runner) runEvent(ctx context.Context, c investigation.Case) (*investigation.Report, error) {
	c.To = time.Now().UTC().Truncate(time.Second).Add(time.Second)
	c.From, c.Tables = c.To.Add(-time.Hour), investigation.Tables
	past, err := r.Investigator.Memory.Past(c.Event)
	if err != nil {
		r.Investigator.Log("memory: %v", err) // the agent can work without it
	}
	c.Past = past
	inv := r.Investigator
	if r.RulesFor != nil {
		inv.Rules = r.RulesFor(c.From, c.To) // the saved rules must look at the same hour
	}
	return r.once(ctx, inv, c)
}
