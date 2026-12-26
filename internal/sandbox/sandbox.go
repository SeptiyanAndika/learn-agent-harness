package sandbox

import (
	"context"
	"crypto/rand"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"risk-monitor/internal/harness"
	"risk-monitor/internal/tools"
)

const sandboxImage = "risk-monitor-agent"

// dockerArgs locks the container that the whole agent runs in.
func dockerArgs(name string) []string {
	return []string{
		"run", "--rm", "-i", "--init", "--name", name,
		"--pull", "never", // use only the image you built
		"--network", "none",
		"--read-only", "--tmpfs", "/tmp:rw,noexec,nosuid,size=64m,mode=1777",
		"--user", "65534:65534",
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges",
		"--memory", "512m", "--memory-swap", "512m", "--cpus", "1", "--pids-limit", "128",
		"--log-driver", "none",
		sandboxImage, "risk-monitor", "inside",
	}
}

// Run starts a new container for one job and deletes it afterwards.
func Run(ctx context.Context, a *harness.Agent, db tools.DB, goal string, record func(harness.Event)) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	name := "agent-" + strings.ToLower(rand.Text())
	cmd := exec.CommandContext(ctx, "docker", dockerArgs(name)...)
	to, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	from, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	problems := &capped{}
	cmd.Stderr = problems
	if err := cmd.Start(); err != nil {
		return err
	}
	err = serveAgent(ctx, a, db, goal, record, to, from)
	// Stopping the docker command does not stop the container, so kill it by name.
	exec.Command("docker", "kill", name).Run()
	cmd.Wait()
	if err != nil && problems.String() != "" {
		return fmt.Errorf("%w\n%s", err, problems)
	}
	return err
}
