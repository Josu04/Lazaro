// Package cli defines the lazaro commands.
package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/spf13/cobra"
)

// Version is set at build time with -ldflags.
var Version = "dev"

// errBadBackup makes «check» exit with 1; any other error exits with 2.
var errBadBackup = errors.New("backup no válido")

type app struct{ config string }

// Execute runs the command line and returns the exit code.
func Execute(ctx context.Context) int {
	// «go install» does not run -ldflags, but it records the module version.
	if info, ok := debug.ReadBuildInfo(); ok && Version == "dev" && info.Main.Version != "" {
		Version = info.Main.Version
	}
	a := &app{}
	root := &cobra.Command{
		Use:           "lazaro",
		Short:         "Comprueba que tus backups se pueden restaurar",
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.PersistentFlags().StringVarP(&a.config, "config", "c", "lazaro.yaml", "archivo de configuración")
	root.AddCommand(a.checkCmd(), a.initCmd(), a.doctorCmd(), a.demoCmd(), a.historyCmd(), a.cleanCmd())

	switch err := root.ExecuteContext(ctx); {
	case err == nil:
		return 0
	case errors.Is(err, errBadBackup):
		return 1
	default:
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}
}
