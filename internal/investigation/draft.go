package investigation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"risk-monitor/internal/harness"
	"risk-monitor/internal/tools"
)

// draft is the shared report of one run. Helpers write their own cases into it at
// the same time, like people in one document. The main agent reviews it.
type draft struct {
	mu       sync.Mutex
	findings []Finding
	cases    []string // every case the main agent said this job has
	warned   bool
}

// expect remembers the cases of the job, so none of them can get lost between the helpers.
func (d *draft) expect(cases []string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, c := range cases {
		if c = strings.TrimSpace(c); c != "" && !slices.Contains(d.cases, c) {
			d.cases = append(d.cases, c)
		}
	}
}

// names says if the subject is this case, or has its ID as a whole word: A-1 is not A-1001.
func names(subject, id string) bool {
	words := strings.FieldsFunc(subject, func(r rune) bool { return strings.ContainsRune(" ,;:/()", r) })
	return strings.EqualFold(subject, id) || slices.Contains(words, id)
}

// missing returns the cases that have no finding yet.
func (d *draft) missing(list []Finding) []string {
	var out []string
	for _, c := range d.cases {
		if !slices.ContainsFunc(list, func(f Finding) bool { return names(f.Subject, c) }) {
			out = append(out, c)
		}
	}
	return out
}

// complete checks that every case is in the report. The first time, the agent hears
// what is missing. After that, a person must look at the cases that nobody wrote.
func (d *draft) complete(list []Finding) ([]Finding, error) {
	if d == nil {
		return list, nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	lost := d.missing(list)
	if len(lost) > 0 && !d.warned {
		d.warned = true
		return nil, fmt.Errorf("these cases have no finding yet, so check them and submit only these: %s", strings.Join(lost, ", "))
	}
	for _, c := range lost {
		list = append(list, Finding{Subject: c, Verdict: "needs_review", Reason: "Nobody wrote a finding for this case, so a person must look at it.", Evidence: []Evidence{}})
	}
	return list, nil
}

// write adds the findings of one helper. The first helper that writes a case owns
// it, so two helpers can never overwrite each other.
func (d *draft) write(by string, list []Finding) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, f := range list {
		if i := d.find(f.Subject); i >= 0 && d.findings[i].By != by {
			return fmt.Errorf("%s already wrote %s, so leave it out", d.findings[i].By, f.Subject)
		}
	}
	for _, f := range list {
		f.By = by
		d.put(f)
	}
	return nil
}

// merge puts the main agent's findings over the draft and returns the whole report.
// A changed case stays changed when the report is sent back and submitted again.
func (d *draft) merge(list []Finding) []Finding {
	if d == nil {
		return list
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	var own []Finding
	for _, f := range list {
		if d.find(f.Subject) >= 0 {
			d.put(f)
		} else {
			own = append(own, f)
		}
	}
	all := append(slices.Clone(d.findings), own...)
	if len(d.findings) > 0 { // helpers finish in any order
		slices.SortStableFunc(all, func(a, b Finding) int { return strings.Compare(a.Subject, b.Subject) })
	}
	return all
}

// keep saves checked findings, so an agent can submit a long report in parts.
func (d *draft) keep(list []Finding) {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, f := range list {
		d.put(f)
	}
}

func (d *draft) find(subject string) int {
	return slices.IndexFunc(d.findings, func(f Finding) bool { return f.Subject == subject })
}

func (d *draft) put(f Finding) {
	if i := d.find(f.Subject); i >= 0 {
		d.findings[i] = f
	} else {
		d.findings = append(d.findings, f)
	}
}

// status tells the main agent how much of the work is in the report.
func (d *draft) status() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	lost := d.missing(d.findings)
	if len(lost) == 0 {
		return "Every case you listed is in the report."
	}
	return fmt.Sprintf("%d of your %d cases are NOT in the report yet: %s. Check them yourself, or give them to a helper.", len(lost), len(d.cases), strings.Join(lost, ", "))
}

// by lists what one helper wrote, short enough to review. The SQL stays out: your code checked it.
func (d *draft) by(name string) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out strings.Builder
	for _, f := range d.findings {
		if f.By != name {
			continue
		}
		fmt.Fprintf(&out, "- %s: %s. %s", f.Subject, f.Verdict, f.Reason)
		for _, e := range f.Evidence {
			fmt.Fprintf(&out, " [%s: %v]", e.Claim, e.Value)
		}
		out.WriteByte('\n')
	}
	return out.String()
}

// writeTool is the pen of one helper. Every number is checked before it is in the report.
func (d *draft) writeTool(db tools.DB, name string) harness.Tool {
	return harness.Tool{
		Name:        "write_findings",
		Description: "Write your cases into the shared report, one finding per case, including cleared ones. Every number is checked against the database.",
		Schema:      findingsSchema(),
		Run: func(ctx context.Context, in json.RawMessage) (string, error) {
			var r Report
			if err := json.Unmarshal(in, &r); err != nil {
				return "", err
			}
			if len(r.Findings) == 0 {
				return "", errors.New("write at least one finding")
			}
			if err := verify(ctx, db, r); err != nil {
				return "", fmt.Errorf("nothing was written, fix it and write again:\n%w", err)
			}
			if err := d.write(name, r.Findings); err != nil {
				return "", err
			}
			return "Written. If all your cases are in, stop here.", nil
		},
	}
}
