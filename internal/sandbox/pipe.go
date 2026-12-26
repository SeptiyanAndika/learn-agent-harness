package sandbox

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	"risk-monitor/internal/harness"
	"risk-monitor/internal/tools"
)

// The agent runs in a container and talks to your app through one pipe, one
// JSON line at a time. The app sends a job, then the agent asks and waits.

type task struct {
	Goal     string
	History  []harness.Message // Bonus: what was said before
	System   string
	Tools    []harness.Tool
	MaxTurns int
}

type ask struct {
	Op    string            // "model", "tool", "rows", "event" or "done"
	Tool  string            `json:",omitempty"`
	Input json.RawMessage   `json:",omitempty"`
	Msgs  []harness.Message `json:",omitempty"`
	Event *harness.Event    `json:",omitempty"` // Bonus: a step to record
	Error string            `json:",omitempty"`
}

type answer struct {
	Text  string         `json:",omitempty"`
	Reply *harness.Reply `json:",omitempty"`
	Error string         `json:",omitempty"`
}

// serveAgent is the app's side. It holds the keys, the database and the rules,
// so it must not trust anything that comes out of the container.
func serveAgent(ctx context.Context, a *harness.Agent, db tools.DB, goal string, record func(harness.Event), to io.Writer, from io.Reader) error {
	send := json.NewEncoder(to)
	if err := send.Encode(task{goal, a.History, a.System, a.Tools, a.MaxTurns}); err != nil {
		return err
	}
	lines := bufio.NewScanner(from)
	lines.Buffer(nil, 4<<20) // refuse a line over 4 MB
	models, others := 0, 0
	var history []harness.Message // the conversation, as the app saw it
	for lines.Scan() {
		var q ask
		if err := json.Unmarshal(lines.Bytes(), &q); err != nil {
			return fmt.Errorf("bad message from the sandbox: %w", err)
		}
		var ans answer
		var err error
		switch q.Op {
		case "done":
			if q.Error != "" {
				return errors.New(q.Error)
			}
			a.History = history
			return nil
		case "event": // the agent reporting a step; your app only writes it down
			// The app already records the tools that it runs itself.
			if record != nil && q.Event != nil && (q.Event.Kind == "think" || q.Event.Tool == "run_cli") {
				record(*q.Event)
			}
		case "model":
			if models++; models > a.MaxTurns {
				return errors.New("too many model calls")
			}
			// The system prompt and the tools come from the app, not from q.
			ans.Reply, err = a.Model.Call(ctx, a.System, a.Tools, q.Msgs)
			if err == nil {
				history = append(slices.Clone(q.Msgs), harness.Message{Role: "assistant", Text: ans.Reply.Text, Reasoning: ans.Reply.Reasoning})
				for i, c := range ans.Reply.Calls {
					if c.Name == "run_cli" { // it runs inside, so write it down here
						a.Log("-> run_cli %s", c.Input)
					}
					if !json.Valid(c.Input) { // broken arguments must still fit in a JSON line
						ans.Reply.Calls[i].Input, _ = json.Marshal(string(c.Input))
					}
				}
			}
		case "tool", "rows":
			if others++; others > 200 {
				return errors.New("too many tool calls")
			}
			if q.Op == "rows" {
				ans.Text, err = exportRows(ctx, db, q.Input)
				break
			}
			res := a.Act(ctx, harness.ToolCall{Name: q.Tool, Input: q.Input}) // checks permission first
			if ans.Text = res.Content; res.IsError {
				ans.Text, ans.Error = "", res.Content
			}
		default:
			return fmt.Errorf("unknown request %q", q.Op)
		}
		if err != nil {
			ans = answer{Error: err.Error()}
		}
		if err := send.Encode(ans); err != nil {
			return err
		}
	}
	if err := lines.Err(); err != nil {
		return err
	}
	return errors.New("the sandbox stopped before the agent was done")
}

// pipe is the agent's side. It is a Model, like ChatAPI, so the loop in
// harness.go does not change.
type pipe struct {
	send *json.Encoder
	recv *json.Decoder
}

func (p pipe) ask(q ask) (answer, error) {
	var ans answer
	if err := p.send.Encode(q); err != nil {
		return ans, err
	}
	if err := p.recv.Decode(&ans); err != nil {
		return ans, err
	}
	if ans.Error != "" {
		return ans, errors.New(ans.Error)
	}
	return ans, nil
}

func (p pipe) Call(_ context.Context, _ string, _ []harness.Tool, msgs []harness.Message) (*harness.Reply, error) {
	ans, err := p.ask(ask{Op: "model", Msgs: msgs})
	return ans.Reply, err
}

// RunInside is what the container runs: the same loop, with the pipe as its
// model and its tools. Only run_cli works here, next to the agent.
func RunInside(in io.Reader, out io.Writer) error {
	p := pipe{json.NewEncoder(out), json.NewDecoder(in)}
	var j task
	if err := p.recv.Decode(&j); err != nil {
		return err
	}
	for i := range j.Tools {
		name := j.Tools[i].Name
		if name == "run_cli" {
			j.Tools[i].Run = p.runCLI
			continue
		}
		j.Tools[i].Run = func(_ context.Context, input json.RawMessage) (string, error) {
			ans, err := p.ask(ask{Op: "tool", Tool: name, Input: input})
			return ans.Text, err
		}
	}
	agent := &harness.Agent{
		Model: p, System: j.System, Tools: j.Tools, MaxTurns: j.MaxTurns, History: j.History,
		Trim: harness.TrimTo(60_000), Log: func(string, ...any) {},
		// Every step the agent takes leaves the box as one more line.
		OnEvent: func(e harness.Event) { p.ask(ask{Op: "event", Event: &e}) },
	}
	done := ask{Op: "done"}
	if _, err := agent.Run(context.Background(), j.Goal); err != nil {
		done.Error = err.Error()
	}
	return p.send.Encode(done)
}
