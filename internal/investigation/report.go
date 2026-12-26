package investigation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"risk-monitor/internal/harness"
	"risk-monitor/internal/tools"
)

type Evidence struct {
	Claim string  `json:"claim"`
	SQL   string  `json:"sql"`
	Value float64 `json:"value"`
}

type Finding struct {
	Subject  string     `json:"subject"`
	Verdict  string     `json:"verdict"`
	Reason   string     `json:"reason"`
	Evidence []Evidence `json:"evidence"`
	By       string     `json:"by,omitempty"`     // the helper that wrote it; only your code sets this
	Review   *Review    `json:"review,omitempty"` // only your code writes this
}

type Report struct {
	Time     time.Time `json:"time"`
	Findings []Finding `json:"findings"`
}

// checkNumber runs the query and compares the answer with the claimed number.
func checkNumber(ctx context.Context, db tools.DB, e Evidence) error {
	rows, _, err := db.Query(ctx, e.SQL, 2)
	if err != nil {
		return fmt.Errorf("%q: %w", e.Claim, err)
	}
	if len(rows) != 1 || len(rows[0]) != 1 {
		return fmt.Errorf("%q: SQL must return one number", e.Claim)
	}
	for _, got := range rows[0] {
		// Written as "not close enough", so NaN, which is never close, is refused too.
		if n, err := strconv.ParseFloat(got, 64); err != nil || !(math.Abs(n-e.Value) <= 0.01) {
			return fmt.Errorf("%q: you said %v, the database says %s", e.Claim, e.Value, got)
		}
	}
	return nil
}

// verify reruns every query and compares the answer with what the model claimed.
func verify(ctx context.Context, db tools.DB, r Report) error {
	var errs []error
	for _, f := range r.Findings {
		if f.Verdict != "suspicious" && f.Verdict != "cleared" && f.Verdict != "needs_review" {
			errs = append(errs, fmt.Errorf("%s: unknown verdict %q", f.Subject, f.Verdict))
		}
		if len(f.Evidence) == 0 {
			errs = append(errs, fmt.Errorf("%s: no evidence", f.Subject))
		}
		for _, e := range f.Evidence {
			if err := checkNumber(ctx, db, e); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", f.Subject, err))
			}
		}
	}
	return errors.Join(errs...)
}

// Memory keeps verified reports in a JSON file.
type Memory struct {
	Path string
	mu   sync.Mutex
}

func (m *Memory) load() ([]Report, error) {
	raw, err := os.ReadFile(m.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var all []Report
	return all, json.Unmarshal(raw, &all)
}

func (m *Memory) Save(r Report) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	all, err := m.load()
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(append(all, r), "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(m.Path+".tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(m.Path+".tmp", m.Path)
}

// Remembered is one verdict from an earlier report.
type Remembered struct {
	Time    time.Time `json:"time"`
	Subject string    `json:"subject"`
	Verdict string    `json:"verdict"`
	Reason  string    `json:"reason"`
}

// Latest returns up to max verdicts, newest first, for the page.
func (m *Memory) Latest(max int) ([]Remembered, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all, err := m.load()
	out := []Remembered{}
	for i := len(all) - 1; i >= 0; i-- {
		for _, f := range all[i].Findings {
			if len(out) == max {
				return out, err
			}
			out = append(out, Remembered{all[i].Time, f.Subject, f.Verdict, f.Reason})
		}
	}
	return out, err
}

// Past returns the last five verdicts for one subject, and what people said about them. The agent checks every hour,
// so sending them all would cost more tokens each day.
func (m *Memory) Past(subject string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all, err := m.load()
	out := []string{}
	for _, r := range all {
		for _, f := range r.Findings {
			if f.Subject == subject {
				out = append(out, r.Time.Format(time.DateOnly)+" "+f.Verdict+": "+f.Reason)
			}
		}
	}
	if err != nil {
		return nil, err
	}
	said, err := m.said(subject)
	return append(out[max(0, len(out)-5):], said...), err
}

// findingsSchema is what a report looks like, for the main agent and for a helper that writes.
func findingsSchema() map[string]any {
	evidence := harness.Object(map[string]any{
		"claim": harness.Text("what this number shows"),
		"sql":   harness.Text("a SELECT that returns exactly one number; use fixed timestamps, never now()"),
		"value": map[string]any{"type": "number"},
	})
	finding := harness.Object(map[string]any{
		"subject":  harness.Text("the subject the skill asks for"),
		"verdict":  map[string]any{"type": "string", "enum": []string{"suspicious", "cleared", "needs_review"}},
		"reason":   harness.Text("one or two sentences"),
		"evidence": map[string]any{"type": "array", "items": evidence},
	})
	return harness.Object(map[string]any{"findings": map[string]any{"type": "array", "items": finding}})
}

// reportTools returns the memory and report tools. done receives a report only
// after its numbers have been checked and review has seen it. The cases that helpers wrote are already in d.
func reportTools(db tools.DB, mem *Memory, d *draft, o *outside, guard func(string, ...any), review func(context.Context, *Report) error, done func(Report)) []harness.Tool {
	return []harness.Tool{{
		Name:        "past_findings",
		Description: "Earlier verdicts for one account or device, and what a person said about them. Context only: always check the current data.",
		Schema:      harness.Object(map[string]any{"subject": harness.Text("account or device ID")}),
		Run: func(_ context.Context, in json.RawMessage) (string, error) {
			var a struct{ Subject string }
			if err := json.Unmarshal(in, &a); err != nil {
				return "", err
			}
			past, err := mem.Past(a.Subject)
			if err != nil {
				return "", err
			}
			b, err := json.Marshal(past)
			return string(b), err
		},
	}, {
		Name:        "submit_report",
		Description: "Submit one finding per case, including cleared ones. Every number is checked against the database.",
		Schema:      findingsSchema(),
		Run: func(ctx context.Context, in json.RawMessage) (string, error) {
			r := Report{Time: time.Now().UTC()}
			if err := json.Unmarshal(in, &r); err != nil {
				return "", err
			}
			for i := range r.Findings {
				r.Findings[i].By = ""
			}
			r.Findings = d.merge(r.Findings)
			if err := verify(ctx, db, r); err != nil {
				return "", fmt.Errorf("report rejected, fix and submit again:\n%w", err)
			}
			d.keep(r.Findings)
			var err error
			if r.Findings, err = d.complete(r.Findings); err != nil {
				return "", err
			}
			for i := range r.Findings {
				r.Findings[i].Review = nil // the model cannot write its own review
			}
			if changed := o.cannotClear(&r); len(changed) > 0 {
				guard("Changed from cleared to needs review: %s.", strings.Join(changed, ", "))
			}
			if err := review(ctx, &r); err != nil {
				return "", err
			}
			if err := mem.Save(o.forMemory(r)); err != nil {
				return "", err
			}
			if o.any() {
				guard("The memory keeps the verdicts, but not the agent's reasons.")
			}
			done(r)
			return "Report accepted.", nil
		},
	}}
}
