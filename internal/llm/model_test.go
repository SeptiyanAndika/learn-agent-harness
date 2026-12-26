package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"risk-monitor/internal/harness"
)

func TestChatAPI(t *testing.T) {
	replies := []string{
		`{"choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","content":null,
			"reasoning_details":[{"type":"reasoning.text","text":"hm","signature":"s1"}],
			"tool_calls":[{"id":"c1","type":"function","function":{"name":"echo","arguments":"{\"x\":\"a\"}"}},
			              {"id":"c2","type":"function","function":{"name":"echo","arguments":"{broken"}}]}}]}`,
		`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"finished"}}]}`,
	}
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/chat/completions" || r.Header.Get("Authorization") != "Bearer k" {
			t.Error(r.URL.Path, r.Header)
		}
		fmt.Fprint(w, replies[len(got)])
		got = append(got, string(b))
	}))
	defer srv.Close()

	echo := harness.Tool{Name: "echo", Schema: harness.Object(map[string]any{"x": harness.Text("x")}), Run: func(_ context.Context, in json.RawMessage) (string, error) {
		var a struct{ X string }
		err := json.Unmarshal(in, &a)
		return "got " + a.X, err
	}}
	agent := &harness.Agent{Model: ChatAPI{"k", "any/model", srv.URL}, System: "sys", Tools: []harness.Tool{echo}, MaxTurns: 3, Log: t.Logf}
	out, err := agent.Run(context.Background(), "goal")
	if err != nil || out != "finished" {
		t.Fatal(out, err)
	}
	for _, want := range []string{`"signature":"s1"`, `"tool_call_id":"c1"`, `"got a"`, `"tool_call_id":"c2"`, `"ERROR: `, `"role":"system"`} {
		if !strings.Contains(got[1], want) {
			t.Errorf("second request is missing %s:\n%s", want, got[1])
		}
	}
	if strings.Contains(got[0], `"provider"`) {
		t.Error("sent OpenRouter settings to another server")
	}
}

func TestChatAPIErrors(t *testing.T) {
	for body, want := range map[string]string{
		`{"choices":[]}`: "no choices",
		`{"choices":[{"finish_reason":"length","message":{"role":"assistant","content":"half an ans"}}]}`: "stopped early: length",
		`{"choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","content":""}}]}`:        "named none",
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, body) }))
		_, err := (&harness.Agent{Model: ChatAPI{"k", "m", srv.URL}, MaxTurns: 1, Log: t.Logf}).Run(context.Background(), "g")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v", body, err)
		}
		srv.Close()
	}
	// An error inside a 200 reply is still an error, and worth another try.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `{"error":{"code":502,"message":"down"}}`) }))
	defer srv.Close()
	if _, retry, err := (ChatAPI{"k", "m", srv.URL}).send(context.Background(), []byte("{}")); err == nil || !retry {
		t.Error(retry, err)
	}
}
