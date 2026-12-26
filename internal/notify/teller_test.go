package notify

import (
	"os"
	"strings"
	"testing"

	"risk-monitor/internal/investigation"
)

func TestAPersonHearsOnlyWhatIsNew(t *testing.T) {
	path, sent := t.TempDir()+"/told.json", 0
	open := func() *Teller {
		return &Teller{Path: path, Send: func(f investigation.Finding) {
			sent++
			if raw, _ := os.ReadFile(path); !strings.Contains(string(raw), f.Subject+"|"+f.Verdict) {
				t.Error("sent before it was saved")
			}
		}}
	}
	tell := func(n *Teller, verdict string, want bool) {
		t.Helper()
		if got := n.Tell(investigation.Finding{Subject: "A-1", Verdict: verdict}); got != want {
			t.Errorf("%s: told %v, want %v", verdict, got, want)
		}
	}
	n := open()
	tell(n, "cleared", false)
	tell(n, "needs_review", true)
	tell(n, "needs_review", false)
	n = open() // the app restarts
	tell(n, "needs_review", false)
	tell(n, "suspicious", true) // the same case, but a new result
	if sent != 2 {
		t.Fatal(sent)
	}
	os.WriteFile(path, []byte("broken"), 0o600)
	tell(n, "suspicious", true) // a broken file must not hide a case
}
