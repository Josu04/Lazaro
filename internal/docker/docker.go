// Package docker is a thin wrapper around the docker command line.
package docker

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Runner runs a docker command and returns its standard output.
type Runner interface {
	Run(ctx context.Context, args ...string) (string, error)
}

// CLI runs the real docker binary.
type CLI struct{}

// Run implements Runner.
func (CLI) Run(ctx context.Context, args ...string) (string, error) {
	var out, errb bytes.Buffer
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", errors.New(lastLines(msg, 6))
	}
	return strings.TrimSpace(out.String()), nil
}

func lastLines(s string, n int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// Ping reports whether the Docker daemon answers.
func Ping(ctx context.Context, r Runner) (string, error) {
	v, err := r.Run(ctx, "info", "--format", "{{.ServerVersion}}")
	if err != nil {
		return "", fmt.Errorf("Docker no responde (¿está abierto Docker Desktop?): %w", err)
	}
	return v, nil
}
