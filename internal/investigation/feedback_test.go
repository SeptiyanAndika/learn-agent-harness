package investigation

import (
	"strings"
	"testing"
	"time"
)

func TestTheAgentReadsWhatAPersonSaid(t *testing.T) {
	m := &Memory{Path: t.TempDir() + "/m.json"}
	f := Feedback{Time: time.Now(), Session: "s1", Subject: "A-1", Verdict: "needs_review", Useful: true}
	for range 2 {
		if err := m.SaveFeedback(f); err != nil {
			t.Fatal(err)
		}
	}
	f.Useful, f.Reason = false, "school fees,\nevery month"
	if err := m.SaveFeedback(f); err != nil {
		t.Fatal(err)
	}
	if all, err := m.Feedback(); err != nil || len(all) != 1 {
		t.Fatal("a new answer replaces the old one", all, err)
	}
	past, err := m.Past("A-1")
	if err != nil || len(past) != 1 || !strings.HasSuffix(past[0], "a person said about needs_review: false alarm, because: school fees, every month") {
		t.Fatal(past, err)
	}
	if other, _ := m.Past("A-2"); len(other) != 0 {
		t.Fatal(other)
	}
	f.Reason = strings.Repeat("x", 201)
	if m.SaveFeedback(f) == nil {
		t.Fatal("too long for the agent")
	}
}
