// Package docker wraps the Docker CLI. The CLI is used instead of the SDK to
// keep the dependency surface small; Docker Desktop guarantees its presence.
package docker

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

func run(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	out, err := cmd.CombinedOutput()
	output := strings.TrimSpace(string(out))
	if err != nil {
		if output == "" {
			return "", fmt.Errorf("docker %s: %w", args[0], err)
		}
		return "", fmt.Errorf("docker %s: %s", args[0], lastLines(output, 15))
	}
	return output, nil
}

func lastLines(s string, n int) string {
	lines := strings.Split(s, "\n")
	if len(lines) <= n {
		return s
	}
	return strings.Join(lines[len(lines)-n:], "\n")
}

func BuildImage(ctx context.Context, contextDir, tag string) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()
	_, err := run(ctx, "build", "-t", tag, contextDir)
	return err
}

// RunContainer starts a detached container and returns its ID.
func RunContainer(ctx context.Context, name, image string, hostPort, containerPort int) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	id, err := run(ctx,
		"run", "-d",
		"--name", name,
		"--restart", "unless-stopped",
		"-p", fmt.Sprintf("127.0.0.1:%d:%d", hostPort, containerPort),
		image,
	)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(id), nil
}

func StartContainer(ctx context.Context, ref string) error {
	_, err := run(ctx, "start", ref)
	return err
}

func StopContainer(ctx context.Context, ref string) error {
	_, err := run(ctx, "stop", ref)
	return err
}

func RestartContainer(ctx context.Context, ref string) error {
	_, err := run(ctx, "restart", ref)
	return err
}

func RemoveContainer(ctx context.Context, ref string) error {
	_, err := run(ctx, "rm", "-f", ref)
	return err
}

func RemoveImage(ctx context.Context, tag string) error {
	_, err := run(ctx, "rmi", "-f", tag)
	return err
}

func Logs(ctx context.Context, ref string, tail int) (string, error) {
	return run(ctx, "logs", "--tail", fmt.Sprint(tail), ref)
}
