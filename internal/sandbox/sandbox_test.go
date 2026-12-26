package sandbox

import (
	"context"
	"encoding/json"
	"io"
	"os/exec"
	"strings"
	"testing"

	"risk-monitor/internal/fake"
	"risk-monitor/internal/harness"
)

func testAgent(t *testing.T, s *fake.Script, allow harness.Policy) *harness.Agent {
	echo := func(_ context.Context, in json.RawMessage) (string, error) { return "ran " + string(in), nil }
	return &harness.Agent{
		Model: s, System: "s", MaxTurns: 12, Allow: allow.Check(nil), Log: t.Logf,
		Tools: []harness.Tool{{Name: "look", Run: echo}, {Name: "pay", Run: echo}, CLITool},
	}
}

// inside connects both sides without Docker.
func inside(t *testing.T, a *harness.Agent) error {
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	go func() {
		RunInside(inR, outW)
		outW.Close()
	}()
	return serveAgent(context.Background(), a, fake.DB("14"), "go", nil, inW, outR)
}

func last(s *fake.Script) harness.ToolResult {
	m := s.Seen[len(s.Seen)-1]
	return m[len(m)-1].Results[0]
}

func TestAgentWorksThroughThePipe(t *testing.T) {
	s := &fake.Script{Replies: []harness.Reply{fake.Call("look", `{"a":1}`), fake.Call("run_cli", `{"sql":"SELECT 14","command":"cat"}`), fake.Finished}}
	if err := inside(t, testAgent(t, s, harness.Policy{"look": harness.Allow})); err != nil {
		t.Fatal(err)
	}
	if got := s.Seen[1][2].Results[0].Content; got != `ran {"a":1}` {
		t.Fatal(got)
	}
	if got := last(s).Content; got != "count\n14\n" {
		t.Fatal(got)
	}
}

func TestEachStepIsRecordedOnce(t *testing.T) {
	s := &fake.Script{Replies: []harness.Reply{fake.Call("look", `{}`), fake.Call("run_cli", `{"sql":"","command":"true"}`), fake.Finished}}
	a := testAgent(t, s, harness.Policy{"look": harness.Allow})
	seen := map[string]int{}
	a.OnEvent = func(e harness.Event) { seen[e.Kind+e.Tool]++ }
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	go func() {
		RunInside(inR, outW)
		outW.Close()
	}()
	if err := serveAgent(context.Background(), a, fake.DB("14"), "go", a.OnEvent, inW, outR); err != nil {
		t.Fatal(err)
	}
	if seen["execlook"] != 1 || seen["execrun_cli"] != 1 || seen["think"] != 1 {
		t.Fatal(seen)
	}
}

func TestTheConversationContinuesThroughThePipe(t *testing.T) {
	s := &fake.Script{Replies: []harness.Reply{fake.Call("look", `{}`), fake.Finished, {Stop: "stop", Text: "second"}}}
	a := testAgent(t, s, harness.Policy{"look": harness.Allow})
	for range 2 { // each run is a new container
		if err := inside(t, a); err != nil {
			t.Fatal(err)
		}
	}
	if len(s.Seen[2]) != 5 || len(a.History) != 6 || a.History[5].Text != "second" {
		t.Fatal(len(s.Seen[2]), a.History)
	}
}

func TestPermissionsAreCheckedOutside(t *testing.T) {
	s := &fake.Script{Replies: []harness.Reply{fake.Call("pay", `{}`), fake.Finished}}
	if err := inside(t, testAgent(t, s, harness.Policy{"look": harness.Allow})); err != nil {
		t.Fatal(err)
	}
	if r := last(s); !r.IsError || !strings.Contains(r.Content, "not approved") {
		t.Fatal(r)
	}
	// A broken agent that ignores the harness gets the same answer.
	var out strings.Builder
	serveAgent(context.Background(), testAgent(t, &fake.Script{}, harness.Policy{}), fake.DB("1"), "go", nil, &out,
		strings.NewReader(`{"Op":"tool","Tool":"pay","Input":{}}`+"\n"))
	if !strings.Contains(out.String(), "not approved") {
		t.Fatal(out.String())
	}
}

func TestBrokenArgumentsDoNotStopTheAgent(t *testing.T) {
	s := &fake.Script{Replies: []harness.Reply{fake.Call("run_cli", `{"sql":`), fake.Finished}}
	if err := inside(t, testAgent(t, s, harness.Policy{})); err != nil || !last(s).IsError {
		t.Fatal(err)
	}
}

func TestSandboxBlocks(t *testing.T) {
	if exec.Command("docker", "image", "inspect", sandboxImage).Run() != nil {
		t.Skip("needs Docker and: docker build -t " + sandboxImage + " .")
	}
	t.Setenv("OPENROUTER_API_KEY", "secret-value")
	t.Setenv("DATABASE_URL", "secret-value")
	blocked := map[string]string{ // command: what the agent must see
		`python3 -c "import socket; socket.create_connection(('1.1.1.1', 53), 3)"`: "unreachable",
		`echo x > /x`:                         "ead-only file system",
		`head -c 90000000 /dev/zero > /tmp/x`: "No space left",
		`python3 -c "bytearray(900_000_000)"`: "",
		`while true; do :; done`:              "stopped after",
		`python3 -c "import os,time;[os.fork() or time.sleep(3) for _ in range(500)]"`: "",
	}
	for command, want := range blocked {
		in, _ := json.Marshal(map[string]string{"sql": "", "command": command})
		s := &fake.Script{Replies: []harness.Reply{fake.Call("run_cli", string(in)), fake.Finished}}
		err := Run(context.Background(), testAgent(t, s, harness.Policy{}), fake.DB("1"), "go", nil)
		if err != nil { // the whole container was stopped, which is fine too
			t.Logf("%.40s: %.120v", command, err)
			continue
		}
		if r := last(s); !r.IsError || !strings.Contains(r.Content, want) {
			t.Errorf("%s was not blocked: %v", command, r)
		}
	}
	s := &fake.Script{Replies: []harness.Reply{fake.Call("run_cli", `{"sql":"","command":"env; cat /proc/*/environ; id -u; ls /"}`), fake.Finished}}
	if err := Run(context.Background(), testAgent(t, s, harness.Policy{}), fake.DB("1"), "go", nil); err != nil {
		t.Fatal(err)
	}
	if out := last(s).Content; strings.Contains(out, "secret-value") || !strings.Contains(out, "65534") {
		t.Fatal(out)
	}
}
