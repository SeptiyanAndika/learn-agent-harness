package sandbox

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os/exec"
	"slices"
	"strings"
	"time"

	"risk-monitor/internal/harness"
	"risk-monitor/internal/tools"
)

const (
	sandboxImage   = "risk-monitor-sandbox"
	sandboxTimeout = 20 * time.Second
	sandboxOutput  = 8_000 // bytes the model may see
)

// dockerArgs builds a locked container that is thrown away after one command.
func dockerArgs(name, command string) []string {
	return []string{
		"run", "--rm", "-i", "--name", name,
		"--pull", "never", // use only the image you built
		"--network", "none",
		"--read-only", "--tmpfs", "/tmp:rw,noexec,nosuid,size=16m,mode=1777",
		"--user", "65534:65534",
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges",
		"--memory", "256m", "--memory-swap", "256m", "--cpus", "1", "--pids-limit", "64",
		"--log-driver", "none", "--workdir", "/tmp",
		sandboxImage, "sh", "-c", command,
	}
}

// runCLI runs one command. The container gets the data on stdin and nothing
// else: no network, no password, no API key and no files from this machine.
func runCLI(ctx context.Context, command string, data []byte) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, sandboxTimeout)
	defer cancel()
	name := "sandbox-" + strings.ToLower(rand.Text())
	cmd := exec.CommandContext(ctx, "docker", dockerArgs(name, command)...)
	// Stopping the docker command does not stop the container, so kill it by name.
	cmd.Cancel = func() error {
		exec.Command("docker", "kill", name).Run()
		return cmd.Process.Kill()
	}
	cmd.WaitDelay = 5 * time.Second
	out := &capped{}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(data), out, out

	err := cmd.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "", fmt.Errorf("stopped after %s; use a faster method", sandboxTimeout)
	}
	if err != nil {
		return "", fmt.Errorf("%w\n%s", err, out)
	}
	return out.String(), nil
}

// capped keeps the first bytes and ignores the rest, so endless printing
// cannot fill this machine's memory.
type capped struct{ buf bytes.Buffer }

func (c *capped) Write(p []byte) (int, error) {
	if room := sandboxOutput - c.buf.Len(); room > 0 {
		c.buf.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

func (c *capped) String() string { return c.buf.String() }

// CLITool runs the query outside the sandbox and passes only the rows in.
func CLITool(db tools.DB) harness.Tool {
	return harness.Tool{
		Name: "run_cli",
		Description: "Run a shell command on the rows of a read-only SELECT. Use it only for work that is hard in SQL. " +
			"The rows arrive on stdin as CSV with a header. You have sh, awk, sort, jq, sqlite3 and python3 with numpy and pandas. " +
			"To validate a result, write a script with files, then run it \u2014 e.g. files: [{name: check.py, body: ...}], command: python3 /tmp/check.py. " +
			"There is no network, and everything is gone after each command.",
		Schema: map[string]any{"type": "object", "required": []string{"sql", "command"}, "properties": map[string]any{
			"sql":     harness.Text("one SELECT, at most 5000 rows (empty string for none)"),
			"command": harness.Text("the shell command, such as: python3 /tmp/check.py"),
			"files": map[string]any{"type": "array", "description": "optional files to create in /tmp before the command runs",
				"items": harness.Object(map[string]any{"name": harness.Text("file name, e.g. check.py"), "body": harness.Text("the file's contents")})},
		}},
		Run: func(ctx context.Context, in json.RawMessage) (string, error) {
			var a struct {
				SQL, Command string
				Files        []cliFile
			}
			if err := json.Unmarshal(in, &a); err != nil {
				return "", err
			}
			command, err := withFiles(a.Command, a.Files)
			if err != nil {
				return "", err
			}
			if len(command) > 200_000 {
				return "", errors.New("command and files too long")
			}
			rows, cut, err := db.Query(ctx, a.SQL, 5000)
			if err != nil {
				return "", err
			}
			if cut {
				return "", errors.New("more than 5000 rows; filter or aggregate first")
			}
			return runCLI(ctx, command, toCSV(rows))
		},
	}
}

// cliFile is a file the agent wants in /tmp before its command runs.
type cliFile struct{ Name, Body string }

// withFiles prepends shell that recreates each file, so the agent can write a
// script and run it in the same locked container. base64 keeps any content
// safe, and the names are checked so nothing escapes /tmp.
func withFiles(command string, files []cliFile) (string, error) {
	var b strings.Builder
	for _, f := range files {
		if f.Name == "" || strings.ContainsAny(f.Name, `/\`) || strings.Contains(f.Name, "..") {
			return "", fmt.Errorf("bad file name %q", f.Name)
		}
		enc := base64.StdEncoding.EncodeToString([]byte(f.Body))
		fmt.Fprintf(&b, "printf %%s '%s' | base64 -d > /tmp/%s\n", enc, f.Name)
	}
	b.WriteString(command)
	return b.String(), nil
}

func toCSV(rows []map[string]string) []byte {
	if len(rows) == 0 {
		return nil
	}
	columns := slices.Sorted(maps.Keys(rows[0]))
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	w.Write(columns)
	for _, row := range rows {
		line := make([]string, len(columns))
		for i, c := range columns {
			line[i] = row[c]
		}
		w.Write(line)
	}
	w.Flush()
	return b.Bytes()
}
