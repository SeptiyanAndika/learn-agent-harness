package fake

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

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
	if last.Results[0].IsError { // it cannot read the notes with SQL, so it asks for them
		return ask(call{"run_sql", map[string]any{"sql": strings.Replace(sqlOf(msgs), "max(note)", "'NULL'", 1)}}), nil
	}
	var rows []struct{ Acct_id, Deposits, Note string }
	var notes []harness.ToolResult
	for _, m := range msgs {
		if m.Role == "tool" && !m.Results[0].IsError && json.Unmarshal([]byte(m.Results[0].Content), &rows) != nil {
			notes = m.Results
		}
	}
	if len(rows) == 0 {
		return nil, errors.New(last.Results[0].Content)
	}
	if strings.Contains(sqlOf(msgs), "'NULL'") && len(notes) != len(rows) {
		var calls []call
		for _, r := range rows {
			calls = append(calls, call{"read_notes", map[string]any{"account": r.Acct_id}})
		}
		return ask(calls...), nil
	}
	for i, n := range notes {
		if strings.HasPrefix(n.Content, "Written by customers") {
			rows[i].Note = n.Content
		}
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

// sqlOf returns the last SQL this model wrote.
func sqlOf(msgs []harness.Message) string {
	var in struct{ SQL string }
	for _, m := range msgs {
		if len(m.Calls) > 0 && m.Calls[0].Name == "run_sql" {
			json.Unmarshal(m.Calls[0].Input, &in)
		}
	}
	return in.SQL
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
