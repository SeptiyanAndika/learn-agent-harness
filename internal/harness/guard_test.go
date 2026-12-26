package harness

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTrim(t *testing.T) {
	big := strings.Repeat("x", 100)
	turn := Message{Role: "assistant", Calls: []ToolCall{{ID: "1"}}, Reasoning: json.RawMessage(`[1]`)}
	result := func(keep bool) Message {
		return Message{Role: "tool", Results: []ToolResult{{Content: big, Keep: keep}}}
	}
	m := []Message{turn, result(true), turn, result(false), turn, result(false)}

	TrimTo(500)(m) // under the limit: nothing may change
	if m[3].Results[0].Content != big || m[4].Reasoning == nil {
		t.Fatal("changed a short history")
	}
	TrimTo(200)(m)
	if m[1].Results[0].Content != big || m[3].Results[0].Content == big || m[5].Results[0].Content != big {
		t.Fatal("trimmed the wrong result")
	}
	if m[2].Reasoning == nil || m[4].Reasoning != nil || len(m[4].Calls) != 1 {
		t.Fatal("reasoning after the change must go, and nothing else")
	}
}
