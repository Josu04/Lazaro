package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/Josu04/lazaro/internal/docker"
	"github.com/Josu04/lazaro/internal/ui"
	"github.com/Josu04/lazaro/internal/verify"
)

const demoImage = "postgres:17-alpine"

const demoSQL = `CREATE TABLE clientes (id serial PRIMARY KEY, nombre text NOT NULL, alta timestamptz DEFAULT now());
INSERT INTO clientes (nombre) SELECT 'Cliente ' || n FROM generate_series(1, 500) n;`

const demoConfig = `source: ./backups/*.dump
image: ` + demoImage + `
checks:
  - name: hay al menos 500 clientes
    query: SELECT count(*) FROM clientes
    min: 500
`

func (a *app) demoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "demo [carpeta]",
		Short: "Genera backups de ejemplo, buenos y malos, para probar",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := "lazaro-demo"
			if len(args) == 1 {
				dir = args[0]
			}
			if _, err := os.Stat(dir); err == nil {
				return fmt.Errorf("%s ya existe; bórrala o elige otra carpeta", dir)
			}
			run := docker.CLI{}
			if _, err := docker.Ping(cmd.Context(), run); err != nil {
				return err
			}
			ui.Title("preparando la demo")
			stop := ui.Spin("Generando backups (la primera vez descarga PostgreSQL)")
			err := buildDemo(cmd.Context(), run, dir)
			stop()
			if err != nil {
				return err
			}
			ui.Hint(fmt.Sprintf("Listo. Prueba:\n  cd %s\n  lazaro check backups/bueno.dump\n  lazaro check backups/roto.dump\n  lazaro check backups/vacio.dump\n  lazaro history", dir))
			return nil
		},
	}
}

func buildDemo(ctx context.Context, run docker.Runner, dir string) error {
	backups := filepath.Join(dir, "backups")
	name := fmt.Sprintf("lazaro-demo-%d", time.Now().UnixNano())
	defer func() {
		c, stop := context.WithTimeout(context.Background(), 30*time.Second)
		defer stop()
		_, _ = run.Run(c, "rm", "-f", "-v", name)
	}()
	if _, err := run.Run(ctx, "run", "-d", "--name", name, "--label", verify.Label,
		"--network", "none", "-e", "POSTGRES_HOST_AUTH_METHOD=trust", demoImage); err != nil {
		return err
	}
	if err := (verify.Verifier{Docker: run}).WaitReady(ctx, name); err != nil {
		return err
	}
	// Created only now, so a failed start does not leave a half-made folder.
	if err := os.MkdirAll(backups, 0o755); err != nil {
		return err
	}
	for _, args := range [][]string{
		{"exec", name, "psql", "-U", "postgres", "-v", "ON_ERROR_STOP=1", "-c", demoSQL},
		{"exec", name, "pg_dump", "-U", "postgres", "-Fc", "-f", "/tmp/bueno.dump", "postgres"},
		{"cp", name + ":/tmp/bueno.dump", filepath.Join(backups, "bueno.dump")},
		// A half-empty table restores fine; only the checks can catch it.
		{"exec", name, "psql", "-U", "postgres", "-v", "ON_ERROR_STOP=1", "-c", "DELETE FROM clientes WHERE id > 20"},
		{"exec", name, "pg_dump", "-U", "postgres", "-Fc", "-f", "/tmp/vacio.dump", "postgres"},
		{"cp", name + ":/tmp/vacio.dump", filepath.Join(backups, "vacio.dump")},
	} {
		if _, err := run.Run(ctx, args...); err != nil {
			return err
		}
	}
	// The broken backup is the good one cut in half, like an interrupted copy.
	good, err := os.ReadFile(filepath.Join(backups, "bueno.dump"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(backups, "roto.dump"), good[:len(good)/2], 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "lazaro.yaml"), []byte(demoConfig), 0o644)
}
