package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/fdbiondi/learning-tracker/internal/desktopentry"
)

// desktopEntryCmd is "learn desktop-entry install": the launcher entry of
// learn-desktop (F4), which must sit next to the learn binary (go install).
func (a *app) desktopEntryCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "desktop-entry",
		Short: "Entrada del lanzador para la app de escritorio (learn-desktop)",
	}
	var force, dry bool
	install := &cobra.Command{
		Use:   "install",
		Short: "Escribir learn-desktop.desktop y su ícono en ~/.local/share/",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			exe, err := os.Executable()
			if err != nil {
				return err
			}
			if exe, err = filepath.EvalSymlinks(exe); err != nil {
				return err
			}
			bin := filepath.Join(filepath.Dir(exe), desktopentry.Name)
			dir, err := desktopentry.DataDir()
			if err != nil {
				return err
			}
			files, err := desktopentry.Install(dir, bin, force, dry)
			if err != nil {
				return err
			}
			for _, f := range files {
				fmt.Fprintf(a.out, "%s: %s\n", f.Path, f.Result)
			}
			fmt.Fprintf(a.out, "binario: %s\n", bin)
			if _, err := os.Stat(bin); err != nil {
				fmt.Fprintf(a.out, "aviso: no existe %s (go install -tags desktop,production,webkit2_41 ./cmd/learn-desktop)\n", bin)
			}
			return nil
		},
	}
	install.Flags().BoolVar(&force, "force", false, "reescribir los archivos si difieren")
	install.Flags().BoolVar(&dry, "dry-run", false, "mostrar qué haría sin escribir")
	c.AddCommand(install)
	return c
}
