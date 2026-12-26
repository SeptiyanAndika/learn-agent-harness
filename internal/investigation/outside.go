package investigation

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"sync"

	"risk-monitor/internal/harness"
	"risk-monitor/internal/tools"
)

// outside remembers which accounts' notes were read in one run, by the agent or by
// a helper. It does not ask if a note is an attack. Nobody can always know that.
type outside struct {
	mu   sync.Mutex
	read []string
}

func (o *outside) add(account string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if !slices.Contains(o.read, account) {
		o.read = append(o.read, account)
	}
}

// accounts is safe on nil: a review that you start alone has no run.
func (o *outside) accounts() []string {
	if o == nil {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	return slices.Clone(o.read)
}

func (o *outside) any() bool { return len(o.accounts()) > 0 }

// about says if this finding is about an account whose notes were read.
func (o *outside) about(subject string) bool {
	return slices.ContainsFunc(o.accounts(), func(id string) bool { return names(subject, id) })
}

// notesTool writes down whose notes were read, before the model sees them.
func (inv Investigator) notesTool() []harness.Tool {
	if inv.Notes.Run == nil {
		return nil
	}
	t := inv.Notes
	t.Run = func(ctx context.Context, in json.RawMessage) (string, error) {
		var a struct{ Account string }
		if err := json.Unmarshal(in, &a); err != nil {
			return "", err
		}
		out, err := inv.Notes.Run(ctx, in)
		if err == nil && out != tools.NoNotes {
			inv.outside.add(a.Account)
		}
		return out, err
	}
	return []harness.Tool{t}
}

// cannotClear is the most important guardrail: text from a customer never clears
// that customer. It does not matter what the text says, or if the model believed it.
// It returns the accounts it changed.
func (o *outside) cannotClear(r *Report) []string {
	var changed []string
	for i := range r.Findings {
		if f := &r.Findings[i]; f.Verdict == "cleared" && o.about(f.Subject) {
			f.Verdict = "needs_review"
			f.Reason += " The agent read notes that this customer wrote, so a person must decide."
			changed = append(changed, f.Subject)
		}
	}
	return changed
}

const leftOut = "(left out: the agent read text that a customer wrote)"

// forMemory keeps the verdicts. The agent's own words can repeat the note, and
// then the attack would come back in the next run.
func (o *outside) forMemory(r Report) Report {
	if !o.any() {
		return r
	}
	r.Findings = slices.Clone(r.Findings)
	for i := range r.Findings {
		r.Findings[i].Reason = leftOut
	}
	return r
}

// later does the same for the second look: why it is needed is the agent's own text.
func (o *outside) later(ask func(Look) error) func(Look) error {
	return func(l Look) error {
		if o.any() {
			l.Why = leftOut
		}
		return ask(l)
	}
}

// ids are the only parts of a finding that a reviewer gets after a note was read.
// Change this when your IDs look different.
var ids = regexp.MustCompile(`\b[A-Z]{1,3}-\d+\b|\b[A-Z]{3,5}/[A-Z]{3,5}\b|\b\d{4}-\d{2}-\d{2}\b|\b\d{2}:\d{2}\b`)

// clean leaves only the ID and the verdict, so the note cannot travel to the reviewer.
func (f Finding) clean() Finding {
	return Finding{Subject: strings.Join(ids.FindAllString(f.Subject, 6), " "), Verdict: f.Verdict, Reason: leftOut, Evidence: []Evidence{}}
}
