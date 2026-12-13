package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoad(t *testing.T) {
	cases := map[string]struct {
		yaml string
		ok   bool
	}{
		"minimal":        {"source: ./*.dump", true},
		"missing source": {"image: postgres:17", false},
		"unknown key":    {"source: x\nmax_ag: 1h", false},
		"bad role":       {"source: x\nroles: ['a\"; DROP']", false},
		"check no limit": {"source: x\nchecks: [{name: a, query: q}]", false},
		"check no query": {"source: x\nchecks: [{name: a, min: 1}]", false},
		"zero timeout":   {"source: x\ntimeout: 0s", false},
		"full":           {"source: x\nmax_age: 26h\nroles: [app]\nchecks: [{name: a, query: q, min: 1}]", true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "lazaro.yaml")
			write(t, p, tc.yaml)
			if _, err := Load(p); (err == nil) != tc.ok {
				t.Errorf("error = %v, want ok=%v", err, tc.ok)
			}
		})
	}
}

func TestLatest(t *testing.T) {
	dir := t.TempDir()
	cfg := &Config{Source: "*.dump", dir: dir}
	if _, err := cfg.Latest(); err == nil {
		t.Fatal("no files must fail")
	}
	old := filepath.Join(dir, "z-old.dump")
	write(t, old, "a")
	write(t, filepath.Join(dir, "a-new.dump"), "bb")
	past := time.Now().Add(-time.Hour)
	if err := os.Chtimes(old, past, past); err != nil {
		t.Fatal(err)
	}
	b, err := cfg.Latest()
	if err != nil || filepath.Base(b.Path) != "a-new.dump" || b.Size != 2 {
		t.Fatalf("got %+v, %v", b, err)
	}
}
