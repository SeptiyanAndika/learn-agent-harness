package investigation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"risk-monitor/internal/harness"
	"risk-monitor/internal/tools"
)

// Note is one box on the investigation graph. From says which box it came from,
// so the agent's plan becomes data that your code can check and your page can draw.
type Note struct {
	ID    string  `json:"id"`
	Kind  string  `json:"kind"` // "case", "idea" or "fact"
	From  string  `json:"from"`
	Text  string  `json:"text"`
	SQL   string  `json:"sql"`
	Value float64 `json:"value"`
}

const maxNotes = 200 // a graph of a full sweep has about 80

// comesFrom lists what each kind may follow. A case starts a branch.
var comesFrom = map[string][]string{
	"case": {""},
	"idea": {"case", "fact"},
	"fact": {"idea"},
}

// board holds the notes of one session.
type board map[string]Note

func (b board) add(ctx context.Context, db tools.DB, n Note) error {
	allowed, known := comesFrom[n.Kind]
	switch {
	case !known:
		return fmt.Errorf("unknown kind %q", n.Kind)
	case n.ID == "" || n.Text == "" || len(n.ID) > 60 || len(n.Text) > 200 || len(n.SQL) > 1500:
		return errors.New("a note needs a short id, a short text and SQL under 1500 characters")
	case b[n.ID].ID != "":
		return fmt.Errorf("id %q is already used", n.ID)
	case len(b) >= maxNotes:
		return errors.New("the graph is full; finish your report")
	case n.From != "" && b[n.From].ID == "":
		return fmt.Errorf("from %q is not on the graph; add it first", n.From)
	}
	fits := false
	for _, kind := range allowed {
		fits = fits || b[n.From].Kind == kind
	}
	if !fits {
		return fmt.Errorf("a %s cannot come from %q; see the tool description", n.Kind, n.From)
	}
	if n.Kind == "fact" { // the same check as the report: no number without proof
		if err := checkNumber(ctx, db, Evidence{Claim: n.Text, SQL: n.SQL, Value: n.Value}); err != nil {
			return err
		}
	}
	b[n.ID] = n
	return nil
}

// noteTool lets the agent draw its investigation. The board belongs to the
// session, so a later question adds to the same graph.
func noteTool(db tools.DB, b board) harness.Tool {
	return harness.Tool{
		Name: "note",
		Description: "Add one box to the investigation graph that people watch. " +
			"case: something to investigate; its id is the exact subject you will report, and from is empty. " +
			"idea: a question to test, from a case or from a fact that raised it. " +
			"fact: one number that answers an idea, from that idea, with the SQL that returns it. The number is checked. " +
			"Call it several times in one turn, a parent before its children.",
		Schema: harness.Object(map[string]any{
			"id":    harness.Text("a short unique id; for a case, the subject"),
			"kind":  map[string]any{"type": "string", "enum": []string{"case", "idea", "fact"}},
			"from":  harness.Text("the id of the box this came from; empty for a case"),
			"text":  harness.Text("at most 10 plain words; do not repeat the subject"),
			"sql":   harness.Text("for a fact: a SELECT that returns exactly one number; otherwise empty"),
			"value": map[string]any{"type": "number", "description": "for a fact: that number; otherwise 0"},
		}),
		Run: func(ctx context.Context, in json.RawMessage) (string, error) {
			var n Note
			if err := json.Unmarshal(in, &n); err != nil {
				return "", err
			}
			if err := b.add(ctx, db, n); err != nil {
				return "", fmt.Errorf("note not added: %w", err)
			}
			return "Added.", nil
		},
	}
}
