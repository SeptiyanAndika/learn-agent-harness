package sandbox

import (
	"context"
	"os/exec"
	"strings"
	"testing"
)

func TestCSV(t *testing.T) {
	got := string(toCSV([]map[string]string{{"b": "2,5", "a": "1"}}))
	if got != "a,b\n1,\"2,5\"\n" {
		t.Fatal(got)
	}
}

func TestSandboxBlocks(t *testing.T) {
	if exec.Command("docker", "image", "inspect", sandboxImage).Run() != nil {
		t.Skip("needs Docker and the sandbox image")
	}
	ctx := context.Background()
	for name, command := range map[string]string{
		"network":   `python3 -c "import socket; socket.create_connection(('1.1.1.1', 53), 3)"`,
		"write":     `echo x > /x`,
		"big file":  `head -c 40000000 /dev/zero > /tmp/x`,
		"memory":    `python3 -c "bytearray(900_000_000)"`,
		"processes": `python3 -c "import os,time;[os.fork() or time.sleep(5) for _ in range(500)]"`,
		"endless":   `while true; do :; done`,
	} {
		if out, err := runCLI(ctx, command, nil); err == nil {
			t.Errorf("%s was not blocked: %s", name, out)
		}
	}
	t.Setenv("OPENROUTER_API_KEY", "secret-value")
	out, err := runCLI(ctx, `cat; env; id -u`, []byte("rows\n"))
	if err != nil || !strings.HasPrefix(out, "rows") || strings.Contains(out, "secret-value") || !strings.Contains(out, "65534") {
		t.Fatal(out, err)
	}
	out, err = runCLI(ctx, `sqlite3 :memory: ".import --csv /dev/stdin t" "SELECT sum(n) FROM t"`, []byte("n\n2\n3\n"))
	if err != nil || strings.TrimSpace(out) != "5" {
		t.Fatal(out, err)
	}
}

func TestSandboxFiles(t *testing.T) {
	if exec.Command("docker", "image", "inspect", sandboxImage).Run() != nil {
		t.Skip("needs Docker and the sandbox image")
	}
	// The agent writes a script, then runs it in the same locked container.
	command, err := withFiles("python3 /tmp/check.py", []cliFile{{Name: "check.py", Body: "print(6 * 7)"}})
	if err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(context.Background(), command, nil)
	if err != nil || strings.TrimSpace(out) != "42" {
		t.Fatal(out, err)
	}
	if _, err := withFiles("", []cliFile{{Name: "../escape", Body: "x"}}); err == nil {
		t.Fatal("bad file name was allowed")
	}
}
