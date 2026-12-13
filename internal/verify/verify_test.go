package verify

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/Josu04/Lazaro/internal/config"
)

type fake struct {
	calls  [][]string
	failOn string
	out    string
}

func (f *fake) Run(_ context.Context, args ...string) (string, error) {
	f.calls = append(f.calls, args)
	if f.failOn != "" && slices.Contains(args, f.failOn) {
		return "", errors.New("boom")
	}
	return f.out, nil
}

func (f *fake) removed() bool {
	return slices.ContainsFunc(f.calls, func(c []string) bool { return c[0] == "rm" })
}

func backup(t *testing.T, content string) config.Backup {
	t.Helper()
	p := filepath.Join(t.TempDir(), "b.dump")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return config.Backup{Path: p, Size: int64(len(content)), ModTime: time.Now()}
}

func TestDetect(t *testing.T) {
	for content, want := range map[string]Format{"PGDMPxxxx": Custom, "\x1f\x8b\x08": GzSQL, "-- sql": SQL, "a": SQL} {
		got, err := Detect(backup(t, content).Path)
		if err != nil || got != want {
			t.Errorf("Detect(%q) = %q, %v; want %q", content, got, err, want)
		}
	}
	if _, err := Detect(backup(t, "").Path); err == nil {
		t.Error("empty file must fail")
	}
}

func TestEvaluate(t *testing.T) {
	five := 5.0
	cases := []struct {
		check config.Check
		out   string
		ok    bool
	}{
		{config.Check{Min: &five}, "5", true},
		{config.Check{Min: &five}, "4", false},
		{config.Check{Max: &five}, "6", false},
		{config.Check{Equals: &five}, "5", true},
		{config.Check{Min: &five}, "", false},
	}
	for _, c := range cases {
		if _, err := Evaluate(c.check, c.out); (err == nil) != c.ok {
			t.Errorf("Evaluate(%q) error = %v, want ok=%v", c.out, err, c.ok)
		}
	}
}

func TestRun(t *testing.T) {
	one := 1.0
	cfg := &config.Config{Image: "postgres:17", Timeout: time.Minute,
		Checks: []config.Check{{Name: "rows", Query: "q", Min: &one}}}

	for name, tc := range map[string]struct {
		failOn string
		ok     bool
	}{
		"good":            {"", true},
		"restore fails":   {"pg_restore", false},
		"container fails": {"run", false},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fake{failOn: tc.failOn, out: "3"}
			rep, _, err := Verifier{Docker: f}.Run(context.Background(), cfg, backup(t, "PGDMPdata"), Options{})
			if err != nil || rep.OK != tc.ok {
				t.Fatalf("ok = %v, err = %v; steps %+v", rep.OK, err, rep.Steps)
			}
			if !f.removed() {
				t.Error("container was not removed")
			}
		})
	}
}
