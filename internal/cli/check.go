package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/Josu04/lazaro/internal/config"
	"github.com/Josu04/lazaro/internal/docker"
	"github.com/Josu04/lazaro/internal/history"
	"github.com/Josu04/lazaro/internal/ui"
	"github.com/Josu04/lazaro/internal/verify"
)

func (a *app) checkCmd() *cobra.Command {
	var asJSON, keep, dry bool
	cmd := &cobra.Command{
		Use:   "check [archivo]",
		Short: "Restaura el último backup (o el indicado) y lo comprueba",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(a.config)
			if err != nil {
				return err
			}
			var backup config.Backup
			if len(args) == 1 {
				info, err := os.Stat(args[0])
				if err != nil {
					return err
				}
				backup = config.Backup{Path: args[0], Size: info.Size(), ModTime: info.ModTime()}
			} else if backup, err = cfg.Latest(); err != nil {
				return err
			}
			if backup.Path, err = filepath.Abs(backup.Path); err != nil {
				return err
			}

			if dry {
				ui.Title("simulación")
				ui.Hint(fmt.Sprintf("  backup: %s (%s)\n  imagen: %s\n  comprobaciones: %d",
					backup.Path, size(backup.Size), cfg.Image, len(cfg.Checks)))
				return nil
			}
			run := docker.CLI{}
			if _, err := docker.Ping(cmd.Context(), run); err != nil {
				return err
			}

			hist := history.Path(cfg.Dir())
			past, err := history.Read(hist)
			if err != nil {
				return err
			}

			opt := verify.Options{Keep: keep}
			if !asJSON {
				ui.Title(filepath.Base(backup.Path) + " · " + size(backup.Size))
				if prev, shrunk := history.Shrunk(past, backup.Size); shrunk {
					ui.Warn(fmt.Sprintf("pesa menos de la mitad que el último válido (%s)", size(prev)))
				}
				stop := func() {}
				opt.OnStart = func(name string) { stop = ui.Spin(name) }
				opt.OnStep = func(s verify.Step) {
					stop()
					ui.Line(s.OK, s.Name, s.Detail, s.Duration)
				}
			}

			rep, container, err := verify.Verifier{Docker: run}.Run(cmd.Context(), cfg, backup, opt)
			if err != nil {
				return err
			}
			// A cancelled run says nothing about the backup: do not record it.
			if cmd.Context().Err() != nil {
				return errors.New("verificación cancelada")
			}
			if err := history.Append(hist, rep); err != nil {
				fmt.Fprintln(os.Stderr, "aviso: no se pudo guardar el historial:", err)
			}

			if asJSON {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				if err := enc.Encode(rep); err != nil {
					return err
				}
			} else {
				ui.Verdict(rep.OK, rep.Duration)
				if len(cfg.Checks) == 0 {
					ui.Warn("sin comprobaciones: solo se ha probado la restauración")
				}
			}
			if container != "" {
				fmt.Fprintf(os.Stderr, "\nContenedor conservado:\n  docker exec -it %s psql -U postgres\n  lazaro clean\n", container)
			}
			if !rep.OK {
				return errBadBackup
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "salida en JSON")
	cmd.Flags().BoolVar(&keep, "keep", false, "no borrar el contenedor, para inspeccionarlo")
	cmd.Flags().BoolVar(&dry, "dry-run", false, "enseñar qué se haría sin usar Docker")
	return cmd
}

func size(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GiB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}
