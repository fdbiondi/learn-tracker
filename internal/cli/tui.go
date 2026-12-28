package cli

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/fdbiondi/learning-tracker/internal/importer"
	"github.com/fdbiondi/learning-tracker/internal/tui"
)

func (a *app) tuiCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Abrir la TUI (tablero de salidas)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := os.Stat(a.cfg.CoursesPath()); err != nil {
				return fmt.Errorf("no existe la carpeta de cursos %s (ver `learn config`)", a.cfg.CoursesPath())
			}
			m := tui.New(tui.Options{Store: a.store(), VaultPath: a.cfg.VaultPath, Now: Now, Fetch: a.fetch(), Failed: importer.DefaultFailLog()})
			_, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
			return err
		},
	}
}
