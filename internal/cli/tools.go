package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Josu04/lazaro/internal/config"
	"github.com/Josu04/lazaro/internal/docker"
	"github.com/Josu04/lazaro/internal/history"
	"github.com/Josu04/lazaro/internal/ui"
	"github.com/Josu04/lazaro/internal/verify"
)

const template = `# Configuración de Lázaro
source: ./backups/*.dump   # se verifica el archivo más reciente
image: postgres:17-alpine
max_age: 26h               # falla si el backup es más antiguo
timeout: 10m
# roles: [app]             # roles que el volcado necesita
checks:
  - name: hay tablas
    query: SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public'
    min: 1
`

func (a *app) initCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Crea un lazaro.yaml de ejemplo",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			// O_EXCL: never overwrite an existing config.
			f, err := os.OpenFile(a.config, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
			if errors.Is(err, os.ErrExist) {
				return fmt.Errorf("%s ya existe, no lo toco", a.config)
			}
			if err != nil {
				return err
			}
			_, werr := f.WriteString(template)
			if err := errors.Join(werr, f.Close()); err != nil {
				return err
			}
			ui.Hint("Creado " + a.config + ". Edítalo y ejecuta: lazaro check")
			return nil
		},
	}
}

func (a *app) doctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Revisa que todo esté listo para verificar",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ui.Title("doctor")
			failed := false
			report := func(name, detail string, err error) {
				if err != nil {
					failed, detail = true, err.Error()
				}
				ui.Line(err == nil, name, detail, 0)
			}
			path, err := exec.LookPath("docker")
			report("Docker instalado", path, err)
			v, err := docker.Ping(cmd.Context(), docker.CLI{})
			report("Docker en marcha", v, err)
			cfg, err := config.Load(a.config)
			report("Configuración", a.config, err)
			if cfg != nil {
				b, err := cfg.Latest()
				report("Backup encontrado", b.Path, err)
			}
			if failed {
				return errors.New("hay cosas que arreglar")
			}
			return nil
		},
	}
}

func (a *app) historyCmd() *cobra.Command {
	var last int
	cmd := &cobra.Command{
		Use:   "history",
		Short: "Muestra las últimas verificaciones",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			reports, err := history.Read(history.Path(filepath.Dir(a.config)))
			if err != nil {
				return err
			}
			if len(reports) == 0 {
				ui.Hint("Todavía no hay verificaciones.")
				return nil
			}
			if last > 0 && len(reports) > last {
				reports = reports[len(reports)-last:]
			}
			ui.Title("historial")
			for _, r := range reports {
				ui.Line(r.OK, r.Time.Format("2006-01-02 15:04")+"  "+filepath.Base(r.Backup)+"  "+size(r.Size), firstFailure(r), r.Duration)
			}
			return nil
		},
	}
	cmd.Flags().IntVarP(&last, "last", "n", 10, "cuántas mostrar (0 = todas)")
	return cmd
}

func firstFailure(r verify.Report) string {
	for _, s := range r.Steps {
		if !s.OK {
			return s.Name + ": " + s.Detail
		}
	}
	return ""
}

func (a *app) cleanCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "clean",
		Short: "Borra los contenedores temporales de Lázaro",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			run := docker.CLI{}
			out, err := run.Run(cmd.Context(), "ps", "-aq", "--filter", "label="+verify.Label)
			if err != nil {
				return err
			}
			ids := strings.Fields(out)
			if len(ids) > 0 {
				if _, err := run.Run(cmd.Context(), append([]string{"rm", "-f", "-v"}, ids...)...); err != nil {
					return err
				}
			}
			ui.Hint(fmt.Sprintf("Contenedores borrados: %d", len(ids)))
			return nil
		},
	}
}
