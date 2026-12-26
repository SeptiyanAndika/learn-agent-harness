package investigation

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"risk-monitor/internal/fake"
)

func TestNotesFormAGraph(t *testing.T) {
	note := noteTool(fake.DB("14"), board{})
	steps := []struct{ in, want string }{ // want is part of the error; empty means it is added
		{`{"id":"i1","kind":"idea","from":"A-1001","text":"Did the money leave?"}`, "not on the graph"},
		{`{"id":"A-1001","kind":"case","from":"","text":"Many deposits"}`, ""},
		{`{"id":"A-1001","kind":"case","from":"","text":"Again"}`, "already used"},
		{`{"id":"f0","kind":"fact","from":"A-1001","text":"Deposits","sql":"SELECT 14","value":14}`, "cannot come from"},
		{`{"id":"i1","kind":"idea","from":"A-1001","text":"Is it a shop?"}`, ""},
		{`{"id":"i2","kind":"idea","from":"","text":"No parent"}`, "cannot come from"},
		{`{"id":"f1","kind":"fact","from":"i1","text":"Deposits","sql":"SELECT 14","value":99}`, "the database says 14"},
		{`{"id":"f1","kind":"fact","from":"i1","text":"Deposits","sql":"SELECT 14","value":14}`, ""},
		{`{"id":"i3","kind":"idea","from":"f1","text":"Who sent them?"}`, ""},
		{`{"id":"x","kind":"verdict","from":"f1","text":"Guilty"}`, "unknown kind"},
	}
	for _, s := range steps {
		_, err := note.Run(context.Background(), json.RawMessage(s.in))
		if s.want == "" && err != nil || s.want != "" && (err == nil || !strings.Contains(err.Error(), s.want)) {
			t.Errorf("%s: got %v, want %q", s.in, err, s.want)
		}
	}
}
