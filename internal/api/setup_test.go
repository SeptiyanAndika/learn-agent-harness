package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"risk-monitor/internal/fake"
	"risk-monitor/internal/harness"
	"risk-monitor/internal/investigation"
	"risk-monitor/internal/llm"
)

// spy remembers the tools that the agent really got.
type spy struct {
	*fake.Script
	tools []string
}

func (s *spy) Call(ctx context.Context, system string, tools []harness.Tool, msgs []harness.Message) (*harness.Reply, error) {
	s.tools = nil
	for _, t := range tools {
		s.tools = append(s.tools, t.Name)
	}
	return s.Script.Call(ctx, system, tools, msgs)
}

func get(t *testing.T, r *Runner, path string, app bool) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	r.Routes(mux)
	req := httptest.NewRequest("GET", path, nil)
	if app {
		req.Header.Set("X-App", "1")
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

type setupBody struct{ Agent investigation.Setup }

func TestThePageShowsTheRealTools(t *testing.T) {
	r := testRunner(t, nil)
	model := &spy{Script: &fake.Script{Replies: []harness.Reply{fake.ReportWith("14"), fake.Finished, fake.Finished}}}
	r.Investigator.Model, r.Sessions = model, &Sessions{}
	var body setupBody
	if err := json.Unmarshal(get(t, r, "/api/setup", true).Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	var check, chat []string
	for _, tool := range body.Agent.Tools {
		if tool.PlanOnly || tool.EventOnly { // plan_test.go and events_test.go look at these
			continue
		}
		if !tool.CheckOnly {
			chat = append(chat, tool.Name)
		}
		if !tool.ChatOnly {
			check = append(check, tool.Name)
		}
		if want := map[bool]string{true: "ask", false: "allow"}[tool.Name == "request_hold"]; tool.Permission != want {
			t.Error(tool.Name, tool.Permission)
		}
	}
	scan := investigation.Scan{Scenario: "rapid-deposit", Title: "Too many deposits"}
	r.Begin(scan.Scenario)
	r.Run(t.Context(), scan)
	slices.Sort(check) // the page lists ask_helpers last
	if got := slices.Sorted(slices.Values(model.tools)); !slices.Equal(got, check) {
		t.Fatal("a check had other tools than the page shows", model.tools, check)
	}
	sess, err := r.Sessions.question(r.Sessions.All()[0].ID, "Why?")
	if err != nil {
		t.Fatal(err)
	}
	r.Discuss(t.Context(), sess, "Why?")
	if !slices.Equal(model.tools, chat) || !slices.Contains(chat, "note") {
		t.Fatal("a chat had other tools than the page shows", model.tools, chat)
	}
	if len(body.Agent.Skills) != 4 || !strings.Contains(body.Agent.Skills[0].Text, "# Linked accounts") {
		t.Fatal(body.Agent.Skills)
	}

	var found []FoundView
	json.Unmarshal(get(t, r, "/api/findings", true).Body.Bytes(), &found)
	if len(found) != 1 || found[0].Session != sess.ID || found[0].Verdict == "" {
		t.Fatal(found)
	}
	var past []investigation.Remembered
	json.Unmarshal(get(t, r, "/api/memory", true).Body.Bytes(), &past)
	if len(past) != 1 || past[0].Subject != found[0].Subject {
		t.Fatal(past)
	}
}

func TestTheKeyNeverLeavesTheServer(t *testing.T) {
	r := testRunner(t, nil)
	r.Investigator.Model = llm.ChatAPI{Key: "sk-secret", Name: "any/model", URL: "https://bob:sk-pass@llm.example.com/v1?key=sk-query"}
	r.Sessions = &Sessions{}
	for _, path := range []string{"/api/setup", "/api/findings", "/api/memory", "/api/sessions", "/api/jobs", "/api/watches", "/api/scans", "/api/feedback"} {
		w := get(t, r, path, true)
		if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "sk-") || strings.Contains(w.Body.String(), "bob") {
			t.Error(path, w.Code, w.Body)
		}
	}
	for _, path := range []string{"/api/findings", "/api/memory", "/api/feedback"} { // empty, never null
		if got := strings.TrimSpace(get(t, r, path, true).Body.String()); got != "[]" {
			t.Error(path, got)
		}
	}
	if body := get(t, r, "/api/setup", true).Body.String(); !strings.Contains(body, `"server":"llm.example.com"`) || !strings.Contains(body, `"model":"any/model"`) {
		t.Error("the page needs the model and its server")
	}
	for _, path := range []string{"/api/setup", "/api/findings", "/api/memory", "/api/feedback"} {
		if get(t, r, path, false).Code != http.StatusForbidden {
			t.Error(path, "answered another website")
		}
	}
}
