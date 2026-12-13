// Package verify restores a backup into a throwaway PostgreSQL and checks it.
package verify

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Josu04/lazaro/internal/config"
	"github.com/Josu04/lazaro/internal/docker"
)

// Label marks every container created by lazaro, so «clean» can find them.
const Label = "lazaro.temp=true"

// Format is the kind of dump file.
type Format string

// Supported dump formats.
const (
	Custom Format = "custom"
	SQL    Format = "sql"
	GzSQL  Format = "sql.gz"
)

// Detect reads the first bytes of the file; the extension is not trusted.
func Detect(path string) (Format, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	head := make([]byte, 5)
	n, err := io.ReadFull(f, head)
	if n == 0 {
		return "", errors.New("el archivo está vacío")
	}
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", err
	}
	switch {
	case bytes.Equal(head[:n], []byte("PGDMP")):
		return Custom, nil
	case n >= 2 && head[0] == 0x1f && head[1] == 0x8b:
		return GzSQL, nil
	}
	return SQL, nil
}

// Step is one line of the report.
type Step struct {
	Name     string        `json:"name"`
	OK       bool          `json:"ok"`
	Detail   string        `json:"detail,omitempty"`
	Duration time.Duration `json:"duration_ns"`
}

// Report is the result of one verification.
type Report struct {
	Time     time.Time     `json:"time"`
	Backup   string        `json:"backup"`
	Size     int64         `json:"size"`
	OK       bool          `json:"ok"`
	Duration time.Duration `json:"duration_ns"`
	Steps    []Step        `json:"steps"`
}

// Options tune a run.
type Options struct {
	Keep    bool              // leave the container running for inspection
	OnStart func(name string) // called when a step begins
	OnStep  func(Step)        // called when a step ends
}

// Verifier runs verifications.
type Verifier struct {
	Docker docker.Runner
	Poll   time.Duration // wait between readiness probes
}

const inside = "/tmp/backup"

// Run verifies a backup. It only returns an error when the verification could
// not be carried out at all; a bad backup is a Report with OK set to false.
// The returned string is the name of the container left running, if any.
func (v Verifier) Run(ctx context.Context, cfg *config.Config, b config.Backup, opt Options) (Report, string, error) {
	start := time.Now()
	rep := Report{Time: start, Backup: b.Path, Size: b.Size, OK: true}
	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()

	step := func(name string, fn func() (string, error)) bool {
		if opt.OnStart != nil {
			opt.OnStart(name)
		}
		t := time.Now()
		detail, err := fn()
		s := Step{Name: name, OK: err == nil, Detail: detail, Duration: time.Since(t)}
		if err != nil {
			s.Detail, rep.OK = err.Error(), false
		}
		rep.Steps = append(rep.Steps, s)
		if opt.OnStep != nil {
			opt.OnStep(s)
		}
		return s.OK
	}
	done := func(container string, err error) (Report, string, error) {
		rep.Duration = time.Since(start)
		return rep, container, err
	}

	if cfg.MaxAge > 0 {
		step("Antigüedad del backup", func() (string, error) {
			age := time.Since(b.ModTime).Round(time.Minute)
			if age > cfg.MaxAge {
				return "", fmt.Errorf("tiene %s y el máximo es %s", age, cfg.MaxAge)
			}
			return age.String(), nil
		})
	}

	var format Format
	if !step("Formato del archivo", func() (string, error) {
		f, err := Detect(b.Path)
		format = f
		return string(f), err
	}) {
		return done("", nil)
	}

	suffix := make([]byte, 4)
	if _, err := rand.Read(suffix); err != nil {
		return done("", err)
	}
	name := "lazaro-" + hex.EncodeToString(suffix)

	kept := ""
	if opt.Keep {
		kept = name
	} else {
		defer func() {
			// A fresh context: cleanup must work after Ctrl+C or a timeout.
			c, stop := context.WithTimeout(context.Background(), 30*time.Second)
			defer stop()
			_, _ = v.Docker.Run(c, "rm", "-f", "-v", name)
		}()
	}

	// No network: the restored data cannot leave the container.
	if !step("Arrancar PostgreSQL temporal", func() (string, error) {
		if _, err := v.Docker.Run(ctx, "run", "-d", "--name", name, "--label", Label,
			"--network", "none", "-e", "POSTGRES_HOST_AUTH_METHOD=trust", cfg.Image); err != nil {
			return "", err
		}
		return cfg.Image, v.WaitReady(ctx, name)
	}) {
		return done(kept, nil)
	}

	if !step("Restaurar", func() (string, error) {
		return "", v.restore(ctx, name, format, cfg.Roles, b.Path)
	}) {
		return done(kept, nil)
	}

	for _, ch := range cfg.Checks {
		step(ch.Name, func() (string, error) {
			out, err := v.psql(ctx, name, ch.Query)
			if err != nil {
				return "", err
			}
			return Evaluate(ch, out)
		})
	}
	return done(kept, nil)
}

// WaitReady probes over TCP: during first boot the image runs a temporary
// server that only listens on the Unix socket.
func (v Verifier) WaitReady(ctx context.Context, name string) error {
	poll := v.Poll
	if poll == 0 {
		poll = 500 * time.Millisecond
	}
	deadline := time.Now().Add(90 * time.Second)
	for {
		_, err := v.Docker.Run(ctx, "exec", name, "pg_isready", "-h", "127.0.0.1", "-U", "postgres")
		if err == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("PostgreSQL no arrancó a tiempo: %w", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(poll):
		}
	}
}

func (v Verifier) psql(ctx context.Context, name, query string) (string, error) {
	return v.Docker.Run(ctx, "exec", name, "psql", "-U", "postgres", "-d", "postgres",
		"-X", "-A", "-t", "-v", "ON_ERROR_STOP=1", "-c", query)
}

func (v Verifier) restore(ctx context.Context, name string, f Format, roles []string, path string) error {
	for _, r := range roles {
		if _, err := v.psql(ctx, name, `CREATE ROLE "`+r+`"`); err != nil {
			return err
		}
	}
	if _, err := v.Docker.Run(ctx, "cp", path, name+":"+inside); err != nil {
		return err
	}
	var cmd []string
	switch f {
	case Custom:
		cmd = []string{"pg_restore", "-U", "postgres", "-d", "postgres", "--no-owner", "--no-privileges", "--exit-on-error", inside}
	case GzSQL:
		cmd = []string{"bash", "-c", "set -o pipefail; gunzip -c " + inside + " | psql -U postgres -d postgres -X -q -v ON_ERROR_STOP=1"}
	default:
		cmd = []string{"psql", "-U", "postgres", "-d", "postgres", "-X", "-q", "-v", "ON_ERROR_STOP=1", "-f", inside}
	}
	_, err := v.Docker.Run(ctx, append([]string{"exec", name}, cmd...)...)
	return err
}

// Evaluate compares the output of a check query with its limits.
func Evaluate(ch config.Check, out string) (string, error) {
	out = strings.TrimSpace(out)
	n, err := strconv.ParseFloat(out, 64)
	if err != nil {
		return "", fmt.Errorf("la consulta debe devolver un solo número, devolvió %q", out)
	}
	switch {
	case ch.Equals != nil && n != *ch.Equals:
		return "", fmt.Errorf("dio %s, se esperaba %g", out, *ch.Equals)
	case ch.Min != nil && n < *ch.Min:
		return "", fmt.Errorf("dio %s, el mínimo es %g", out, *ch.Min)
	case ch.Max != nil && n > *ch.Max:
		return "", fmt.Errorf("dio %s, el máximo es %g", out, *ch.Max)
	}
	return out, nil
}
