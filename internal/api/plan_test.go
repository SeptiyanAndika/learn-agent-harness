package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"risk-monitor/internal/fake"
	"risk-monitor/internal/harness"
	"risk-monitor/internal/investigation"
)

func TestAPlanWaitsForAPerson(t *testing.T) {
	plan := func(step string) harness.Reply { return fake.Call("submit_plan", `{"steps":["`+step+`"]}`) }
	step := fake.Call("finish_step", `{"step":1,"status":"done","why":""}`)
	model := &spy{Script: &fake.Script{Replies: []harness.Reply{
		plan("Count deposits"), fake.Finished,
		plan("Count senders"), fake.Finished,
		step, {Stop: "length"}, // the first try fails
		step, fake.ReportWith("14"), fake.Finished,
	}}}
	r := testRunner(t, nil)
	dir := t.TempDir()
	r.Investigator.Model = model
	r.Sessions, _ = LoadSessions(dir)
	mux := http.NewServeMux()
	r.Routes(mux)
	post := func(path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", path, strings.NewReader(body))
		req.Header.Set("X-App", "1")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w
	}
	wait := func(status string) *Session {
		t.Helper()
		for range 200 {
			if s := r.Sessions.All()[0]; s.Status == status {
				return s
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal("never", status, r.Sessions.All()[0])
		return nil
	}

	if post("/api/ask", `{"Instruction":"Check A-1001","Plan":true,"EveryMin":5}`).Code != http.StatusBadRequest {
		t.Fatal("nobody is there to approve a repeat")
	}
	var started struct{ Session string }
	json.Unmarshal(post("/api/ask", `{"Instruction":"Check A-1001","Plan":true}`).Body.Bytes(), &started)
	path := "/api/sessions/" + started.Session
	if s := wait("waiting"); s.Plan.Steps[0].Text != "Count deposits" || s.Plan.Approved || s.Verdicts != nil {
		t.Fatal(s.Plan)
	}
	for _, bad := range []string{`{}`, `{"Steps":["a"]}`, `{"Steps":["a"],"Approve":true,"Change":"b"}`, `{"Approve":true}`, `{"Steps":[" "],"Approve":true}`} {
		if post(path+"/plan", bad).Code != http.StatusBadRequest {
			t.Error("accepted", bad)
		}
	}
	if post(path+"/ask", `{"Question":"Why?"}`).Code != http.StatusConflict {
		t.Fatal("a question must not go around the plan")
	}

	if w := post(path+"/plan", `{"Steps":["Count deposits"],"Change":"Count the senders too"}`); w.Code != http.StatusAccepted {
		t.Fatal(w.Body)
	}
	time.Sleep(10 * time.Millisecond)
	if s := wait("waiting"); s.Plan.Steps[0].Text != "Count senders" {
		t.Fatal(s.Plan)
	}
	r.Sessions, _ = LoadSessions(dir) // the app starts again, and the plan is still there
	if s := wait("waiting"); s.Plan.Steps[0].Text != "Count senders" {
		t.Fatal("the plan is gone", s.Plan)
	}

	approve := `{"Steps":["Count senders, my words"],"Approve":true}`
	post(path+"/plan", approve)
	if s := wait("waiting"); s.Plan.Approved || s.Plan.Steps[0].Status != "todo" || s.Steps[len(s.Steps)-1].Kind != "error" {
		t.Fatal("a failed try must give the plan back", s.Plan)
	}
	post(path+"/plan", approve)
	s := wait("done")
	if s.Plan.Steps[0].Status != "done" || s.Plan.Steps[0].Text != "Count senders, my words" || len(s.Verdicts) != 1 {
		t.Fatal(s.Plan, s.Verdicts)
	}
	if !slices.Contains(model.tools, "finish_step") || slices.Contains(model.tools, "submit_plan") {
		t.Fatal(model.tools)
	}
	if post(path+"/plan", approve).Code != http.StatusConflict {
		t.Fatal("a finished plan was approved again")
	}
}

func TestAStoppedAppGivesThePlanBack(t *testing.T) {
	dir := t.TempDir()
	r := testRunner(t, &fake.Script{Replies: []harness.Reply{fake.Call("submit_plan", `{"steps":["Count"]}`), fake.Finished}})
	r.Sessions, _ = LoadSessions(dir)
	sess := r.Sessions.begin("ask", "x")
	r.Propose(t.Context(), sess, "Check A-1001", "")
	if _, err := r.Sessions.decide(sess.ID, *sess.Plan, ""); err != nil {
		t.Fatal(err)
	}
	again, _ := LoadSessions(dir) // the app stops while the agent works
	if s := again.All()[0]; s.Status != "waiting" || s.Plan.Approved {
		t.Fatal(s.Status, s.Plan)
	}
}

func TestThePageShowsThePlanTools(t *testing.T) {
	var body setupBody
	json.Unmarshal(get(t, testRunner(t, nil), "/api/setup", true).Body.Bytes(), &body)
	var planning []string
	for _, tool := range body.Agent.Tools {
		if tool.Planning {
			planning = append(planning, tool.Name)
		}
	}
	slices.Sort(planning)
	if !slices.Equal(planning, []string{"ask_person", "describe_table", "load_skill", "submit_plan"}) {
		t.Fatal(planning)
	}
}

func TestAnAnswerIsNotAnApproval(t *testing.T) {
	dir := t.TempDir()
	r := testRunner(t, &fake.Script{Replies: []harness.Reply{
		fake.Call("ask_person", `{"questions":[{"text":"Which risk?","options":["Deposits","Payments"]}]}`), fake.Finished,
		{Stop: "length"}, // the first try after the answers fails
		fake.Call("submit_plan", `{"steps":["Count deposits"]}`), fake.Finished,
	}})
	r.Sessions, _ = LoadSessions(dir)
	sess := r.Sessions.begin("ask", "x")
	r.Propose(t.Context(), sess, "Check the accounts", "")
	r.Sessions, _ = LoadSessions(dir) // the questions survive a restart
	s := r.Sessions.All()[0]
	if s.Status != "waiting" || s.Plan != nil || len(s.Questions) != 1 {
		t.Fatal(s)
	}
	made, _ := investigation.NewPlan([]string{"Read everything"})
	if _, err := r.Sessions.decide(s.ID, made, ""); err == nil {
		t.Fatal("a plan that the agent never showed was approved")
	}
	if _, _, err := r.Sessions.reply(s.ID, []string{"a", "b"}); err == nil {
		t.Fatal("two answers for one question")
	}
	for i, want := range []bool{false, true} {
		sess, text, err := r.Sessions.reply(s.ID, []string{"Deposits"})
		if err != nil {
			t.Fatal(i, err)
		}
		r.Propose(t.Context(), sess, "", text)
		if s := r.Sessions.All()[0]; s.Status != "waiting" || (s.Plan != nil) != want || want && s.Plan.Approved {
			t.Fatal(i, s.Status, s.Plan)
		}
	}
	if _, _, err := r.Sessions.reply(s.ID, []string{"Deposits"}); err == nil {
		t.Fatal("the questions were answered twice")
	}
}
