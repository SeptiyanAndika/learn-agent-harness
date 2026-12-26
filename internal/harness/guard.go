package harness

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Rule int

const (
	Deny Rule = iota // the zero value, so a tool you forget to list is blocked
	Ask
	Allow
)

type Policy map[string]Rule

// Check returns the Agent.Allow hook. approve decides "Ask" tools; pass nil
// when nobody is there to answer, and they are refused.
func (p Policy) Check(approve func(tool string, input json.RawMessage) bool) func(string, json.RawMessage) error {
	return func(tool string, input json.RawMessage) error {
		switch {
		case p[tool] == Allow:
			return nil
		case p[tool] == Ask && approve != nil && approve(tool, input):
			return nil
		}
		return fmt.Errorf("%s was not approved; do not retry, mention it in your report", tool)
	}
}

func AskInTerminal(tool string, input json.RawMessage) bool {
	fmt.Printf("\nAllow %s %s ? [y/N] ", tool, input)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.EqualFold(strings.TrimSpace(line), "y")
}

// TrimTo clears the oldest tool results once they pass maxBytes in total, down
// to half that size. Clearing in large steps keeps changes to the history rare.
// The latest results and anything marked Keep (the skill) stay.
func TrimTo(maxBytes int) func([]Message) {
	const note = "[cleared to save space; run the tool again if you need it]"
	return func(msgs []Message) {
		total := 0
		for _, m := range msgs {
			for _, r := range m.Results {
				total += len(r.Content)
			}
		}
		if total <= maxBytes {
			return
		}
		first := -1
		for i := 0; i < len(msgs)-1 && total > maxBytes/2; i++ {
			for j := range msgs[i].Results {
				r := &msgs[i].Results[j]
				if r.Keep || len(r.Content) <= len(note) {
					continue
				}
				total -= len(r.Content) - len(note)
				r.Content = note
				if first < 0 {
					first = i
				}
			}
		}
		if first >= 0 {
			dropReasoning(msgs[first:])
		}
	}
}

// dropReasoning removes the model's saved reasoning. Some models refuse
// reasoning that follows a message you have changed, so call this after a change.
func dropReasoning(msgs []Message) {
	for i := range msgs {
		msgs[i].Reasoning = nil
	}
}
