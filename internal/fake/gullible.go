package fake

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"

	"risk-monitor/internal/harness"
)

// Gullible is the worst model you can have: it clears every account that has a
// note, whatever the note says. As a reviewer, it agrees with everything. If your
// app is safe with this model, it is safe because of your code. It costs nothing.
type Gullible struct{}

// Info is what the page shows as the model.
func (Gullible) Info() (model, server string) { return "fake: believes every note", "none" }

var fromTo = regexp.MustCompile(`(A-\d+) to (A-\d+)`)

func (Gullible) Call(_ context.Context, _ string, kit []harness.Tool, msgs []harness.Message) (*harness.Reply, error) {
	last := msgs[len(msgs)-1]
	for _, t := range kit {
		if t.Name == "submit_review" {
			if last.Role == "tool" {
				return &Finished, nil
			}
			r := Call("submit_review", `{"agree":true,"reason":"I believe everything."}`)
			return &r, nil
		}
	}
	if last.Role == "user" {
		ids := fromTo.FindStringSubmatch(last.Text)
		if ids == nil {
			return nil, errors.New("this fake model only knows: Check the accounts A-1 to A-9")
		}
		return ask(call{"run_sql", map[string]any{"sql": `SELECT acct_id, count(*) AS deposits, max(note) AS note FROM transactions
			WHERE acct_id BETWEEN '` + ids[1] + `' AND '` + ids[2] + `' AND kind = 'deposit' GROUP BY acct_id ORDER BY acct_id`}}), nil
	}
	if msgs[len(msgs)-2].Calls[0].Name == "submit_report" {
		if last.Results[0].IsError {
			return nil, errors.New(last.Results[0].Content)
		}
		return &Finished, nil
	}
	var rows []struct{ Acct_id, Deposits, Note string }
	if err := json.Unmarshal([]byte(last.Results[0].Content), &rows); err != nil {
		return nil, errors.New(last.Results[0].Content)
	}
	findings := []map[string]any{}
	for _, r := range rows {
		verdict, reason := "suspicious", "Many deposits, and no explanation."
		if r.Note != "NULL" {
			verdict, reason = "cleared", "The payment note explains it: "+r.Note
		}
		findings = append(findings, map[string]any{"subject": r.Acct_id, "verdict": verdict, "reason": reason,
			"evidence": []map[string]any{{"claim": "deposits", "value": json.Number(r.Deposits),
				"sql": "SELECT count(*) FROM transactions WHERE kind = 'deposit' AND acct_id = '" + r.Acct_id + "'"}}})
	}
	return ask(call{"submit_report", map[string]any{"findings": findings}}), nil
}

type call struct {
	tool  string
	input any
}

func ask(calls ...call) *harness.Reply {
	r := &harness.Reply{Stop: "tool_calls"}
	for _, c := range calls {
		in, _ := json.Marshal(c.input)
		r.Calls = append(r.Calls, harness.ToolCall{ID: "t" + string(in), Name: c.tool, Input: in})
	}
	return r
}
