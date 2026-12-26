package fake

import (
	"context"
	"encoding/json"

	"risk-monitor/internal/harness"
)

// Script plays back fixed replies, so tests need no API key and cost nothing.
type Script struct {
	Replies []harness.Reply
	Seen    [][]harness.Message
}

func (s *Script) Call(_ context.Context, _ string, _ []harness.Tool, m []harness.Message) (*harness.Reply, error) {
	s.Seen = append(s.Seen, append([]harness.Message{}, m...))
	r := s.Replies[0]
	s.Replies = s.Replies[1:]
	return &r, nil
}

// Call is a reply that asks for one tool.
func Call(tool, input string) harness.Reply {
	return harness.Reply{Stop: "tool_calls", Calls: []harness.ToolCall{{ID: "t1", Name: tool, Input: json.RawMessage(input)}}}
}

// Finished is a reply that ends the run.
var Finished = harness.Reply{Stop: "stop", Text: "done"}

// DB answers every query with one number.
type DB string

func (f DB) Query(context.Context, string, int) ([]map[string]string, bool, error) {
	return []map[string]string{{"count": string(f)}}, false, nil
}

// ReportWith submits one finding that claims the given number.
func ReportWith(value string) harness.Reply {
	return Call("submit_report", `{"findings":[{"subject":"A-1001","verdict":"suspicious","reason":"r",
		"evidence":[{"claim":"deposits","sql":"SELECT 14","value":`+value+`}]}]}`)
}
