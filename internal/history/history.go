// Package history keeps one JSON line per verification.
package history

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/Josu04/Lazaro/internal/verify"
)

// Path is the history file that belongs to a config folder.
func Path(dir string) string { return filepath.Join(dir, ".lazaro", "history.jsonl") }

// Append adds a report to the history.
func Append(path string, r verify.Report) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	return errors.Join(json.NewEncoder(f).Encode(r), f.Close())
}

// Read returns all reports, oldest first. Damaged lines are skipped.
func Read(path string) ([]verify.Report, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []verify.Report
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for s.Scan() {
		var r verify.Report
		if json.Unmarshal(s.Bytes(), &r) == nil {
			out = append(out, r)
		}
	}
	return out, s.Err()
}

// Shrunk reports whether size is less than half of the last good backup,
// and returns that previous size.
func Shrunk(past []verify.Report, size int64) (int64, bool) {
	for i := len(past) - 1; i >= 0; i-- {
		if past[i].OK {
			return past[i].Size, size < past[i].Size/2
		}
	}
	return 0, false
}
