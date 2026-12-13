package history

import (
	"os"
	"testing"

	"github.com/Josu04/lazaro/internal/verify"
)

func TestAppendAndRead(t *testing.T) {
	path := Path(t.TempDir())
	if got, err := Read(path); err != nil || len(got) != 0 {
		t.Fatalf("missing file: %v, %v", got, err)
	}
	if err := Append(path, verify.Report{Backup: "one", OK: true}); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("damaged\n"); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := Append(path, verify.Report{Backup: "two"}); err != nil {
		t.Fatal(err)
	}
	got, err := Read(path)
	if err != nil || len(got) != 2 || got[0].Backup != "one" || got[1].Backup != "two" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestShrunk(t *testing.T) {
	past := []verify.Report{{Size: 100, OK: true}, {Size: 1, OK: false}}
	if prev, shrunk := Shrunk(past, 49); !shrunk || prev != 100 {
		t.Errorf("49 vs last good 100: %d, %v", prev, shrunk)
	}
	if _, shrunk := Shrunk(past, 60); shrunk {
		t.Error("60 is not less than half of 100")
	}
	if _, shrunk := Shrunk(nil, 1); shrunk {
		t.Error("no history must not warn")
	}
}
