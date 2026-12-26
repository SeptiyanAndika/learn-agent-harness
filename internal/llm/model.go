package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"risk-monitor/internal/harness"
)

const openRouterURL = "https://openrouter.ai/api/v1"

// ChatAPI talks to OpenRouter, or to any server with the same
// "chat completions" format. This is the only file that knows that format.
type ChatAPI struct{ Key, Name, URL string }

// Reviewer is the model that checks the first one. Set REVIEW_MODEL to use another
// model, which makes other mistakes.
func Reviewer() harness.Model {
	c := New().(ChatAPI)
	if name := os.Getenv("REVIEW_MODEL"); name != "" {
		c.Name = name
	}
	return c
}

// New reads the model from the environment, so changing it needs no code.
func New() harness.Model {
	c := ChatAPI{Key: os.Getenv("OPENROUTER_API_KEY"), Name: os.Getenv("MODEL"), URL: os.Getenv("MODEL_URL")}
	if c.URL == "" {
		c.URL = openRouterURL
	}
	if c.Key == "" || c.Name == "" {
		log.Fatal("set OPENROUTER_API_KEY and MODEL (see openrouter.ai/models?supported_parameters=tools)")
	}
	return c
}

// Info is what a page may show: the model, and the server without its path. The
// key is not here, so it can never end up on a page.
func (c ChatAPI) Info() (model, server string) {
	if u, err := url.Parse(c.URL); err == nil {
		server = u.Host // Host has no user name or password
	}
	return c.Name, server
}

type wireCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type wireMessage struct {
	Role       string          `json:"role"`
	Content    *string         `json:"content"`
	ToolCalls  []wireCall      `json:"tool_calls,omitempty"`
	ToolCallID string          `json:"tool_call_id,omitempty"`
	Reasoning  json.RawMessage `json:"reasoning_details,omitempty"`
}

func (c ChatAPI) Call(ctx context.Context, system string, tools []harness.Tool, msgs []harness.Message) (*harness.Reply, error) {
	request := map[string]any{"model": c.Name, "max_tokens": 32_000, "messages": toWire(system, msgs)}
	if len(tools) > 0 {
		list := []map[string]any{}
		for _, t := range tools {
			list = append(list, map[string]any{"type": "function", "function": map[string]any{
				"name": t.Name, "description": t.Description, "parameters": t.Schema,
			}})
		}
		request["tools"] = list
	}
	if c.URL == openRouterURL {
		// Only use providers that support tools and do not collect your data.
		request["provider"] = map[string]any{"require_parameters": true, "data_collection": "deny"}
	}
	body, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	for try := 1; ; try++ {
		reply, retry, err := c.send(ctx, body)
		if err == nil || !retry || try == 4 {
			return reply, err
		}
		select { // busy or rate limited: wait 2s, 4s, 8s
		case <-time.After(time.Second << try):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (c ChatAPI) send(ctx context.Context, body []byte) (reply *harness.Reply, retry bool, err error) {
	req, err := http.NewRequestWithContext(ctx, "POST", c.URL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Key)
	resp, err := http.DefaultClient.Do(req)
	if err != nil { // no connection: try again, unless we were told to stop
		return nil, ctx.Err() == nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, false, err
	}
	if resp.StatusCode != http.StatusOK {
		retry := resp.StatusCode == 429 || resp.StatusCode >= 500
		return nil, retry, fmt.Errorf("model API %d: %.500s", resp.StatusCode, data)
	}
	var out struct {
		Error   json.RawMessage `json:"error"`
		Choices []struct {
			FinishReason string      `json:"finish_reason"`
			Message      wireMessage `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, false, err
	}
	// A provider can fail after the 200 status was already sent.
	if len(out.Error) > 0 && string(out.Error) != "null" {
		return nil, true, fmt.Errorf("model API: %.500s", out.Error)
	}
	if len(out.Choices) == 0 {
		return nil, false, errors.New("model API returned no choices")
	}
	reply = fromWire(out.Choices[0].Message)
	reply.Stop = out.Choices[0].FinishReason
	if reply.Stop == "stop" && len(reply.Calls) > 0 { // some providers mix these up
		reply.Stop = "tool_calls"
	}
	if reply.Stop == "tool_calls" && len(reply.Calls) == 0 {
		return nil, false, errors.New("model asked for tools but named none")
	}
	return reply, false, nil
}

func toWire(system string, msgs []harness.Message) []wireMessage {
	out := []wireMessage{{Role: "system", Content: &system}}
	for _, m := range msgs {
		if m.Role == "tool" { // one message per result
			for _, r := range m.Results {
				content := r.Content
				if r.IsError {
					content = "ERROR: " + content
				}
				out = append(out, wireMessage{Role: "tool", ToolCallID: r.ID, Content: &content})
			}
			continue
		}
		w := wireMessage{Role: m.Role, Reasoning: m.Reasoning}
		if m.Text != "" || len(m.Calls) == 0 {
			w.Content = &m.Text
		}
		for _, call := range m.Calls {
			wc := wireCall{ID: call.ID, Type: "function"}
			wc.Function.Name, wc.Function.Arguments = call.Name, string(call.Input)
			w.ToolCalls = append(w.ToolCalls, wc)
		}
		out = append(out, w)
	}
	return out
}

func fromWire(w wireMessage) *harness.Reply {
	r := &harness.Reply{Reasoning: w.Reasoning}
	if w.Content != nil {
		r.Text = *w.Content
	}
	for _, call := range w.ToolCalls {
		args := call.Function.Arguments
		if strings.TrimSpace(args) == "" {
			args = "{}"
		}
		r.Calls = append(r.Calls, harness.ToolCall{ID: call.ID, Name: call.Function.Name, Input: json.RawMessage(args)})
	}
	return r
}
