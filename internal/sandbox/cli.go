package sandbox

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"

	"risk-monitor/internal/harness"
	"risk-monitor/internal/tools"
)

const (
	cliTimeout = 20 * time.Second
	cliOutput  = 8_000 // bytes the model may see
)

// CLITool describes run_cli to the model. The container does the work.
var CLITool = harness.Tool{
	Name: "run_cli",
	Description: "Run a shell command in your sandbox. Use it for work that is hard in SQL. " +
		"If sql is not empty, the rows of that SELECT (at most 5000) arrive on stdin as CSV with a header. " +
		"You have sh, awk, sort, jq, sqlite3 and python3 with numpy and pandas. " +
		"There is no network. Files in /tmp stay until you finish, so you can write a script " +
		"(e.g. check.py) and run it with python3 to validate a result.",
	Schema: harness.Object(map[string]any{
		"sql":     harness.Text("one SELECT, or an empty string"),
		"command": harness.Text("the shell command"),
	}),
	Run: func(context.Context, json.RawMessage) (string, error) {
		return "", errors.New("run_cli works only inside the sandbox")
	},
}

// runCLI runs next to the agent, inside the container.
func (p pipe) runCLI(ctx context.Context, in json.RawMessage) (string, error) {
	var a struct{ SQL, Command string }
	if err := json.Unmarshal(in, &a); err != nil {
		return "", err
	}
	rows := ""
	if a.SQL != "" {
		ans, err := p.ask(ask{Op: "rows", Input: in})
		if err != nil {
			return "", err
		}
		rows = ans.Text
	}
	ctx, cancel := context.WithTimeout(ctx, cliTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", a.Command)
	cmd.Dir = "/tmp"
	cmd.Env = []string{"PATH=/usr/local/bin:/usr/bin:/bin", "HOME=/tmp"}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // so we can stop its children too
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 2 * time.Second
	out := &capped{}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(rows), out, out
	err := cmd.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "", fmt.Errorf("stopped after %s; use a faster method", cliTimeout)
	}
	if err != nil {
		return "", fmt.Errorf("%w\n%s", err, out)
	}
	return out.String(), nil
}

// capped keeps the first bytes and ignores the rest, so endless printing
// cannot fill the memory.
type capped struct{ buf bytes.Buffer }

func (c *capped) Write(p []byte) (int, error) {
	if room := cliOutput - c.buf.Len(); room > 0 {
		c.buf.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

func (c *capped) String() string { return c.buf.String() }

// exportRows runs in the app, with the same read-only check as run_sql.
func exportRows(ctx context.Context, db tools.DB, in json.RawMessage) (string, error) {
	var a struct{ SQL string }
	if err := json.Unmarshal(in, &a); err != nil {
		return "", err
	}
	rows, cut, err := db.Query(ctx, a.SQL, 5000)
	if err != nil {
		return "", err
	}
	if cut {
		return "", errors.New("more than 5000 rows; filter or aggregate first")
	}
	return toCSV(rows), nil
}

func toCSV(rows []map[string]string) string {
	if len(rows) == 0 {
		return ""
	}
	columns := slices.Sorted(maps.Keys(rows[0]))
	var b strings.Builder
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
	return b.String()
}
