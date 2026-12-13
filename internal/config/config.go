// Package config loads lazaro.yaml and locates the backup to verify.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"go.yaml.in/yaml/v3"
)

// Check is a query that must return a single number within the given limits.
type Check struct {
	Name   string   `yaml:"name"`
	Query  string   `yaml:"query"`
	Min    *float64 `yaml:"min"`
	Max    *float64 `yaml:"max"`
	Equals *float64 `yaml:"equals"`
}

// Config is the content of lazaro.yaml.
type Config struct {
	Source  string        `yaml:"source"`
	Image   string        `yaml:"image"`
	MaxAge  time.Duration `yaml:"max_age"`
	Timeout time.Duration `yaml:"timeout"`
	Roles   []string      `yaml:"roles"`
	Checks  []Check       `yaml:"checks"`

	dir string
}

var roleName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Dir is the folder that holds the config file.
func (c *Config) Dir() string { return c.dir }

// Load reads and validates a config file. Unknown keys are errors.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("no existe %s (créalo con: lazaro init)", path)
	}
	if err != nil {
		return nil, err
	}

	cfg := &Config{Image: "postgres:17-alpine", Timeout: 10 * time.Minute, dir: filepath.Dir(path)}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

func (c *Config) validate() error {
	if c.Source == "" {
		return errors.New("falta «source»")
	}
	if c.Timeout <= 0 {
		return errors.New("«timeout» debe ser mayor que cero")
	}
	for _, r := range c.Roles {
		if !roleName.MatchString(r) {
			return fmt.Errorf("rol no válido: %q", r)
		}
	}
	for i, ch := range c.Checks {
		if ch.Name == "" || ch.Query == "" {
			return fmt.Errorf("la comprobación %d necesita «name» y «query»", i+1)
		}
		if ch.Min == nil && ch.Max == nil && ch.Equals == nil {
			return fmt.Errorf("la comprobación %q necesita «min», «max» o «equals»", ch.Name)
		}
	}
	return nil
}

// Backup is a backup file found on disk.
type Backup struct {
	Path    string
	Size    int64
	ModTime time.Time
}

// Latest returns the most recently modified file matching source.
func (c *Config) Latest() (Backup, error) {
	pattern := c.Source
	if !filepath.IsAbs(pattern) {
		pattern = filepath.Join(c.dir, pattern)
	}
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return Backup{}, fmt.Errorf("patrón no válido %q: %w", c.Source, err)
	}
	var latest Backup
	for _, m := range matches {
		info, err := os.Stat(m)
		if err != nil || info.IsDir() {
			continue
		}
		if latest.Path == "" || info.ModTime().After(latest.ModTime) {
			latest = Backup{Path: m, Size: info.Size(), ModTime: info.ModTime()}
		}
	}
	if latest.Path == "" {
		return Backup{}, fmt.Errorf("no hay ningún backup que coincida con %q", c.Source)
	}
	return latest, nil
}
