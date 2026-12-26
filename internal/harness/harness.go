package harness

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"
)

// Message is one step of the conversation, in your own format. Only model.go
// knows how a provider wants it written.
type Message struct {
	Role      string          // "user", "assistant" or "tool"
	Text      string          // the goal, or what the model wrote
	Calls     []ToolCall      // tools the model asked for
	Results   []ToolResult    // what those tools returned
	Reasoning json.RawMessage `json:",omitempty"` // the model's reasoning, sent back unchanged
}

type ToolCall struct {
	ID, Name string
	Input    json.RawMessage
}

type ToolResult struct {
	ID      string
	Content string
	IsError bool
	Keep    bool // never trimmed from the context (Lesson 4)
}

type Tool struct {
	Name        string
	Description string
	Schema      map[string]any
	Keep        bool
	Run         func(context.Context, json.RawMessage) (string, error) `json:"-"`
}

// Reply is what a model returns. Stop is "stop" for a finished answer and
// "tool_calls" when it wants tools. Anything else means it was cut off.
type Reply struct {
	Stop      string
	Text      string
	Calls     []ToolCall
	Reasoning json.RawMessage `json:",omitempty"`
}

// Event is one thing the agent did, reported as it happens. A nil OnEvent
// turns it off, so the harness stays the same when nobody is watching.
type Event struct {
	Kind    string          // "think" or "exec"
	Text    string          // for think: what the model wrote
	Tool    string          // for exec
	Input   json.RawMessage // for exec
	Output  string
	IsError bool
	Millis  int64
}

// Model is any language model. To change provider, write a type with this method.
type Model interface {
	Call(ctx context.Context, system string, tools []Tool, msgs []Message) (*Reply, error)
}

type Agent struct {
	Model    Model
	System   string
	Tools    []Tool
	MaxTurns int
	Allow    func(tool string, input json.RawMessage) error // Lesson 4
	Trim     func(msgs []Message)                           // Lesson 4
	Compact  func(context.Context, []Message) []Message     // Bonus
	Log      func(format string, args ...any)
	OnEvent  func(Event) // Bonus: watch the agent work
	History  []Message   // Bonus: the conversation so far; Run continues it
}

// copyOf also copies the tool results, because Trim clears old ones in place.
func copyOf(history []Message) []Message {
	msgs := slices.Clone(history)
	for i := range msgs {
		msgs[i].Results = slices.Clone(msgs[i].Results)
	}
	return msgs
}

// Run is the whole harness: ask, act, observe, repeat.
func (a *Agent) Run(ctx context.Context, goal string) (string, error) {
	// Work on a copy, so a run that fails leaves the history as it was.
	msgs := append(copyOf(a.History), Message{Role: "user", Text: goal})
	for turn := 0; turn < a.MaxTurns; turn++ {
		if a.Compact != nil { // before Trim, so the summary sees the full results
			msgs = a.Compact(ctx, msgs)
		}
		if a.Trim != nil {
			a.Trim(msgs)
		}
		reply, err := a.Model.Call(ctx, a.System, a.Tools, msgs)
		if err != nil {
			return "", err
		}
		msgs = append(msgs, Message{Role: "assistant", Text: reply.Text, Calls: reply.Calls, Reasoning: reply.Reasoning})
		if a.OnEvent != nil && reply.Text != "" {
			a.OnEvent(Event{Kind: "think", Text: reply.Text})
		}

		switch reply.Stop {
		case "stop":
			a.History = msgs
			return reply.Text, nil
		case "tool_calls":
			var results []ToolResult
			for _, call := range reply.Calls {
				results = append(results, a.Act(ctx, call))
			}
			msgs = append(msgs, Message{Role: "tool", Results: results})
		default: // cut off, filtered and so on: never treat these as an answer
			return "", fmt.Errorf("model stopped early: %s", reply.Stop)
		}
	}
	return "", fmt.Errorf("no answer after %d turns", a.MaxTurns)
}

// Act runs one tool. Errors go back to the model so it can correct itself.
func (a *Agent) Act(ctx context.Context, call ToolCall) ToolResult {
	a.Log("-> %s %s", call.Name, call.Input)
	start := time.Now()
	res := ToolResult{ID: call.ID}
	for _, t := range a.Tools {
		if t.Name != call.Name {
			continue
		}
		var err error
		if a.Allow != nil {
			err = a.Allow(call.Name, call.Input)
		}
		if err == nil {
			res.Content, err = t.Run(ctx, call.Input)
		}
		if err != nil {
			res.Content, res.IsError = err.Error(), true
		}
		res.Keep = t.Keep
		if a.OnEvent != nil {
			a.OnEvent(Event{Kind: "exec", Tool: call.Name, Input: call.Input,
				Output: res.Content, IsError: res.IsError, Millis: time.Since(start).Milliseconds()})
		}
		return res
	}
	res.Content, res.IsError = "unknown tool: "+call.Name, true
	return res
}

// Object builds a JSON Schema where every field is required.
func Object(props map[string]any) map[string]any {
	req := []string{}
	for k := range props {
		req = append(req, k)
	}
	return map[string]any{"type": "object", "properties": props, "required": req}
}

func Text(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}
