package investigation

import (
	"testing"
)

func TestPastIsShort(t *testing.T) {
	m := &Memory{Path: t.TempDir() + "/m.json"}
	for range 8 {
		if err := m.Save(Report{Findings: []Finding{{Subject: "A-1001", Verdict: "cleared"}}}); err != nil {
			t.Fatal(err)
		}
	}
	if past, err := m.Past("A-1001"); err != nil || len(past) != 5 {
		t.Fatal(len(past), err)
	}
}
